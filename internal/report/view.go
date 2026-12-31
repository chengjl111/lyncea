package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

// All renderers use recorded data only, including when inspecting older packages.
type view struct {
	host   models.Snapshot
	cpu    models.CPUStats
	mem    models.MemoryStats
	disk   models.FilesystemStats
	net    models.NetworkStats
	tcp    models.TCPStats
	dns    models.DNSStats
	route  models.RouteStats
	proc   models.ProcessStats
	units  models.SystemdStats
	items  map[string]models.Evidence
	fields map[string]map[string]json.RawMessage
	issues []string
}

func load(s models.Snapshot) *view {
	v := &view{host: s, items: map[string]models.Evidence{}, fields: map[string]map[string]json.RawMessage{}}
	for _, x := range []struct {
		name string
		out  any
	}{
		{"cpu", &v.cpu}, {"memory", &v.mem}, {"filesystem", &v.disk}, {"network", &v.net}, {"tcp", &v.tcp}, {"dns", &v.dns}, {"route", &v.route}, {"process", &v.proc}, {"systemd", &v.units},
	} {
		var e models.Evidence
		for _, i := range s.Evidence {
			if i.Type == x.name {
				e = i
				break
			}
		}
		if e.Type == "" {
			v.issues = append(v.issues, x.name+" missing")
			continue
		}
		v.items[x.name] = e
		if e.Status != models.EvidenceSuccess {
			v.issues = append(v.issues, x.name+" "+string(e.Status))
		}
		if e.Status != models.EvidenceSuccess && e.Status != models.EvidencePartial {
			continue
		}
		var f map[string]json.RawMessage
		if json.Unmarshal(e.Data, &f) != nil || len(f) == 0 || json.Unmarshal(e.Data, x.out) != nil {
			v.issues = append(v.issues, x.name+" invalid")
			if x.name == "process" {
				v.proc.Top = nil
			}
			continue
		}
		v.fields[x.name] = f
	}
	sort.SliceStable(v.net.Interfaces, func(i, j int) bool {
		a, b := v.net.Interfaces[i], v.net.Interfaces[j]
		if a.Name == "lo" {
			return false
		}
		if b.Name == "lo" {
			return true
		}
		if a.Rate == nil || b.Rate == nil {
			return a.Rate != nil
		}
		return a.Rate.RX+a.Rate.TX > b.Rate.RX+b.Rate.TX
	})
	sort.SliceStable(v.disk.Devices, func(i, j int) bool {
		x, y := v.disk.Devices[i], v.disk.Devices[j]
		return x.ReadBPS+x.WriteBPS > y.ReadBPS+y.WriteBPS
	})
	return v
}
func (v *view) has(name, keys string) bool {
	for _, k := range strings.Fields(keys) {
		if f := v.fields[name][k]; len(f) == 0 || string(f) == "null" {
			return false
		}
	}
	return true
}
func (v *view) missing(name string) string {
	e, ok := v.items[name]
	if !ok {
		return "not collected"
	}
	if e.Status == models.EvidenceSuccess {
		return "incomplete data"
	}
	if e.Status == models.EvidenceUnavailable {
		return "unavailable"
	}
	return strings.TrimSpace(string(e.Status) + " " + safe(e.Error))
}

