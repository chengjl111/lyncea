package rules

import (
	"path/filepath"
	"testing"
)

func TestLoadMetadata(t *testing.T) {
	path := filepath.Join("..", "..", "rules", "builtin.yaml")
	value, err := LoadMetadata(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(value.Rules) != 11 {
		t.Fatalf("got %d rules", len(value.Rules))
	}
}
