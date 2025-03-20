package plant_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/plant"
)

func TestWinterAirNeedsWater(t *testing.T) {
	winter := state(t, 2, 0.8)
	room := state(t, 17, 0.88)
	h, err := plant.Humidity(winter, room, 1300, 6000)
	if err != nil {
		t.Fatal(err)
	}
	dry := 1300 * winter.Density / (1 + winter.Ratio)
	near(t, h.Water, dry*(room.Ratio-winter.Ratio), 1e-9, "water")
	if h.Water < 11 || h.Water > 13 {
		t.Errorf("1300 m3 an hour of winter air takes about 12 kg of water an hour, not %.2f", h.Water)
	}
	near(t, h.Steam, h.Water*plant.SteamEnergy/3600, 1e-9, "steam power")
	if h.Supply.Dry <= 2 || h.Supply.Dry >= 17 {
		t.Errorf("the mixed supply lies between the two: %v", h.Supply.Dry)
	}
}

func TestWetSummerAirNeedsNone(t *testing.T) {
	h, err := plant.Humidity(state(t, 22, 0.95), state(t, 17, 0.88), 1300, 0)
	if err != nil {
		t.Fatal(err)
	}
	near(t, h.Water, 0, 0, "no water")
	near(t, h.Supply.Dry, 22, 1e-6, "with nothing recirculated the supply is the fresh air")
}

func TestHumidityRefusals(t *testing.T) {
	w, r := state(t, 2, 0.8), state(t, 17, 0.88)
	for _, c := range [][2]float64{{0, 100}, {math.Inf(1), 0}, {100, -1}, {100, math.NaN()}} {
		if _, err := plant.Humidity(w, r, c[0], c[1]); err == nil {
			t.Errorf("%v should be refused", c)
		}
	}
	if _, err := plant.Humidity(air.State{}, r, 100, 100); err == nil {
		t.Error("missing outdoor air is refused")
	}
	hot, cold := state(t, 35, 0.95), state(t, -10, 0.95)
	if _, err := plant.Humidity(hot, cold, 1000, 1000); err == nil {
		t.Error("a mix that fogs is refused")
	}
}
