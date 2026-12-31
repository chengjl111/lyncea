package diagnostic

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

type Rule interface {
	ID() string
	Version() string
	Category() string
	Evaluate(ctx context.Context, snapshot models.Snapshot) (models.Finding, error)
}

type Registry struct{ rules map[string]Rule }

func NewRegistry(rules ...Rule) *Registry {
	result := &Registry{rules: make(map[string]Rule, len(rules))}
	for _, rule := range rules {
		result.rules[rule.ID()] = rule
	}
	return result
}

func (r *Registry) List() []Rule {
	result := make([]Rule, 0, len(r.rules))
	for _, rule := range r.rules {
		result = append(result, rule)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID() < result[j].ID() })
	return result
}

type Engine struct{ Registry *Registry }

func (e Engine) Diagnose(ctx context.Context, snapshot models.Snapshot) []models.Finding {
	if e.Registry == nil {
		return nil
	}
	findings := make([]models.Finding, 0, len(e.Registry.rules))
	for _, rule := range e.Registry.List() {
		finding, err := rule.Evaluate(ctx, snapshot)
		if err != nil {
			findings = append(findings, models.Finding{RuleID: rule.ID(), RuleVersion: rule.Version(), Category: rule.Category(), Status: models.FindingError, Severity: models.SeverityInfo, Title: rule.ID(), Error: err.Error(), CreatedAt: time.Now().UTC()})
			continue
		}
		finding.RuleID = rule.ID()
		finding.RuleVersion = rule.Version()
		finding.Category = rule.Category()
		if finding.CreatedAt.IsZero() {
			finding.CreatedAt = time.Now().UTC()
		}
		findings = append(findings, finding)
	}
	return findings
}

type EvidenceRequirementError struct{ Type string }

func (e EvidenceRequirementError) Error() string {
	return fmt.Sprintf("required evidence %q is unavailable", e.Type)
}
