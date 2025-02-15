package species_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/species"
)

func TestEveryStageIsSane(t *testing.T) {
	for _, s := range species.All() {
		if len(s.Stages) < 3 {
			t.Errorf("%s has only %d stages", s.Key, len(s.Stages))
		}
		if s.EfficiencyLow <= 0 || s.EfficiencyLow > s.EfficiencyHigh || s.EfficiencyHigh > 1.5 {
			t.Errorf("%s: efficiency %v to %v", s.Key, s.EfficiencyLow, s.EfficiencyHigh)
		}
		if s.Flushes < 1 || (s.Flushes > 1) != (s.FlushDays > 0) {
			t.Errorf("%s: %d flushes %v days apart", s.Key, s.Flushes, s.FlushDays)
		}
		for _, st := range s.Stages {
			where := s.Key + " " + st.Name
			if st.AirLow >= st.AirHigh || st.AirLow < 0 || st.AirHigh > 30 {
				t.Errorf("%s: air %v to %v", where, st.AirLow, st.AirHigh)
			}
			if math.IsNaN(st.BedLow) != math.IsNaN(st.BedHigh) {
				t.Errorf("%s: only one bed bound", where)
			}
			if !math.IsNaN(st.BedLow) && st.BedLow >= st.BedHigh {
				t.Errorf("%s: bed %v to %v", where, st.BedLow, st.BedHigh)
			}
			if st.HumidityLow >= st.HumidityHigh || st.HumidityHigh > 1 || st.HumidityLow < 0.5 {
				t.Errorf("%s: humidity %v to %v", where, st.HumidityLow, st.HumidityHigh)
			}
			if st.CO2Max < 800 || st.CO2Max > 20000 {
				t.Errorf("%s: carbon dioxide %v", where, st.CO2Max)
			}
			if st.DaysLow <= 0 || st.DaysLow > st.DaysHigh {
				t.Errorf("%s: days %v to %v", where, st.DaysLow, st.DaysHigh)
			}
		}
	}
}

func TestCompostIsWarmInTheRunAndAiredToPin(t *testing.T) {
	s, err := species.Find("white")
	if err != nil {
		t.Fatal(err)
	}
	run, _ := s.Stage("spawn run")
	pin, _ := s.Stage("pinning")
	if pin.AirHigh >= run.AirLow {
		t.Errorf("pinning air %v should sit below the spawn run's %v", pin.AirHigh, run.AirLow)
	}
	if pin.CO2Max >= run.CO2Max/5 {
		t.Errorf("pinning wants fresh air: %v ppm against %v", pin.CO2Max, run.CO2Max)
	}
	brown, _ := species.Find("chestnut")
	bp, _ := brown.Stage("pinning")
	if bp.AirLow != pin.AirLow+1 {
		t.Errorf("brown is pinned a degree warmer: %v against %v", bp.AirLow, pin.AirLow)
	}
}

func TestFindByKeyNameOrLatin(t *testing.T) {
	cases := map[string]string{
		"white": "white", "White Button": "white", "agaricus bisporus": "white",
		"Lion's mane": "lionsmane", "lions-mane": "lionsmane", "LIONSMANE": "lionsmane",
		"Pleurotus eryngii": "king", " king  oyster ": "king", "Cyclocybe aegerita": "pioppino",
	}
	for name, want := range cases {
		s, err := species.Find(name)
		if err != nil || s.Key != want {
			t.Errorf("%q: got %q, %v", name, s.Key, err)
		}
	}
	_, err := species.Find("truffle")
	if err == nil || !strings.Contains(err.Error(), "shiitake") {
		t.Errorf("an unknown species should list the catalogue: %v", err)
	}
	if _, err := species.Find("  "); err == nil {
		t.Error("an empty name should be refused")
	}
}

func TestStageLookup(t *testing.T) {
	s, _ := species.Find("shiitake")
	st, err := s.Stage("Incubation")
	if err != nil || st.DaysLow != 60 || !st.Light {
		t.Errorf("shiitake incubation: %+v %v", st, err)
	}
	_, err = s.Stage("case run")
	if err == nil || !strings.Contains(err.Error(), "incubation, primordia, fruiting") {
		t.Errorf("a missing stage should name the stages there are: %v", err)
	}
}

func TestCycleDays(t *testing.T) {
	white, _ := species.Find("white")
	low, high := white.CycleDays()
	if low != 49 || high != 64 {
		t.Errorf("white: %v to %v days", low, high)
	}
	// shiitake: 60+5+5 = 70 and 90+7+8 = 105 for the first flush, then three more at 18
	shiitake, _ := species.Find("shiitake")
	low, high = shiitake.CycleDays()
	if low != 124 || high != 159 {
		t.Errorf("shiitake: %v to %v days", low, high)
	}
	king, _ := species.Find("king")
	low, high = king.CycleDays()
	if low != 36 || high != 52 {
		t.Errorf("king oyster, one flush: %v to %v days", low, high)
	}
}

func TestAllAndKeysAreSortedAndMatch(t *testing.T) {
	all := species.All()
	keys := species.Keys()
	if len(all) != len(keys) || len(all) < 10 {
		t.Fatalf("%d species, %d keys", len(all), len(keys))
	}
	for i := range all {
		if all[i].Key != keys[i] {
			t.Errorf("at %d: %s against %s", i, all[i].Key, keys[i])
		}
		if i > 0 && keys[i-1] >= keys[i] {
			t.Errorf("keys out of order at %d", i)
		}
	}
	all[0].Key = "changed"
	if species.All()[0].Key == "changed" {
		t.Error("All should hand back a copy")
	}
}
