package rules

import (
	"context"
	"encoding/json"
	"github.com/chengjl111/lyncea/internal/diagnostic"
	"github.com/chengjl111/lyncea/pkg/models"
	"testing"
)

func TestWindowOverridesHistoricalRatios(t *testing.T) {
	engine := diagnostic.Engine{Registry: diagnostic.NewRegistry(Builtins()...)}
	for _, test := range []struct {
		name string
		w    *models.TCPWindow
		want models.FindingStatus
	}{
		{"recovered", &models.TCPWindow{Out: 100}, models.FindingPass},
		{"boundary", &models.TCPWindow{Out: 100, Retrans: 5}, models.FindingFinding},
		{"idle", &models.TCPWindow{}, models.FindingSkipped},
		{"reset", nil, models.FindingSkipped},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := evidenceFixture(t, "tcp-id", "tcp", models.TCPStats{Window: test.w, RetransmissionRate: .8, OutSegments: 1000})
			e.SampleWindowMillis = 2000
			f := engine.Diagnose(context.Background(), models.Snapshot{Evidence: []models.Evidence{e}})
			for _, x := range f {
				if x.RuleID != "tcp.retransmission.rate.high" {
					continue
				}
				if x.Status != test.want || x.Basis == "" || x.Condition == "" || len(x.EvidenceIDs) != 1 || x.EvidenceIDs[0] != e.ID {
					t.Fatalf("%+v", x)
				}
				return
			}
			t.Fatal("TCP missing")
		})
	}
}
func TestEvidenceQuality(t *testing.T) {
	engine := diagnostic.Engine{Registry: diagnostic.NewRegistry(Builtins()...)}
	for _, test := range []struct {
		typ, rule, raw string
		status         models.EvidenceStatus
		want           models.FindingStatus
	}{
		{"cpu", "cpu.usage.high", "{}", models.EvidenceSuccess, models.FindingSkipped},
		{"cpu", "cpu.usage.high", "{\"usage_percent\":\"?\"}", models.EvidenceSuccess, models.FindingError},
		{"cpu", "cpu.usage.high", "{\"usage_percent\":85}", models.EvidenceSuccess, models.FindingFinding},
		{"cpu", "cpu.usage.high", "{\"usage_percent\":0}", models.EvidenceSuccess, models.FindingPass},
		{"cpu", "cpu.usage.high", "{\"usage_percent\":95}", models.EvidenceFailed, models.FindingSkipped},
		{"process", "process.zombie", "{\"zombie_count\":0,\"truncated\":true}", models.EvidencePartial, models.FindingSkipped},
		{"process", "process.zombie", "{\"zombie_count\":1,\"truncated\":true}", models.EvidencePartial, models.FindingFinding},
		{"dns", "dns.resolution.failed", "{\"target\":\"\",\"resolved\":false}", models.EvidenceSuccess, models.FindingSkipped},
		{"systemd", "systemd.service.failed", "{\"available\":false}", models.EvidenceUnavailable, models.FindingSkipped},
	} {
		e := models.Evidence{ID: "id", Type: test.typ, Status: test.status, Data: json.RawMessage(test.raw)}
		matched := false
		for _, x := range engine.Diagnose(context.Background(), models.Snapshot{Evidence: []models.Evidence{e}}) {
			if x.RuleID != test.rule {
				continue
			}
			matched = true
			if x.Status != test.want || x.Observed == "" || x.Basis == "" || x.Condition == "" || len(x.EvidenceIDs) != 1 || (x.Status == models.FindingFinding) != (len(x.Recommendations) > 0) {
				t.Fatalf("%s %s: %+v", test.rule, test.raw, x)
			}
		}
		if !matched {
			t.Fatal(test.rule)
		}
	}
}
