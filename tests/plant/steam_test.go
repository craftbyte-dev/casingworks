package plant_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/plant"
)

var room4 = plant.CookOutRoom{Compost: 28800, Racks: 1690, Volume: 647.68, Surface: 2 * (22*6.4 + 22*4.6 + 6.4*4.6), U: 0.35,
	From: 18, Hold: 70, Outside: 5, Rise: 8, Hours: 12}

func TestCookOutSteamAddsUp(t *testing.T) {
	s, err := plant.CookOutSteam(room4)
	if err != nil {
		t.Fatal(err)
	}
	warm := (28800*3300 + 1690*500 + 647.68*1006) * 52.0
	if math.Abs(s.Warming-warm) > 1e-3 {
		t.Errorf("warming %v, want %v", s.Warming, warm)
	}
	wall := room4.Surface * 0.35
	lost := wall*(44-5)*8*3600 + wall*(70-5)*12*3600
	if math.Abs(s.Lost-lost) > 1e-3 {
		t.Errorf("lost %v, want %v", s.Lost, lost)
	}
	per := plant.SteamDelivered(70)
	if math.Abs(per-(2257e3+4186*30)) > 1e-9 || math.Abs(s.Kg-(warm+lost)/per) > 1e-9 {
		t.Errorf("steam %v at %v", s.Kg, per)
	}
	if math.Abs(s.Boiler-(warm+wall*39*8*3600)/(8*3600)) > 1e-6 || math.Abs(s.HoldRate-wall*65/per*3600) > 1e-9 {
		t.Errorf("boiler %v, hold %v", s.Boiler, s.HoldRate)
	}
	// Roughly seventy to ninety kilograms of steam a tonne of compost, as farms find.
	if perT := s.Kg / 32; perT < 60 || perT > 100 {
		t.Errorf("%v kg a tonne", perT)
	}
}

func TestCookOutSteamOnAWarmDayLosesNothing(t *testing.T) {
	r := room4
	r.Outside, r.U = 80, 0.35
	s, err := plant.CookOutSteam(r)
	if err != nil {
		t.Fatal(err)
	}
	if s.Lost != 0 || s.HoldRate != 0 {
		t.Errorf("hotter outside than in: %+v", s)
	}
	r.Rise *= 2
	slow, _ := plant.CookOutSteam(r)
	if math.Abs(slow.Boiler*2-s.Boiler) > 1e-6 {
		t.Error("twice the rise halves the boiler")
	}
}

func TestCookOutSteamRefusals(t *testing.T) {
	for _, change := range []func(*plant.CookOutRoom){
		func(r *plant.CookOutRoom) { r.Compost = 0 },
		func(r *plant.CookOutRoom) { r.Racks = -1 },
		func(r *plant.CookOutRoom) { r.Volume = math.Inf(1) },
		func(r *plant.CookOutRoom) { r.Surface = 0 },
		func(r *plant.CookOutRoom) { r.U = 20 },
		func(r *plant.CookOutRoom) { r.Hold = 15 },
		func(r *plant.CookOutRoom) { r.Hold = 100 },
		func(r *plant.CookOutRoom) { r.Rise = 0 },
		func(r *plant.CookOutRoom) { r.Hours = 100 },
		func(r *plant.CookOutRoom) { r.Outside = math.NaN() },
	} {
		r := room4
		change(&r)
		if _, err := plant.CookOutSteam(r); err == nil {
			t.Errorf("steamed %+v", r)
		}
	}
}
