package plant

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/casingworks/air"
)

// HeatPerCO2 is the heat respiration gives off for each gram of carbon dioxide, J: the
// burning of a sugar to carbon dioxide and water, 2805 kJ for the six moles of carbon
// dioxide a mole of glucose makes.
const HeatPerCO2 = 2805e3 / (6 * 44.01)

// Picker is the heat a person working in a room gives off, W.
const Picker = 150.0

// Load is a room's heat, W, by where it comes from.
type Load struct {
	Compost, FreshAir, Walls, Equipment, People float64
}

// Total is the whole load.
func (l Load) Total() float64 { return l.Compost + l.FreshAir + l.Walls + l.Equipment + l.People }

// Room is what a cooling load is worked out from.
type Room struct {
	// Tonnes of substrate respiring at Rate grams of carbon dioxide a tonne an hour.
	Tonnes, Rate float64
	// Inside is the room's air and Outside the air drawn in.
	Inside, Outside air.State
	// Fresh is the outdoor air drawn in, cubic metres an hour.
	Fresh float64
	// Surface is the room's walls, ceiling and floor, square metres, at a U value in W a
	// square metre a degree.
	Surface, U float64
	// Equipment is fans, lights and pumps in the room, W, and Pickers the people at work.
	Equipment float64
	Pickers   int
}

// Cooling works out a room's heat load. Fresh air cooler than the room takes heat away,
// so its part may be below zero, and a cold day can leave the whole load so.
func Cooling(r Room) (Load, error) {
	switch {
	case !(r.Tonnes >= 0) || !(r.Rate >= 0) || math.IsInf(r.Tonnes*r.Rate, 0):
		return Load{}, fmt.Errorf("the substrate and its respiration must be amounts")
	case !(r.Fresh >= 0) || math.IsInf(r.Fresh, 0):
		return Load{}, fmt.Errorf("a fresh air flow of %v is not one", r.Fresh)
	case !(r.Surface >= 0) || !(r.U >= 0) || math.IsInf(r.Surface*r.U, 0):
		return Load{}, fmt.Errorf("the walls and their U value must be amounts")
	case !(r.Equipment >= 0) || math.IsInf(r.Equipment, 0) || r.Pickers < 0:
		return Load{}, fmt.Errorf("the equipment and the pickers must be amounts")
	case r.Inside.Pressure == 0 || r.Outside.Pressure == 0:
		return Load{}, fmt.Errorf("the inside and outside air must both be given")
	}
	var l Load
	l.Compost = r.Tonnes * r.Rate * HeatPerCO2 / 3600
	// a cubic metre of outdoor air at its own density, cooled and dried to the room's state
	dry := r.Outside.Density / (1 + r.Outside.Ratio)
	l.FreshAir = r.Fresh / 3600 * dry * (r.Outside.Enthalpy - r.Inside.Enthalpy) * 1000
	l.Walls = r.Surface * r.U * (r.Outside.Dry - r.Inside.Dry)
	l.Equipment = r.Equipment
	l.People = float64(r.Pickers) * Picker
	return l, nil
}

// Condensed is the water the cooler takes out of the fresh air, kg an hour, when the
// outdoor air holds more than the room's.
func Condensed(r Room) float64 {
	dry := r.Outside.Density / (1 + r.Outside.Ratio)
	return math.Max(r.Fresh*dry*(r.Outside.Ratio-r.Inside.Ratio), 0)
}
