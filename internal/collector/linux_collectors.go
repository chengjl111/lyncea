//go:build linux

package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

// A Sampler belongs to one command. It keeps just the previous counters.
type Sampler struct{ previous *sample }
type sample struct {
	at        time.Time
	cpu       [8]uint64
	cpuErr    error
	net       map[string]link
	netErr    error
	tcp       models.TCPWindow
	tcpErr    error
	procs     map[int]proc
	procErr   error
	truncated bool
	missed    int
	disks     map[string]sectors
}

func capture(ctx context.Context, max int) *sample {
	p := &sample{at: time.Now()}
	p.cpu, p.cpuErr = readCPU()
	p.net, p.netErr = readNetwork()
	p.tcp, p.tcpErr = readTCP()
	p.disks = readDisks()
	p.procs, p.truncated, p.missed, p.procErr = readProcesses(ctx, max)
	return p
}

type measurement struct {
	name, path string
	start, end time.Time
	measure    func() (any, error)
}

func (m measurement) Name() string { return m.name }

var errUnsupported = errors.New("systemd unavailable")

func (m measurement) Collect(ctx context.Context, _ Options) (models.Evidence, error) {
	start := m.start
	if start.IsZero() {
		start = time.Now()
	}
	e := models.Evidence{ID: m.name, Type: m.name, Source: m.path, ObservedAt: start.UTC(), Status: models.EvidenceSuccess,
		Provenance: models.Provenance{Source: m.path, Platform: "linux", CollectorVersion: "0.2.0"}}
	if !m.end.IsZero() {
		e.SampleWindowMillis = m.end.Sub(start).Milliseconds()
	}
	v, err := m.measure()
	e.CollectedAt = time.Now().UTC()
	if err != nil {
		if errors.Is(err, errUnsupported) {
			e.Status = models.EvidenceUnavailable
			e.Error = err.Error()
			return e, nil
		}
		if v == nil {
			return e, err
		}
		e.Status = models.EvidencePartial
		e.Error = err.Error()
	}
	e.Data, err = json.Marshal(v)
	return e, err
}
func (s *Sampler) Snapshot(ctx context.Context, o Options) models.Snapshot {
	if o.MaxProcesses <= 0 {
		o.MaxProcesses = 500
	}
	if o.SampleWindow <= 0 {
		o.SampleWindow = 250 * time.Millisecond
	}
	snap := models.Snapshot{SchemaVersion: "1.1", OS: runtime.GOOS, Architecture: runtime.GOARCH, CollectedAt: time.Now().UTC()}
	snap.Hostname, _ = os.Hostname()
	if data, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		snap.Kernel = strings.TrimSpace(string(data))
	}
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		if fields := strings.Fields(string(data)); len(fields) > 0 {
			up, _ := strconv.ParseFloat(fields[0], 64)
			snap.UptimeSeconds = int64(up)
		}
	}
	first := s.previous
	if first == nil {
		first = capture(ctx, o.MaxProcesses)
		timer := time.NewTimer(o.SampleWindow)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
		}
	}
	last := first
	if ctx.Err() == nil {
		last = capture(ctx, o.MaxProcesses)
	}
	s.previous = last
	pair := func(name, path string, fn func(*sample, *sample) (any, error)) Collector {
		return measurement{name, path, first.at, last.at, func() (any, error) { return fn(first, last) }}
	}
	single := func(name, path string, fn func() (any, error)) Collector {
		return measurement{name: name, path: path, measure: fn}
	}
	manager := Manager{Collectors: []Collector{
		pair("cpu", "/proc/stat, /proc/loadavg, /proc/pressure/cpu", cpuStats),
		single("memory", "/proc/meminfo, /proc/pressure/memory", memoryStats),
		pair("filesystem", "statfs, /proc/self/mountinfo, /proc/diskstats", func(a, b *sample) (any, error) { return filesystemStats(ctx, a, b) }),
		pair("process", "/proc/[pid]/stat, fd", processStats),
		pair("network", "/proc/net/dev, sysfs ifindex", networkStats),
		pair("tcp", "/proc/net/snmp, /proc/net/sockstat", tcpStats),
		single("dns", "/etc/resolv.conf", func() (any, error) { return dnsStats(ctx, o.DNSTarget) }),
		single("route", "/proc/net/route", routeStats),
		single("systemd", "systemctl --failed", func() (any, error) { return serviceStats(ctx) }),
	}}
	snap.Evidence = manager.Collect(ctx, o)
	return snap
}

