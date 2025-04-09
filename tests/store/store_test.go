package store_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/store"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

var white = store.Crops["white"]

func TestEverySpeciesHasItsProduce(t *testing.T) {
	for _, k := range species.Keys() {
		p, ok := store.Crops[k]
		if !ok {
			t.Errorf("%s has no produce", k)
			continue
		}
		if p.Respiration <= 0 || p.Q10 < 1.5 || p.Life < 3 || p.Freezes >= 0 {
			t.Errorf("%s: %+v", k, p)
		}
	}
	if len(store.Crops) != len(species.Keys()) {
		t.Errorf("%d crops for %d species", len(store.Crops), len(species.Keys()))
	}
}

func TestRespirationRisesByQ10(t *testing.T) {
	near(t, white.RespirationAt(0), 28, 1e-12, "at 0 C")
	near(t, white.RespirationAt(10), 28*2.7, 1e-9, "ten degrees warmer")
	near(t, white.RespirationAt(20)/white.RespirationAt(10), 2.7, 1e-12, "and ten more")
	// 28 mg an hour is 28e-3 g, at 10.62 kJ a gram, over 3600 seconds.
	near(t, white.HeatAt(0), 28e-3*store.HeatPerCO2/3600, 1e-12, "the heat")
	near(t, store.HeatPerCO2, 10622.6, 0.1, "joules a gram of carbon dioxide")
}

func TestForcedAirFollowsNewton(t *testing.T) {
	m, err := store.FindMethod("forced")
	if err != nil {
		t.Fatal(err)
	}
	// From 18.5 to 2.5 over air at 0.5 is 18 to 2 above the air: log2 of 9 half times.
	r, err := store.Cool(white, m, store.Load{Kg: 1000, Picked: 18.5, Target: 2.5, Air: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.Hours, 0.9*math.Log2(9), 1e-12, "time to the target")
	near(t, r.Sensible, 1000*3900*16, 1e-6, "the crop's own heat")
	near(t, r.Peak, 1000*3900*18*math.Ln2/(0.9*3600)+1000*white.HeatAt(18.5), 1e-9, "the first moment")
	// The heat respired lies between the crop held at the target and held where it was picked.
	lo, hi := 1000*white.HeatAt(2.5)*r.Hours*3600, 1000*white.HeatAt(18.5)*r.Hours*3600
	if r.Respired <= lo || r.Respired >= hi {
		t.Errorf("respired %v outside %v to %v", r.Respired, lo, hi)
	}
	near(t, r.WaterLost, r.Sensible/store.LatentHeat/10, 1e-12, "a little water")
	near(t, r.HalfCooled, 0.9, 0, "half cooling")
}

func TestASlowerRoomTakesLongerAndRespiresMore(t *testing.T) {
	load := store.Load{Kg: 1616, Picked: 18, Target: 3, Air: 0.5}
	var last store.Result
	for i, m := range store.Methods[:2] {
		r, err := store.Cool(white, m, load)
		if err != nil {
			t.Fatal(err)
		}
		if i > 0 && (r.Hours >= last.Hours || r.Respired >= last.Respired || r.Peak <= last.Peak) {
			t.Errorf("%s against the slower: %+v %+v", m.Key, r, last)
		}
		last = r
	}
}

func TestVacuumCoolingBoilsTheHeatAway(t *testing.T) {
	m, _ := store.FindMethod("vacuum")
	r, err := store.Cool(white, m, store.Load{Kg: 1000, Picked: 18, Target: 3, Air: 20})
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.Hours, 25.0/60, 1e-12, "a cycle")
	// About one per cent for every six degrees.
	near(t, r.WaterLost/1000, 15*3900/2.48e6, 2e-4, "the water boiled off")
	if !math.IsNaN(r.HalfCooled) {
		t.Error("a vacuum cooler has no half-cooling time")
	}
	near(t, r.Peak, (r.Sensible+r.Respired)/(r.Hours*3600), 1e-9, "an even load over the cycle")
}

func TestCoolRefusals(t *testing.T) {
	forced, _ := store.FindMethod("forced")
	for _, l := range []store.Load{
		{Kg: 0, Picked: 18, Target: 3, Air: 1},
		{Kg: 1, Picked: 3, Target: 3, Air: 1},
		{Kg: 1, Picked: 18, Target: 3, Air: 3},
		{Kg: 1, Picked: 18, Target: -2, Air: -3},
		{Kg: 1, Picked: 18, Target: 3, Air: -5},
		{Kg: math.NaN(), Picked: 18, Target: 3, Air: 1},
	} {
		if _, err := store.Cool(white, forced, l); err == nil {
			t.Errorf("cooled %+v", l)
		}
	}
	if _, err := store.FindMethod("ice"); err == nil {
		t.Error("ice")
	}
}
