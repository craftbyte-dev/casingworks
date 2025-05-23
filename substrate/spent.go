package substrate

import (
	"errors"
	"math"
)

// What a tonne of spent compost and casing holds as it leaves the farm, kg, and how it
// stacks. Figures are for spent mushroom compost fresh from the rooms.
const (
	SpentN      = 7.0  // nitrogen
	SpentP2O5   = 5.0  // phosphate
	SpentK2O    = 9.0  // potash
	SpentDry    = 0.38 // its dry share
	SpentBulk   = 550  // kg a cubic metre, heaped
	CropShrinks = 0.9  // the share of the compost filled that leaves: the crop breathes the rest away
	// CasingPerM2 is the casing on a square metre of bed at fifty millimetres, kg.
	CasingPerM2 = 40.0
)

// Spent is what leaves a farm as spent compost.
type Spent struct {
	Tonnes, Volume float64 // t, and m3 heaped
	N, P2O5, K2O   float64 // kg
	// Hectares is the land it can be spread on within a nitrogen limit a hectare.
	Hectares float64
}

// SpentFrom works out the spent compost from fills of a weight of compost and a bed area
// each, spread within a nitrogen limit, kg a hectare a year.
func SpentFrom(fills int, compost, area, limit float64) (Spent, error) {
	if fills < 1 || fills > 10000 {
		return Spent{}, errors.New("give 1 to 10000 fills")
	}
	if !(compost > 0) || !(area >= 0) || math.IsInf(compost+area, 0) {
		return Spent{}, errors.New("the compost must be above zero and the bed area zero or more")
	}
	if !(limit > 0) || limit > 1000 {
		return Spent{}, errors.New("the nitrogen limit must be from above zero to 1000 kg a hectare")
	}
	kg := float64(fills) * (compost*CropShrinks + area*CasingPerM2)
	t := kg / 1000
	s := Spent{Tonnes: t, Volume: kg / SpentBulk, N: t * SpentN, P2O5: t * SpentP2O5, K2O: t * SpentK2O}
	s.Hectares = s.N / limit
	return s, nil
}
