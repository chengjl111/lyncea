package report

import (
	"fmt"
	"strings"

	"github.com/chengjl111/lyncea/pkg/models"
)

type Screen struct {
	Width, Height int
	Panel         string
	Color         bool
	Live          bool
}

const (
	cyan  = "1;36"
	muted = "90"
	bold  = "1"
	amber = "1;33"
	red   = "1;31"
)

func (s Screen) paint(style, text string) string {
	if !s.Color || style == "" {
		return text
	}
	return "\x1b[" + style + "m" + text + "\x1b[0m"
}

// Frame returns complete rows. The CLI owns cursor movement and cleanup.
func (s Screen) Frame(r models.Report) string {
	v := load(r.Snapshot)
	width := max(1, s.Width-1)
	height := s.Height
	if height <= 0 {
		height = 10000
	}
	var lines []string
	add := func(style, text string) { lines = append(lines, s.paint(style, cut(text, width))) }
	row := func(label, value string) {
		if width < 15 {
			add("", label+" "+value)
			return
		}
		lines = append(lines, s.paint(cyan, fmt.Sprintf("%-9s", cut(label, 9)))+cut(value, width-9))
	}
	mode := "SNAPSHOT"
	if s.Live {
		mode = "LIVE"
	}
	clock := r.FinishedAt.Local().Format("15:04:05")
	add(cyan, fmt.Sprintf("LYNCEA   %s   %s   %s   %s", mode, clock, strings.ToUpper(s.Panel), cut(v.host.Hostname, 30)))
	sum := r.Summary
	style := bold
	if sum.WarningFindings > 0 {
		style = amber
	}
	if sum.CriticalFindings > 0 {
		style = red
	}
	add(style, fmt.Sprintf("Critical %d   Warning %d   Skipped %d   Errors %d   Gaps %d", sum.CriticalFindings, sum.WarningFindings, sum.SkippedRules, sum.FailedRules, len(v.issues)))
	footer := "top --panel process | network | disk | services    --once"
	if s.Live {
		footer = "Ctrl+C exit   " + footer
	}
	var alerts []string
	for _, level := range []models.Severity{models.SeverityCritical, models.SeverityWarning, models.SeverityInfo} {
		for _, f := range r.Findings {
			if f.Severity != level {
				continue
			}
			switch f.Status {
			case models.FindingFinding:
				alerts = append(alerts, strings.ToUpper(string(level))+"  "+f.Title+"   "+f.Observed)
			case models.FindingError:
				alerts = append(alerts, "ERROR  "+f.RuleID+"   "+f.Error)
			}
		}
	}
	if len(v.issues) > 0 {
		alerts = append(alerts, "GAPS   "+strings.Join(v.issues, ", "))
	}
	maxAlerts := max(2, min(4, height/5))
	if len(alerts) > maxAlerts {
		alerts = append(alerts[:maxAlerts-1], fmt.Sprintf("+%d alerts or gaps (see diagnose)", len(alerts)-maxAlerts+1))
	}
	for _, line := range alerts {
		tone := amber
		if strings.HasPrefix(line, "CRITICAL") {
			tone = red
		}
		add(tone, line)
	}
	if width < 62 || height < 16 {
		footer = "--panel process / network / disk / services"
		if s.Live {
			footer = "Ctrl+C   " + footer
		}
	}
	add(muted, fmt.Sprintf("%s/%s  %s   up %s   window %s", v.host.OS, v.host.Architecture, known(v.host.Kernel), v.uptime(), window(v.items["cpu"])))
	if s.Panel == "all" {
		if width < 62 || height < 16 {
			if v.has("cpu", "usage_percent") {
				row("CPU", fmt.Sprintf("%.1f%% busy", v.cpu.UsagePercent))
			} else {
				row("CPU", v.missing("cpu"))
			}
			if v.has("memory", "used_percent") {
				row("RAM", fmt.Sprintf("%.1f%% used", v.mem.UsedPercent))
			} else {
				row("RAM", v.missing("memory"))
			}
		} else {
			if v.fields["cpu"] != nil {
				l := v.cpuLines()
				row("CPU", l[0])
				row("LOAD", l[1])
			} else {
				row("CPU", v.missing("cpu"))
			}
			if v.fields["memory"] != nil {
				l := v.memoryLines()
				row("RAM", l[0])
				row("SWAP", l[1])
			} else {
				row("RAM", v.missing("memory"))
			}
		}
	}
	if s.Panel == "all" || s.Panel == "disk" {
		if v.has("filesystem", "mount_point usage_percent total_bytes used_bytes") {
			row("DISK", volumeLine(v.disk, v.host.SchemaVersion == "1.1" && v.has("filesystem", "read_only")))
			if s.Panel == "disk" {
				if v.has("filesystem", "available_bytes") {
					row("FREE", bytesText(v.disk.AvailableBytes)+"  "+known(v.disk.Filesystem))
				}
				for _, d := range v.disk.Mounts {
					row("", volumeLine(d, true))
				}
				if v.disk.Note != "" {
					row("LIMIT", v.disk.Note)
				}
			}
			if len(v.disk.Devices) == 0 {
				row("IO", "n/a")
			}
			for i, d := range v.disk.Devices {
				if s.Panel == "all" && i > 0 {
					break
				}
				label := "IO"
				if s.Panel == "all" && len(v.disk.Devices) > 1 {
					label = fmt.Sprintf("IO 1/%d", len(v.disk.Devices))
				}
				row(label, deviceLine(d))
			}
		} else {
			row("DISK", v.missing("filesystem"))
		}
	}
	if s.Panel == "all" || s.Panel == "network" {
		if v.fields["network"] != nil {
			row("NET ALL", throughput(v.net.Window))
		} else {
			row("NET", v.missing("network"))
		}
		if v.fields["tcp"] != nil {
			row("TCP", v.tcpLine())
		} else {
			row("TCP", v.missing("tcp"))
		}
		row("DNS", v.dnsLine()+"   "+v.routeLine())
		if s.Panel == "network" {
			if v.has("tcp", "out_segments retransmission_segments") {
				row("TOTAL", fmt.Sprintf("TCP out %d   retrans %d (cumulative)", v.tcp.OutSegments, v.tcp.RetransmissionSegments))
			}
			if v.fields["network"] == nil {
				v.net.Interfaces = nil
			}
			for _, nic := range v.net.Interfaces {
				row(nic.Name, throughput(nic.Rate))
				row("TOTAL", fmt.Sprintf("RX %s  TX %s   drops %d  errors %d", bytesText(nic.RXBytes), bytesText(nic.TXBytes), nic.RXDropped+nic.TXDropped, nic.RXErrors+nic.TXErrors))
			}
		}
	}
	if s.Panel == "all" || s.Panel == "services" {
		row("SYSTEMD", v.serviceLine())
		if s.Panel == "services" && v.has("systemd", "available") {
			add(muted, "Failed units at "+clockText(v.items["systemd"].CollectedAt))
			for _, name := range v.units.FailedUnits {
				add(amber, "  "+name)
			}
			if v.units.Count > len(v.units.FailedUnits) {
				add(muted, "List limited to 32 units")
			}
			if v.units.Available {
				add(muted, "Only failed units are checked. Use systemctl status UNIT for details.")
			}
		}
	}
	if s.Panel == "all" && height >= 22 && len(lines) < height-5 {
		add(muted, strings.Repeat("-", min(width, 95)))
	}
	if s.Panel == "all" || s.Panel == "process" {
		row("PROCESS", v.processLine())
		if len(v.proc.Top) > 0 && v.fields["process"] != nil {
			add(muted, processHeader)
			for _, p := range v.proc.Top {
				add("", processLine(p))
			}
		} else {
			add(muted, "No per-process sample")
		}
	}
	if s.Panel == "all" && len(v.issues) == 0 && len(alerts) == 0 && len(lines) < height-2 && s.Live {
		add(muted, "No alerts in checked rules. Run diagnose for skipped checks.")
	}
	if len(lines) >= height && height >= 3 {
		more := len(lines) - height + 1
		lines = lines[:height-1]
		footer = fmt.Sprintf("+%d rows   %s", more, footer)
	}
	if height > len(lines) {
		add(muted, footer)
	}
	return strings.Join(lines[:min(height, len(lines))], "\n") + "\n"
}

// Terminal keeps the decision rows readable without a Markdown renderer.
func Terminal(r models.Report, width int, color bool) string {
	s := Screen{Width: width, Panel: "all", Color: color}
	var b strings.Builder
	b.WriteString(s.Frame(r))
	b.WriteString("\n" + s.paint(cyan, "RULES    OBSERVATION / TRIGGER") + "\n")
	for _, f := range r.Findings {
		label, style := string(f.Status), muted
		if f.Status == models.FindingFinding {
			label = string(f.Severity)
			style = amber
			if f.Severity == models.SeverityCritical {
				style = red
			}
		}
		if f.Status == models.FindingError {
			style = red
		}
		details := f.Observed + "   /   " + f.Condition
		if f.Status == models.FindingSkipped || f.Status == models.FindingError {
			details = f.Basis + " " + f.Error
		}
		fmt.Fprintf(&b, "%s %s   %s\n", s.paint(style, fmt.Sprintf("%-8s", label)), safe(f.RuleID), safe(details))
		for _, tip := range f.Recommendations {
			fmt.Fprintf(&b, "         %s\n", safe(tip))
		}
	}
	b.WriteString("\nChecks cover this sample only. Use --format markdown for sources and times.\n")
	return b.String()
}
