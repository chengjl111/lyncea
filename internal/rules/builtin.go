package rules

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/chengjl111/lyncea/internal/diagnostic"
	"github.com/chengjl111/lyncea/pkg/models"
)

const RuleVersion = "0.2.0"

const (
	CPUUsageWarningThreshold       = 85.0
	LoadMultiplierWarningThreshold = 2.0
	MemoryAvailableWarningPercent  = 10.0
	SwapUsageWarningThreshold      = 50.0
	FilesystemWarningThreshold     = 85.0
	FilesystemCriticalThreshold    = 95.0
	NetworkDropWarningThreshold    = 0.01
	TCPRetransWarningThreshold     = 0.05
)

type check struct {
	value    string
	hit      bool
	critical bool
	skip     string
}

func observed(s string, hit bool) check { return check{value: s, hit: hit} }
func skip(reason string) check          { return check{skip: reason} }

type rule struct {
	id, category, source, title, condition, next string
	eval                                         func(models.Evidence) (check, error)
}

func (r rule) ID() string       { return r.id }
func (r rule) Version() string  { return RuleVersion }
func (r rule) Category() string { return r.category }

// A missing JSON key must never become a measurement of zero during replay.
func inspect[T any](keys string, fn func(T, models.Evidence) check) func(models.Evidence) (check, error) {
	return func(e models.Evidence) (check, error) {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(e.Data, &fields); err != nil {
			return check{}, err
		}
		for _, key := range strings.Fields(keys) {
			if raw := fields[key]; len(raw) == 0 || string(raw) == "null" {
				return skip("missing " + key), nil
			}
		}
		var d T
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return check{}, err
		}
		return fn(d, e), nil
	}
}
func (r rule) Evaluate(ctx context.Context, s models.Snapshot) (models.Finding, error) {
	f := models.Finding{Required: r.source, Condition: r.condition, Title: r.id, Severity: models.SeverityInfo, Status: models.FindingSkipped, Confidence: "unknown", Basis: "missing " + r.source + " evidence", Observed: "n/a"}
	for _, e := range s.Evidence {
		if e.Type != r.source {
			continue
		}
		if e.ID != "" {
			f.EvidenceIDs = []string{e.ID}
		}
		if e.Status != models.EvidenceSuccess && e.Status != models.EvidencePartial {
			f.Basis = string(e.Status) + " " + e.Error
			return f, nil
		}
		if len(e.Data) == 0 {
			f.Basis = "empty evidence"
			return f, nil
		}
		result, err := r.eval(e)
		if err != nil {
			f.Status = models.FindingError
			f.Error = "invalid " + e.Type + " data"
			f.Basis = "decode failed"
			return f, nil
		}
		if result.skip != "" {
			f.Basis = result.skip
			return f, nil
		}
		f.Observed = result.value
		f.Status = models.FindingPass
		f.Confidence = "high"
		f.Basis = "direct snapshot"
		if e.SampleWindowMillis > 0 && r.id != "load.average.high" && r.source != "filesystem" && r.source != "process" {
			f.Confidence = "limited"
			f.Basis = "single interval"
		}
		if e.SampleWindowMillis == 0 && (r.source == "network" || r.source == "tcp") {
			f.Confidence = "limited"
			f.Basis = "cumulative counters"
		}
		if r.source == "memory" || r.id == "load.average.high" {
			f.Confidence = "limited"
			f.Basis = "single indicator"
		}
		if r.source == "dns" {
			f.Confidence = "limited"
			f.Basis = "one lookup"
		}
		if e.Status == models.EvidencePartial {
			f.Confidence = "limited"
			f.Basis = "partial evidence"
		}
		f.Description = f.Observed + " (trigger: " + f.Condition + ")"
		if result.hit {
			f.Status = models.FindingFinding
			f.Title = r.title
			f.Severity = models.SeverityWarning
			if result.critical {
				f.Severity = models.SeverityCritical
			}
			f.Recommendations = []string{r.next}
		}
		return f, nil
	}
	return f, nil
}

