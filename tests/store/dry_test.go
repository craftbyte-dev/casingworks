package store_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/store"
)

func spec() store.DryingSpec {
	return store.DryingSpec{Fresh: 600, Moisture: 0.88, Target: 0.1, Air: 50, Slice: 0.005, Efficiency: 0.45,
		TrayArea: 24, Load: 8}
}

func TestDryBalancesTheWater(t *testing.T) {
	d, err := store.Dry(spec())
	if err != nil {
		t.Fatal(err)
	}
	// 72 kg of solids carry 8 kg of water at 10%.
	if math.Abs(d.Dried-80) > 1e-9 || math.Abs(d.Water-520) > 1e-9 {
		t.Errorf("dried %v water %v", d.Dried, d.Water)
	}
	if math.Abs(d.Energy-520*2.38e6/0.45/3.6e6) > 1e-9 || d.Loads != 4 || d.PerLoad != 192 {
		t.Errorf("%+v", d)
	}
	// From 7.33 to 0.111 over the dry matter, closing on 0.05 at 0.35 an hour.
	want := math.Log((0.88/0.12-0.05)/(0.1/0.9-0.05)) / 0.35
	if math.Abs(d.Hours-want) > 1e-9 {
		t.Errorf("hours %v, want %v", d.Hours, want)
	}
}

func TestDryingRunsFasterWarmerAndThinner(t *testing.T) {
	base, _ := store.Dry(spec())
	s := spec()
	s.Air = 60
	warm, _ := store.Dry(s)
	if math.Abs(base.Hours/warm.Hours-store.DryingQ10) > 1e-9 {
		t.Errorf("ten degrees warmer: %v then %v", base.Hours, warm.Hours)
	}
	s = spec()
	s.Slice = 0.01
	thick, _ := store.Dry(s)
	if math.Abs(thick.Hours/base.Hours-4) > 1e-9 {
		t.Errorf("twice as thick: %v then %v", base.Hours, thick.Hours)
	}
	// Exactly full trays take no extra load.
	s = spec()
	s.Fresh = 384
	if d, _ := store.Dry(s); d.Loads != 2 {
		t.Errorf("loads %d", d.Loads)
	}
}

func TestEveryCropHasItsMoisture(t *testing.T) {
	for k, p := range store.Crops {
		if !(p.Moisture >= 0.85 && p.Moisture <= 0.93) {
			t.Errorf("%s at %v", k, p.Moisture)
		}
	}
}

func TestDryRefusals(t *testing.T) {
	for _, c := range []struct {
		change func(*store.DryingSpec)
		want   string
	}{
		{func(s *store.DryingSpec) { s.Fresh = 0 }, "fresh crop"},
		{func(s *store.DryingSpec) { s.Fresh = math.Inf(1) }, "fresh crop"},
		{func(s *store.DryingSpec) { s.Moisture = 0.4 }, "fresh moisture"},
		{func(s *store.DryingSpec) { s.Target = 0.9 }, "target"},
		{func(s *store.DryingSpec) { s.Target = 0.04 }, "equilibrium"},
		{func(s *store.DryingSpec) { s.Air = 95 }, "30 to 90 C"},
		{func(s *store.DryingSpec) { s.Air = math.NaN() }, "30 to 90 C"},
		{func(s *store.DryingSpec) { s.Slice = 0.001 }, "2 to 50 mm"},
		{func(s *store.DryingSpec) { s.Efficiency = 1.2 }, "efficiency"},
		{func(s *store.DryingSpec) { s.Load = 0 }, "tray area"},
	} {
		s := spec()
		c.change(&s)
		if _, err := store.Dry(s); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v, want %q", s, err, c.want)
		}
	}
}
