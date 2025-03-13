// Package casing works out the casing layer spread over spawn-run compost: how much of it
// a room takes, how it splits between peat and lime, and the water that brings it to a
// moisture the mushrooms will pin in.
//
// Casing is spread loose and settles as it is levelled and watered, so a layer is mixed a
// share larger than the bed area times its depth. The lime, sugar beet lime or ground
// chalk, holds the peat's pH near 7.5 and is mixed by volume. Peat is delivered at a
// moisture of its own; water brings it up to the target before spreading, since water
// poured onto a dry casing on the bed runs through it and wets the compost instead.
package casing

import (
	"fmt"
	"math"
)

// Mix is what a casing is made to.
type Mix struct {
	// Area is the bed area cased, square metres, and Depth the settled layer, m.
	Area, Depth float64
	// Settle is how much larger the loose casing is than the settled layer.
	Settle float64
	// Lime is the lime's share of the loose volume.
	Lime float64
	// Peat is the delivered peat's bulk density, kg a cubic metre, Delivered its water
	// share as delivered, and Target the water share the peat is wetted to. The lime
	// holds little water and is not counted in it.
	Peat, Delivered, Target float64
	// LimeDensity is the lime's bulk density, kg a cubic metre.
	LimeDensity float64
}

// Usual is the mix most compost farms make: a five centimetre layer of black peat with a
// fifth of its volume in lime, the peat wetted to four fifths water.
var Usual = Mix{Depth: 0.05, Settle: 1.15, Lime: 0.2, Peat: 420, Delivered: 0.55, Target: 0.80, LimeDensity: 1100}

// Casing is the casing a mix makes.
type Casing struct {
	Loose      float64 // m3, as mixed
	PeatVolume float64 // m3
	LimeVolume float64
	PeatWeight float64 // kg as delivered
	LimeWeight float64
	Water      float64 // kg to add
	Wet        float64 // kg on the beds
	// PerSquareMetre is the wet casing on each square metre of bed, kg.
	PerSquareMetre float64
}

// Make works out a casing.
func Make(m Mix) (Casing, error) {
	switch {
	case !(m.Area > 0) || math.IsInf(m.Area, 0):
		return Casing{}, fmt.Errorf("an area of %v square metres is not one to case", m.Area)
	case !(m.Depth >= 0.02) || m.Depth > 0.1:
		return Casing{}, fmt.Errorf("a casing %v m deep is outside 20 to 100 mm", m.Depth)
	case !(m.Settle >= 1) || m.Settle > 2:
		return Casing{}, fmt.Errorf("a settling factor of %v is not between 1 and 2", m.Settle)
	case !(m.Lime >= 0) || m.Lime >= 0.6:
		return Casing{}, fmt.Errorf("lime of %v of the volume is not a casing", m.Lime)
	case !(m.Peat > 50) || m.Peat > 1200 || !(m.LimeDensity > 300) || m.LimeDensity > 2500:
		return Casing{}, fmt.Errorf("a density of peat or lime is not one they have")
	case !(m.Delivered >= 0) || m.Delivered >= 1 || !(m.Target > 0) || m.Target >= 1:
		return Casing{}, fmt.Errorf("a water share must lie between 0 and the whole")
	}
	c := Casing{Loose: m.Area * m.Depth * m.Settle}
	c.LimeVolume = c.Loose * m.Lime
	c.PeatVolume = c.Loose - c.LimeVolume
	c.PeatWeight = c.PeatVolume * m.Peat
	c.LimeWeight = c.LimeVolume * m.LimeDensity
	dry := c.PeatWeight * (1 - m.Delivered)
	have := c.PeatWeight * m.Delivered
	want := dry * m.Target / (1 - m.Target)
	if want < have-1e-9 {
		return Casing{}, fmt.Errorf("peat delivered at %.0f%% water is already wetter than the %.0f%% it is to be wetted to", m.Delivered*100, m.Target*100)
	}
	c.Water = math.Max(want-have, 0)
	c.Wet = c.PeatWeight + c.LimeWeight + c.Water
	c.PerSquareMetre = c.Wet / m.Area
	return c, nil
}
