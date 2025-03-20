package air_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/air"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestSaturationPressureAgainstTables(t *testing.T) {
	// steam tables give 611.2 Pa at 0 C, 2339 Pa at 20 C and 7384 Pa at 40 C
	near(t, air.SaturationPressure(0), 611.21, 0.01, "0 C")
	near(t, air.SaturationPressure(20), 2339, 4, "20 C")
	near(t, air.SaturationPressure(40), 7384, 20, "40 C")
	near(t, air.SaturationPressure(17), 1938, 4, "17 C")
}

func TestPressureFallsWithAltitude(t *testing.T) {
	near(t, air.PressureAt(0), 101325, 0.001, "sea level")
	near(t, air.PressureAt(1000), 89875, 5, "1000 m")
	near(t, air.PressureAt(1500), 84556, 5, "1500 m")
}

func TestACroppingRoom(t *testing.T) {
	// 17 C at 88 percent, the middle of a white button crop
	s, err := air.FromHumidity(17, 0.88, air.SeaLevel)
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Vapour, 0.88*1938, 4, "vapour pressure")
	near(t, s.Dew, 15.0, 0.1, "dew point")
	near(t, s.Ratio, 0.01064, 0.0001, "moisture content")
	near(t, s.Absolute*1000, 12.73, 0.05, "grams a cubic metre")
	near(t, s.Enthalpy, 44.07, 0.2, "enthalpy")
	near(t, s.Density, 1.209, 0.002, "density")
	near(t, s.Deficit, 0.12*1938, 4, "deficit")
	near(t, s.Wet, 15.7, 0.15, "wet bulb")
	if !s.Condenses(14.5) || s.Condenses(16) {
		t.Errorf("a surface below the dew point of %.1f should be wet and one above dry", s.Dew)
	}
}

func TestSaturatedAirHasItsWetBulbAndDewAtTheDryBulb(t *testing.T) {
	for _, temp := range []float64{-10, 0, 12, 25, 60} {
		s, err := air.FromHumidity(temp, 1, air.SeaLevel)
		if err != nil {
			t.Fatal(err)
		}
		near(t, s.Dew, temp, 1e-6, "dew of saturated air")
		near(t, s.Wet, temp, 0.02, "wet bulb of saturated air")
		near(t, s.Deficit, 0, 1e-9, "deficit of saturated air")
	}
}

func TestWetBulbRoundTrip(t *testing.T) {
	// a ventilated psychrometer reading 17 dry and 15.7 wet is about 88 percent
	s, err := air.FromWetBulb(17, 15.7, air.SeaLevel, air.Ventilated)
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Humidity, 0.876, 0.006, "humidity from a ventilated bulb")
	still, err := air.FromWetBulb(17, 15.7, air.SeaLevel, air.Still)
	if err != nil {
		t.Fatal(err)
	}
	if still.Humidity >= s.Humidity {
		t.Errorf("a still wet bulb reads high, so the same depression means drier air: %v against %v", still.Humidity, s.Humidity)
	}
}

func TestDewPointRoundTrip(t *testing.T) {
	s, err := air.FromDewPoint(24, 22.5, air.SeaLevel)
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Dew, 22.5, 1e-6, "dew point")
	near(t, s.Humidity, 0.913, 0.003, "humidity")
	if _, err := air.FromDewPoint(18, 19, air.SeaLevel); err == nil {
		t.Error("a dew point above the air should be refused")
	}
}

func TestStatesAreRefusedWithAReason(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{second(air.FromHumidity(95, 0.5, air.SeaLevel)), "outside"},
		{second(air.FromHumidity(math.NaN(), 0.5, air.SeaLevel)), "outside"},
		{second(air.FromHumidity(20, 0, air.SeaLevel)), "not between"},
		{second(air.FromHumidity(20, 1.2, air.SeaLevel)), "not between"},
		{second(air.FromHumidity(20, 0.5, 20000)), "not one a farm sees"},
		{second(air.FromWetBulb(17, 18, air.SeaLevel, air.Ventilated)), "cannot read above"},
		{second(air.FromWetBulb(40, 5, air.SeaLevel, air.Ventilated)), "drier than any air"},
		{second(air.FromWetBulb(17, 15, air.SeaLevel, 0)), "constant"},
		{second(air.FromWetBulb(90, 15, air.SeaLevel, air.Ventilated)), "outside"},
	}
	for i, c := range cases {
		if c.err == nil || !strings.Contains(c.err.Error(), c.want) {
			t.Errorf("case %d: got %v, want %q", i, c.err, c.want)
		}
	}
	_, err := air.FromHumidity(-50, 0.5, air.SeaLevel)
	if !errors.Is(err, air.ErrOutOfRange) {
		t.Errorf("a cold store below the formulas should wrap ErrOutOfRange: %v", err)
	}
}

func second(_ air.State, err error) error { return err }

func TestFromRatioRoundTrip(t *testing.T) {
	s, _ := air.FromHumidity(17, 0.88, air.SeaLevel)
	back, err := air.FromRatio(17, s.Ratio, air.SeaLevel)
	if err != nil {
		t.Fatal(err)
	}
	near(t, back.Humidity, 0.88, 1e-9, "humidity")
	if _, err := air.FromRatio(17, 0.05, air.SeaLevel); err == nil || !strings.Contains(err.Error(), "fog") {
		t.Errorf("too much water: %v", err)
	}
	if _, err := air.FromRatio(17, 0, air.SeaLevel); err == nil {
		t.Error("bone dry air is refused")
	}
}

func TestMixingTwoAirstreams(t *testing.T) {
	winter, _ := air.FromHumidity(2, 0.8, air.SeaLevel)
	room, _ := air.FromHumidity(17, 0.88, air.SeaLevel)
	m, err := air.Mix(winter, room, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	near(t, m.Ratio, 0.25*winter.Ratio+0.75*room.Ratio, 1e-12, "moisture mixes in proportion")
	near(t, m.Enthalpy, 0.25*winter.Enthalpy+0.75*room.Enthalpy, 1e-9, "enthalpy mixes in proportion")
	if m.Dry < 13 || m.Dry > 13.5 {
		t.Errorf("a quarter of 2 C air in 17 C air is about 13.2 C, not %v", m.Dry)
	}
	same, _ := air.Mix(room, room, 0.6)
	near(t, same.Dry, 17, 1e-9, "a stream mixed with itself")
	if _, err := air.Mix(winter, room, 1.5); err == nil {
		t.Error("a share past one is refused")
	}
	high, _ := air.FromHumidity(17, 0.88, air.PressureAt(1000))
	if _, err := air.Mix(winter, high, 0.5); err == nil {
		t.Error("streams at two pressures are refused")
	}
	hot, _ := air.FromHumidity(35, 0.95, air.SeaLevel)
	cold, _ := air.FromHumidity(-10, 0.95, air.SeaLevel)
	if _, err := air.Mix(hot, cold, 0.5); err == nil || !strings.Contains(err.Error(), "fog") {
		t.Errorf("hot wet air into frost fogs: %v", err)
	}
}
