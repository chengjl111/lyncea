package report

import (
	"encoding/json"
	"github.com/chengjl111/lyncea/pkg/models"
	"strings"
	"testing"
)

func TestFrameClipsAndEscapes(t *testing.T) {
	r := sampleReport()
	r.Snapshot.Hostname = "demo\n\x1b[2J"
	r.Snapshot.Evidence[0].Data = json.RawMessage("{\"usage_percent\":18.6}")
	r.Snapshot.Evidence = append(r.Snapshot.Evidence, models.Evidence{Type: "memory", Status: models.EvidenceFailed, Error: "permission denied\n\x1b[31m"})
	for _, dims := range [][2]int{{1, 1}, {44, 11}, {80, 24}, {120, 35}} {
		s := Screen{Width: dims[0], Height: dims[1], Panel: "all", Live: true}
		out := s.Frame(r)
		if strings.Contains(out, "\x1b") || strings.Contains(out, "0.0% used") {
			t.Fatal(out)
		}
		rows := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if len(rows) > s.Height {
			t.Fatalf("too many rows %d", len(rows))
		}
		for _, row := range rows {
			if len(row) > s.Width {
				t.Fatal(row)
			}
		}
		if s.Width > 40 && (!strings.Contains(out, "--panel") || !strings.Contains(out, "18.6%") || !strings.Contains(out, "memory failed")) {
			t.Fatal(out)
		}
	}
}
func TestReportEvidenceAcrossFormats(t *testing.T) {
	r := sampleReport()
	e := &r.Snapshot.Evidence[0]
	e.Data = json.RawMessage("{\"usage_percent\":92.75}")
	e.SampleWindowMillis = 250
	f := &r.Findings[0]
	f.Condition = "busy >= 85%"
	f.Observed = "92.75% busy"
	f.EvidenceIDs = []string{"cpu"}
	f.Recommendations = []string{"Check workload."}
	md := Markdown(r)
	for _, x := range []string{"92.8% busy", "92.75% busy", "85%", "250ms", "Check workload.", "fixture", "not collected", "breakdown n/a"} {
		if !strings.Contains(md, x) {
			t.Fatalf("missing %q in %s", x, md)
		}
	}
	if strings.Contains(md, "0.0% used") {
		t.Fatalf("invented measurement: %s", md)
	}
	path := t.TempDir() + "/export.zip"
	if err := ExportZIP(path, r); err != nil {
		t.Fatal(err)
	}
	got, err := ReadZIP(path)
	if err != nil || Markdown(got) != md {
		t.Fatalf("round trip %v", err)
	}
}
