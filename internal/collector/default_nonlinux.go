//go:build !linux

package collector

import (
	"context"
	"github.com/chengjl111/lyncea/pkg/models"
	"runtime"
	"time"
)

type Sampler struct{}

func (*Sampler) Snapshot(ctx context.Context, o Options) models.Snapshot {
	return models.Snapshot{SchemaVersion: "1.1", OS: runtime.GOOS, Architecture: runtime.GOARCH, CollectedAt: time.Now().UTC(), Evidence: Manager{DefaultCollectors()}.Collect(ctx, o)}
}

func DefaultCollectors() []Collector {
	return []Collector{
		unsupportedCollector{name: "cpu"},
		unsupportedCollector{name: "memory"},
		unsupportedCollector{name: "filesystem"},
		unsupportedCollector{name: "process"},
		unsupportedCollector{name: "network"},
		unsupportedCollector{name: "tcp"},
		unsupportedCollector{name: "dns"},
		unsupportedCollector{name: "route"},
		unsupportedCollector{name: "systemd"},
	}
}
