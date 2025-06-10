// Package store works out how picked mushrooms cool and keep: the heat a cold store must
// take out of a day's crop, how long the crop takes to come down, the water it loses on
// the way and the shelf life it has left.
//
// Picked mushrooms are still alive. They respire, and they respire faster the warmer they
// are, by a factor Q10 for every ten degrees. Their heat comes out by Newton's law of
// cooling: each half-cooling time halves the gap between the crop and the air on it, so a
// crop comes seven eighths of the way down in three half-cooling times.
package store

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/casingworks/plant"
)

// HeatCapacity is the specific heat of fresh mushrooms above freezing, J/kg K: they are
// nine tenths water.
const HeatCapacity = 3900.0

// LatentHeat is the heat to evaporate a kilogram of water at cold store temperatures, J.
const LatentHeat = 2.48e6

// HeatPerCO2 is the heat respiration gives off for each gram of carbon dioxide, J: the
// same in a picked mushroom as in the compost it grew on.
const HeatPerCO2 = plant.HeatPerCO2

// Produce is how a species' crop behaves once picked.
type Produce struct {
	// Respiration is the carbon dioxide a kilogram gives off an hour at 0 °C, mg.
	Respiration float64
	// Q10 is how many times faster it respires ten degrees warmer.
	Q10 float64
	// Life is its shelf life held at 2 °C, days.
	Life float64
	// Freezes is the highest temperature at which the crop starts to freeze, °C.
	Freezes float64
	// Moisture is its water over its fresh weight as picked.
	Moisture float64
}

// Crops holds each species' produce, by species key.
var Crops = map[string]Produce{
	"white":     {Respiration: 28, Q10: 2.7, Life: 7, Freezes: -0.9, Moisture: 0.92},
	"brown":     {Respiration: 26, Q10: 2.7, Life: 8, Freezes: -0.9, Moisture: 0.91},
	"oyster":    {Respiration: 40, Q10: 2.6, Life: 6, Freezes: -0.8, Moisture: 0.9},
	"king":      {Respiration: 20, Q10: 2.5, Life: 14, Freezes: -1.0, Moisture: 0.88},
	"shiitake":  {Respiration: 22, Q10: 2.6, Life: 12, Freezes: -1.0, Moisture: 0.88},
	"lionsmane": {Respiration: 35, Q10: 2.6, Life: 6, Freezes: -0.8, Moisture: 0.9},
	"enoki":     {Respiration: 18, Q10: 2.4, Life: 14, Freezes: -1.0, Moisture: 0.89},
	"nameko":    {Respiration: 25, Q10: 2.5, Life: 8, Freezes: -0.9, Moisture: 0.92},
	"maitake":   {Respiration: 30, Q10: 2.6, Life: 7, Freezes: -0.9, Moisture: 0.9},
	"pioppino":  {Respiration: 26, Q10: 2.5, Life: 9, Freezes: -0.9, Moisture: 0.9},
}

// RespirationAt is the carbon dioxide a kilogram gives off an hour at a temperature, mg.
func (p Produce) RespirationAt(c float64) float64 {
	return p.Respiration * math.Pow(p.Q10, c/10)
}

// HeatAt is the heat a kilogram gives off at a temperature, W.
func (p Produce) HeatAt(c float64) float64 {
	return p.RespirationAt(c) / 1000 * HeatPerCO2 / 3600
}

// Method is a way of cooling a crop.
type Method struct {
	Key, Name string
	// HalfTime is the half-cooling time, hours; zero for vacuum cooling, which is not by air.
	HalfTime float64
	// Cycle is the time a vacuum cooler takes over a load, hours.
	Cycle float64
}

// Methods are the usual ways of cooling a crop, slowest first.
var Methods = []Method{
	{Key: "room", Name: "a cold room with no forced air", HalfTime: 3.0},
	{Key: "forced", Name: "forced air through the punnets", HalfTime: 0.9},
	{Key: "vacuum", Name: "a vacuum cooler", Cycle: 25.0 / 60},
}

// FindMethod finds a method by its key.
func FindMethod(key string) (Method, error) {
	for _, m := range Methods {
		if m.Key == key {
			return m, nil
		}
	}
	return Method{}, fmt.Errorf("%q is not a way of cooling: give room, forced or vacuum", key)
}

// Load is a crop coming into the store.
type Load struct {
	Kg     float64
	Picked float64 // the crop's temperature off the beds, °C
	Target float64 // the temperature it must reach, °C
	Air    float64 // the temperature of the air on it, °C
}

// Result is what cooling a load takes.
type Result struct {
	Hours      float64 // to the target
	Sensible   float64 // the heat in the crop itself, J
	Respired   float64 // the heat the crop gives off as it cools, J
	Peak       float64 // the heat to take out in the first moment, W
	WaterLost  float64 // kg
	HalfCooled float64 // hours to come halfway down, NaN for a vacuum cooler
}

// Cool works out cooling a load by a method.
func Cool(p Produce, m Method, l Load) (Result, error) {
	if !(l.Kg > 0) {
		return Result{}, errors.New("the load must be above zero")
	}
	if !(l.Target < l.Picked) {
		return Result{}, errors.New("the target must be below the crop's temperature")
	}
	if l.Target < p.Freezes || l.Air < p.Freezes-1 {
		return Result{}, fmt.Errorf("the crop starts to freeze at %.1f °C", p.Freezes)
	}
	var r Result
	r.Sensible = l.Kg * HeatCapacity * (l.Picked - l.Target)
	if m.HalfTime == 0 {
		// A vacuum cooler boils water off the crop, and the boiling takes the heat.
		r.Hours = m.Cycle
		r.HalfCooled = math.NaN()
		r.WaterLost = r.Sensible / LatentHeat
		// Respiration as it comes down, taken at the mean of the two temperatures.
		r.Respired = l.Kg * p.HeatAt((l.Picked+l.Target)/2) * r.Hours * 3600
		r.WaterLost += r.Respired / LatentHeat
		r.Peak = (r.Sensible + r.Respired) / (r.Hours * 3600)
		return r, nil
	}
	if !(l.Air < l.Target) {
		return Result{}, errors.New("the air must be colder than the target")
	}
	h := m.HalfTime
	r.HalfCooled = h
	r.Hours = h * math.Log2((l.Picked-l.Air)/(l.Target-l.Air))
	// The heat respired on the way down, summed through the cooling curve.
	const steps = 200
	dt := r.Hours / steps
	for i := 0; i < steps; i++ {
		t := (float64(i) + 0.5) * dt
		c := l.Air + (l.Picked-l.Air)*math.Pow(0.5, t/h)
		r.Respired += l.Kg * p.HeatAt(c) * dt * 3600
	}
	r.Peak = l.Kg*HeatCapacity*(l.Picked-l.Air)*math.Ln2/(h*3600) + l.Kg*p.HeatAt(l.Picked)
	// Air cooling dries the crop a little: about a tenth of the vacuum cooler's loss.
	r.WaterLost = r.Sensible / LatentHeat / 10
	return r, nil
}
