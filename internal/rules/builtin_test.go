package rules

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/chengjl111/lyncea/internal/diagnostic"
	"github.com/chengjl111/lyncea/pkg/models"
)

func evidenceFixture(t *testing.T, id, typ string, value any) models.Evidence {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return models.Evidence{ID: id, Type: typ, Status: models.EvidenceSuccess, Data: raw, CollectedAt: time.Now().UTC()}
}

func TestBuiltinsDetectAbnormalFixture(t *testing.T) {
	snapshot := models.Snapshot{SchemaVersion: "1.0", Evidence: []models.Evidence{
		evidenceFixture(t, "cpu", "cpu", models.CPUStats{UsagePercent: 92, Load1: 8, Cores: 2}),
		evidenceFixture(t, "memory", "memory", models.MemoryStats{TotalBytes: 100, UsedPercent: 95, SwapTotalBytes: 100, SwapUsedPercent: 70}),
		evidenceFixture(t, "filesystem", "filesystem", models.FilesystemStats{MountPoint: "/", UsagePercent: 97}),
		evidenceFixture(t, "process", "process", models.ProcessStats{ZombieCount: 2}),
		evidenceFixture(t, "network", "network", models.NetworkStats{DropRatio: 0.02}),
		evidenceFixture(t, "tcp", "tcp", models.TCPStats{OutSegments: 100, RetransmissionRate: 0.08}),
	}}
	findings := diagnostic.Engine{Registry: diagnostic.NewRegistry(Builtins()...)}.Diagnose(context.Background(), snapshot)
	detected := 0
	for _, f := range findings {
		if f.Status == models.FindingFinding {
			detected++
		}
	}
	if detected < 7 {
		t.Fatalf("expected at least 7 findings, got %d: %+v", detected, findings)
	}
}

func TestBuiltinsSkipMissingEvidence(t *testing.T) {
	findings := diagnostic.Engine{Registry: diagnostic.NewRegistry(Builtins()...)}.Diagnose(context.Background(), models.Snapshot{})
	for _, f := range findings {
		if f.Status != models.FindingSkipped {
			t.Fatalf("rule %s status=%s", f.RuleID, f.Status)
		}
	}
}

func TestPassFindingUsesPassDescription(t *testing.T) {
	snapshot := models.Snapshot{Evidence: []models.Evidence{evidenceFixture(t, "cpu", "cpu", models.CPUStats{UsagePercent: 10, Cores: 2})}}
	findings := diagnostic.Engine{Registry: diagnostic.NewRegistry(Builtins()...)}.Diagnose(context.Background(), snapshot)
	for _, finding := range findings {
		if finding.RuleID == "cpu.usage.high" {
			if finding.Status != models.FindingPass || finding.Observed != "10.00% busy" || finding.Condition != "busy >= 85%" || len(finding.EvidenceIDs) != 1 || len(finding.Recommendations) > 0 {
				t.Fatalf("unexpected pass finding: %+v", finding)
			}
			return
		}
	}
	t.Fatal("cpu rule result not found")
}
