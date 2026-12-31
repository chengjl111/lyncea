package collector

import (
	"context"
	"errors"

	"net"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

type link struct {
	models.NetworkInterfaceStats
	index string
}

func readNetwork() (map[string]link, error) {
	raw, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return nil, err
	}
	links := map[string]link{}
	for _, line := range strings.Split(string(raw), "\n") {
		before, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		name := strings.TrimSpace(before)
		f := strings.Fields(rest)
		if len(f) < 12 || name == "" || strings.Contains(name, "/") {
			return nil, errors.New("invalid interface counters")
		}
		var v [8]uint64
		for i, k := range []int{0, 1, 2, 3, 8, 9, 10, 11} {
			v[i], err = strconv.ParseUint(f[k], 10, 64)
			if err != nil {
				return nil, err
			}
		}
		idx, _ := os.ReadFile("/sys/class/net/" + name + "/ifindex")
		links[name] = link{models.NetworkInterfaceStats{Name: name, RXBytes: v[0], RXPackets: v[1], RXErrors: v[2], RXDropped: v[3], TXBytes: v[4], TXPackets: v[5], TXErrors: v[6], TXDropped: v[7]}, string(idx)}
	}
	if len(links) == 0 {
		return nil, errors.New("no visible interfaces")
	}
	return links, nil
}
func linkDelta(a, b link, t float64) *models.InterfaceRate {
	if t <= 0 || a.index == "" || a.index != b.index || b.RXBytes < a.RXBytes || b.TXBytes < a.TXBytes || b.RXPackets < a.RXPackets || b.TXPackets < a.TXPackets || b.RXErrors < a.RXErrors || b.TXErrors < a.TXErrors || b.RXDropped < a.RXDropped || b.TXDropped < a.TXDropped {
		return nil
	}
	return &models.InterfaceRate{RX: float64(b.RXBytes-a.RXBytes) / t, TX: float64(b.TXBytes-a.TXBytes) / t,
		Packets: (b.RXPackets - a.RXPackets) + (b.TXPackets - a.TXPackets),
		Drops:   (b.RXDropped - a.RXDropped) + (b.TXDropped - a.TXDropped),
		Errors:  (b.RXErrors - a.RXErrors) + (b.TXErrors - a.TXErrors)}
}
func networkStats(a, b *sample) (any, error) {
	if b.netErr != nil {
		return nil, b.netErr
	}
	var d models.NetworkStats
	var packets, drops uint64
	total := &models.InterfaceRate{}
	complete := a.netErr == nil && len(a.net) == len(b.net)
	for name, l := range b.net {
		row := l.NetworkInterfaceStats
		d.ErrorCount += row.RXErrors + row.TXErrors
		packets += row.RXPackets + row.TXPackets
		drops += row.RXDropped + row.TXDropped
		row.Rate = linkDelta(a.net[name], l, b.at.Sub(a.at).Seconds())
		if w := row.Rate; w != nil {
			total.RX += w.RX
			total.TX += w.TX
			total.Packets += w.Packets
			total.Drops += w.Drops
			total.Errors += w.Errors
		} else {
			complete = false
		}
		d.Interfaces = append(d.Interfaces, row)
	}
	sort.Slice(d.Interfaces, func(i, j int) bool { return d.Interfaces[i].Name < d.Interfaces[j].Name })
	if packets+drops > 0 {
		d.DropRatio = float64(drops) / float64(packets+drops)
	}
	if !complete {
		return d, errors.New("interface changed, reset or missing baseline")
	}
	d.Window = total
	return d, nil
}
func readTCP() (models.TCPWindow, error) {
	var t models.TCPWindow
	raw, err := os.ReadFile("/proc/net/snmp")
	if err != nil {
		return t, err
	}
	var keys []string
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "Tcp:") {
			continue
		}
		f := strings.Fields(line)
		if keys == nil {
			keys = f
			continue
		}
		if len(keys) != len(f) {
			break
		}
		found := 0
		for i, k := range keys {
			switch k {
			case "OutSegs":
				t.Out, err = strconv.ParseUint(f[i], 10, 64)
			case "RetransSegs":
				t.Retrans, err = strconv.ParseUint(f[i], 10, 64)
			case "CurrEstab":
				t.Current, err = strconv.Atoi(f[i])
			default:
				continue
			}
			if err != nil {
				return t, err
			}
			found++
		}
		if found == 3 {
			return t, nil
		}
	}
	return t, errors.New("TCP counters missing")
}
func tcpStats(a, b *sample) (any, error) {
	if b.tcpErr != nil {
		return nil, b.tcpErr
	}
	d := models.TCPStats{RetransmissionSegments: b.tcp.Retrans, OutSegments: b.tcp.Out, Established: b.tcp.Current}
	if d.OutSegments > 0 {
		d.RetransmissionRate = float64(d.RetransmissionSegments) / float64(d.OutSegments)
	}
	raw, _ := os.ReadFile("/proc/net/sockstat")
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "TCP:") {
			continue
		}
		f := strings.Fields(line)
		for i := 1; i+1 < len(f); i += 2 {
			if f[i] == "tw" {
				n, err := strconv.Atoi(f[i+1])
				if err == nil {
					d.TimeWait = n
					d.StatesAvailable = true
				}
			}
		}
	}
	if a.tcpErr != nil || !b.at.After(a.at) || b.tcp.Out < a.tcp.Out || b.tcp.Retrans < a.tcp.Retrans {
		return d, errors.New("TCP counters reset or missing baseline")
	}
	d.Window = &models.TCPWindow{Out: b.tcp.Out - a.tcp.Out, Retrans: b.tcp.Retrans - a.tcp.Retrans}
	return d, nil
}

