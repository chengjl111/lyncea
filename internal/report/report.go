package report

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chengjl111/lyncea/pkg/models"
)

func WriteJSON(w io.Writer, value models.Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// WritePrivate atomically replaces the destination, even if an older report
// has broader permissions. A failed render never truncates the old report.
func WritePrivate(path string, write func(io.Writer) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular output file")
	}
	f, err := os.CreateTemp(dir, ".lyncea-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func ExportZIP(path string, value models.Report) error {
	return WritePrivate(path, func(w io.Writer) error {
		archive := zip.NewWriter(w)
		if err := writeArchive(archive, value); err != nil {
			return err
		}
		return archive.Close()
	})
}
func writeArchive(archive *zip.Writer, value models.Report) error {
	jsonBytes, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	markdown := []byte(Markdown(value))
	manifest := map[string]any{"schema_version": value.SchemaVersion, "tool_version": value.ToolVersion, "ruleset_version": value.RulesetVersion, "files": []string{"manifest.json", "report.json", "report.md"}}
	manifestBytes, _ := json.MarshalIndent(manifest, "", "  ")
	files := map[string][]byte{"manifest.json": manifestBytes, "report.json": jsonBytes, "report.md": markdown}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	checksums := strings.Builder{}
	for _, name := range names {
		entry, err := archive.Create(name)
		if err != nil {
			return err
		}
		if _, err = entry.Write(files[name]); err != nil {
			return err
		}
		sum := sha256.Sum256(files[name])
		checksums.WriteString(hex.EncodeToString(sum[:]) + "  " + name + "\n")
	}
	entry, err := archive.Create("checksums.sha256")
	if err != nil {
		return err
	}
	_, err = io.WriteString(entry, checksums.String())
	return err
}

func ReadZIP(path string) (models.Report, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return models.Report{}, err
	}
	defer archive.Close()
	for _, file := range archive.File {
		if filepath.Clean(file.Name) != "report.json" {
			continue
		}
		if file.UncompressedSize64 > 32*1024*1024 {
			return models.Report{}, fmt.Errorf("report.json is too large")
		}
		reader, err := file.Open()
		if err != nil {
			return models.Report{}, err
		}
		defer reader.Close()
		// Keep the tool version when inspecting pre-1.2 packages.
		var record struct {
			models.Report
			LegacyVersion string `json:"doctor_version"`
		}
		if err := json.NewDecoder(reader).Decode(&record); err != nil {
			return models.Report{}, err
		}
		if record.ToolVersion == "" {
			record.ToolVersion = record.LegacyVersion
		}
		return record.Report, nil
	}
	return models.Report{}, fmt.Errorf("report.json not found in archive")
}
