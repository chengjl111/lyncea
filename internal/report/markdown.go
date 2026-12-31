package report

import (
	"fmt"
	"github.com/chengjl111/lyncea/pkg/models"
	"strings"
)

func cell(s string) string {
	return strings.NewReplacer("|", "/", "`", "'", "<", "&lt;", ">", "&gt;", "[", "\\[", "]", "\\]").Replace(known(s))
}
func Markdown(r models.Report) string {
	var b strings.Builder
	line := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }
	v := load(r.Snapshot)
	a := r.Summary
	line("# Lyncea   /   Diagnostic report\n")
	line("**%s**   %s/%s   kernel %s   up %s  ", cell(v.host.Hostname), cell(v.host.OS), cell(v.host.Architecture), cell(v.host.Kernel), v.uptime())
	line("Sample started %s   /   rules %s\n", clockText(v.host.CollectedAt), cell(r.RulesetVersion))
	line("**%d critical   ·   %d warnings   ·   %d skipped   ·   %d rule errors**  ", a.CriticalFindings, a.WarningFindings, a.SkippedRules, a.FailedRules)
	line("Only the checks below were evaluated. Missing data is unknown.")
	if len(v.issues) > 0 {
		line("\nData gaps — %s", cell(strings.Join(v.issues, ", ")))
	}
	line("\n## Measurements\n")
	line("| Signal | Observation |")
	line("| --- | --- |")
	row := func(label, text string) { line("| %s | %s |", cell(label), cell(text)) }
	if v.fields["cpu"] != nil {
		l := v.cpuLines()
		row("CPU", l[0])
		row("Load", l[1])
	} else {
		row("CPU", v.missing("cpu"))
	}
	if v.fields["memory"] != nil {
		l := v.memoryLines()
		row("Memory", l[0])
		row("Swap", l[1])
	} else {
		row("Memory", v.missing("memory"))
	}
	if v.has("filesystem", "mount_point usage_percent total_bytes used_bytes available_bytes") {
		for _, d := range append([]models.FilesystemStats{v.disk}, v.disk.Mounts...) {
			row("Disk", volumeLine(d, v.host.SchemaVersion == "1.1")+"   available "+bytesText(d.AvailableBytes))
		}
		if v.disk.Note != "" {
			row("Mounts", v.disk.Note)
		}
		if len(v.disk.Devices) == 0 {
			row("Disk I/O", "n/a")
		}
		for _, d := range v.disk.Devices {
			row("Disk I/O", deviceLine(d))
		}
	} else {
		row("Disk", v.missing("filesystem"))
	}
	if v.fields["network"] != nil {
		row("Network", throughput(v.net.Window))
		for _, n := range v.net.Interfaces {
			row(n.Name, throughput(n.Rate))
			row(n.Name+" counters", fmt.Sprintf("RX/TX %s / %s   packets %d / %d   drops %d / %d   errors %d / %d (cumulative)", bytesText(n.RXBytes), bytesText(n.TXBytes), n.RXPackets, n.TXPackets, n.RXDropped, n.TXDropped, n.RXErrors, n.TXErrors))
		}
		if v.has("network", "drop_ratio") {
			row("Drop ratio", fmt.Sprintf("%.3f%% cumulative", v.net.DropRatio*100))
		}
	} else {
		row("Network", v.missing("network"))
	}
	if v.fields["tcp"] != nil {
		row("TCP", v.tcpLine())
		if v.has("tcp", "retransmission_segments out_segments") {
			row("TCP counters", fmt.Sprintf("retrans %d / out %d (cumulative)", v.tcp.RetransmissionSegments, v.tcp.OutSegments))
		}
	} else {
		row("TCP", v.missing("tcp"))
	}
	row("DNS", v.dnsLine())
	row("Route", v.routeLine())
	row("Processes", v.processLine())
	row("Systemd", v.serviceLine())
	line("\nPSI is the 'some' average over 10s. CPU idle includes I/O wait. CurrEstab includes CLOSE_WAIT. A dash or n/a indicates unavailable data.")
	if len(v.proc.Top) > 0 {
		line("\n## Top processes   /   one core = 100%%\n")
		line("```text")
		line("%s", processHeader)
		for _, p := range v.proc.Top {
			line("%s", strings.ReplaceAll(processLine(p), "`", "'"))
		}
		line("```")
	}
	line("\n## Findings\n")
	found := 0
	for _, level := range []models.Severity{models.SeverityCritical, models.SeverityWarning, models.SeverityInfo} {
		for _, f := range r.Findings {
			if f.Status != models.FindingFinding || f.Severity != level {
				continue
			}
			found++
			line("- **%s**   %s   (%s)  ", strings.ToUpper(string(level)), cell(f.Title), cell(f.RuleID))
			if f.Observed != "" {
				line("  %s   /   trigger %s  ", cell(f.Observed), cell(f.Condition))
			} else if f.Description != "" {
				line("  %s  ", cell(f.Description))
			}
			for _, rec := range f.Recommendations {
				line("  %s  ", cell(rec))
			}
		}
	}
	if found == 0 {
		line("No threshold violation reported. Check skipped rules and collection gaps below.")
	}
	line("\n## Rule decisions\n")
	line("| Rule | Result | Observed | Trigger | Evidence ID | Confidence and basis |")
	line("| --- | --- | --- | --- | --- | --- |")
	for _, f := range r.Findings {
		id := strings.Join(f.EvidenceIDs, ", ")
		if id == "" && f.Required != "" {
			id = "missing " + f.Required
		}
		basis := strings.TrimSpace(f.Basis + " " + f.Error)
		if basis == "" && f.Status != models.FindingFinding {
			basis = f.Title
		}
		line("| %s | %s | %s | %s | %s | %s |", cell(f.RuleID), cell(string(f.Status)), cell(f.Observed), cell(f.Condition), cell(id), cell(strings.TrimSpace(f.Confidence+" "+basis)))
	}
	line("\n## Evidence   /   UTC\n")
	line("| ID | Status | Source | Observed | Collected | Window | Notes |")
	line("| --- | --- | --- | --- | --- | --- | --- |")
	for _, e := range v.host.Evidence {
		note := e.Error
		if note == "" {
			note = "-"
		}
		line("| %s | %s | %s | %s | %s | %s | %s |", cell(e.ID), cell(string(e.Status)), cell(e.Source), clockText(e.ObservedAt), clockText(e.CollectedAt), window(e), cell(note))
	}
	return b.String()
}
