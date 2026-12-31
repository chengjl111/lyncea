package collector

import (
	"context"
	"fmt"
	"time"

	"github.com/chengjl111/lyncea/pkg/models"
)

type Options struct {
	Deep         bool
	DNSTarget    string
	SampleWindow time.Duration
	MaxProcesses int
}

type Collector interface {
	Name() string
	Collect(ctx context.Context, options Options) (models.Evidence, error)
}

type Manager struct {
	Collectors []Collector
}

func (m Manager) Collect(ctx context.Context, options Options) []models.Evidence {
	evidence := make([]models.Evidence, 0, len(m.Collectors))
	for _, c := range m.Collectors {
		started := time.Now().UTC()
		var item models.Evidence
		err := ctx.Err()
		if err == nil {
			item, err = c.Collect(ctx, options)
		}
		if item.ID == "" {
			item.ID = c.Name()
		}
		if item.Type == "" {
			item.Type = c.Name()
		}
		if item.CollectedAt.IsZero() {
			item.CollectedAt = started
		}
		if err != nil {
			item.Status = models.EvidenceFailed
			item.Error = err.Error()
			if item.Source == "" {
				item.Source = c.Name()
			}
			if item.Provenance.Source == "" {
				item.Provenance.Source = c.Name()
			}
			evidence = append(evidence, item)
			continue
		}
		if item.Status == "" {
			item.Status = models.EvidenceSuccess
		}
		evidence = append(evidence, item)
	}
	return evidence
}

type unsupportedCollector struct{ name string }

func (c unsupportedCollector) Name() string { return c.name }

func (c unsupportedCollector) Collect(context.Context, Options) (models.Evidence, error) {
	return models.Evidence{ID: c.name, Type: c.name, Source: c.name}, fmt.Errorf("collector %s is only available on Linux", c.name)
}
