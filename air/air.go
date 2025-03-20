// Package air works out the state of moist air in a growing room: how much water it
// holds, where it will condense, and how much heat it carries.
//
// Saturation vapour pressure is Buck's 1996 equation over water, within a few hundredths
// of a percent of the steam tables from 0 to 50 C and close enough beyond for every room,
// tunnel and cold store on a farm. A psychrometer's wet bulb is read
// with the Assmann constant for a ventilated instrument and a larger one for a still
// wet bulb, which reads high in the quiet air of a cropping room.
package air

import (
	"errors"
	"fmt"
	"math"
)

// Constants of moist air.
const (
	SeaLevel = 101325.0 // Pa
	// Ratio is the molar mass of water over that of dry air.
	Ratio = 0.621945
	// DryGas and VapourGas are the gas constants of dry air and of water vapour, J/kg K.
	DryGas    = 287.058
	VapourGas = 461.495
	// Ventilated is the psychrometer constant of an aspirated wet bulb, per K; Still is
	// the constant for one in still air.
	Ventilated = 6.62e-4
	Still      = 8.0e-4
	kelvin     = 273.15
)

// SaturationPressure is the vapour pressure of air saturated over water at t C, in Pa.
func SaturationPressure(t float64) float64 {
	return 611.21 * math.Exp((18.678-t/234.5)*(t/(257.14+t)))
}

// PressureAt is the standard air pressure at an altitude in metres, Pa.
func PressureAt(altitude float64) float64 {
	return SeaLevel * math.Pow(1-2.25577e-5*altitude, 5.25588)
}

// State is the full description of a parcel of moist air.
type State struct {
	Dry      float64 // dry bulb, C
	Humidity float64 // relative humidity, a fraction
	Pressure float64 // Pa
	Vapour   float64 // vapour pressure, Pa
	Dew      float64 // dew point, C
	Wet      float64 // thermodynamic wet bulb, C
	Ratio    float64 // kg of water a kg of dry air
	Absolute float64 // kg of water a cubic metre
	Enthalpy float64 // kJ a kg of dry air
	Density  float64 // kg a cubic metre of moist air
	Deficit  float64 // vapour pressure deficit, Pa
}

// ErrOutOfRange is returned for air outside the range the formulas hold in.
var ErrOutOfRange = errors.New("outside -40 to 80 C")

func check(t, rh, p float64) error {
	if math.IsNaN(t) || t < -40 || t > 80 {
		return fmt.Errorf("a dry bulb of %v C is %w", t, ErrOutOfRange)
	}
	if math.IsNaN(rh) || rh <= 0 || rh > 1 {
		return fmt.Errorf("a relative humidity of %v is not between 0 and 100%%", rh*100)
	}
	if math.IsNaN(p) || p < 50000 || p > 110000 {
		return fmt.Errorf("an air pressure of %v Pa is not one a farm sees", p)
	}
	return nil
}

// FromHumidity is the state of air at a dry bulb t C and relative humidity rh, at
// pressure p Pa.
func FromHumidity(t, rh, p float64) (State, error) {
	if err := check(t, rh, p); err != nil {
		return State{}, err
	}
	es := SaturationPressure(t)
	e := rh * es
	s := State{Dry: t, Humidity: rh, Pressure: p, Vapour: e, Deficit: es - e}
	s.Dew = dewPoint(e)
	s.Ratio = Ratio * e / (p - e)
	tk := t + kelvin
	s.Absolute = e / (VapourGas * tk)
	s.Enthalpy = 1.006*t + s.Ratio*(2501+1.86*t)
	s.Density = (p-e)/(DryGas*tk) + s.Absolute
	s.Wet = wetBulb(t, s.Ratio, p)
	return s, nil
}

// FromWetBulb is the state of air read on a psychrometer, with the constant of the
// instrument: Ventilated or Still.
func FromWetBulb(dry, wet, p, constant float64) (State, error) {
	if wet > dry {
		return State{}, fmt.Errorf("a wet bulb of %v C cannot read above the dry bulb's %v C", wet, dry)
	}
	if constant <= 0 {
		return State{}, fmt.Errorf("a psychrometer constant must be above zero")
	}
	if err := check(dry, 0.5, p); err != nil {
		return State{}, err
	}
	e := SaturationPressure(wet) - constant*p*(dry-wet)
	if e <= 0 {
		return State{}, fmt.Errorf("a wet bulb %v C below a dry bulb of %v C is drier than any air", dry-wet, dry)
	}
	return FromHumidity(dry, e/SaturationPressure(dry), p)
}

// FromDewPoint is the state of air at a dry bulb t C whose dew point is dew C.
func FromDewPoint(t, dew, p float64) (State, error) {
	if dew > t {
		return State{}, fmt.Errorf("a dew point of %v C cannot sit above the air's %v C", dew, t)
	}
	return FromHumidity(t, SaturationPressure(dew)/SaturationPressure(t), p)
}

// dewPoint finds by bisection the temperature at which vapour pressure e saturates;
// Buck's equation has no closed inverse.
func dewPoint(e float64) float64 {
	lo, hi := -100.0, 100.0
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if SaturationPressure(mid) > e {
			hi = mid
		} else {
			lo = mid
		}
	}
	return (lo + hi) / 2
}

// wetBulb finds the thermodynamic wet bulb by bisection: the temperature at which air
// brought to saturation by evaporating water keeps its enthalpy.
func wetBulb(t, w, p float64) float64 {
	lo, hi := -60.0, t
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		es := SaturationPressure(mid)
		ws := Ratio * es / (p - es)
		// the energy balance of the adiabatic saturation process
		got := ((2501-2.326*mid)*ws - 1.006*(t-mid)) / (2501 + 1.86*t - 4.186*mid)
		if got > w {
			hi = mid
		} else {
			lo = mid
		}
	}
	return (lo + hi) / 2
}

// Condenses reports whether air in state s leaves water on a surface at t C.
func (s State) Condenses(surface float64) bool { return surface <= s.Dew }

// FromRatio is the state of air at a dry bulb t C holding ratio kg of water a kg of dry
// air, at pressure p Pa.
func FromRatio(t, ratio, p float64) (State, error) {
	if math.IsNaN(ratio) || ratio <= 0 {
		return State{}, fmt.Errorf("air holding %v kg of water a kg is not air a room has", ratio)
	}
	e := ratio * p / (Ratio + ratio)
	es := SaturationPressure(t)
	if e > es*(1+1e-9) {
		return State{}, fmt.Errorf("air at %v C cannot hold %.2f g of water a kg; it would fog", t, ratio*1000)
	}
	return FromHumidity(t, math.Min(e/es, 1), p)
}

// Mix is the state of two airstreams mixed, a share of the first by mass of dry air. The
// moisture and the enthalpy mix in proportion; the temperature follows from them, and a
// mix past saturation fogs, which is refused.
func Mix(a, b State, share float64) (State, error) {
	if !(share >= 0 && share <= 1) {
		return State{}, fmt.Errorf("a share of %v is not between 0 and 1", share)
	}
	if a.Pressure != b.Pressure {
		return State{}, fmt.Errorf("airstreams at %v and %v Pa cannot be mixed", a.Pressure, b.Pressure)
	}
	w := share*a.Ratio + (1-share)*b.Ratio
	h := share*a.Enthalpy + (1-share)*b.Enthalpy
	t := (h - 2501*w) / (1.006 + 1.86*w)
	return FromRatio(t, w, a.Pressure)
}
