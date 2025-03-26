// Package crop plans a room's crop through time: its stages, its flushes and the days the
// room is taken up, and sets one room's crop against another's.
package crop

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/craftbyte-dev/casingworks/species"
)

// Pace is where in each stage's usual span a crop is planned.
type Pace float64

// The paces a crop may be planned at.
const (
	Quick  Pace = 0
	Usual  Pace = 0.5
	Steady Pace = 1
)

// PaceNamed reads a pace by name.
func PaceNamed(name string) (Pace, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "quick", "short":
		return Quick, nil
	case "usual", "", "middle":
		return Usual, nil
	case "steady", "long", "slow":
		return Steady, nil
	}
	return 0, fmt.Errorf("no pace %q; use quick, usual or steady", name)
}

// Step is one stretch of a crop.
type Step struct {
	Name       string
	Start, End time.Time
	// Flush is the flush picked in the step, from one; zero for a step with no picking.
	Flush int
}

// Days is the step's length.
func (s Step) Days() float64 { return s.End.Sub(s.Start).Hours() / 24 }

// Cycle is a crop from its first step to the room standing empty.
type Cycle struct {
	Species species.Species
	Steps   []Step
}

// Start is when the crop begins, and End when the room is free again.
func (c Cycle) Start() time.Time { return c.Steps[0].Start }

// End is when the room is free again.
func (c Cycle) End() time.Time { return c.Steps[len(c.Steps)-1].End }

// Days is the room's days taken up by the crop.
func (c Cycle) Days() float64 { return c.End().Sub(c.Start()).Hours() / 24 }

// Flushes lists the picking steps.
func (c Cycle) Flushes() []Step {
	var out []Step
	for _, s := range c.Steps {
		if s.Flush > 0 {
			out = append(out, s)
		}
	}
	return out
}

// Turnaround is the steaming and emptying that ends a compost crop, and the cleaning that
// ends one on blocks, days.
const (
	CookOutDays = 1.0
	EmptyDays   = 1.0
	CleanDays   = 2.0
)

func days(d float64) time.Duration { return time.Duration(math.Round(d * 24 * float64(time.Hour))) }

// Plan lays a crop out from a stage onward, starting at a time, at a pace.
func Plan(s species.Species, from string, start time.Time, pace Pace) (Cycle, error) {
	if pace < Quick || pace > Steady || math.IsNaN(float64(pace)) {
		return Cycle{}, fmt.Errorf("a pace of %v is not between quick and steady", float64(pace))
	}
	first := 0
	if from != "" {
		st, err := s.Stage(from)
		if err != nil {
			return Cycle{}, err
		}
		for i, x := range s.Stages {
			if x.Name == st.Name {
				first = i
			}
		}
	}
	c := Cycle{Species: s}
	at := start
	add := func(name string, d float64, flush int) {
		end := at.Add(days(d))
		c.Steps = append(c.Steps, Step{Name: name, Start: at, End: end, Flush: flush})
		at = end
	}
	last := len(s.Stages) - 1
	for i := first; i <= last; i++ {
		st := s.Stages[i]
		d := st.DaysLow + float64(pace)*(st.DaysHigh-st.DaysLow)
		if i != last {
			add(st.Name, d, 0)
			continue
		}
		if s.Substrate == species.Compost {
			// the cropping stage is its flushes, evenly split
			for f := 1; f <= s.Flushes; f++ {
				add(fmt.Sprintf("flush %d", f), d/float64(s.Flushes), f)
			}
			continue
		}
		add("flush 1", d, 1)
		for f := 2; f <= s.Flushes; f++ {
			// a rest, a soak or a cold shock, then the flush fruits again
			add(fmt.Sprintf("rest before flush %d", f), s.FlushDays-d, 0)
			add(fmt.Sprintf("flush %d", f), d, f)
		}
	}
	if s.Substrate == species.Compost {
		add("cook-out", CookOutDays, 0)
		add("empty and wash", EmptyDays, 0)
	} else {
		add("clear and clean", CleanDays, 0)
	}
	return c, nil
}