func dnsStats(ctx context.Context, target string) (any, error) {
	data, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return nil, err
	}
	result := models.DNSStats{Target: target}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "nameserver" {
			result.Count++
		}
	}
	if target == "" {
		return result, nil
	}
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	_, err = net.DefaultResolver.LookupHost(probe, target)
	result.DurationMillis = time.Since(start).Milliseconds()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		result.Error = "lookup failed"
		var de *net.DNSError
		if errors.As(err, &de) {
			switch {
			case de.IsTimeout:
				result.Error = "lookup timeout"
			case de.IsNotFound:
				result.Error = "name not found"
			}
		}
	} else {
		result.Resolved = true
	}
	return result, nil
}
func routeStats() (any, error) {
	raw, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return nil, err
	}
	result := models.RouteStats{}
	lines := strings.Split(string(raw), "\n")
	if !strings.Contains(lines[0], "Destination") {
		return nil, errors.New("invalid IPv4 route table")
	}
	for _, line := range lines[1:] {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) < 8 {
			return nil, errors.New("short IPv4 route entry")
		}
		flags, err := strconv.ParseUint(f[3], 16, 32)
		if err != nil {
			return nil, err
		}
		if f[1] == "00000000" && f[7] == "00000000" && flags&1 != 0 && flags&0x200 == 0 {
			result.DefaultRoute = true
			result.Interface = f[0]
			break
		}
	}
	return result, nil
}
func serviceStats(ctx context.Context) (any, error) {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		if os.IsNotExist(err) {
			return nil, errUnsupported
		}
		return nil, err
	}
	child, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	cmd := exec.CommandContext(child, "/usr/bin/systemctl", "--failed", "--plain", "--no-legend", "--no-pager", "--full")
	cmd.Env = []string{"LC_ALL=C", "SYSTEMD_COLORS=0"}
	cmd.WaitDelay = 200 * time.Millisecond
	output, err := cmd.Output()
	if child.Err() != nil {
		return nil, child.Err()
	}
	if err != nil {
		return nil, err
	}
	units := parseFailedUnits(string(output))
	result := models.SystemdStats{Available: true, FailedUnits: units, Count: len(units)}
	if len(units) > 32 {
		result.FailedUnits = units[:32]
	}
	return result, nil
}

func parseFailedUnits(output string) []string {
	failed := make([]string, 0)
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		unit := fields[0]
		if unit == "●" && len(fields) > 1 {
			unit = fields[1]
		}
		failed = append(failed, unit)
	}
	return failed
}
