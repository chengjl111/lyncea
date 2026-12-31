package collector

import (
	"context"
	"errors"
	"testing"

	"github.com/chengjl111/lyncea/pkg/models"
)

type testCollector struct {
	name string
	err  error
}

func (c testCollector) Name() string { return c.name }
func (c testCollector) Collect(context.Context, Options) (models.Evidence, error) {
	return models.Evidence{ID: c.name, Type: c.name, Status: models.EvidenceSuccess}, c.err
}

func TestManagerContinuesAfterCollectorFailure(t *testing.T) {
	evidence := Manager{Collectors: []Collector{testCollector{name: "broken", err: errors.New("fixture failure")}, testCollector{name: "healthy"}}}.Collect(context.Background(), Options{})
	if len(evidence) != 2 {
		t.Fatalf("got %d evidence items", len(evidence))
	}
	if evidence[0].Status != models.EvidenceFailed {
		t.Fatalf("broken collector status=%s", evidence[0].Status)
	}
	if evidence[1].Status != models.EvidenceSuccess {
		t.Fatalf("healthy collector status=%s", evidence[1].Status)
	}
}
