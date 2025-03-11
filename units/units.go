// Package units reads and writes the quantities a mushroom farm is run in.
//
// Values are held in base units: metres, square metres, cubic metres, kilograms, degrees
// Celsius, hours, cubic metres an hour of air, watts, pascals, parts per million of carbon
// dioxide and metres a second. Every reader goes through Parse, so a missing or wrong unit
// is reported the same way everywhere. A bare "ton" is refused: a short ton is about nine
// tenths of a tonne, and compost ordered in the wrong one fills a room a tenth short.
package units

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Kind is what a quantity measures.
type Kind int

const (
	Length Kind = iota
	Area
	Volume
	Mass
	Temperature
	Duration
	Airflow
	Power
	Pressure
	Concentration
	Speed
)

var kindNames = [...]string{"length", "area", "volume", "mass", "temperature", "duration",
	"airflow", "power", "pressure", "concentration", "speed"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// Conversion factors to the base units.
const (
	Inch     = 0.0254
	Foot     = 0.3048
	Pound    = 0.45359237
	ShortTon = 2000 * Pound
	USGallon = 3.785411784e-3 // in cubic metres
	CubicFt  = Foot * Foot * Foot
	BTUHour  = 0.29307107 // in watts
	// TonRefrigeration is the cooling that melts a short ton of ice in a day.
	TonRefrigeration = 12000 * BTUHour
)

var factors = map[Kind]map[string]float64{
	Length: {
		"m": 1, "metre": 1, "metres": 1, "meter": 1, "meters": 1, "mm": 0.001, "cm": 0.01,
		"in": Inch, "inch": Inch, "inches": Inch, "ft": Foot, "foot": Foot, "feet": Foot,
	},
	Area: {
		"m2": 1, "m^2": 1, "sq m": 1, "ft2": Foot * Foot, "sq ft": Foot * Foot, "cm2": 1e-4,
	},
	Volume: {
		"m3": 1, "l": 0.001, "litre": 0.001, "litres": 0.001, "liter": 0.001, "liters": 0.001,
		"ml": 1e-6, "ft3": CubicFt, "cu ft": CubicFt, "gal": USGallon, "gallon": USGallon,
		"gallons": USGallon, "yd3": 27 * CubicFt,
	},
	Mass: {
		"kg": 1, "g": 0.001, "t": 1000, "tonne": 1000, "tonnes": 1000,
		"lb": Pound, "lbs": Pound, "pound": Pound, "pounds": Pound, "oz": Pound / 16,
		"short ton": ShortTon, "short tons": ShortTon, "us ton": ShortTon, "us tons": ShortTon,
	},
	Duration: {
		"h": 1, "hr": 1, "hrs": 1, "hour": 1, "hours": 1, "min": 1.0 / 60, "mins": 1.0 / 60,
		"minute": 1.0 / 60, "minutes": 1.0 / 60, "s": 1.0 / 3600, "d": 24, "day": 24,
		"days": 24, "wk": 168, "week": 168, "weeks": 168,
	},
	Airflow: {
		"m3/h": 1, "m3/s": 3600, "l/s": 3.6, "cfm": CubicFt * 60,
	},
	Power: {
		"w": 1, "kw": 1000, "btu/h": BTUHour, "tr": TonRefrigeration, "hp": 745.69987,
	},
	Pressure: {
		"pa": 1, "kpa": 1000, "hpa": 100, "mbar": 100, "bar": 1e5, "psi": 6894.757293168,
		"inwg": 249.08891, "in wg": 249.08891, "mmwg": 9.80665,
	},
	Concentration: {
		"ppm": 1, "%": 1e4, "percent": 1e4,
	},
	Speed: {
		"m/s": 1, "km/h": 1 / 3.6, "fpm": Foot / 60, "ft/min": Foot / 60, "mph": 0.44704,
	},
}

// MaxMagnitude is the largest number a quantity may be written with.
const MaxMagnitude = 1e15

// tonWords are the bare words for a ton, which could mean either of two masses.
var tonWords = map[string]bool{"ton": true, "tons": true}

var quantity = regexp.MustCompile(`^\s*([-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?)\s*(.*?)\s*$`)

// Parse reads a number and its unit, such as "1.4 m", "18 C" or "1200 ppm", and returns
// the value in the base unit of the kind.
func Parse(text string, kind Kind) (float64, error) {
	m := quantity.FindStringSubmatch(text)
	if m == nil {
		return 0, fmt.Errorf("%q is not a %s: write a number and a unit", text, kind)
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%q is not a number", m[1])
	}
	if math.Abs(v) > MaxMagnitude {
		// past this no farm quantity lies, and a conversion could run to infinity
		return 0, fmt.Errorf("%q is too large to be a %s", text, kind)
	}
	unit := strings.ToLower(strings.Join(strings.Fields(m[2]), " "))
	if unit == "" {
		return 0, fmt.Errorf("%q has no unit; a %s takes one of %s", text, kind, strings.Join(Names(kind), ", "))
	}
	if kind == Temperature {
		return temperature(v, unit, text)
	}
	if kind == Mass && tonWords[unit] {
		return 0, fmt.Errorf("%q: say tonnes or short tons, since a ton is either", text)
	}
	f, ok := factors[kind][unit]
	if !ok {
		return 0, fmt.Errorf("%q: %q is not a unit of %s; use one of %s", text, m[2], kind, strings.Join(Names(kind), ", "))
	}
	return v * f, nil
}

func temperature(v float64, unit, text string) (float64, error) {
	switch unit {
	case "c", "°c", "degc":
		return v, nil
	case "f", "°f", "degf":
		return (v - 32) * 5 / 9, nil
	case "k":
		if v < 0 {
			return 0, fmt.Errorf("%q is below absolute zero", text)
		}
		return v - 273.15, nil
	}
	return 0, fmt.Errorf("%q: a temperature is in C, F or K", text)
}

// Names lists the units a kind may be written in, in order.
func Names(kind Kind) []string {
	if kind == Temperature {
		return []string{"C", "F", "K"}
	}
	out := make([]string, 0, len(factors[kind]))
	for n := range factors[kind] {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// In converts a base value to the named unit.
func In(v float64, kind Kind, unit string) (float64, error) {
	u := strings.ToLower(unit)
	if kind == Temperature {
		switch u {
		case "c":
			return v, nil
		case "f":
			return v*9/5 + 32, nil
		case "k":
			return v + 273.15, nil
		}
		return 0, fmt.Errorf("%q is not a unit of temperature", unit)
	}
	f, ok := factors[kind][u]
	if !ok {
		return 0, fmt.Errorf("%q is not a unit of %s", unit, kind)
	}
	return v / f, nil
}

// Positive reads a quantity that must be above zero.
func Positive(text string, kind Kind) (float64, error) {
	v, err := Parse(text, kind)
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return 0, fmt.Errorf("%q must be more than zero", text)
	}
	return v, nil
}

// Fraction reads a share written as a percentage, such as "68%", or as a plain fraction
// such as 0.68, and returns it as a fraction between 0 and 1.
func Fraction(text string) (float64, error) {
	t := strings.TrimSpace(text)
	percent := strings.HasSuffix(t, "%")
	t = strings.TrimSpace(strings.TrimSuffix(t, "%"))
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a share: write 68%% or 0.68", text)
	}
	if percent || v > 1 {
		v /= 100
	}
	if v < 0 || v > 1 {
		return 0, fmt.Errorf("%q is not between 0 and 100%%", text)
	}
	return v, nil
}

// Per reads a quantity of one kind over another, such as "95 kg/m2" or "19.5 lb/sq ft",
// and returns it in base units of each: kilograms a square metre in that example. The
// last slash splits the two, so a rate already holding one, as "1.2 m3/h", cannot be
// read over anything.
func Per(text string, top, bottom Kind) (float64, error) {
	i := strings.LastIndex(text, "/")
	if i < 0 {
		return 0, fmt.Errorf("%q is not a %s over a %s, such as 95 kg/m2", text, top, bottom)
	}
	v, err := Parse(text[:i], top)
	if err != nil {
		return 0, err
	}
	per, err := Parse("1 "+text[i+1:], bottom)
	if err != nil {
		return 0, fmt.Errorf("%q: %q is not a unit of %s", text, strings.TrimSpace(text[i+1:]), bottom)
	}
	return v / per, nil
}
