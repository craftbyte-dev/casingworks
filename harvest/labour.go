package harvest

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

// DayShares spreads a flush over its picking days. A flush comes on slowly, peaks about a
// third of the way through and tails off, so the shares rise in a line to the peak day and
// fall in a line after it.
func DayShares(days int) []float64 {
	if days < 1 {
		return nil
	}
	peak := days / 3
	if days >= 3 && peak == 0 {
		peak = 1
	}
	w := make([]float64, days)
	sum := 0.0
	for i := range w {
		if i <= peak {
			w[i] = float64(i+1) / float64(peak+1)
		} else {
			w[i] = float64(days-i) / float64(days-peak)
		}
		sum += w[i]
	}
	for i := range w {
		w[i] /= sum
	}
	return w
}

// Shape learns how a farm's flushes spread over their days from its pick sheet: the share
// of each flush picked on its first day, its second and so on, averaged over the flushes
// of each room. A flush's days count from its first pick.
func Shape(picks []Pick) []float64 {
	type key struct {
		room  string
		flush int
	}
	first := map[key]time.Time{}
	for _, p := range picks {
		k := key{p.Room, p.Flush}
		if f, ok := first[k]; !ok || p.Day.Before(f) {
			first[k] = p.Day
		}
	}
	days := map[key][]float64{}
	for _, p := range picks {
		k := key{p.Room, p.Flush}
		d := int(p.Day.Sub(first[k]).Hours()/24 + 0.5)
		for len(days[k]) <= d {
			days[k] = append(days[k], 0)
		}
		days[k][d] += p.Kg
	}
	var sum []float64
	n := 0
	for _, kg := range days {
		total := 0.0
		for _, v := range kg {
			total += v
		}
		if total == 0 {
			continue
		}
		n++
		for i, v := range kg {
			if i >= len(sum) {
				sum = append(sum, 0)
			}
			sum[i] += v / total
		}
	}
	for i := range sum {
		sum[i] /= float64(n)
	}
	return sum
}

// Day is one picking day of a plan.
type Day struct {
	Flush, Day int // both from 1
	Kg         float64
	Hours      float64 // of picking
	Pickers    int
}

// Plan works out the pickers each day of a crop needs: each flush's kilograms spread by
// the day shares, picked at a rate in kilograms an hour by pickers working a shift of so
// many hours.
func Plan(flushes []float64, shares []float64, rate, shift float64) ([]Day, error) {
	if len(flushes) == 0 {
		return nil, errors.New("give at least one flush")
	}
	if len(shares) == 0 {
		return nil, errors.New("give the share of each picking day")
	}
	if !(rate > 0) || !(shift > 0) || shift > 16 {
		return nil, errors.New("the rate must be above zero and the shift from above zero to 16 hours")
	}
	total := 0.0
	for _, s := range shares {
		if !(s >= 0) {
			return nil, fmt.Errorf("a day's share of %v is not a share", s)
		}
		total += s
	}
	if total == 0 {
		return nil, errors.New("the day shares come to nothing")
	}
	var out []Day
	for f, kg := range flushes {
		if !(kg >= 0) {
			return nil, fmt.Errorf("flush %d: %v kg is not a crop", f+1, kg)
		}
		for d, s := range shares {
			day := Day{Flush: f + 1, Day: d + 1, Kg: kg * s / total}
			day.Hours = day.Kg / rate
			// A small part of a picker left over is picked by the rest working on.
			day.Pickers = int(math.Ceil(day.Hours/shift - 0.05))
			out = append(out, day)
		}
	}
	return out, nil
}

// Peak is the busiest day of a plan.
func Peak(days []Day) Day {
	best := Day{}
	for _, d := range days {
		if d.Pickers > best.Pickers || d.Pickers == best.Pickers && d.Kg > best.Kg {
			best = d
		}
	}
	return best
}

// Crew is the pickers at work on one day of a sheet.
type Crew struct {
	Day     time.Time
	Pickers int
	Kg      float64
	Hours   float64
}

// Crews sums a sheet by day.
func Crews(picks []Pick) []Crew {
	m := map[time.Time]*Crew{}
	who := map[time.Time]map[string]bool{}
	for _, p := range picks {
		c, ok := m[p.Day]
		if !ok {
			c = &Crew{Day: p.Day}
			m[p.Day] = c
			who[p.Day] = map[string]bool{}
		}
		c.Kg += p.Kg
		if !math.IsNaN(p.Hours) {
			c.Hours += p.Hours
		}
		who[p.Day][p.Picker] = true
	}
	out := make([]Crew, 0, len(m))
	for d, c := range m {
		c.Pickers = len(who[d])
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out
}
