// Package cost works out what a crop costs to grow, line by line, and what it costs a
// kilogram picked. Prices are plain numbers in whatever money the farm keeps its books in.
package cost

import (
	"errors"
	"fmt"
	"math"
)

// Crop is what one crop of a room takes and gives.
type Crop struct {
	Compost, CompostPrice float64 // tonnes, and the price a tonne delivered
	Casing, CasingPrice   float64 // cubic metres, and the price a cubic metre
	Spawn, SpawnPrice     float64 // kg, and the price a kg
	PickRate              float64 // kg a picker picks an hour
	OtherHours            float64 // hours of work besides picking: filling, casing, watering, emptying
	Wage                  float64 // the cost of an hour's work
	Energy, Power         float64 // kWh, and the price a kWh
	Packing               float64 // the cost of packing a kg
	Fixed                 float64 // the room's share of rent, repairs and the rest, a crop
	Picked                float64 // kg
}

// Line is one line of a crop's costs.
type Line struct {
	Name   string
	Amount float64
}

// Sheet is a crop's costs.
type Sheet struct {
	Lines []Line
	Total float64
	PerKg float64
}

// Work out a crop's costs.
func Work(c Crop) (Sheet, error) {
	for name, v := range map[string]float64{
		"compost": c.Compost, "compost price": c.CompostPrice, "casing": c.Casing, "casing price": c.CasingPrice,
		"spawn": c.Spawn, "spawn price": c.SpawnPrice, "other hours": c.OtherHours, "wage": c.Wage, "energy": c.Energy,
		"power price": c.Power, "packing": c.Packing, "fixed": c.Fixed,
	} {
		if !(v >= 0) || math.IsInf(v, 0) {
			return Sheet{}, fmt.Errorf("the %s must be zero or more", name)
		}
	}
	if !(c.Picked > 0) || math.IsInf(c.Picked, 0) {
		return Sheet{}, errors.New("the crop picked must be above zero")
	}
	if !(c.PickRate > 0) {
		return Sheet{}, errors.New("the picking rate must be above zero")
	}
	s := Sheet{Lines: []Line{
		{"compost", c.Compost * c.CompostPrice},
		{"casing", c.Casing * c.CasingPrice},
		{"spawn", c.Spawn * c.SpawnPrice},
		{"picking", c.Picked / c.PickRate * c.Wage},
		{"other work", c.OtherHours * c.Wage},
		{"energy", c.Energy * c.Power},
		{"packing", c.Picked * c.Packing},
		{"fixed", c.Fixed},
	}}
	for _, l := range s.Lines {
		s.Total += l.Amount
	}
	s.PerKg = s.Total / c.Picked
	return s, nil
}

// Biggest is the line that costs the most.
func (s Sheet) Biggest() Line {
	best := Line{}
	for _, l := range s.Lines {
		if l.Amount > best.Amount {
			best = l
		}
	}
	return best
}
