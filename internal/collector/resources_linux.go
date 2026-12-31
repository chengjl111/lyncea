package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/chengjl111/lyncea/pkg/models"
	"golang.org/x/sys/unix"
)

type proc struct {
	row          models.Process
	ticks, start uint64
}

func parseProc(pid int, raw string) (proc, error) {
	// comm can include both spaces and closing parentheses.
	l, r := strings.IndexByte(raw, '('), strings.LastIndexByte(raw, ')')
	if l < 0 || r <= l {
		return proc{}, errors.New("missing process name")
	}
	f := strings.Fields(raw[r+1:])
	if len(f) < 22 {
		return proc{}, errors.New("short process stat")
	}
	// f[0] is field 3 (state). 14,15,20,22 and 24 follow.
	var v [5]uint64
	for i, k := range []int{11, 12, 17, 19, 21} {
		n, err := strconv.ParseUint(f[k], 10, 64)
		if err != nil {
			return proc{}, err
		}
		v[i] = n
	}
	return proc{row: models.Process{PID: pid, Name: raw[l+1 : r], State: f[0], Threads: int(v[2]), RSS: v[4] * uint64(os.Getpagesize())}, ticks: v[0] + v[1], start: v[3]}, nil
}
func readProcesses(ctx context.Context, max int) (map[int]proc, bool, int, error) {
	dir, err := os.Open("/proc")
	if err != nil {
		return nil, false, 0, err
	}
	defer dir.Close()
	result := map[int]proc{}
	missed, seen := 0, 0
	for {
		names, err := dir.Readdirnames(128)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, false, 0, err
		}
		for _, name := range names {
			pid, err := strconv.Atoi(name)
			if err != nil {
				continue
			}
			if ctx.Err() != nil {
				return nil, false, 0, ctx.Err()
			}
			if seen >= max {
				return result, true, missed, nil
			}
			seen++
			raw, err := os.ReadFile("/proc/" + name + "/stat")
			if err != nil {
				if !errors.Is(err, os.ErrNotExist) {
					missed++
				}
				continue
			}
			p, err := parseProc(pid, string(raw))
			if err != nil {
				missed++
				continue
			}
			result[pid] = p
		}
	}
	return result, false, missed, nil
}
func fdCount(p proc) *int {
	root := "/proc/" + strconv.Itoa(p.row.PID)
	f, err := os.Open(root + "/fd")
	if err != nil {
		return nil
	}
	defer f.Close()
	names, err := f.Readdirnames(4097)
	if (err != nil && err != io.EOF) || len(names) > 4096 {
		return nil
	}
	// Don't attach the descriptor count of a different process after PID reuse.
	stat, err := os.ReadFile(root + "/stat")
	if err != nil {
		return nil
	}
	now, err := parseProc(p.row.PID, string(stat))
	if err != nil || p.start != now.start {
		return nil
	}
	count := len(names)
	return &count
}
func processStats(a, b *sample) (any, error) {
	if b.procErr != nil {
		return nil, b.procErr
	}
	d := models.ProcessStats{ProcessCount: len(b.procs), Truncated: b.truncated, Unreadable: b.missed}
	elapsed := b.at.Sub(a.at).Seconds()
	for pid, p := range b.procs {
		row := p.row
		if row.State == "Z" {
			d.ZombieCount++
		}
		d.RSSBytes += row.RSS
		if prev, ok := a.procs[pid]; ok && prev.start == p.start && p.ticks >= prev.ticks && elapsed > 0 {
			// Linux USER_HZ is 100 on the supported amd64 and arm64 targets. One busy core = 100%.
			pct := float64(p.ticks-prev.ticks) / elapsed
			row.CPU = &pct
		}
		d.Top = append(d.Top, row)
	}
	sort.Slice(d.Top, func(i, j int) bool {
		x, y := d.Top[i], d.Top[j]
		var cx, cy float64
		if x.CPU != nil {
			cx = *x.CPU
		}
		if y.CPU != nil {
			cy = *y.CPU
		}
		if cx != cy {
			return cx > cy
		}
		if x.RSS != y.RSS {
			return x.RSS > y.RSS
		}
		return x.PID < y.PID
	})
	if len(d.Top) > 20 {
		d.Top = d.Top[:20]
	}
	for i, p := range d.Top {
		d.Top[i].FD = fdCount(b.procs[p.PID])
	}
	if d.Truncated || b.missed > 0 {
		return d, fmt.Errorf("limited process sample, truncated=%t, unreadable=%d", d.Truncated, b.missed)
	}
	return d, nil
}

