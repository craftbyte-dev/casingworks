package plant

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/casingworks/air"
)

// SteamEnergy is the energy to turn a kilogram of mains water at 10 C into steam at
// 100 C, J: heating it ninety degrees and boiling it.
const SteamEnergy = 4186*90 + 2257e3

// Humidify is the water that brings fresh air up to a room's moisture.
type Humidify struct {
	// Water is kg an hour; zero when the fresh air is already wetter than the room.
	Water float64
	// Steam is the power a steam humidifier draws to make that water, W.
	Steam float64
	// Supply is the air the fans blow in, fresh and recirculated mixed, before it is
	// humidified.
	Supply air.State
}

// Humidity works out the water fresh air takes, cubic metres an hour of outdoor air, to
// reach the room's moisture, with recirculated room air mixed in before the humidifier.
func Humidity(outside, room air.State, fresh, recirculated float64) (Humidify, error) {
	if !(fresh > 0) || math.IsInf(fresh, 0) || !(recirculated >= 0) || math.IsInf(recirculated, 0) {
		return Humidify{}, fmt.Errorf("the fresh and recirculated air must be flows")
	}
	if outside.Pressure == 0 || room.Pressure == 0 {
		return Humidify{}, fmt.Errorf("the outdoor and room air must both be given")
	}
	freshDry := fresh * outside.Density / (1 + outside.Ratio)
	roomDry := recirculated * room.Density / (1 + room.Ratio)
	h := Humidify{Water: math.Max(freshDry*(room.Ratio-outside.Ratio), 0)}
	h.Steam = h.Water * SteamEnergy / 3600
	supply, err := air.Mix(outside, room, freshDry/(freshDry+roomDry))
	if err != nil {
		return Humidify{}, err
	}
	h.Supply = supply
	return h, nil
}
