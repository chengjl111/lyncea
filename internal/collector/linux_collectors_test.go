//go:build linux

package collector

import "testing"

func TestParseFailedUnitsSkipsSystemdBullet(t *testing.T) {
	units := parseFailedUnits("● demo.service loaded failed failed Temporary fixture\nother.service loaded failed failed Other fixture\n")
	if len(units) != 2 || units[0] != "demo.service" || units[1] != "other.service" {
		t.Fatalf("unexpected units: %#v", units)
	}
}
