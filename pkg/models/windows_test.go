package models

import (
	"encoding/json"
	"testing"
)

func TestIncompleteWindowIsNotZero(t *testing.T) {
	for _, x := range []struct {
		target any
		raw    string
	}{
		{&TCPStats{}, "{\"window\":{\"out_delta\":20}}"},
		{&NetworkStats{}, "{\"window\":{\"packets_delta\":10,\"errors_delta\":0}}"},
	} {
		if err := json.Unmarshal([]byte(x.raw), x.target); err == nil {
			t.Fatalf("accepted %s", x.raw)
		}
	}
}
