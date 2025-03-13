package casing_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/casing"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestCasingARoom(t *testing.T) {
	m := casing.Usual
	m.Area = 336
	c, err := casing.Make(m)
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Loose, 336*0.05*1.15, 1e-9, "loose volume")
	near(t, c.LimeVolume, c.Loose*0.2, 1e-9, "lime")
	near(t, c.PeatVolume+c.LimeVolume, c.Loose, 1e-9, "the parts add up")
	near(t, c.PeatWeight, c.PeatVolume*420, 1e-9, "peat")
	near(t, c.LimeWeight, c.LimeVolume*1100, 1e-9, "lime weight")
	// the water share of the wetted peat is the target; the lime is not counted
	water := c.PeatWeight*0.55 + c.Water
	near(t, water/(c.Wet-c.LimeWeight), 0.80, 1e-12, "moisture of the peat")
	near(t, c.PerSquareMetre, c.Wet/336, 1e-12, "kg a square metre")
	if c.PerSquareMetre < 40 || c.PerSquareMetre > 80 {
		t.Errorf("a 5 cm casing should weigh 40 to 80 kg a square metre wet, not %.1f", c.PerSquareMetre)
	}
}

func TestDeeperCasingTakesMore(t *testing.T) {
	m := casing.Usual
	m.Area = 100
	thin, _ := casing.Make(m)
	m.Depth = 0.06
	thick, _ := casing.Make(m)
	near(t, thick.Loose/thin.Loose, 1.2, 1e-12, "a sixth deeper is a fifth more")
}

func TestWetPeatIsRefused(t *testing.T) {
	m := casing.Usual
	m.Area, m.Lime, m.Delivered, m.Target = 100, 0, 0.85, 0.80
	if _, err := casing.Make(m); err == nil || !strings.Contains(err.Error(), "already wetter") {
		t.Errorf("got %v", err)
	}
	m.Delivered = 0.80
	c, err := casing.Make(m)
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Water, 0, 1e-9, "peat at the target takes no water")
}

func TestMakeRefusesImpossibleMixes(t *testing.T) {
	bad := []func(*casing.Mix){
		func(m *casing.Mix) { m.Area = 0 },
		func(m *casing.Mix) { m.Area = math.Inf(1) },
		func(m *casing.Mix) { m.Depth = 0.01 },
		func(m *casing.Mix) { m.Depth = 0.2 },
		func(m *casing.Mix) { m.Settle = 0.9 },
		func(m *casing.Mix) { m.Lime = 0.7 },
		func(m *casing.Mix) { m.Peat = 10 },
		func(m *casing.Mix) { m.LimeDensity = 9000 },
		func(m *casing.Mix) { m.Delivered = 1 },
		func(m *casing.Mix) { m.Target = 0 },
		func(m *casing.Mix) { m.Target = math.NaN() },
	}
	for i, change := range bad {
		m := casing.Usual
		m.Area = 100
		change(&m)
		if _, err := casing.Make(m); err == nil {
			t.Errorf("case %d should be refused: %+v", i, m)
		}
	}
}
