package store

import (
	"errors"
	"math"
)

// How a tray drier takes the water out of sliced mushrooms. Drying runs as a falling rate
// from the start, the moisture over the dry matter closing on the equilibrium the air
// leaves by a fixed share an hour; the share grows with the air's warmth and shrinks with
// the square of the slice.
const (
	// DryingRate is the share an hour at 50 °C for slices five millimetres thick.
	DryingRate = 0.35
	// DryingQ10 is how many times faster it goes ten degrees warmer.
	DryingQ10 = 1.5
	// Equilibrium is the moisture over the dry matter that warm drying air leaves.
	Equilibrium = 0.05
	// DryingLatent is the heat to evaporate a kilogram of water at drying temperatures, J.
	DryingLatent = 2.38e6
	// Scorches is the air above which caps darken and harden on the outside.
	Scorches = 60.0
	// KeepsDry is the most moisture over the dried weight that keeps without mould.
	KeepsDry = 0.12
)

// Drying is a batch of fresh mushrooms dried on trays.
type Drying struct {
	// Dried and Water are the dried weight and the water driven off, kg.
	Dried, Water float64
	// Energy is the heat the drier burns, kWh, and Hours the time for one load.
	Energy, Hours float64
	// Loads is how many loads of the trays the fresh crop takes, and PerLoad the fresh
	// weight a load holds, kg.
	Loads   int
	PerLoad float64
}

// DryingSpec is what Dry needs to know.
type DryingSpec struct {
	Fresh            float64 // kg
	Moisture, Target float64 // water over the wet weight, fresh and dried
	Air              float64 // °C
	Slice            float64 // m
	Efficiency       float64 // of the heat burned, the share that evaporates water
	TrayArea, Load   float64 // m2, and fresh kg a square metre
}

// Dry works out the drying of a crop.
func Dry(s DryingSpec) (Drying, error) {
	if !(s.Fresh > 0) || math.IsInf(s.Fresh, 0) {
		return Drying{}, errors.New("the fresh crop must be above zero")
	}
	if !(s.Moisture > 0.5 && s.Moisture < 0.98) {
		return Drying{}, errors.New("the fresh moisture must be from 50% to 98%")
	}
	if !(s.Target > 0.02 && s.Target < s.Moisture) {
		return Drying{}, errors.New("the target moisture must be above 2% and below the fresh moisture")
	}
	if !(s.Target/(1-s.Target) > Equilibrium) {
		return Drying{}, errors.New("air cannot dry mushrooms below its equilibrium of about 5% over the dry matter")
	}
	if !(s.Air >= 30 && s.Air <= 90) {
		return Drying{}, errors.New("the drying air must be from 30 to 90 C")
	}
	if !(s.Slice >= 0.002 && s.Slice <= 0.05) {
		return Drying{}, errors.New("the slices must be from 2 to 50 mm thick")
	}
	if !(s.Efficiency > 0 && s.Efficiency <= 1) {
		return Drying{}, errors.New("the efficiency must be above zero and no more than 100%")
	}
	if !(s.TrayArea > 0) || !(s.Load > 0) || math.IsInf(s.TrayArea*s.Load, 0) {
		return Drying{}, errors.New("the tray area and the load on it must be above zero")
	}
	solids := s.Fresh * (1 - s.Moisture)
	d := Drying{Dried: solids / (1 - s.Target)}
	d.Water = s.Fresh - d.Dried
	d.Energy = d.Water * DryingLatent / s.Efficiency / 3.6e6
	from := s.Moisture / (1 - s.Moisture)
	to := s.Target / (1 - s.Target)
	rate := DryingRate * math.Pow(DryingQ10, (s.Air-50)/10) * math.Pow(0.005/s.Slice, 2)
	d.Hours = math.Log((from-Equilibrium)/(to-Equilibrium)) / rate
	d.PerLoad = s.TrayArea * s.Load
	d.Loads = int(math.Ceil(s.Fresh/d.PerLoad - 1e-9))
	return d, nil
}