type sectors struct{ read, write uint64 }

func readDisks() map[string]sectors {
	data, err := os.ReadFile("/proc/diskstats")
	if err != nil {
		return nil
	}
	out := map[string]sectors{}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) < 14 {
			continue
		}
		name := f[2]
		if strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "ram") {
			continue
		}
		if _, err := os.Stat("/sys/block/" + name); err != nil {
			continue
		}
		read, e1 := strconv.ParseUint(f[5], 10, 64)
		write, e2 := strconv.ParseUint(f[9], 10, 64)
		if e1 == nil && e2 == nil {
			out[name] = sectors{read, write}
		}
		if len(out) >= 64 {
			break
		}
	}
	return out
}
func volume(path, fs string) (models.FilesystemStats, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return models.FilesystemStats{}, err
	}
	if st.Blocks == 0 || st.Bfree > st.Blocks || st.Ffree > st.Files {
		return models.FilesystemStats{}, errors.New("invalid filesystem counters")
	}
	size := uint64(st.Bsize)
	d := models.FilesystemStats{MountPoint: path, Filesystem: fs, TotalBytes: st.Blocks * size, UsedBytes: (st.Blocks - st.Bfree) * size, AvailableBytes: st.Bavail * size, InodeTotal: st.Files, InodeUsed: st.Files - st.Ffree, ReadOnly: st.Flags&unix.ST_RDONLY != 0}
	if d.UsedBytes+d.AvailableBytes > 0 {
		d.UsagePercent = 100 * float64(d.UsedBytes) / float64(d.UsedBytes+d.AvailableBytes)
	}
	if d.InodeTotal > 0 {
		d.InodeUsagePercent = 100 * float64(d.InodeUsed) / float64(d.InodeTotal)
	}
	return d, nil
}
func filesystemStats(ctx context.Context, a, b *sample) (any, error) {
	d, err := volume("/", "")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		d.Note = "mount list unavailable"
	}
	for _, line := range strings.Split(string(data), "\n") {
		left, right, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		fields, tail := strings.Fields(left), strings.Fields(right)
		if len(fields) < 6 || len(tail) < 1 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return d, err
		}
		path := strings.ReplaceAll(fields[4], "\\040", " ")
		fs := tail[0]
		if path == "/" {
			d.Filesystem = fs
			continue
		}
		// Avoid remote, pseudo and automount filesystems.
		switch fs {
		case "ext2", "ext3", "ext4", "xfs", "btrfs", "vfat", "f2fs", "zfs":
		default:
			continue
		}
		if len(d.Mounts) >= 16 {
			d.Note = "limited to 16 additional local mounts"
			break
		}
		vol, err := volume(path, fs)
		if err != nil {
			d.Note = "some local mounts unavailable"
			continue
		}
		d.Mounts = append(d.Mounts, vol)
	}
	seconds := b.at.Sub(a.at).Seconds()
	for name, v := range b.disks {
		u, ok := a.disks[name]
		if !ok || v.read < u.read || v.write < u.write || seconds <= 0 {
			continue
		}
		d.Devices = append(d.Devices, models.DiskRate{Device: name, ReadBPS: float64(v.read-u.read) * 512 / seconds, WriteBPS: float64(v.write-u.write) * 512 / seconds})
	}
	sort.Slice(d.Devices, func(i, j int) bool { return d.Devices[i].Device < d.Devices[j].Device })
	if len(d.Devices) == 0 {
		d.Note = strings.TrimSpace(d.Note + " I/O rates unavailable")
	}
	if d.Note != "" {
		return d, errors.New(d.Note)
	}
	return d, nil
}
