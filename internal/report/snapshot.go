package report

import (
	"encoding/json"
	"errors"
	"github.com/chengjl111/lyncea/pkg/models"
	"os"
)

func LoadSnapshot(path string) (models.Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return models.Snapshot{}, err
	}
	var envelope struct {
		Snapshot json.RawMessage `json:"snapshot"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return models.Snapshot{}, err
	}
	if len(envelope.Snapshot) > 0 {
		data = envelope.Snapshot
	}
	var s models.Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return models.Snapshot{}, err
	}
	if s.Evidence == nil {
		return models.Snapshot{}, errors.New("expected snapshot evidence or a report containing a snapshot")
	}
	return s, nil
}
