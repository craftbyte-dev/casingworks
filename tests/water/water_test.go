package water_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/water"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestEvaporationFollowsTheDeficit(t *testing.T) {
	// At 17 C and 88%: the vapour a cubic metre is short, times the transfer, over a day.
	deficit := air.SaturationPressure(17) * 0.12 / (461.5 * 290.15)
	near(t, water.Evaporation(17, 0.88, 0.2), 0.0033*deficit*86400, 1e-12, "at 17 C")
	if water.Evaporation(17, 1, 0.2) != 0 || water.Evaporation(17, 1.2, 0.2) != 0 {
		t.Error("saturated air takes nothing")
	}
	if !(water.Evaporation(17, 0.8, 0.2) > water.Evaporation(17, 0.9, 0.2)) {
		t.Error("drier air takes more")
	}
	if !(water.Evaporation(20, 0.88, 0.2) > water.Evaporation(15, 0.88, 0.2)) {
		t.Error("warmer air takes more at the same humidity")
	}
	if !(water.Evaporation(17, 0.88, 0.5) > water.Evaporation(17, 0.88, 0.1)) {
		t.Error("faster air takes more")
	}
	near(t, water.Transfer(0), 0.0025, 0, "still air")
}

func TestNeedForThreeFlushes(t *testing.T) {
	need, err := water.Need([]float64{4600, 3100, 1500}, 336, 7, 17, 0.88, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	evap := water.Evaporation(17, 0.88, 0.2) * 336 * 7
	near(t, need[0].InCrop, 4600*0.92, 1e-9, "the first flush's water")
	near(t, need[0].Evaporated, evap, 1e-9, "a week's evaporation")
	near(t, need[2].PerM2, (1500*0.92+evap)/336, 1e-12, "a square metre")
	for _, f := range need {
		if float64(f.Waterings)*water.MostAtOnce < f.PerM2 || float64(f.Waterings-1)*water.MostAtOnce >= f.PerM2 {
			t.Errorf("%d waterings for %v L/m2", f.Waterings, f.PerM2)
		}
	}
	exact, _ := water.Need([]float64{0}, 1, 1, 17, 1, 0)
	if exact[0].Waterings != 0 {
		t.Errorf("nothing to water: %+v", exact[0])
	}
}

func TestNeedRefusals(t *testing.T) {
	for _, c := range []struct {
		crop                []float64
		area, days, t, h, v float64
	}{
		{nil, 1, 7, 17, 0.9, 0.2},
		{[]float64{1}, 0, 7, 17, 0.9, 0.2},
		{[]float64{1}, 1, 0, 17, 0.9, 0.2},
		{[]float64{1}, 1, 40, 17, 0.9, 0.2},
		{[]float64{1}, 1, 7, 17, 1.2, 0.2},
		{[]float64{1}, 1, 7, 17, 0.9, 9},
		{[]float64{1}, 1, 7, 60, 0.9, 0.2},
		{[]float64{-1}, 1, 7, 17, 0.9, 0.2},
		{[]float64{math.NaN()}, 1, 7, 17, 0.9, 0.2},
	} {
		if _, err := water.Need(c.crop, c.area, c.days, c.t, c.h, c.v); err == nil {
			t.Errorf("watered %+v", c)
		}
	}
}
