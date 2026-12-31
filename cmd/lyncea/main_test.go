package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

func runOffline(args ...string) error {
	cmd := newRootCommand()
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	return cmd.Execute()
}

func TestOfflineCommandsPreserveInput(t *testing.T) {
	dir := t.TempDir()
	fixture := filepath.Join(dir, "snapshot.json")
	archive := filepath.Join(dir, "evidence.zip")
	if err := os.WriteFile(fixture, []byte(`{"evidence":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runOffline("diagnose", "--fixture", fixture, "--export", archive); err != nil {
		t.Fatal(err)
	}
	if err := runOffline("replay", archive, "--output", filepath.Join(dir, "replay.md")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, source, flag string
	}{
		{"report over fixture", fixture, "--output"},
		{"export over fixture", fixture, "--export"},
		{"replay over archive", archive, "--output"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, err := os.ReadFile(tc.source)
			if err != nil {
				t.Fatal(err)
			}
			input := filepath.Join(t.TempDir(), filepath.Base(tc.source))
			if err := os.WriteFile(input, before, 0600); err != nil {
				t.Fatal(err)
			}
			args := []string{"diagnose", "--fixture", input, tc.flag, input}
			if tc.source == archive {
				args = []string{"replay", input, tc.flag, input}
			}
			if err := runOffline(args...); err == nil || !strings.Contains(err.Error(), tc.flag) {
				t.Errorf("expected a conflict for %s, got %v", tc.flag, err)
			}
			if after, err := os.ReadFile(input); err != nil || !bytes.Equal(before, after) {
				t.Errorf("input changed: %v", err)
			}
		})
	}
}

func TestFixtureAliasRejectedBeforeExport(t *testing.T) {
	dir := t.TempDir()
	fixture := filepath.Join(dir, "snapshot.json")
	if err := os.WriteFile(fixture, []byte(`{"evidence":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(dir, alias); err != nil {
		t.Skipf("directory symlinks unavailable: %v", err)
	}
	archive := filepath.Join(dir, "evidence.zip")
	err := runOffline("diagnose", "--fixture", fixture, "--export", archive, "--output", filepath.Join(alias, "snapshot.json"))
	if err == nil || !strings.Contains(err.Error(), "--output") {
		t.Fatalf("expected an output conflict, got %v", err)
	}
	if _, err := os.Stat(archive); !os.IsNotExist(err) {
		t.Fatalf("unexpected export before validation: %v", err)
	}
}

func TestBuildReportSummary(t *testing.T) {
	findings := []models.Finding{
		{Status: models.FindingFinding, Severity: models.SeverityCritical},
		{Status: models.FindingFinding, Severity: models.SeverityWarning},
		{Status: models.FindingSkipped},
		{Status: models.FindingError},
	}
	snapshot := models.Snapshot{Evidence: []models.Evidence{{Status: models.EvidenceFailed}}}
	report := buildReport(snapshot, findings, time.Now().UTC())
	if report.Summary.CriticalFindings != 1 || report.Summary.WarningFindings != 1 {
		t.Fatalf("unexpected finding summary: %+v", report.Summary)
	}
	if report.Summary.SkippedRules != 1 || report.Summary.FailedRules != 1 || report.Summary.FailedCollectors != 1 {
		t.Fatalf("unexpected failure summary: %+v", report.Summary)
	}
}
