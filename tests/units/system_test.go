package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/units"
)

func TestSystemNamed(t *testing.T) {
	for name, want := range map[string]string{"metric": "metric", "SI": "metric", " us ": "us", "Imperial": "us"} {
		s, err := units.SystemNamed(name)
		if err != nil || s.Name != want {
			t.Errorf("%q: got %q, %v", name, s.Name, err)
		}
	}
	if _, err := units.SystemNamed("cubits"); err == nil {
		t.Error("an unknown system should be refused")
	}
}

func TestNumberNeverWritesMinusZero(t *testing.T) {
	cases := []struct {
		v    float64
		d    int
		want string
	}{
		{-0.0001, 2, "0.00"}, {-0.4, 0, "0"}, {2.345, 1, "2.3"}, {-2.35, 1, "-2.4"},
		{math.NaN(), 1, "-"}, {math.Inf(1), 0, "inf"}, {math.Inf(-1), 0, "-inf"},
	}
	for _, c := range cases {
		if got := units.Number(c.v, c.d); got != c.want {
			t.Errorf("Number(%v, %d) = %q, want %q", c.v, c.d, got, c.want)
		}
	}
}

func TestGroupedSplitsThousands(t *testing.T) {
	cases := map[float64]string{
		0: "0", 950: "950", 9500: "9500", 12400: "12 400", 1234567: "1 234 567",
		-48250: "-48 250", 99999.6: "100 000", -9500: "-9500",
	}
	for v, want := range cases {
		if got := units.Grouped(v); got != want {
			t.Errorf("Grouped(%v) = %q, want %q", v, got, want)
		}
	}
	if got := units.Grouped(math.Inf(1)); got != "inf" {
		t.Errorf("infinity: %q", got)
	}
}

func TestEachSystemWritesEveryKind(t *testing.T) {
	cases := []struct {
		s    units.System
		v    float64
		kind units.Kind
		want string
	}{
		{units.Metric, 20, units.Length, "20.0 m"},
		{units.US, 20, units.Length, "65.6 ft"},
		{units.Metric, 300, units.Area, "300.0 m2"},
		{units.US, 300, units.Area, "3229.2 sq ft"},
		{units.US, 1, units.Volume, "35.3 cu ft"},
		{units.US, 18, units.Temperature, "64.4 F"},
		{units.Metric, 12, units.Duration, "12.0 h"},
		{units.US, 1699.0108, units.Airflow, "1000.0 cfm"},
		{units.Metric, 3500, units.Power, "3.5 kW"},
		{units.US, 249.08891, units.Pressure, "1.0 in wg"},
		{units.US, 2.032, units.Speed, "400.0 fpm"},
		{units.US, 1200, units.Concentration, "1200.0 ppm"},
		{units.Metric, 1, units.Mass, "1.0 kg"},
	}
	for _, c := range cases {
		if got := c.s.Write(c.v, c.kind, 1); got != c.want {
			t.Errorf("%s %s: got %q, want %q", c.s.Name, c.kind, got, c.want)
		}
	}
}

func TestSystemHelpers(t *testing.T) {
	if got := units.Metric.ShortLength(0.045, 0); got != "45 mm" {
		t.Errorf("casing depth: %q", got)
	}
	if got := units.US.ShortLength(0.0508, 1); got != "2.0 in" {
		t.Errorf("casing depth in inches: %q", got)
	}
	if got := units.Metric.Tonnage(24500, 1); got != "24.5 t" {
		t.Errorf("tonnage: %q", got)
	}
	if got := units.US.Tonnage(907.18474, 1); got != "1.0 short tons" {
		t.Errorf("short tons: %q", got)
	}
	if got := units.US.Degrees(10, 0); got != "18 F" {
		t.Errorf("a difference in F: %q", got)
	}
	if got := units.Metric.Degrees(-2.5, 1); got != "-2.5 C" {
		t.Errorf("a difference in C: %q", got)
	}
	if got := units.Metric.PerArea(32.5, 1); got != "32.5 kg/m2" {
		t.Errorf("crop a square metre: %q", got)
	}
	// 32.5 kg a square metre is 6.66 lb a square foot
	if got := units.US.PerArea(32.5, 2); got != "6.66 lb/sq ft" {
		t.Errorf("crop a square foot: %q", got)
	}
	if got := units.Metric.PerTonne(340, 0); got != "340 kg/t" {
		t.Errorf("crop a tonne: %q", got)
	}
	// a short ton is 0.907 of a tonne, so 340 kg/t is 308 kg or 680 lb a short ton
	if got := units.US.PerTonne(340, 0); got != "680 lb/short ton" {
		t.Errorf("crop a short ton: %q", got)
	}
	if got := units.Format(3, units.Mass, "furlong", 0); got != "3 ?furlong" {
		t.Errorf("an unknown unit: %q", got)
	}
}
