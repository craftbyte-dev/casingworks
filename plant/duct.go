package plant

import (
	"errors"
	"math"
)

// A perforated duct runs the length of a room over the racks and blows its air out through
// two rows of holes. It shares the air evenly only while the holes' area is no more than
// the duct's own cross section; past that the far end, where the air has slowed and its
// pressure has risen, blows harder than the near end.

// DuctSizes are the round duct diameters made, m.
var DuctSizes = []float64{0.315, 0.355, 0.4, 0.45, 0.5, 0.56, 0.63, 0.71, 0.8, 0.9, 1.0, 1.12, 1.25}

// Discharge is the discharge coefficient of a punched hole.
const Discharge = 0.65

// Friction is the Darcy friction factor of smooth plastic duct.
const Friction = 0.02

// AirDensity is room air's density for the duct's pressures, kg/m3.
const AirDensity = 1.2

// Duct is a duct worked out.
type Duct struct {
	Diameter  float64 // m
	Velocity  float64 // m/s at the fan end
	Holes     int     // in all, in two rows
	Spacing   float64 // m between holes along a row
	Ratio     float64 // the holes' area over the duct's cross section
	Pressure  float64 // Pa the fan must give at the duct
	Even      bool
	OverSized bool // no duct made is large enough
}

// SizeDuct works out a duct for an airflow, m3/s, along a length at most at a velocity,
// with holes of a diameter blowing at a jet speed.
func SizeDuct(flow, length, velocity, hole, jet float64) (Duct, error) {
	switch {
	case !(flow > 0) || math.IsInf(flow, 0):
		return Duct{}, errors.New("the airflow must be above zero")
	case !(length > 0) || length > 200:
		return Duct{}, errors.New("the duct must be from above zero to 200 m long")
	case !(velocity > 0) || velocity > 30:
		return Duct{}, errors.New("the duct's velocity must be from above zero to 30 m/s")
	case !(hole > 0) || hole > 0.2:
		return Duct{}, errors.New("the holes must be from above zero to 200 mm across")
	case !(jet > 0) || jet > 40:
		return Duct{}, errors.New("the jet must be from above zero to 40 m/s")
	}
	need := math.Sqrt(4 * flow / (math.Pi * velocity))
	d := Duct{Diameter: DuctSizes[len(DuctSizes)-1], OverSized: true}
	for _, s := range DuctSizes {
		if s >= need {
			d.Diameter, d.OverSized = s, false
			break
		}
	}
	section := math.Pi * d.Diameter * d.Diameter / 4
	d.Velocity = flow / section
	holeArea := math.Pi * hole * hole / 4
	d.Holes = int(math.Ceil(flow / (jet * Discharge * holeArea)))
	if d.Holes%2 == 1 {
		d.Holes++
	}
	d.Spacing = length / float64(d.Holes/2)
	d.Ratio = float64(d.Holes) * holeArea / section
	d.Even = d.Ratio <= 1
	// The holes' pressure, and friction along a duct whose flow falls to nothing, which
	// is a third of the friction the full flow would meet.
	velocityPressure := AirDensity * d.Velocity * d.Velocity / 2
	d.Pressure = AirDensity*jet*jet/2 + Friction*length/d.Diameter*velocityPressure/3
	return d, nil
}
