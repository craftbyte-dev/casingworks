package plant_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/plant"
)

func state(t *testing.T, temp, rh float64) air.State {
	t.Helper()
	s, err := air.FromHumidity(temp, rh, air.SeaLevel)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func summerRoom(t *testing.T) plant.Room {
	return plant.Room{
		Tonnes: 32, Rate: 80, Inside: state(t, 17, 0.88), Outside: state(t, 28, 0.6),
		Fresh: 1300, Surface: 2 * (22*5.4 + 22*4.6 + 5.4*4.6), U: 0.35, Equipment: 2200, Pickers: 6,
	}
}

func TestHeatPerGramOfCarbonDioxide(t *testing.T) {
	near(t, plant.HeatPerCO2, 10623, 1, "joules a gram")
}

func TestASummerCroppingRoom(t *testing.T) {
	r := summerRoom(t)
	l, err := plant.Cooling(r)
	if err != nil {
		t.Fatal(err)
	}
	near(t, l.Compost, 32*80*plant.HeatPerCO2/3600, 1e-9, "compost")
	if l.Compost < 7000 || l.Compost > 8000 {
		t.Errorf("32 t cropping give off about 7.5 kW, not %.0f W", l.Compost)
	}
	// 1300 m3 an hour of 28 C air at 60 percent brought to 17 C at 88 percent
	if l.FreshAir < 7000 || l.FreshAir > 10000 {
		t.Errorf("the fresh air load: %.0f W", l.FreshAir)
	}
	near(t, l.Walls, r.Surface*0.35*11, 1e-9, "walls")
	near(t, l.People, 900, 0, "pickers")
	near(t, l.Total(), l.Compost+l.FreshAir+l.Walls+2200+900, 1e-9, "total")
	if w := plant.Condensed(r); w < 3 || w > 8 {
		t.Errorf("the cooler drips about 5 kg an hour of the summer air's water: %.2f", w)
	}
}

func TestColdOutsideAirCoolsTheRoom(t *testing.T) {
	r := summerRoom(t)
	r.Outside = state(t, 2, 0.8)
	l, err := plant.Cooling(r)
	if err != nil {
		t.Fatal(err)
	}
	if l.FreshAir >= 0 || l.Walls >= 0 {
		t.Errorf("winter air and walls take heat away: %+v", l)
	}
	near(t, plant.Condensed(r), 0, 0, "dry winter air leaves no water")
}

func TestCoolingRefusals(t *testing.T) {
	bad := []func(*plant.Room){
		func(r *plant.Room) { r.Tonnes = -1 },
		func(r *plant.Room) { r.Rate = math.NaN() },
		func(r *plant.Room) { r.Fresh = math.Inf(1) },
		func(r *plant.Room) { r.U = -0.2 },
		func(r *plant.Room) { r.Equipment = -5 },
		func(r *plant.Room) { r.Pickers = -1 },
		func(r *plant.Room) { r.Outside = air.State{} },
	}
	for i, change := range bad {
		r := summerRoom(t)
		change(&r)
		if _, err := plant.Cooling(r); err == nil {
			t.Errorf("case %d should be refused", i)
		}
	}
}