// Keep control sequences, bidi overrides and line breaks out of terminal cells.
// ASCII also makes clipping independent of the terminal's character width table.
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return '?'
		}
		return r
	}, s)
}
func known(s string) string {
	if s == "" {
		return "n/a"
	}
	return safe(s)
}
func cut(s string, n int) string {
	s = safe(s)
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	if n < 4 {
		return s[:n]
	}
	return s[:n-3] + "..."
}
func size(x float64) string {
	for _, u := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
		if x < 1024 || u == "EiB" {
			if u == "B" {
				return fmt.Sprintf("%.0fB", x)
			}
			return fmt.Sprintf("%.1f%s", x, u)
		}
		x /= 1024
	}
	return "n/a"
}
func bytesText(b uint64) string { return size(float64(b)) }
func percent(p *float64) string {
	if p == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.2f%%", *p)
}
func ratio(x, n uint64) string {
	if n == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.2f%%", float64(x)*100/float64(n))
}
func clockText(t time.Time) string {
	if t.IsZero() {
		return "n/a"
	}
	return t.UTC().Format("2006-01-02 15:04:05.000Z")
}
func window(e models.Evidence) string {
	if e.SampleWindowMillis <= 0 {
		return "snapshot"
	}
	return (time.Duration(e.SampleWindowMillis) * time.Millisecond).String()
}
func (v *view) uptime() string {
	s := v.host.UptimeSeconds
	if s <= 0 {
		return "n/a"
	}
	return fmt.Sprintf("%dd %02dh%02dm", s/86400, s/3600%24, s/60%60)
}
func (v *view) cpuLines() []string {
	c := v.cpu
	busy := "n/a"
	if v.has("cpu", "usage_percent") {
		busy = fmt.Sprintf("%.1f%% busy", c.UsagePercent)
	}
	split := "breakdown n/a"
	if v.has("cpu", "user_percent system_percent idle_percent") {
		split = fmt.Sprintf("user %.1f%%   sys %.1f%%   idle %.1f%%", c.UserPercent, c.SystemPercent, c.IdlePercent)
	}
	load := "n/a"
	if !c.LoadUnavailable && v.has("cpu", "load_1 load_5 load_15") {
		load = fmt.Sprintf("%.2f   %.2f   %.2f", c.Load1, c.Load5, c.Load15)
	}
	cores := "n/a"
	if c.Cores > 0 {
		cores = fmt.Sprint(c.Cores)
	}
	return []string{fmt.Sprintf("%-13s %s   %s CPUs", busy, split, cores), fmt.Sprintf("1/5/15m   %-24s CPU PSI 10s  %s", load, percent(c.Pressure))}
}
func (v *view) memoryLines() []string {
	m := v.mem
	ram := "memory n/a"
	if v.has("memory", "total_bytes used_bytes available_bytes used_percent") && m.TotalBytes > 0 {
		ram = fmt.Sprintf("%.1f%% used   %s / %s   available %s", m.UsedPercent, bytesText(m.UsedBytes), bytesText(m.TotalBytes), bytesText(m.AvailableBytes))
	}
	swap := "n/a"
	if !m.SwapUnavailable && v.has("memory", "swap_total_bytes swap_used_bytes") {
		swap = "off"
		if m.SwapTotalBytes > 0 {
			swap = fmt.Sprintf("%s / %s", bytesText(m.SwapUsedBytes), bytesText(m.SwapTotalBytes))
		}
	}
	return []string{ram, fmt.Sprintf("%-34s RAM PSI 10s  %s", swap, percent(m.Pressure))}
}
func volumeLine(d models.FilesystemStats, current bool) string {
	inode := "n/a"
	if d.InodeTotal > 0 {
		inode = fmt.Sprintf("%.1f%%", d.InodeUsagePercent)
	}
	mode := ""
	if current {
		mode = " rw"
		if d.ReadOnly {
			mode = " RO"
		}
	}
	return fmt.Sprintf("%s%s   %.1f%% used   %s / %s   inode %s", cut(d.MountPoint, 22), mode, d.UsagePercent, bytesText(d.UsedBytes), bytesText(d.TotalBytes), inode)
}
func deviceLine(d models.DiskRate) string {
	return fmt.Sprintf("%-12s read %s/s   write %s/s", cut(d.Device, 12), size(d.ReadBPS), size(d.WriteBPS))
}
func throughput(w *models.InterfaceRate) string {
	if w == nil {
		return "rate n/a"
	}
	return fmt.Sprintf("RX %-11s TX %-11s drops +%d  errors +%d", size(w.RX)+"/s", size(w.TX)+"/s", w.Drops, w.Errors)
}
func (v *view) tcpLine() string {
	t := v.tcp
	states := "states n/a"
	if t.StatesAvailable && v.has("tcp", "established time_wait") {
		states = fmt.Sprintf("CurrEstab %d   TW %d", t.Established, t.TimeWait)
	}
	retrans := "retrans n/a"
	if w := t.Window; w != nil {
		retrans = fmt.Sprintf("retrans %d/%d  %s", w.Retrans, w.Out, ratio(w.Retrans, w.Out))
	} else if v.items["tcp"].SampleWindowMillis == 0 && v.has("tcp", "retransmission_rate out_segments") && t.OutSegments > 0 {
		retrans = fmt.Sprintf("cumulative retrans %.2f%%", 100*t.RetransmissionRate)
	}
	return states + "   " + retrans
}
func (v *view) dnsLine() string {
	if !v.has("dns", "target") {
		return v.missing("dns")
	}
	if v.dns.Target == "" {
		return fmt.Sprintf("resolvers %d, probe off", v.dns.Count)
	}
	result := "resolved"
	if !v.has("dns", "resolved") {
		return "result n/a"
	}
	if !v.dns.Resolved {
		result = "failed"
	}
	if v.host.SchemaVersion == "1.0" {
		return result
	}
	return fmt.Sprintf("%d resolvers, %s in %dms", v.dns.Count, result, v.dns.DurationMillis)
}
func (v *view) routeLine() string {
	if !v.has("route", "default_route") {
		return v.missing("route")
	}
	if !v.route.DefaultRoute {
		return "IPv4 default missing"
	}
	return "IPv4 default via " + known(v.route.Interface)
}
func (v *view) serviceLine() string {
	if !v.has("systemd", "available") || !v.units.Available {
		return v.missing("systemd")
	}
	n := max(v.units.Count, len(v.units.FailedUnits))
	s := fmt.Sprintf("%d failed units", n)
	if n > 0 {
		s += "   " + strings.Join(v.units.FailedUnits, ", ")
	}
	return s
}
func (v *view) processLine() string {
	p := v.proc
	if !v.has("process", "process_count zombie_count") {
		return v.missing("process")
	}
	s := fmt.Sprintf("%d sampled   %d zombies", p.ProcessCount, p.ZombieCount)
	if p.Truncated {
		s += "   TRUNCATED"
	}
	if p.Unreadable > 0 {
		s += fmt.Sprintf("   %d unreadable", p.Unreadable)
	}
	return s
}

const processHeader = "     PID     CPU%         RSS   THR     FD   S   NAME"

func processLine(p models.Process) string {
	fd, cpu := "-", "-"
	if p.FD != nil {
		fd = fmt.Sprint(*p.FD)
	}
	if p.CPU != nil {
		cpu = fmt.Sprintf("%.1f", *p.CPU)
	}
	return fmt.Sprintf("%8d  %7s  %10s  %4d  %5s   %s   %s", p.PID, cpu, bytesText(p.RSS), p.Threads, fd, cut(p.State, 1), cut(p.Name, 32))
}
