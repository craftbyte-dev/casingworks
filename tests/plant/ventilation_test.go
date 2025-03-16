package plant_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/plant"
	"github.com/craftbyte-dev/casingworks/species"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestCO2Density(t *testing.T) {
	// carbon dioxide at 0 C and one atmosphere is 1.977 kg a cubic metre
	near(t, plant.CO2Density(0, 101325), 1.9635, 0.002, "at 0 C")
	near(t, plant.CO2Density(17, 101325), 1.849, 0.002, "at 17 C")
}

func TestFreshAirForACroppingRoom(t *testing.T) {
	// 32 tonnes cropping at 80 g a tonne an hour held at 1200 ppm
	v, err := plant.FreshAir(32, 80, 1200, plant.Outside, 17, 101325, 546)
	if err != nil {
		t.Fatal(err)
	}
	near(t, v.Produced, 2.56, 1e-12, "kg an hour")
	want := 2.56 / ((1200 - 420) * 1e-6 * plant.CO2Density(17, 101325))
	near(t, v.Fresh, want, 1e-9, "fresh air")
	if v.Fresh < 1500 || v.Fresh > 2000 {
		t.Errorf("a cropping room of 32 t wants about 1800 m3 an hour, not %.0f", v.Fresh)
	}
	near(t, v.Changes, v.Fresh/546, 1e-12, "air changes")
}

func TestAHigherSetpointNeedsLessAir(t *testing.T) {
	low, _ := plant.FreshAir(32, 140, 1200, plant.Outside, 24, 101325, 546)
	high, _ := plant.FreshAir(32, 140, 5000, plant.Outside, 24, 101325, 546)
	if high.Fresh*5 > low.Fresh {
		t.Errorf("the spawn run held at 5000 ppm needs a sixth of the air: %v against %v", high.Fresh, low.Fresh)
	}
}

func TestEveryStageOfEverySpeciesHasARate(t *testing.T) {
	for _, s := range species.All() {
		for _, st := range s.Stages {
			if _, err := plant.RespirationOf(st.Name); err != nil {
				t.Errorf("%s: %v", s.Key, err)
			}
		}
	}
	if _, err := plant.RespirationOf("harvest"); err == nil {
		t.Error("an unknown stage should be refused")
	}
	r, _ := plant.RespirationOf(" Spawn Run ")
	near(t, r, 140, 0, "case and spacing")
}

func TestFreshAirRefusals(t *testing.T) {
	cases := [][4]float64{
		{0, 80, 1200, 546}, {math.Inf(1), 80, 1200, 546}, {32, -1, 1200, 546},
		{32, 80, 400, 546}, {32, 80, math.NaN(), 546}, {32, 80, 1200, 0},
	}
	for _, c := range cases {
		if _, err := plant.FreshAir(c[0], c[1], c[2], plant.Outside, 17, 101325, c[3]); err == nil {
			t.Errorf("%v should be refused", c)
		}
	}
	v, err := plant.FreshAir(32, 0, 1200, plant.Outside, 17, 101325, 546)
	if err != nil || v.Fresh != 0 {
		t.Errorf("a room that does not breathe needs no air: %v %v", v, err)
	}
}
