package units

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// System is the set of units results are written in.
type System struct {
	Name        string
	Length      string // rooms and shelves
	Short       string // casing depth, cap diameter
	Area        string // bed area
	Volume      string // casing, water
	Mass        string // a picked crate, a bag of spawn
	Heavy       string // a room's compost
	Temperature string
	Duration    string
	Airflow     string
	Power       string
	Pressure    string // fan static pressure
	Speed       string // air in a duct or over the beds
}

var (
	// Metric is the system used on most farms outside the United States.
	Metric = System{
		Name: "metric", Length: "m", Short: "mm", Area: "m2", Volume: "m3", Mass: "kg",
		Heavy: "t", Temperature: "C", Duration: "h", Airflow: "m3/h", Power: "kW",
		Pressure: "Pa", Speed: "m/s",
	}
	// US is the system of American farms: feet, square feet, pounds, short tons, cfm and
	// British thermal units.
	US = System{
		Name: "us", Length: "ft", Short: "in", Area: "sq ft", Volume: "cu ft", Mass: "lb",
		Heavy: "short tons", Temperature: "F", Duration: "h", Airflow: "cfm", Power: "btu/h",
		Pressure: "in wg", Speed: "fpm",
	}
)

// SystemNamed finds a system by name.
func SystemNamed(name string) (System, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "metric", "si":
		return Metric, nil
	case "us", "imperial":
		return US, nil
	}
	return System{}, fmt.Errorf("no unit system %q; use metric or us", name)
}

// Number writes v to the given decimals, never as -0.
func Number(v float64, decimals int) string {
	switch {
	case math.IsNaN(v):
		return "-"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}

// Grouped writes a whole number with thin groups of three, as 12 400, so a room's
// kilograms read at a glance.
func Grouped(v float64) string {
	s := Number(math.Round(v), 0)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	if len(s) <= 4 || strings.ContainsAny(s, "-inf") {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// Format writes a base value in the named unit, to the given decimals.
func Format(v float64, kind Kind, unit string, decimals int) string {
	x, err := In(v, kind, unit)
	if err != nil {
		return Number(v, decimals) + " ?" + unit
	}
	return Number(x, decimals) + " " + unit
}

// Unit is the unit a system writes a kind in.
func (s System) Unit(kind Kind) string {
	switch kind {
	case Length:
		return s.Length
	case Area:
		return s.Area
	case Volume:
		return s.Volume
	case Mass:
		return s.Mass
	case Temperature:
		return s.Temperature
	case Duration:
		return s.Duration
	case Airflow:
		return s.Airflow
	case Power:
		return s.Power
	case Pressure:
		return s.Pressure
	case Speed:
		return s.Speed
	}
	return "ppm"
}

// Write formats a base value in the system's unit for its kind.
func (s System) Write(v float64, kind Kind, decimals int) string {
	return Format(v, kind, s.Unit(kind), decimals)
}

// ShortLength writes a small length, a casing layer or a cap, in mm or inches.
func (s System) ShortLength(v float64, decimals int) string {
	return Format(v, Length, s.Short, decimals)
}

// Tonnage writes a room's compost in tonnes or short tons.
func (s System) Tonnage(kg float64, decimals int) string {
	return Format(kg, Mass, s.Heavy, decimals)
}

// Degrees writes a difference of temperatures, which takes no offset.
func (s System) Degrees(delta float64, decimals int) string {
	if s.Temperature == "F" {
		return Number(delta*9/5, decimals) + " F"
	}
	return Number(delta, decimals) + " C"
}

// PerArea writes kilograms a square metre, or pounds a square foot, the measure of a
// room's fill and of its crop.
func (s System) PerArea(kgPerM2 float64, decimals int) string {
	if s.Name == "us" {
		return Number(kgPerM2/Pound*Foot*Foot, decimals) + " lb/sq ft"
	}
	return Number(kgPerM2, decimals) + " kg/m2"
}

// PerTonne writes kilograms a tonne of compost, or pounds a short ton.
func (s System) PerTonne(kgPerT float64, decimals int) string {
	if s.Name == "us" {
		return Number(kgPerT/Pound*ShortTon/1000, decimals) + " lb/short ton"
	}
	return Number(kgPerT, decimals) + " kg/t"
}
