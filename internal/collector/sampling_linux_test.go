package collector

import (
	"context"
	"github.com/chengjl111/lyncea/pkg/models"
	"testing"
	"time"
)

func TestWindowAndReset(t *testing.T) {
	before := link{models.NetworkInterfaceStats{RXBytes: 200, TXBytes: 100, RXPackets: 10, TXPackets: 1, RXDropped: 3}, "7"}
	after := link{models.NetworkInterfaceStats{RXBytes: 1200, TXBytes: 500, RXPackets: 107, TXPackets: 2, RXDropped: 5, TXErrors: 1}, "7"}
	w := linkDelta(before, after, 2)
	if w == nil || w.RX != 500 || w.TX != 200 || w.Packets != 98 || w.Drops != 2 || w.Errors != 1 {
		t.Fatalf("bad delta %+v", w)
	}
	if linkDelta(after, before, 2) != nil || linkDelta(before, after, 0) != nil {
		t.Fatal("invalid time or reset returned a rate")
	}
	after.index = "8"
	if linkDelta(before, after, 2) != nil {
		t.Fatal("recreated interface reused baseline")
	}
	a := &sample{at: time.Unix(1, 0), tcp: models.TCPWindow{Out: 1000, Retrans: 100}}
	b := &sample{at: time.Unix(3, 0), tcp: models.TCPWindow{Out: 1040, Retrans: 102}}
	value, err := tcpStats(a, b)
	if err != nil {
		t.Fatal(err)
	}
	got := value.(models.TCPStats)
	if got.Window == nil || got.Window.Out != 40 || got.Window.Retrans != 2 {
		t.Fatalf("tcp %+v", got)
	}
	b.tcp.Retrans = 3
	value, err = tcpStats(a, b)
	if err == nil || value.(models.TCPStats).Window != nil {
		t.Fatal("reset returned a rate")
	}
}
func TestProcessIdentityAndCPU(t *testing.T) {
	p, err := parseProc(99999999, "99999999 (test ) process) S 1 2 3 4 5 6 7 8 9 10 200 5 0 0 20 0 7 0 111 0 4")
	if err != nil || p.ticks != 205 || p.start != 111 || p.row.Threads != 7 || p.row.Name != "test ) process" {
		t.Fatalf("%v %+v", err, p)
	}
	a := &sample{at: time.Unix(1, 0), procs: map[int]proc{p.row.PID: p}}
	p.ticks += 100
	b := &sample{at: time.Unix(3, 0), procs: map[int]proc{p.row.PID: p}}
	val, err := processStats(a, b)
	if err != nil {
		t.Fatal(err)
	}
	cpu := val.(models.ProcessStats).Top[0].CPU
	if cpu == nil || *cpu != 50 {
		t.Fatalf("expected 50%% of a core, got %v", cpu)
	}
	p.start++
	b.procs[p.row.PID] = p
	val, _ = processStats(a, b)
	if val.(models.ProcessStats).Top[0].CPU != nil {
		t.Fatal("CPU leaked across PID reuse")
	}
	b.truncated = true
	if _, err := processStats(a, b); err == nil {
		t.Fatal("truncated result lacks reason")
	}
}
func TestSamplerCancellationAndRealCounters(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := (&Sampler{}).Snapshot(ctx, Options{SampleWindow: time.Hour})
	if len(s.Evidence) != 9 {
		t.Fatal(len(s.Evidence))
	}
	for _, e := range s.Evidence {
		if e.Status == models.EvidenceSuccess {
			t.Fatalf("canceled sample marked successful: %s", e.Type)
		}
	}
	sampler := Sampler{}
	s = sampler.Snapshot(context.Background(), Options{MaxProcesses: 1, SampleWindow: 100 * time.Millisecond})
	for _, e := range s.Evidence {
		if e.Source == "" || e.CollectedAt.IsZero() {
			t.Fatalf("unattributed %s", e.Type)
		}
		switch e.Type {
		case "cpu", "network", "process", "filesystem", "tcp":
			if e.SampleWindowMillis < 100 || e.ObservedAt.IsZero() {
				t.Fatalf("missing window for %s", e.Type)
			}
		case "dns":
			if e.Status != models.EvidenceSuccess {
				t.Fatal(e.Error)
			}
		}
	}
}
