package rules

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type MetadataFile struct {
	Version string         `yaml:"version"`
	Rules   []RuleMetadata `yaml:"rules"`
}

type RuleMetadata struct {
	ID        string   `yaml:"id"`
	Version   string   `yaml:"version"`
	Category  string   `yaml:"category"`
	Severity  string   `yaml:"severity"`
	Evidence  []string `yaml:"evidence"`
	Threshold string   `yaml:"threshold"`
}

func LoadMetadata(path string) (MetadataFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return MetadataFile{}, err
	}
	var value MetadataFile
	if err := yaml.Unmarshal(data, &value); err != nil {
		return MetadataFile{}, err
	}
	if err := ValidateMetadata(value); err != nil {
		return MetadataFile{}, err
	}
	return value, nil
}

func ValidateMetadata(value MetadataFile) error {
	if value.Version == "" {
		return fmt.Errorf("ruleset version is required")
	}
	if len(value.Rules) == 0 {
		return fmt.Errorf("at least one rule is required")
	}
	seen := make(map[string]struct{}, len(value.Rules))
	for _, rule := range value.Rules {
		if rule.ID == "" || rule.Version == "" || rule.Category == "" || rule.Severity == "" {
			return fmt.Errorf("rule metadata is missing required fields")
		}
		if _, ok := seen[rule.ID]; ok {
			return fmt.Errorf("duplicate rule id %q", rule.ID)
		}
		seen[rule.ID] = struct{}{}
	}
	return nil
}
