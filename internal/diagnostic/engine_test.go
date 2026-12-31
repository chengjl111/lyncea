package diagnostic

import (
	"context"
	"errors"
	"testing"

	"github.com/chengjl111/lyncea/pkg/models"
)

type errorRule struct{}

func (errorRule) ID() string       { return "test.error" }
func (errorRule) Version() string  { return "0.1.0" }
func (errorRule) Category() string { return "test" }
func (errorRule) Evaluate(context.Context, models.Snapshot) (models.Finding, error) {
	return models.Finding{}, errors.New("expected failure")
}

type passRule struct{}

func (passRule) ID() string       { return "test.pass" }
func (passRule) Version() string  { return "0.1.0" }
func (passRule) Category() string { return "test" }
func (passRule) Evaluate(context.Context, models.Snapshot) (models.Finding, error) {
	return models.Finding{Status: models.FindingPass}, nil
}

func TestEngineIsolatesRuleFailure(t *testing.T) {
	findings := Engine{Registry: NewRegistry(errorRule{}, passRule{})}.Diagnose(context.Background(), models.Snapshot{})
	if len(findings) != 2 {
		t.Fatalf("got %d findings", len(findings))
	}
	var sawError, sawPass bool
	for _, f := range findings {
		if f.Status == models.FindingError {
			sawError = true
		}
		if f.Status == models.FindingPass {
			sawPass = true
		}
	}
	if !sawError || !sawPass {
		t.Fatalf("rule isolation failed: %+v", findings)
	}
}
