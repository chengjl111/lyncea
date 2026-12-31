package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/chengjl111/lyncea/internal/collector"
	"github.com/chengjl111/lyncea/internal/diagnostic"
	"github.com/chengjl111/lyncea/internal/report"
	"github.com/chengjl111/lyncea/internal/rules"
	"github.com/chengjl111/lyncea/pkg/models"
	"github.com/spf13/cobra"
)

var version = "0.2.0-dev"

func main() {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{Use: "lyncea", Short: "Evidence-based Linux diagnostics", SilenceUsage: true}
	root.AddCommand(versionCommand(), diagnoseCommand(), rulesCommand(), reportCommand(), replayCommand(), topCommand())
	return root
}

func versionCommand() *cobra.Command {
	return &cobra.Command{Use: "version", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { fmt.Println(version) }}
}

func registry() *diagnostic.Registry { return diagnostic.NewRegistry(rules.Builtins()...) }

// Compare existing files by identity, including paths through symlinked directories.
func checkDestination(input, dest, flag string) error {
	if dest == "" {
		return nil
	}
	out, err := os.Stat(dest)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	in, err := os.Stat(input)
	if err != nil {
		return err
	}
	if os.SameFile(in, out) {
		return fmt.Errorf("%s must be different from the input file", flag)
	}
	return nil
}

func diagnoseCommand() *cobra.Command {
	var format, output, export, fixture, target string
	var deep bool
	var timeout time.Duration
	cmd := &cobra.Command{Use: "diagnose", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if timeout <= 0 {
			return fmt.Errorf("timeout must be positive")
		}
		if target != "" && (fixture != "" || !validTarget(target)) {
			return fmt.Errorf("use --dns-target with a hostname and live diagnosis only")
		}
		if !strings.EqualFold(format, "markdown") && !strings.EqualFold(format, "json") {
			return fmt.Errorf("use markdown or json")
		}
		if output != "" && export != "" {
			a, err := filepath.Abs(output)
			if err != nil {
				return err
			}
			b, err := filepath.Abs(export)
			if err != nil {
				return err
			}
			if a == b {
				return fmt.Errorf("--output and --export require different files")
			}
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		started := time.Now().UTC()
		var snapshot models.Snapshot
		if fixture != "" {
			// Validate both destinations before writing either one.
			if err := checkDestination(fixture, output, "--output"); err != nil {
				return err
			}
			if err := checkDestination(fixture, export, "--export"); err != nil {
				return err
			}
			var err error
			snapshot, err = report.LoadSnapshot(fixture)
			if err != nil {
				return fmt.Errorf("load fixture: %w", err)
			}
		} else {
			snapshot = (&collector.Sampler{}).Snapshot(ctx, collector.Options{Deep: deep, SampleWindow: 250 * time.Millisecond, MaxProcesses: 500, DNSTarget: target})
		}
		if snapshot.SchemaVersion == "" {
			snapshot.SchemaVersion = "1.0"
		}
		if snapshot.CollectedAt.IsZero() {
			snapshot.CollectedAt = started
		}
		if snapshot.OS == "" {
			snapshot.OS = runtime.GOOS
		}
		if snapshot.Architecture == "" {
			snapshot.Architecture = runtime.GOARCH
		}
		findings := diagnostic.Engine{Registry: registry()}.Diagnose(ctx, snapshot)
		result := buildReport(snapshot, findings, started)
		if export != "" {
			if err := report.ExportZIP(export, result); err != nil {
				return err
			}
		}
		if width, _, tty := dimensions(cmd.OutOrStdout()); tty && output == "" && !cmd.Flags().Changed("format") {
			_, err := io.WriteString(cmd.OutOrStdout(), report.Terminal(result, width, os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"))
			return err
		}
		return outputReport(cmd, result, format, output)
	}}
	cmd.Flags().StringVar(&target, "dns-target", "", "Opt in to resolving this hostname once")
	cmd.Flags().StringVar(&format, "format", "markdown", "Output format: markdown or json")
	cmd.Flags().StringVar(&output, "output", "", "Write report to a file")
	cmd.Flags().StringVar(&export, "export", "", "Export a ZIP diagnostic package")
	cmd.Flags().StringVar(&fixture, "fixture", "", "Run rules against a JSON Snapshot fixture")
	cmd.Flags().BoolVar(&deep, "deep", false, "Enable deeper collection where supported")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "Diagnostic timeout")
	return cmd
}

func buildReport(snapshot models.Snapshot, findings []models.Finding, started time.Time) models.Report {
	result := models.Report{SchemaVersion: "1.2", ToolVersion: version, RulesetVersion: rules.RuleVersion, CreatedAt: started, FinishedAt: time.Now().UTC(), Snapshot: snapshot, Findings: findings}
	for _, item := range findings {
		switch item.Status {
		case models.FindingFinding:
			if item.Severity == models.SeverityCritical {
				result.Summary.CriticalFindings++
			} else if item.Severity == models.SeverityWarning {
				result.Summary.WarningFindings++
			} else {
				result.Summary.InfoFindings++
			}
		case models.FindingSkipped:
			result.Summary.SkippedRules++
		case models.FindingError:
			result.Summary.FailedRules++
		}
	}
	for _, item := range snapshot.Evidence {
		if item.Status == models.EvidenceFailed || item.Status == models.EvidenceUnavailable {
			result.Summary.FailedCollectors++
		}
	}
	return result
}

func rulesCommand() *cobra.Command {
	list := &cobra.Command{Use: "list", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) {
		for _, rule := range registry().List() {
			fmt.Printf("%-36s %s\n", rule.ID(), rule.Version())
		}
	}}
	validate := &cobra.Command{Use: "validate FILE", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		metadata, err := rules.LoadMetadata(args[0])
		if err != nil {
			return err
		}
		fmt.Printf("valid ruleset %s with %d rule(s)\n", metadata.Version, len(metadata.Rules))
		return nil
	}}
	command := &cobra.Command{Use: "rules", Short: "Inspect diagnostic rules"}
	command.AddCommand(list, validate)
	return command
}

