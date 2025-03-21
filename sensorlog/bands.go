package sensorlog

import (
	"fmt"
	"math"
	"time"
)

// Excursion is a stretch a series spent outside its band.
type Excursion struct {
	Start, End time.Time
	// Worst is the reading furthest outside the band, and High whether it was above.
	Worst float64
	High  bool
}

// Hours is the excursion's length.
func (x Excursion) Hours() float64 { return x.End.Sub(x.Start).Hours() }

// Band is how a series kept to a band.
type Band struct {
	Low, High float64
	// Inside is the share of the read hours the series spent within the band.
	Inside float64
	// Read is the hours with a reading at the start of them.
	Read       float64
	Excursions []Excursion
}

// Longest is the longest excursion, zero hours if there was none.
func (b Band) Longest() float64 {
	longest := 0.0
	for _, x := range b.Excursions {
		longest = math.Max(longest, x.Hours())
	}
	return longest
}

// Hold measures how a series kept between low and high, each reading held until the
// next. An excursion runs from the first reading outside to the next reading back
// inside, and a missing reading ends one where the sensor last saw it.
func (l Log) Hold(series string, low, high float64) (Band, error) {
	vs, ok := l.Series[series]
	if !ok {
		return Band{}, fmt.Errorf("the log has no %s column", series)
	}
	if !(low <= high) {
		return Band{}, fmt.Errorf("a band from %v to %v is upside down", low, high)
	}
	b := Band{Low: low, High: high}
	inside := 0.0
	var open *Excursion
	closeAt := func(t time.Time) {
		if open != nil {
			open.End = t
			b.Excursions = append(b.Excursions, *open)
			open = nil
		}
	}
	for i, v := range vs {
		if math.IsNaN(v) {
			if i > 0 {
				closeAt(l.Times[i])
			}
			continue
		}
		out := v < low || v > high
		if !out {
			closeAt(l.Times[i])
		} else {
			beyond := v > high
			if open == nil || open.High != beyond {
				closeAt(l.Times[i])
				open = &Excursion{Start: l.Times[i], Worst: v, High: beyond}
			}
			if (beyond && v > open.Worst) || (!beyond && v < open.Worst) {
				open.Worst = v
			}
		}
		if i+1 < len(vs) {
			h := l.Times[i+1].Sub(l.Times[i]).Hours()
			b.Read += h
			if !out {
				inside += h
			}
		}
	}
	closeAt(l.Times[len(l.Times)-1])
	if b.Read > 0 {
		b.Inside = inside / b.Read
	} else if len(b.Excursions) == 0 {
		b.Inside = 1
	}
	return b, nil
}
