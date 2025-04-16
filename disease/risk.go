package disease

import (
	"errors"
	"math"
	"time"
)

// Levels of exposure.
const (
	Low      = "low"
	Moderate = "moderate"
	High     = "high"
	Unknown  = "not by climate"
)

// WetHumidity is the humidity at which a cap no longer dries, a fraction.
const WetHumidity = 0.95

// DampHumidity is the humidity under which even cooling air does not wet the caps.
const DampHumidity = 0.9

// CoolingFog is the fall in the air, °C in an interval, that wets the caps of a damp room:
// the caps lag the air, and the air's moisture lands on them.
const CoolingFog = 0.5

// Exposure is the time a room spent in the climate a disease is favoured by.
type Exposure struct {
	Disease Disease
	Hours   float64
	Share   float64 // of the hours read
	Longest float64 // the longest unbroken spell, hours
	Level   string
}

// Within reports whether a moment of the room's climate is one a disease is favoured by.
// The cooling is the fall in the air since the reading before.
func (c Climate) Within(temp, rh, cooling float64) bool {
	if !c.Any() {
		return false
	}
	if c.TempHigh > 0 && (temp < c.TempLow || temp > c.TempHigh) {
		return false
	}
	if c.Humidity > 0 && rh < c.Humidity {
		return false
	}
	if c.WetCaps && rh < WetHumidity && !(cooling > CoolingFog && rh >= DampHumidity) {
		return false
	}
	return true
}

// Assess reads a room log of air temperature and humidity for the hours spent in each
// disease's climate. An interval counts at the mean of its two ends; one with a reading
// missing at either end is not counted. It returns the hours read too.
func Assess(times []time.Time, temp, rh []float64, ds []Disease) ([]Exposure, float64, error) {
	if len(times) != len(temp) || len(times) != len(rh) {
		return nil, 0, errors.New("a temperature and a humidity for every time")
	}
	out := make([]Exposure, len(ds))
	spell := make([]float64, len(ds))
	for i, d := range ds {
		out[i].Disease = d
	}
	read := 0.0
	for k := 1; k < len(times); k++ {
		if math.IsNaN(temp[k-1]) || math.IsNaN(temp[k]) || math.IsNaN(rh[k-1]) || math.IsNaN(rh[k]) {
			for i := range spell {
				spell[i] = 0
			}
			continue
		}
		h := times[k].Sub(times[k-1]).Hours()
		read += h
		t, r := (temp[k-1]+temp[k])/2, (rh[k-1]+rh[k])/2
		cooling := temp[k-1] - temp[k]
		for i, d := range ds {
			if d.Favours.Within(t, r, cooling) {
				out[i].Hours += h
				spell[i] += h
				out[i].Longest = math.Max(out[i].Longest, spell[i])
			} else {
				spell[i] = 0
			}
		}
	}
	if read == 0 {
		return nil, 0, errors.New("the log has no stretch with both temperature and humidity read")
	}
	for i := range out {
		e := &out[i]
		e.Share = e.Hours / read
		switch {
		case !e.Disease.Favours.Any():
			e.Level = Unknown
		case e.Share >= 0.3 || e.Disease.Favours.WetCaps && e.Longest >= 3:
			e.Level = High
		case e.Share >= 0.1 || e.Longest >= 6:
			e.Level = Moderate
		default:
			e.Level = Low
		}
	}
	return out, read, nil
}
