// Package room describes a growing room: its shelving, the beds on it, the compost those
// beds hold, and the air around them.
//
// Most compost rooms are shelf rooms in the Dutch pattern: two or three rows of racks
// running the length of the room, five or six tiers high, with a bed on each tier and
// aisles between the rows wide enough for a picking trolley. The checks here are the
// ones that cost a crop when they are wrong: an aisle a picker cannot work in, a top tier
// too close to the ceiling for the air to sweep it, and too little air for the compost.
package room

import (
	"fmt"
	"math"
)

// Room is a growing room and its shelving.
type Room struct {
	Name string
	// Length, Width and Height are the room inside the walls, m.
	Length, Width, Height float64
	// Rows of racks, Tiers on each, and the bed on each tier.
	Rows, Tiers         int
	BedWidth, BedLength float64
	// Floor is the clearance under the bottom tier and Gap the spacing of tiers, m.
	Floor, Gap float64
}

// The clearances a room is held to, m.
const (
	MinAisle    = 0.70
	MinHeadroom = 0.60
	MinGap      = 0.40
	// MinVolume is the least room air a tonne of compost wants, cubic metres.
	MinVolume = 5.0
)

// Check refuses a room that cannot be built.
func (r Room) Check() error {
	for _, d := range []struct {
		name string
		v    float64
	}{{"length", r.Length}, {"width", r.Width}, {"height", r.Height}, {"bed width", r.BedWidth},
		{"bed length", r.BedLength}, {"tier spacing", r.Gap}} {
		if !(d.v > 0) || d.v > 500 || math.IsInf(d.v, 0) {
			return fmt.Errorf("a %s of %v m is not one a room has", d.name, d.v)
		}
	}
	if r.Floor < 0 || math.IsNaN(r.Floor) {
		return fmt.Errorf("a floor clearance of %v m is not one a rack has", r.Floor)
	}
	if r.Rows < 1 || r.Rows > 20 || r.Tiers < 1 || r.Tiers > 12 {
		return fmt.Errorf("%d rows of %d tiers is not a shelf room", r.Rows, r.Tiers)
	}
	if r.BedLength > r.Length {
		return fmt.Errorf("beds %v m long do not fit a room %v m long", r.BedLength, r.Length)
	}
	if float64(r.Rows)*r.BedWidth >= r.Width {
		return fmt.Errorf("%d rows of beds %v m wide fill a room %v m wide", r.Rows, r.BedWidth, r.Width)
	}
	if r.RackHeight() >= r.Height {
		return fmt.Errorf("%d tiers %v m apart stand taller than a room %v m high", r.Tiers, r.Gap, r.Height)
	}
	return nil
}

// BedArea is the area of every bed in the room, square metres.
func (r Room) BedArea() float64 {
	return float64(r.Rows*r.Tiers) * r.BedWidth * r.BedLength
}

// Volume is the air in the room, cubic metres, less the beds' compost at a depth.
func (r Room) Volume() float64 { return r.Length * r.Width * r.Height }

// RackHeight is the height of the top tier's bed above the floor.
func (r Room) RackHeight() float64 { return r.Floor + float64(r.Tiers-1)*r.Gap }

// Aisle is the width of each walkway, with aisles between the rows and along both walls.
func (r Room) Aisle() float64 {
	return (r.Width - float64(r.Rows)*r.BedWidth) / float64(r.Rows+1)
}

// Fill is a room filled with compost at a rate, kg a square metre of bed.
type Fill struct {
	Compost float64 // kg
	Depth   float64 // m, at a density
	// VolumePerTonne is the room's air for each tonne of compost, cubic metres.
	VolumePerTonne float64
}

// Filled works out a room's compost at a fill rate, kg a square metre, and a filled
// density, kg a cubic metre.
func (r Room) Filled(rate, density float64) (Fill, error) {
	if !(rate > 0) || rate > 300 {
		return Fill{}, fmt.Errorf("a fill of %v kg a square metre is not one a bed holds", rate)
	}
	if !(density > 100) || density > 1200 {
		return Fill{}, fmt.Errorf("a compost density of %v kg a cubic metre is not one compost has", density)
	}
	f := Fill{Compost: r.BedArea() * rate, Depth: rate / density}
	f.VolumePerTonne = r.Volume() / (f.Compost / 1000)
	return f, nil
}

// Findings lists what in a room and its fill will cost a crop.
func (r Room) Findings(f Fill) []string {
	var out []string
	if a := r.Aisle(); a < MinAisle {
		out = append(out, fmt.Sprintf("aisles of %.2f m are narrower than the %.2f m a picker works in", a, MinAisle))
	}
	if h := r.Height - r.RackHeight(); h < MinHeadroom {
		out = append(out, fmt.Sprintf("the top bed is %.2f m under the ceiling, short of the %.2f m the air needs to sweep it", h, MinHeadroom))
	}
	if r.Gap < MinGap {
		out = append(out, fmt.Sprintf("tiers %.2f m apart leave no room to pick between them; %.2f m is the least", r.Gap, MinGap))
	}
	if f.Gap(r) < 0.25 {
		out = append(out, fmt.Sprintf("compost %.0f mm deep leaves %.0f mm over it on each tier", f.Depth*1000, f.Gap(r)*1000))
	}
	if f.VolumePerTonne < MinVolume {
		out = append(out, fmt.Sprintf("%.1f cubic metres of air a tonne is under the %.0f the compost breathes in", f.VolumePerTonne, MinVolume))
	}
	return out
}

// Gap is the space over the compost on each tier, m.
func (f Fill) Gap(r Room) float64 { return r.Gap - f.Depth }
