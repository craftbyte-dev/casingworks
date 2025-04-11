package store

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Rate is how fast a crop uses up its shelf life at a temperature, against holding it at
// 2 °C: an hour at a rate of 3 uses as much life as three hours at 2 °C. Spoiling follows
// respiration, so the rate rises by the crop's Q10 for every ten degrees.
func (p Produce) Rate(c float64) float64 { return math.Pow(p.Q10, (c-2)/10) }

// Spell is a crop held at one temperature for a time.
type Spell struct {
	Hours float64
	C     float64
}

// Band is a range of temperatures a cold chain is summed by.
type Band struct {
	Name     string
	Low      float64 // the band holds temperatures at or above this
	Hours    float64
	UsedDays float64 // days of life at 2 °C
}

// Bands are the ranges a chain is summed by, coldest first.
var Bands = []float64{math.Inf(-1), 2, 4, 8, 12}

// Chain is a crop's history from picking.
type Chain struct {
	Bands []Band
	Hours float64 // covered
	Used  float64 // days of life at 2 °C
	Gaps  float64 // hours the log had no reading across
}

func bandName(i int) string {
	switch {
	case i == 0:
		return "below 2 C"
	case i == len(Bands)-1:
		return fmt.Sprintf("%g C and over", Bands[i])
	default:
		return fmt.Sprintf("%g to %g C", Bands[i], Bands[i+1])
	}
}

func newChain() Chain {
	c := Chain{}
	for i, low := range Bands {
		c.Bands = append(c.Bands, Band{Name: bandName(i), Low: low})
	}
	return c
}

func (c *Chain) add(hours, temp, used float64) {
	i := len(Bands) - 1
	for i > 0 && temp < Bands[i] {
		i--
	}
	c.Bands[i].Hours += hours
	c.Bands[i].UsedDays += used
	c.Hours += hours
	c.Used += used
}

// Follow sums the life a crop uses up along a logged chain and then a list of spells held
// after it. A log's interval counts at the mean of the rates at its two ends, as the rate
// curves upward; an interval with no reading at either end is a gap.
func (p Produce) Follow(times []time.Time, temps []float64, then []Spell) (Chain, error) {
	if len(times) != len(temps) {
		return Chain{}, errors.New("a time for every temperature")
	}
	c := newChain()
	for i := 1; i < len(times); i++ {
		h := times[i].Sub(times[i-1]).Hours()
		if math.IsNaN(temps[i-1]) || math.IsNaN(temps[i]) {
			c.Gaps += h
			continue
		}
		used := h * (p.Rate(temps[i-1]) + p.Rate(temps[i])) / 2 / 24
		c.add(h, (temps[i-1]+temps[i])/2, used)
	}
	for _, s := range then {
		if !(s.Hours > 0) {
			return Chain{}, fmt.Errorf("a spell of %v hours", s.Hours)
		}
		if math.IsNaN(s.C) || s.C < p.Freezes-1 || s.C > 40 {
			return Chain{}, fmt.Errorf("%v °C is not a temperature to hold a crop at", s.C)
		}
		c.add(s.Hours, s.C, s.Hours*p.Rate(s.C)/24)
	}
	if c.Hours == 0 {
		return Chain{}, errors.New("the chain holds no time")
	}
	return c, nil
}

// Left is the days of life a crop has left held at a temperature after a chain, and zero
// once the chain has used it all.
func (p Produce) Left(c Chain, at float64) float64 {
	return math.Max(0, p.Life-c.Used) / p.Rate(at)
}
