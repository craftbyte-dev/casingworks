// Package heat sums how much killing a run of temperatures has done: the pasteurising
// peak of phase II compost, the cook-out of a spent room and the sterilising of
// substrate bags.
//
// Lethality is counted the way canners count it. Each minute at a temperature T does the
// work of 10^((T-Ref)/z) minutes at the reference Ref, so z is how many degrees it takes
// to do the same work ten times faster. The reading at the start of each interval and
// the one at its end are averaged in rate, not in degrees, since the rate is what kills.
package heat

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Rule is a reference temperature, a z value and the hours at the reference a process
// must reach.
type Rule struct {
	Name   string
	Ref, Z float64 // C
	Target float64 // hours at Ref
	// Floor is the temperature below which the rule counts nothing, so a long cool tail
	// does not add up to a kill it never makes.
	Floor float64
}

var (
	// Pasteurise is the phase II peak: six hours at 57 C or two at 60 C kill the pests,
	// nematodes and moulds, so z is three degrees over the log of three.
	Pasteurise = Rule{Name: "pasteurisation", Ref: 57, Z: 3 / math.Log10(3), Target: 6, Floor: 52}
	// CookOut is a spent room steamed before it is emptied: twelve hours with the compost
	// at 70 C.
	CookOut = Rule{Name: "cook-out", Ref: 70, Z: 6.3, Target: 12, Floor: 60}
	// Sterilise is F0, minutes at 121.1 C with z of ten, held here in hours.
	Sterilise = Rule{Name: "sterilisation", Ref: 121.1, Z: 10, Target: 1, Floor: 100}
)

// Check refuses a rule that cannot be summed.
func (r Rule) Check() error {
	if !(r.Z > 0) || math.IsInf(r.Z, 0) {
		return fmt.Errorf("a z of %v degrees is not above zero", r.Z)
	}
	if !(r.Target > 0) || math.IsInf(r.Target, 0) {
		return fmt.Errorf("a target of %v hours is not above zero", r.Target)
	}
	if math.IsNaN(r.Ref) || math.IsNaN(r.Floor) || r.Floor > r.Ref {
		return fmt.Errorf("the floor %v C must sit at or below the reference %v C", r.Floor, r.Ref)
	}
	return nil
}

// Rate is the hours at the reference that an hour at t is worth; nothing below the floor.
func (r Rule) Rate(t float64) float64 {
	if math.IsNaN(t) || t < r.Floor {
		return 0
	}
	return math.Pow(10, (t-r.Ref)/r.Z)
}

// Result is what a run of temperatures did.
type Result struct {
	// Equivalent is the hours at the reference the run is worth.
	Equivalent float64
	// Above is the hours spent at or above the reference, and Longest the longest
	// unbroken stretch of them.
	Above, Longest float64
	Peak           float64
	PeakAt         time.Time
	// Reached is when the target was met; zero if it never was.
	Reached time.Time
	// Gaps is the hours across which a reading was missing and nothing was counted.
	Gaps float64
}

// Met reports whether the run reached its rule's target.
func (res Result) Met() bool { return !res.Reached.IsZero() }

// Sum sums a rule over readings at their times. Readings must run forward in time; a
// missing reading (NaN) breaks the intervals either side of it.
func Sum(r Rule, times []time.Time, temps []float64) (Result, error) {
	if err := r.Check(); err != nil {
		return Result{}, err
	}
	if len(times) != len(temps) {
		return Result{}, errors.New("the times and the temperatures do not pair up")
	}
	if len(times) < 2 {
		return Result{}, errors.New("a sum needs two readings or more")
	}
	res := Result{Peak: math.Inf(-1)}
	run := 0.0
	for i, t := range temps {
		if !math.IsNaN(t) && t > res.Peak {
			res.Peak, res.PeakAt = t, times[i]
		}
		if i == 0 {
			continue
		}
		h := times[i].Sub(times[i-1]).Hours()
		if h <= 0 {
			return Result{}, fmt.Errorf("reading %d does not come after the one before", i+1)
		}
		a, b := temps[i-1], t
		if math.IsNaN(a) || math.IsNaN(b) {
			res.Gaps += h
			run = 0
			continue
		}
		before := res.Equivalent
		res.Equivalent += h * (r.Rate(a) + r.Rate(b)) / 2
		if res.Reached.IsZero() && res.Equivalent >= r.Target*(1-1e-12) {
			// place the moment within the interval by the share of it that was needed
			share := (r.Target - before) / (res.Equivalent - before)
			res.Reached = times[i-1].Add(time.Duration(share * h * float64(time.Hour)))
		}
		above := hoursAbove(a, b, h, r.Ref)
		res.Above += above
		switch {
		case a >= r.Ref && b >= r.Ref:
			run += h
		case b >= r.Ref:
			run = above
		default:
			run += above
			res.Longest = math.Max(res.Longest, run)
			run = 0
		}
		res.Longest = math.Max(res.Longest, run)
	}
	if math.IsInf(res.Peak, -1) {
		return Result{}, errors.New("every reading is missing")
	}
	return res, nil
}

// hoursAbove is the part of an interval of h hours, running straight from a to b, spent
// at or above the line.
func hoursAbove(a, b, h, line float64) float64 {
	switch {
	case a >= line && b >= line:
		return h
	case a < line && b < line:
		return 0
	case b >= line:
		return h * (b - line) / (b - a)
	}
	return h * (a - line) / (a - b)
}

// Within is the hours a run spent between two temperatures, each reading held until the
// next, as conditioning compost is held between 45 and 50 C. An interval with a missing
// reading at either end counts nothing.
func Within(times []time.Time, temps []float64, low, high float64) float64 {
	total := 0.0
	for i := 1; i < len(temps) && i < len(times); i++ {
		t := temps[i-1]
		if !math.IsNaN(t) && !math.IsNaN(temps[i]) && t >= low && t <= high {
			total += times[i].Sub(times[i-1]).Hours()
		}
	}
	return total
}