func Builtins() []diagnostic.Rule {
	return []diagnostic.Rule{
		rule{"cpu.usage.high", "system", "cpu", "High CPU usage", fmt.Sprintf("busy >= %g%%", CPUUsageWarningThreshold), "Check the busiest processes over several refreshes.",
			inspect("usage_percent", func(d models.CPUStats, _ models.Evidence) check {
				return observed(fmt.Sprintf("%.2f%% busy", d.UsagePercent), d.UsagePercent >= CPUUsageWarningThreshold)
			})},
		rule{"load.average.high", "system", "cpu", "High one-minute load", fmt.Sprintf("load1 >= %g x CPUs", LoadMultiplierWarningThreshold), "Compare runnable tasks, I/O waits and CPU usage.",
			inspect("load_1 cores", func(d models.CPUStats, _ models.Evidence) check {
				if d.LoadUnavailable || d.Cores <= 0 {
					return skip("load or CPU count unavailable")
				}
				return observed(fmt.Sprintf("%.2f on %d CPUs", d.Load1, d.Cores), d.Load1 >= float64(d.Cores)*LoadMultiplierWarningThreshold)
			})},
		rule{"memory.pressure", "memory", "memory", "Low available memory", fmt.Sprintf("available <= %g%%", MemoryAvailableWarningPercent), "Check memory PSI and the RSS of the largest processes.",
			inspect("used_percent total_bytes", func(d models.MemoryStats, _ models.Evidence) check {
				if d.TotalBytes == 0 {
					return skip("unknown memory size")
				}
				free := 100 - d.UsedPercent
				return observed(fmt.Sprintf("%.2f%% available", free), free <= MemoryAvailableWarningPercent)
			})},
		rule{"swap.usage.high", "memory", "memory", "High swap occupancy", fmt.Sprintf("swap used >= %g%%", SwapUsageWarningThreshold), "Confirm ongoing swap activity before concluding memory pressure.",
			inspect("swap_total_bytes swap_used_percent", func(d models.MemoryStats, _ models.Evidence) check {
				if d.SwapUnavailable {
					return skip("swap counters missing")
				}
				if d.SwapTotalBytes == 0 {
					return skip("no swap configured")
				}
				return observed(fmt.Sprintf("%.2f%% used", d.SwapUsedPercent), d.SwapUsedPercent >= SwapUsageWarningThreshold)
			})},
		rule{"filesystem.root.usage.high", "disk", "filesystem", "Low root filesystem space", fmt.Sprintf("used >= %g%% (critical >= %g%%)", FilesystemWarningThreshold, FilesystemCriticalThreshold), "Check free blocks, inodes and recent log growth on /.",
			inspect("mount_point usage_percent", func(d models.FilesystemStats, _ models.Evidence) check {
				if d.MountPoint != "/" {
					return skip("no root mount")
				}
				return check{value: fmt.Sprintf("/ %.2f%% used", d.UsagePercent), hit: d.UsagePercent >= FilesystemWarningThreshold, critical: d.UsagePercent >= FilesystemCriticalThreshold}
			})},
		rule{"process.zombie", "process", "process", "Zombie processes detected", "zombies > 0", "Check whether the parent process is reaping its children.",
			inspect("zombie_count", func(d models.ProcessStats, e models.Evidence) check {
				if d.ZombieCount == 0 && (d.Truncated || d.Unreadable > 0 || e.Status == models.EvidencePartial) {
					return skip("incomplete PID scan")
				}
				return observed(fmt.Sprintf("%d zombies", d.ZombieCount), d.ZombieCount > 0)
			})},
		rule{"network.drop.rate.high", "network", "network", "Packet drops detected", fmt.Sprintf("drops / (packets + drops) >= %g%%", 100*NetworkDropWarningThreshold), "Compare interface drop and error deltas over several intervals.",
			inspect("drop_ratio", func(d models.NetworkStats, e models.Evidence) check {
				if e.SampleWindowMillis == 0 {
					return observed(fmt.Sprintf("%.2f%% cumulative", 100*d.DropRatio), d.DropRatio >= NetworkDropWarningThreshold)
				}
				w := d.Window
				if w == nil {
					return skip("interface baseline unavailable")
				}
				n := w.Packets + w.Drops
				if n == 0 {
					return skip("no packets in window")
				}
				ratio := float64(w.Drops) / float64(n)
				return observed(fmt.Sprintf("%d/%d (%.2f%%)", w.Drops, n, 100*ratio), ratio >= NetworkDropWarningThreshold)
			})},
		rule{"tcp.retransmission.rate.high", "network", "tcp", "TCP retransmissions detected", fmt.Sprintf("retrans / out >= %g%%", 100*TCPRetransWarningThreshold), "Check path loss and compare retransmissions over a longer interval.",
			inspect("out_segments retransmission_rate", func(d models.TCPStats, e models.Evidence) check {
				if e.SampleWindowMillis == 0 {
					if d.OutSegments == 0 {
						return skip("no TCP output")
					}
					return observed(fmt.Sprintf("%.2f%% cumulative", 100*d.RetransmissionRate), d.RetransmissionRate >= TCPRetransWarningThreshold)
				}
				w := d.Window
				if w == nil {
					return skip("TCP baseline unavailable")
				}
				if w.Out == 0 {
					return skip("no TCP output in window")
				}
				ratio := float64(w.Retrans) / float64(w.Out)
				return observed(fmt.Sprintf("%d/%d (%.2f%%)", w.Retrans, w.Out, 100*ratio), ratio >= TCPRetransWarningThreshold)
			})},
		rule{"dns.resolution.failed", "network", "dns", "Name resolution failed", "requested lookup failed", "Check resolver configuration and route to the configured DNS server.",
			inspect("target resolved", func(d models.DNSStats, _ models.Evidence) check {
				if d.Target == "" {
					return skip("lookup off, use diagnose --dns-target")
				}
				if !d.Resolved {
					return observed("failed "+d.Error, true)
				}
				return observed("resolved", false)
			})},
		rule{"route.default.missing", "network", "route", "No visible IPv4 default route", "no IPv4 default", "Verify IPv4 requirements, IPv6 and policy routing in this namespace.",
			inspect("default_route", func(d models.RouteStats, _ models.Evidence) check {
				if !d.DefaultRoute {
					return check{value: "missing", hit: true, critical: true}
				}
				return observed("via "+d.Interface, false)
			})},
		rule{"systemd.service.failed", "service", "systemd", "Failed systemd units", "failed units > 0", "Inspect the failed units and their recent journal entries locally.",
			inspect("available", func(d models.SystemdStats, _ models.Evidence) check {
				if !d.Available {
					return skip("systemd unavailable")
				}
				n := max(d.Count, len(d.FailedUnits))
				return observed(fmt.Sprintf("%d failed", n), n > 0)
			})},
	}
}
