package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

func sampleReport() models.Report {
	return models.Report{SchemaVersion: "1.0", ToolVersion: "test", RulesetVersion: "test", CreatedAt: time.Now().UTC(), FinishedAt: time.Now().UTC(), Snapshot: models.Snapshot{SchemaVersion: "1.0", Hostname: "fixture-host", OS: "linux", Architecture: "amd64", Evidence: []models.Evidence{{ID: "cpu", Type: "cpu", Source: "fixture", Status: models.EvidenceSuccess}}}, Findings: []models.Finding{{RuleID: "cpu.usage.high", RuleVersion: "0.1.0", Severity: models.SeverityWarning, Status: models.FindingFinding, Title: "CPU usage is high"}}}
}

func TestMarkdownContainsEvidenceAndFinding(t *testing.T) {
	text := Markdown(sampleReport())
	if !strings.Contains(text, "CPU usage is high") || !strings.Contains(text, "fixture-host") {
		t.Fatalf("markdown missing expected content: %s", text)
	}
}
func TestExportAndReadZIP(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.zip")
	if err := ExportZIP(path, sampleReport()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	value, err := ReadZIP(path)
	if err != nil {
		t.Fatal(err)
	}
	if value.Snapshot.Hostname != "fixture-host" {
		t.Fatalf("hostname=%q", value.Snapshot.Hostname)
	}
}
