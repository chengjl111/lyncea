package models

import (
	"encoding/json"
	"errors"
)

// In an older or incomplete report, absent measurements must remain
// distinguishable from a sampled zero when rendering and replaying rules.
func (w *TCPWindow) UnmarshalJSON(raw []byte) error {
	var fields struct {
		Retrans *uint64 `json:"retrans_delta"`
		Out     *uint64 `json:"out_delta"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if fields.Retrans == nil || fields.Out == nil {
		return errors.New("incomplete TCP window")
	}
	w.Retrans = *fields.Retrans
	w.Out = *fields.Out
	return nil
}
func (w *InterfaceRate) UnmarshalJSON(raw []byte) error {
	var fields struct {
		RX      *float64 `json:"rx_bytes_per_sec"`
		TX      *float64 `json:"tx_bytes_per_sec"`
		Packets *uint64  `json:"packets_delta"`
		Drops   *uint64  `json:"drops_delta"`
		Errors  *uint64  `json:"errors_delta"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if fields.RX == nil || fields.TX == nil || fields.Packets == nil || fields.Drops == nil || fields.Errors == nil {
		return errors.New("incomplete interface window")
	}
	w.RX, w.TX, w.Packets, w.Drops, w.Errors = *fields.RX, *fields.TX, *fields.Packets, *fields.Drops, *fields.Errors
	return nil
}
