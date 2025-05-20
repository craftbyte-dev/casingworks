// Package water works out the water a cased crop needs: what each flush carries out of the
// beds in the mushrooms themselves and what the beds lose to the air between waterings.
//
// A fresh mushroom is about nine tenths water, nearly all of it drawn from the casing and
// the compost under it, so a flush has to be watered back in before it forms. The beds
// also lose water to the air by evaporation, at a rate set by how far the air is from
// saturated at the bed's temperature and how fast it moves over the surface.
package water

import (
	"errors"
	"math"

	"github.com/craftbyte-dev/casingworks/air"
)

// InMushrooms is the water share of a fresh mushroom.
const InMushrooms = 0.92

// VapourConstant is the gas constant of water vapour, J/kg K.
const VapourConstant = 461.5

// MostAtOnce is the water a casing takes in one watering before it runs through into the
// compost, litres a square metre.
const MostAtOnce = 1.5

// Transfer is the mass transfer coefficient over a bed with air moving at a speed, m/s.
func Transfer(speed float64) float64 { return 0.0025 + 0.004*speed }

// Evaporation is the water a square metre of bed loses a day, litres, at an air temperature
// and humidity with the air moving over it at a speed. The surface is taken at the air's
// temperature, as a cropping bed runs close to it.
func Evaporation(temp, humidity, speed float64) float64 {
	k := temp + 273.15
	es := air.SaturationPressure(temp)
	deficit := es * (1 - humidity) / (VapourConstant * k) // kg of vapour a cubic metre short
	return math.Max(0, Transfer(speed)*deficit*86400)
}

// Flush is the water one flush needs.
type Flush struct {
	Crop       float64 // kg picked
	InCrop     float64 // litres carried out in the mushrooms
	Evaporated float64 // litres lost to the air over the flush's days
	PerM2      float64 // litres a square metre in all
	Waterings  int     // of at most MostAtOnce a square metre each
}

// Need is the water each flush of a crop needs on a bed area, the flushes days apart.
func Need(flushes []float64, area, days, temp, humidity, speed float64) ([]Flush, error) {
	if len(flushes) == 0 {
		return nil, errors.New("give at least one flush")
	}
	if !(area > 0) || math.IsInf(area, 0) {
		return nil, errors.New("the bed area must be above zero")
	}
	if !(days > 0) || days > 30 {
		return nil, errors.New("a flush comes every 1 to 30 days")
	}
	if !(humidity >= 0 && humidity <= 1) || !(speed >= 0 && speed <= 5) || !(temp > -5 && temp < 45) {
		return nil, errors.New("the air must be read as a temperature, a humidity and a speed a room has")
	}
	evap := Evaporation(temp, humidity, speed) * area * days
	var out []Flush
	for _, kg := range flushes {
		if !(kg >= 0) || math.IsInf(kg, 0) {
			return nil, errors.New("a flush must be a crop of zero or more")
		}
		f := Flush{Crop: kg, InCrop: kg * InMushrooms, Evaporated: evap}
		f.PerM2 = (f.InCrop + f.Evaporated) / area
		f.Waterings = int(math.Ceil(f.PerM2/MostAtOnce - 1e-9))
		out = append(out, f)
	}
	return out, nil
}
