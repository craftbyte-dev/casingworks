package spawn_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/spawn"
	"github.com/craftbyte-dev/casingworks/species"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func white(t *testing.T) spawn.Habit {
	t.Helper()
	s, _ := species.Find("white")
	h, err := spawn.For(s)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestEverySpeciesHasASaneHabit(t *testing.T) {
	for _, s := range species.All() {
		h, err := spawn.For(s)
		if err != nil {
			t.Errorf("%s: %v", s.Key, err)
			continue
		}
		if !(h.RateLow < h.Rate && h.Rate < h.RateHigh) || h.Usual <= 0 || h.Width <= 0 {
			t.Errorf("%s: %+v", s.Key, h)
		}
		run, _ := s.Stage(s.Stages[0].Name)
		if !math.IsNaN(run.BedLow) && (h.Best < run.BedLow-1 || h.Best > run.BedHigh+1) {
			t.Errorf("%s runs best at %v, outside its stage's bed band %v to %v", s.Key, h.Best, run.BedLow, run.BedHigh)
		}
	}
	if _, err := spawn.For(species.Species{Key: "morel", Name: "Morel"}); err == nil {
		t.Error("a species without a habit should be refused")
	}
}

func TestSpeedPeaksAtTheBestAndHalvesAWidthAway(t *testing.T) {
	h := white(t)
	near(t, h.Speed(25), 1, 1e-12, "best")
	near(t, h.Speed(21), 0.5, 1e-12, "a width under")
	near(t, h.Speed(29), 0.5, 1e-12, "a width over")
	near(t, h.Speed(5), 0.05, 1e-12, "the floor")
}

func TestDaysFollowRateAndTemperature(t *testing.T) {
	h := white(t)
	d, err := h.Days(0.007, 25)
	if err != nil {
		t.Fatal(err)
	}
	near(t, d, 14, 1e-9, "the usual run")
	double, _ := h.Days(0.014, 25)
	near(t, double, 14/math.Cbrt(2), 1e-9, "double the spawn saves a fifth")
	cool, _ := h.Days(0.007, 21)
	near(t, cool, 28, 1e-9, "four degrees cool doubles the run")
	for _, bad := range [][2]float64{{0, 25}, {0.6, 25}, {math.NaN(), 25}, {0.007, -2}, {0.007, 45}, {0.007, math.NaN()}} {
		if _, err := h.Days(bad[0], bad[1]); err == nil {
			t.Errorf("%v should be refused", bad)
		}
	}
}

func TestNeedRoundsUpToWholeBags(t *testing.T) {
	p, err := spawn.Need(white(t), 20000, 0.007, 25, 10, 3.2)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Spawn, 140, 1e-9, "spawn")
	if p.Bags != 14 {
		t.Errorf("bags: %d", p.Bags)
	}
	near(t, p.Cost, 448, 1e-9, "cost")
	p, _ = spawn.Need(white(t), 20100, 0.007, 25, 10, 3.2)
	if p.Bags != 15 {
		t.Errorf("140.7 kg takes fifteen bags: %d", p.Bags)
	}
	bad := [][4]float64{{0, 0.007, 10, 3}, {math.Inf(1), 0.007, 10, 3}, {1000, 0.007, 0, 3}, {1000, 0.007, 10, -1}, {1000, 0, 10, 3}}
	for _, b := range bad {
		if _, err := spawn.Need(white(t), b[0], b[1], 25, b[2], b[3]); err == nil {
			t.Errorf("%v should be refused", b)
		}
	}
}
