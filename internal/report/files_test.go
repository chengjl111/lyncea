package report

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestReportsReplacePrivatelyAndReload(t *testing.T) {
	dir := t.TempDir()
	r := sampleReport()
	for _, name := range []string{"local.json", "export.zip"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := WritePrivate(path, func(w io.Writer) error { return errors.New("synthetic failure") }); err == nil {
			t.Fatal("write failure ignored")
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "old" {
			t.Fatal("lost previous report")
		}
		switch name {
		case "local.json":
			if err := WritePrivate(path, func(w io.Writer) error { return WriteJSON(w, r) }); err != nil {
				t.Fatal(err)
			}
			s, err := LoadSnapshot(path)
			if err != nil || s.Hostname != "fixture-host" || len(s.Evidence) != 1 {
				t.Fatalf("wrapped snapshot: %+v %v", s, err)
			}
		case "export.zip":
			if err := ExportZIP(path, r); err != nil {
				t.Fatal(err)
			}
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
			t.Fatal("permissions too broad")
		}
	}
	if s, err := LoadSnapshot(filepath.Join("..", "..", "tests", "fixtures", "abnormal.json")); err != nil || len(s.Evidence) != 6 {
		t.Fatalf("raw snapshot: %v", err)
	}
}

func TestLegacyPackageVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.zip")
	err := WritePrivate(path, func(out io.Writer) error {
		z := zip.NewWriter(out)
		w, err := z.Create("report.json")
		if err != nil {
			return err
		}
		if _, err = io.WriteString(w, `{"schema_version":"1.1","doctor_version":"0.1.0","snapshot":{"evidence":[]}}`); err != nil {
			return err
		}
		return z.Close()
	})
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReadZIP(path)
	if err != nil || r.ToolVersion != "0.1.0" {
		t.Fatalf("missing legacy version: %v", err)
	}
}