func pressure(kind string) *float64 {
	b, err := os.ReadFile("/proc/pressure/" + kind)
	if err != nil {
		return nil
	}
	line, _, _ := strings.Cut(string(b), "\n")
	if !strings.HasPrefix(line, "some ") {
		return nil
	}
	for _, f := range strings.Fields(line) {
		if s, ok := strings.CutPrefix(f, "avg10="); ok {
			if val, err := strconv.ParseFloat(s, 64); err == nil && val >= 0 && val <= 100 {
				return &val
			}
		}
	}
	return nil
}
func readCPU() ([8]uint64, error) {
	var out [8]uint64
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return out, err
	}
	line, _, _ := strings.Cut(string(b), "\n")
	fields := strings.Fields(line)
	if len(fields) < 9 || fields[0] != "cpu" {
		return out, fmt.Errorf("incomplete CPU counters")
	}
	for i := range out {
		out[i], err = strconv.ParseUint(fields[i+1], 10, 64)
		if err != nil {
			return out, err
		}
	}
	return out, nil
}
func cpuStats(a, b *sample) (any, error) {
	if err := errors.Join(a.cpuErr, b.cpuErr); err != nil {
		return nil, err
	}
	var d [8]uint64
	var total uint64
	for i, v := range b.cpu {
		if v < a.cpu[i] {
			return nil, errors.New("CPU counter reset")
		}
		d[i] = v - a.cpu[i]
		total += d[i]
	}
	if total == 0 {
		return nil, errors.New("no CPU ticks in sample")
	}
	pct := func(x uint64) float64 { return 100 * float64(x) / float64(total) }
	idle := pct(d[3] + d[4])
	data := models.CPUStats{UsagePercent: 100 - idle, IdlePercent: idle, UserPercent: pct(d[0] + d[1]), SystemPercent: pct(d[2] + d[5] + d[6]), Cores: runtime.NumCPU(), Pressure: pressure("cpu")}
	load, _ := os.ReadFile("/proc/loadavg")
	if n, err := fmt.Sscan(string(load), &data.Load1, &data.Load5, &data.Load15); err != nil || n != 3 {
		data.LoadUnavailable = true
		return data, errors.New("load averages unavailable")
	}
	return data, nil
}
func memoryStats() (any, error) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	values := map[string]uint64{}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		v, err := strconv.ParseUint(f[1], 10, 64)
		if err == nil {
			values[f[0]] = v * 1024
		}
	}
	total := values["MemTotal:"]
	available, ok := values["MemAvailable:"]
	if total == 0 || !ok || available > total {
		return nil, errors.New("total or available memory missing or invalid")
	}
	d := models.MemoryStats{TotalBytes: total, AvailableBytes: available, UsedBytes: total - available, UsedPercent: 100 * float64(total-available) / float64(total), Pressure: pressure("memory")}
	swap, hasSwap := values["SwapTotal:"]
	free, hasFree := values["SwapFree:"]
	if !hasSwap || !hasFree || free > swap {
		d.SwapUnavailable = true
		return d, errors.New("swap counters unavailable")
	}
	d.SwapTotalBytes = swap
	d.SwapUsedBytes = swap - free
	if swap > 0 {
		d.SwapUsedPercent = 100 * float64(swap-free) / float64(swap)
	}
	return d, nil
}
