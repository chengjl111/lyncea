package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/chengjl111/lyncea/internal/collector"
	"github.com/chengjl111/lyncea/internal/diagnostic"
	"github.com/chengjl111/lyncea/internal/report"
	"github.com/spf13/cobra"
)

func validTarget(s string) bool {
	if len(s) > 253 {
		return false
	}
	for _, part := range strings.Split(strings.TrimSuffix(s, "."), ".") {
		if len(part) == 0 || len(part) > 63 || strings.HasPrefix(part, "-") || strings.HasSuffix(part, "-") {
			return false
		}
		for _, r := range part {
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-') {
				return false
			}
		}
	}
	return true
}
func topCommand() *cobra.Command {
	var once bool
	var interval time.Duration
	var panel, format string
	cmd := &cobra.Command{Use: "top", Short: "Watch local Linux metrics and alerts (Ctrl+C to exit)", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		switch panel {
		case "all", "network", "process", "disk", "services":
		default:
			return fmt.Errorf("unknown panel, use all, process, network, disk or services")
		}
		if interval < 500*time.Millisecond || interval > time.Minute {
			return fmt.Errorf("interval must be between 500ms and 1m")
		}
		switch format {
		case "text", "markdown", "json":
		default:
			return fmt.Errorf("use text, markdown or json")
		}
		if runtime.GOOS != "linux" {
			return fmt.Errorf("live sampling requires Linux")
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		out := cmd.OutOrStdout()
		w, h, tty := dimensions(out)
		live := tty && os.Getenv("TERM") != "dumb" && !once && format == "text"
		if live {
			defer fmt.Fprint(out, "\x1b[0m\x1b[?25h\x1b[?1049l")
			if _, err := fmt.Fprint(out, "\x1b[?1049h\x1b[?25l\x1b[H\x1b[2JLYNCEA   sampling..."); err != nil {
				return err
			}
		}
		sampler := collector.Sampler{}
		engine := diagnostic.Engine{Registry: registry()}
		for ctx.Err() == nil {
			start := time.Now()
			budget := max(2*time.Second, interval)
			frame, cancel := context.WithTimeout(ctx, budget)
			snap := sampler.Snapshot(frame, collector.Options{SampleWindow: 250 * time.Millisecond, MaxProcesses: 500})
			cancel()
			if ctx.Err() != nil {
				break
			}
			result := buildReport(snap, engine.Diagnose(ctx, snap), start.UTC())
			switch format {
			case "json":
				return report.WriteJSON(out, result)
			case "markdown":
				_, err := io.WriteString(out, report.Markdown(result))
				return err
			}
			if !live {
				_, err := io.WriteString(out, report.Screen{Width: 140, Panel: panel}.Frame(result))
				return err
			}
			w, h, _ = dimensions(out)
			screen := report.Screen{Width: w, Height: h, Panel: panel, Color: os.Getenv("NO_COLOR") == "", Live: true}
			rows := strings.TrimSuffix(screen.Frame(result), "\n")
			display := "\x1b[H" + strings.ReplaceAll(rows, "\n", "\x1b[K\r\n") + "\x1b[J"
			if _, err := io.WriteString(out, display); err != nil {
				return err
			}
			wait := interval - time.Since(start)
			if wait <= 0 {
				wait = interval
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(wait):
			}
		}
		return nil
	}}
	cmd.Flags().BoolVar(&once, "once", false, "Emit one plain frame")
	cmd.Flags().DurationVar(&interval, "interval", 2*time.Second, "Refresh interval (500ms to 1m)")
	cmd.Flags().StringVar(&panel, "panel", "all", "all, process, network, disk or services")
	cmd.Flags().StringVar(&format, "format", "text", "text or a single full json or markdown report")
	return cmd
}
