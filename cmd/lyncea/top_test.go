package main

import (
	"bytes"
	"encoding/json"
	"github.com/chengjl111/lyncea/pkg/models"
	"runtime"
	"strings"
	"testing"
)

func runTop(args ...string) (string, error) {
	root := newRootCommand()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(append([]string{"top"}, args...))
	err := root.Execute()
	return buf.String(), err
}
func TestTopFlags(t *testing.T) {
	for _, args := range [][]string{{"--panel", "unknown"}, {"--interval", "0s"}, {"--interval", "1ms"}, {"--format", "xml"}, {"--interval", "100h"}} {
		if _, err := runTop(args...); err == nil {
			t.Fatal(args)
		}
	}
}
func TestTopPipe(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("live collection requires Linux")
	}
	for _, test := range []struct{ panel, want string }{
		{"all", "NET ALL"}, {"disk", "DISK"}, {"process", "PROCESS"}, {"network", "TCP"}, {"services", "SYSTEMD"},
	} {
		args := []string{"--panel", test.panel}
		if test.panel != "all" {
			args = append(args, "--once")
		}
		out, err := runTop(args...)
		if err != nil || strings.Contains(out, "\x1b") || strings.Count(out, "LYNCEA") != 1 || !strings.Contains(out, test.want) {
			t.Fatalf("panel %q: %v (output size %d)", test.panel, err, len(out))
		}
	}
	out, err := runTop("--format", "json")
	var r models.Report
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || len(r.Snapshot.Evidence) != 9 || len(r.Findings) != 11 {
		t.Fatalf("JSON: %v", err)
	}
	for _, f := range r.Findings {
		if f.RuleID == "dns.resolution.failed" && f.Status != models.FindingSkipped {
			t.Fatal("implicit DNS lookup")
		}
	}
}
