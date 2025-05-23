package substrate_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/substrate"
)

func TestSpentFromAYearOfFills(t *testing.T) {
	s, err := substrate.SpentFrom(52, 32000, 336, 170)
	if err != nil {
		t.Fatal(err)
	}
	tonnes := 52 * (32000*0.9 + 336*40) / 1000.0
	if math.Abs(s.Tonnes-tonnes) > 1e-9 || math.Abs(s.Volume-tonnes*1000/550) > 1e-9 {
		t.Errorf("%v t, %v m3", s.Tonnes, s.Volume)
	}
	if math.Abs(s.N-tonnes*7) > 1e-9 || math.Abs(s.P2O5-tonnes*5) > 1e-9 || math.Abs(s.K2O-tonnes*9) > 1e-9 {
		t.Errorf("nutrients %+v", s)
	}
	if math.Abs(s.Hectares-s.N/170) > 1e-12 {
		t.Errorf("hectares %v", s.Hectares)
	}
	strict, _ := substrate.SpentFrom(52, 32000, 336, 85)
	if math.Abs(strict.Hectares-2*s.Hectares) > 1e-9 {
		t.Error("half the limit takes twice the land")
	}
	bare, _ := substrate.SpentFrom(1, 1000, 0, 170)
	if bare.Tonnes != 0.9 {
		t.Errorf("no casing: %v t", bare.Tonnes)
	}
}

func TestSpentRefusals(t *testing.T) {
	for _, c := range []struct {
		fills                int
		compost, area, limit float64
	}{{0, 1, 1, 170}, {20000, 1, 1, 170}, {1, 0, 1, 170}, {1, 1, -1, 170}, {1, math.Inf(1), 1, 170}, {1, 1, 1, 0}, {1, 1, 1, 5000}} {
		if _, err := substrate.SpentFrom(c.fills, c.compost, c.area, c.limit); err == nil {
			t.Errorf("spent %+v", c)
		}
	}
}
