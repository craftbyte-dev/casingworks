package crop

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/casingworks/species"
)

// Yield is how a crop did, or is doing, against its substrate.
type Yield struct {
	// Picked is the fresh crop so far, kg, over Flushes flushes.
	Picked  float64
	Flushes int
	// Efficiency is the picked crop over the dry substrate, and PerTonne the picked crop
	// a tonne of wet substrate, kg.
	Efficiency, PerTonne float64
	// Projected is the whole crop the flushes so far point to, by the species' flush
	// shares, kg; the same as Picked once every flush is in.
	Projected, ProjectedEfficiency float64
}

// Done reports whether every flush has been picked.
func (y Yield) Done(s species.Species) bool { return y.Flushes >= s.Flushes }

// Assess works out a crop's yield from its picks, kg a flush in order, on wet substrate,
// kg, of a dry share.
func Assess(s species.Species, wet, dry float64, picks []float64) (Yield, error) {
	if !(wet > 0) || math.IsInf(wet, 0) {
		return Yield{}, fmt.Errorf("%v kg of substrate is not a fill", wet)
	}
	if !(dry > 0) || dry >= 1 {
		return Yield{}, fmt.Errorf("a dry share of %v is not a share", dry)
	}
	if len(picks) == 0 {
		return Yield{}, fmt.Errorf("give at least one flush's pick")
	}
	if len(picks) > s.Flushes {
		return Yield{}, fmt.Errorf("%s gives %d flushes, not %d", s.Name, s.Flushes, len(picks))
	}
	y := Yield{Flushes: len(picks)}
	for i, p := range picks {
		if !(p >= 0) || math.IsInf(p, 0) {
			return Yield{}, fmt.Errorf("flush %d: %v kg is not a pick", i+1, p)
		}
		y.Picked += p
	}
	shares := Shares(s)
	so := 0.0
	for _, x := range shares[:len(picks)] {
		so += x
	}
	y.Efficiency = y.Picked / (wet * dry)
	y.PerTonne = y.Picked / wet * 1000
	y.Projected = y.Picked / so
	y.ProjectedEfficiency = y.Projected / (wet * dry)
	return y, nil
}
