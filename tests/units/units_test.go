package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/units"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestParseReadsEachKindIntoItsBaseUnit(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"1.4 m", units.Length, 1.4},
		{"45 mm", units.Length, 0.045},
		{"2 ft", units.Length, 0.6096},
		{"100 sq ft", units.Area, 9.290304},
		{"250 l", units.Volume, 0.25},
		{"1 yd3", units.Volume, 0.764554857984},
		{"95 kg", units.Mass, 95},
		{"2.5 t", units.Mass, 2500},
		{"1 short ton", units.Mass, 907.18474},
		{"16 oz", units.Mass, 0.45359237},
		{"18 C", units.Temperature, 18},
		{"64.4 F", units.Temperature, 18},
		{"291.15 K", units.Temperature, 18},
		{"90 min", units.Duration, 1.5},
		{"2 days", units.Duration, 48},
		{"1 wk", units.Duration, 168},
		{"1000 cfm", units.Airflow, 1699.0108},
		{"1 l/s", units.Airflow, 3.6},
		{"3 kW", units.Power, 3000},
		{"1 TR", units.Power, 3516.85284},
		{"1 in wg", units.Pressure, 249.08891},
		{"1.2 hPa", units.Pressure, 120},
		{"0.12 %", units.Concentration, 1200},
		{"800 ppm", units.Concentration, 800},
		{"400 fpm", units.Speed, 2.032},
	}
	for _, c := range cases {
		got, err := units.Parse(c.text, c.kind)
		if err != nil {
			t.Errorf("%s: %v", c.text, err)
			continue
		}
		near(t, got, c.want, 1e-4, c.text)
	}
}

func TestParseAcceptsSpacingAndCase(t *testing.T) {
	for _, text := range []string{"1200PPM", "  1200 ppm ", "1.2e3 ppm", "+1200 ppm"} {
		v, err := units.Parse(text, units.Concentration)
		if err != nil || v != 1200 {
			t.Errorf("%q: got %v, %v", text, v, err)
		}
	}
}

func TestParseRefusesWithAReason(t *testing.T) {
	cases := []struct {
		text, kind, want string
		k                units.Kind
	}{
		{"12", "mass", "has no unit", units.Mass},
		{"3 tons", "mass", "tonnes or short tons", units.Mass},
		{"12 furlongs", "length", "not a unit of length", units.Length},
		{"warm", "temperature", "not a temperature", units.Temperature},
		{"20 R", "temperature", "in C, F or K", units.Temperature},
		{"-3 K", "temperature", "below absolute zero", units.Temperature},
		{"1e300 kg", "mass", "too large", units.Mass},
		{"12 kg", "volume", "not a unit of volume", units.Volume},
	}
	for _, c := range cases {
		_, err := units.Parse(c.text, c.k)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q as %s: got %v, want an error saying %q", c.text, c.kind, err, c.want)
		}
	}
}

func TestInIsTheInverseOfParse(t *testing.T) {
	for kind := units.Length; kind <= units.Speed; kind++ {
		for _, name := range units.Names(kind) {
			v, err := units.Parse("2.5 "+name, kind)
			if err != nil {
				t.Errorf("%s in %s: %v", name, kind, err)
				continue
			}
			back, err := units.In(v, kind, name)
			if err != nil {
				t.Errorf("back to %s: %v", name, err)
				continue
			}
			near(t, back, 2.5, 1e-9, kind.String()+" "+name)
		}
	}
	if _, err := units.In(1, units.Mass, "furlong"); err == nil {
		t.Error("converting to a unit of another kind should fail")
	}
	if _, err := units.In(1, units.Temperature, "R"); err == nil {
		t.Error("converting to Rankine should fail")
	}
}

func TestKindNames(t *testing.T) {
	if units.Airflow.String() != "airflow" || units.Concentration.String() != "concentration" {
		t.Errorf("names: %s %s", units.Airflow, units.Concentration)
	}
	if got := units.Kind(42).String(); got != "Kind(42)" {
		t.Errorf("an unknown kind: %s", got)
	}
}

func TestPositiveRefusesZeroAndBelow(t *testing.T) {
	if _, err := units.Positive("0 kg", units.Mass); err == nil {
		t.Error("zero should be refused")
	}
	if _, err := units.Positive("-2 m", units.Length); err == nil {
		t.Error("a negative length should be refused")
	}
	if _, err := units.Positive("kg", units.Mass); err == nil {
		t.Error("a missing number should be refused")
	}
	if v, err := units.Positive("2 m", units.Length); err != nil || v != 2 {
		t.Errorf("2 m: %v %v", v, err)
	}
}

func TestFractionReadsPercentagesAndShares(t *testing.T) {
	cases := map[string]float64{"68%": 0.68, "0.68": 0.68, "68": 0.68, " 5 % ": 0.05, "1": 1, "0": 0}
	for text, want := range cases {
		got, err := units.Fraction(text)
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		near(t, got, want, 1e-12, text)
	}
	for _, bad := range []string{"", "lots", "120%", "-4%", "NaN"} {
		if _, err := units.Fraction(bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestPerReadsARateOverAnother(t *testing.T) {
	v, err := units.Per("95 kg/m2", units.Mass, units.Area)
	if err != nil {
		t.Fatal(err)
	}
	near(t, v, 95, 1e-12, "kg a square metre")
	v, err = units.Per("19.5lb/sq ft", units.Mass, units.Area)
	if err != nil {
		t.Fatal(err)
	}
	near(t, v, 19.5*0.45359237/(0.3048*0.3048), 1e-9, "lb a square foot")
	v, _ = units.Per("2 l/kg", units.Volume, units.Mass)
	near(t, v, 0.002, 1e-15, "litres a kilogram")
	for text, want := range map[string]string{
		"95 kg":      "is not a mass over a area",
		"95 kg/acre": "not a unit of area",
		"95/m2":      "has no unit",
		"x kg/m2":    "not a mass",
	} {
		if _, err := units.Per(text, units.Mass, units.Area); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", text, err, want)
		}
	}
}
