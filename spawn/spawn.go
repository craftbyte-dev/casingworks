// Package spawn works out how much spawn a fill takes and how long the mycelium will take
// to run through it.
//
// The run is modelled on the distance between grains. Spawn mixed through a substrate at
// a rate r leaves grains a distance apart that goes as the cube root of 1/r, and the
// mycelium closes that gap at a speed that peaks at the species' best temperature and
// falls away either side of it. Doubling the rate therefore shortens the run by about a
// fifth, not by half, which is why growers seldom spawn heavier than the spawn maker
// asks: the extra spawn costs more than the days it saves, and feeds green mould besides.
package spawn

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/casingworks/species"
)

// Habit is how a species is spawned and how its mycelium runs.
type Habit struct {
	// RateLow, Rate and RateHigh are spawn as a share of the wet substrate's weight.
	RateLow, Rate, RateHigh float64
	// Usual is the run in days at the usual rate and the best temperature.
	Usual float64
	// Best is the substrate temperature the mycelium runs fastest at, C, and Width the
	// degrees either side at which it runs at half speed.
	Best, Width float64
}

// Habits are the usual spawning bands. Compost is spawned light with grain through the
// whole depth; blocks are spawned heavier on the surface and through the bag.
var Habits = map[string]Habit{
	"white":     {0.005, 0.007, 0.010, 14, 25, 4},
	"brown":     {0.005, 0.007, 0.010, 15, 25, 4},
	"oyster":    {0.03, 0.05, 0.10, 14, 26, 5},
	"king":      {0.03, 0.05, 0.08, 28, 24, 4},
	"shiitake":  {0.02, 0.04, 0.06, 60, 24, 5},
	"lionsmane": {0.03, 0.05, 0.08, 12, 23, 4},
	"enoki":     {0.03, 0.05, 0.08, 22, 23, 4},
	"nameko":    {0.03, 0.05, 0.08, 45, 22, 4},
	"maitake":   {0.03, 0.05, 0.08, 35, 22, 4},
	"pioppino":  {0.03, 0.05, 0.08, 22, 24, 5},
}

// For finds a species' spawning habit.
func For(s species.Species) (Habit, error) {
	h, ok := Habits[s.Key]
	if !ok {
		return Habit{}, fmt.Errorf("no spawning habit for %s", s.Name)
	}
	return h, nil
}

// Speed is how fast the mycelium runs at t C as a share of its best: one at the best
// temperature, a half Width away, and never below a twentieth, since mycelium crawls on
// even in a cold room.
func (h Habit) Speed(t float64) float64 {
	d := (t - h.Best) / h.Width
	return math.Max(math.Exp(-math.Ln2*d*d), 0.05)
}

// Days is how long a run takes at a spawn rate and a substrate temperature.
func (h Habit) Days(rate, t float64) (float64, error) {
	if !(rate > 0) || rate >= 0.5 {
		return 0, fmt.Errorf("a spawn rate of %v is not a share of the substrate", rate)
	}
	if math.IsNaN(t) || t < 0 || t > 40 {
		return 0, fmt.Errorf("mycelium does not run at %v C", t)
	}
	return h.Usual * math.Cbrt(h.Rate/rate) / h.Speed(t), nil
}

// Plan is the spawn a fill takes.
type Plan struct {
	Spawn float64 // kg
	Bags  int     // bags of spawn, whole
	Days  float64
	Cost  float64
}

// Need plans the spawn for a fill of wet substrate, kg, in bags of a size, kg, at a price
// a kilogram.
func Need(h Habit, substrate, rate, t, bag, price float64) (Plan, error) {
	if !(substrate > 0) || math.IsInf(substrate, 0) {
		return Plan{}, fmt.Errorf("a fill of %v kg is not one to spawn", substrate)
	}
	if !(bag > 0) || math.IsInf(bag, 0) || price < 0 || math.IsNaN(price) || math.IsInf(price, 0) {
		return Plan{}, fmt.Errorf("a bag must weigh something and spawn cannot cost less than nothing")
	}
	days, err := h.Days(rate, t)
	if err != nil {
		return Plan{}, err
	}
	kg := substrate * rate
	bags := int(math.Ceil(kg/bag - 1e-9))
	return Plan{Spawn: kg, Bags: bags, Days: days, Cost: float64(bags) * bag * price}, nil
}
