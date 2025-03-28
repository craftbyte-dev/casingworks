package crop

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/craftbyte-dev/casingworks/species"
)

// Shares is the part of a crop each flush gives. Compost gives about half its crop in the
// first flush, a third in the second and the rest in the third; blocks fall away by
// about a third each flush.
func Shares(s species.Species) []float64 {
	if s.Flushes <= 0 {
		return nil
	}
	out := make([]float64, s.Flushes)
	if s.Substrate == species.Compost && s.Flushes == 3 {
		return []float64{0.5, 1.0 / 3, 1.0 / 6}
	}
	total, w := 0.0, 1.0
	for i := range out {
		out[i] = w
		total += w
		w *= 0.6
	}
	for i := range out {
		out[i] /= total
	}
	return out
}

// Fill is one crop in one room of a rotation.
type Fill struct {
	Room  int
	Cycle Cycle
}

// Rotate staggers crops through rooms so that one starts every interval, each room
// starting again the day it is free, until a time. The interval is the crop's days over
// the rooms, rounded up to whole days so fills fall on the same hour.
func Rotate(s species.Species, from string, start time.Time, pace Pace, rooms int, until time.Time) ([]Fill, float64, error) {
	if rooms < 1 || rooms > 200 {
		return nil, 0, fmt.Errorf("%d rooms is not a farm", rooms)
	}
	if !until.After(start) {
		return nil, 0, fmt.Errorf("the rotation must end after it starts")
	}
	if until.Sub(start) > 5*366*24*time.Hour {
		return nil, 0, fmt.Errorf("a rotation is planned five years ahead at most")
	}
	first, err := Plan(s, from, start, pace)
	if err != nil {
		return nil, 0, err
	}
	interval := math.Ceil(first.Days() / float64(rooms))
	var out []Fill
	for r := 0; r < rooms; r++ {
		at := start.Add(days(interval * float64(r)))
		for at.Before(until) {
			c, err := Plan(s, from, at, pace)
			if err != nil {
				return nil, 0, err
			}
			out = append(out, Fill{Room: r + 1, Cycle: c})
			// the room starts again when it is free, held to the rotation's step
			at = at.Add(days(interval * float64(rooms)))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Cycle.Start().Before(out[j].Cycle.Start()) })
	return out, interval, nil
}

// Week is the crop picked in a week of a rotation.
type Week struct {
	Start  time.Time
	Picked float64 // kg
	Rooms  int     // rooms picking at some point in the week
}

// Weekly spreads each fill's crop, kg, over its flushes by share and each flush evenly
// over its days, and sums it by weeks starting on the day the rotation starts.
func Weekly(fills []Fill, crop float64, start, until time.Time) []Week {
	n := int(math.Ceil(until.Sub(start).Hours() / (24 * 7)))
	weeks := make([]Week, n)
	picking := make([]map[int]bool, n)
	for i := range weeks {
		weeks[i].Start = start.Add(time.Duration(i) * 7 * 24 * time.Hour)
		picking[i] = map[int]bool{}
	}
	for _, f := range fills {
		shares := Shares(f.Cycle.Species)
		for _, step := range f.Cycle.Flushes() {
			kg := crop * shares[step.Flush-1]
			total := step.End.Sub(step.Start)
			for t := step.Start; t.Before(step.End); {
				w := int(t.Sub(start) / (7 * 24 * time.Hour))
				next := start.Add(time.Duration(w+1) * 7 * 24 * time.Hour)
				if next.After(step.End) {
					next = step.End
				}
				if w >= 0 && w < n && t.Before(until) {
					weeks[w].Picked += kg * float64(next.Sub(t)) / float64(total)
					picking[w][f.Room] = true
				}
				t = next
			}
		}
	}
	for i := range weeks {
		weeks[i].Rooms = len(picking[i])
	}
	return weeks
}
