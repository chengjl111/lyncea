package main

import (
	"testing"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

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
