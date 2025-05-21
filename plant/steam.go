package plant

import (
	"errors"
	"math"
)

// The heat capacities a cook-out warms, J/kg K.
const (
	// SpentCompost is spent compost and casing at the end of a crop, about two thirds water.
	SpentCompost = 3300.0
	// Shelving is the steel or aluminium of the racks, taken as steel.
	Shelving = 500.0
	// AirHeat is air at constant pressure.
	AirHeat = 1006.0
)

// SteamDelivered is the heat a kilogram of steam gives up condensing and cooling to the
// cook-out's temperature, J: its latent heat and the fall from 100 C.
func SteamDelivered(hold float64) float64 { return 2257e3 + 4186*(100-hold) }

// CookOutRoom is what a cook-out's steam is worked out from.
type CookOutRoom struct {
	Compost, Racks float64 // kg
	Volume         float64 // cubic metres of air
	Surface, U     float64 // the walls, ceiling and floor, m2, and their U value, W/m2 K
	From, Hold     float64 // the room's temperature at the start and the one held, C
	Outside        float64 // C, beyond the walls
	Rise, Hours    float64 // hours to come up, and hours held
}

// Steam is a cook-out's steam.
type Steam struct {
	Warming  float64 // J into the compost, the racks and the air
	Lost     float64 // J through the walls over the rise and the hold
	Kg       float64 // steam in all
	Boiler   float64 // W the boiler must give to come up in time
	HoldRate float64 // kg an hour to hold the room once it is up
}

// CookOutSteam works out the steam a cook-out takes.
func CookOutSteam(r CookOutRoom) (Steam, error) {
	switch {
	case !(r.Compost > 0) || !(r.Racks >= 0) || !(r.Volume > 0) || math.IsInf(r.Compost+r.Racks+r.Volume, 0):
		return Steam{}, errors.New("the compost and the room must be above zero")
	case !(r.Surface > 0) || !(r.U >= 0) || r.U > 10:
		return Steam{}, errors.New("the room's surface must be above zero and its U value from 0 to 10")
	case !(r.Hold > r.From) || r.Hold > 99:
		return Steam{}, errors.New("the hold must be above the room's temperature and below boiling")
	case !(r.Rise > 0) || !(r.Hours >= 0) || r.Rise+r.Hours > 96:
		return Steam{}, errors.New("the rise must be above zero, and the rise and the hold within four days")
	case math.IsNaN(r.Outside):
		return Steam{}, errors.New("give the temperature outside the walls")
	}
	var s Steam
	dt := r.Hold - r.From
	s.Warming = (r.Compost*SpentCompost + r.Racks*Shelving + r.Volume*1.0*AirHeat) * dt
	// Through the rise the room averages halfway up; through the hold it is at the hold.
	wall := r.Surface * r.U
	riseLoss := wall * ((r.From+r.Hold)/2 - r.Outside) * r.Rise * 3600
	holdLoss := wall * (r.Hold - r.Outside) * r.Hours * 3600
	s.Lost = math.Max(0, riseLoss) + math.Max(0, holdLoss)
	per := SteamDelivered(r.Hold)
	s.Kg = (s.Warming + s.Lost) / per
	s.Boiler = (s.Warming + math.Max(0, riseLoss)) / (r.Rise * 3600)
	s.HoldRate = math.Max(0, wall*(r.Hold-r.Outside)) / per * 3600
	return s, nil
}
