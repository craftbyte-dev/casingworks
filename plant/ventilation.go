// Package plant sizes the air handling of a growing room: the fresh air that holds its
// carbon dioxide down, the cooling that carries off the compost's heat, and the water
// that keeps the air moist.
//
// The compost and the crop breathe. What they give off is set here a tonne of substrate
// at a time by the stage of the crop, from the respiration rates growers' trials report:
// highest while the mycelium runs through the compost, lower once it is cased and lowest
// in cropping, when the room is airing hardest. A farm with a carbon dioxide meter in the
// room and a measured fresh air flow should fit its own figure and give it instead.
package plant

import (
	"fmt"
	"math"
	"strings"
)

// Outside is the carbon dioxide of the air drawn in from outdoors, ppm.
const Outside = 420.0

// Respiration is carbon dioxide given off a tonne of wet substrate an hour, grams, by
// stage.
var Respiration = map[string]float64{
	"spawn run": 140, "case run": 120, "pinning": 100, "cropping": 80,
	"incubation": 60, "primordia": 80, "fruiting": 100,
}

// RespirationOf finds a stage's rate.
func RespirationOf(stage string) (float64, error) {
	r, ok := Respiration[strings.ToLower(strings.TrimSpace(stage))]
	if !ok {
		return 0, fmt.Errorf("no respiration rate for the stage %q", stage)
	}
	return r, nil
}

// CO2Density is the density of carbon dioxide at t C and p Pa, kg a cubic metre.
func CO2Density(t, p float64) float64 {
	return p * 0.04401 / (8.314462618 * (t + 273.15))
}

// Ventilation is the fresh air a room needs.
type Ventilation struct {
	// Produced is the carbon dioxide given off, kg an hour.
	Produced float64
	// Fresh is the outdoor air needed, cubic metres an hour.
	Fresh float64
	// Changes is the fresh air as changes of the room's air an hour.
	Changes float64
}

// FreshAir works out the outdoor air, cubic metres an hour, that holds a room at a
// setpoint in ppm when its substrate, tonnes, breathes at a rate in grams a tonne an
// hour, with the room air at t C and p Pa and of volume cubic metres.
func FreshAir(tonnes, rate, setpoint, outside, t, p, volume float64) (Ventilation, error) {
	switch {
	case !(tonnes > 0) || math.IsInf(tonnes, 0):
		return Ventilation{}, fmt.Errorf("%v tonnes of substrate is not a room's", tonnes)
	case !(rate >= 0) || math.IsInf(rate, 0):
		return Ventilation{}, fmt.Errorf("a respiration of %v g a tonne an hour is not one", rate)
	case !(outside >= 0) || !(setpoint > outside):
		return Ventilation{}, fmt.Errorf("a setpoint of %v ppm must sit above the outside air's %v ppm", setpoint, outside)
	case !(volume > 0) || math.IsInf(volume, 0):
		return Ventilation{}, fmt.Errorf("a room of %v cubic metres holds no air", volume)
	}
	v := Ventilation{Produced: tonnes * rate / 1000}
	// each cubic metre of fresh air carries off the difference in concentration
	perCubic := (setpoint - outside) * 1e-6 * CO2Density(t, p)
	v.Fresh = v.Produced / perCubic
	v.Changes = v.Fresh / volume
	return v, nil
}