func reportCommand() *cobra.Command {
	var format string
	inspect := &cobra.Command{Use: "inspect FILE", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		value, err := report.ReadZIP(args[0])
		if err != nil {
			return err
		}
		return outputReport(cmd, value, format, "")
	}}
	inspect.Flags().StringVar(&format, "format", "markdown", "Output format: markdown or json")
	command := &cobra.Command{Use: "report", Short: "Inspect diagnostic packages"}
	command.AddCommand(inspect)
	return command
}

func replayCommand() *cobra.Command {
	var output, format string
	cmd := &cobra.Command{Use: "replay FILE", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkDestination(args[0], output, "--output"); err != nil {
			return err
		}
		original, err := report.ReadZIP(args[0])
		if err != nil {
			return err
		}
		findings := diagnostic.Engine{Registry: registry()}.Diagnose(context.Background(), original.Snapshot)
		result := buildReport(original.Snapshot, findings, time.Now().UTC())
		return outputReport(cmd, result, format, output)
	}}
	cmd.Flags().StringVar(&output, "output", "", "Write replay result to a file")
	cmd.Flags().StringVar(&format, "format", "markdown", "Output format: markdown or json")
	return cmd
}

func outputReport(cmd *cobra.Command, r models.Report, format, path string) error {
	write := func(out io.Writer) error {
		switch strings.ToLower(format) {
		case "json":
			return report.WriteJSON(out, r)
		case "markdown":
			_, err := io.WriteString(out, report.Markdown(r))
			return err
		default:
			return fmt.Errorf("use markdown or json")
		}
	}
	if path == "" {
		return write(cmd.OutOrStdout())
	}
	return report.WritePrivate(path, write)
}
