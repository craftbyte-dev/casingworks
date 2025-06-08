package farm

import (
	"sort"
	"time"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
)

// Gap is a stretch a room stood empty between two of its crops.
type Gap struct {
	From, To time.Time
}

// Days is the gap's length in whole days.
func (g Gap) Days() int { return days(g.From, g.To) }

// Use is how one room was used over a stretch of the record.
type Use struct {
	Room  string
	Crops int
	// Full and Empty are the days the room held a crop and the days it held none.
	Full, Empty int
	// Gaps are the turnarounds between crops, in order. The days before the first crop and
	// after the last count as empty but are not gaps.
	Gaps []Gap
	// Spans are the stretches the room was full, in order, run together where crops touch.
	Spans []Gap
}

// Occupied is the share of the days the room held a crop.
func (u Use) Occupied() float64 {
	if u.Full+u.Empty == 0 {
		return 0
	}
	return float64(u.Full) / float64(u.Full+u.Empty)
}

// Longest is the room's longest turnaround, and false for a room that had fewer than two
// crops.
func (u Use) Longest() (Gap, bool) {
	if len(u.Gaps) == 0 {
		return Gap{}, false
	}
	best := u.Gaps[0]
	for _, g := range u.Gaps[1:] {
		if g.Days() > best.Days() {
			best = g
		}
	}
	return best, true
}

// Usage reckons each room's use from one day to another. A crop still in counts as full
// to the last day, and a fill whose date cannot be read is left out, as Check reports it.
func (f Farm) Usage(from, to time.Time) []Use {
	var out []Use
	for _, r := range f.Rooms {
		u := Use{Room: r.Name}
		var spans []Gap
		for _, x := range f.FillsOf(r.Name) {
			start, end := x.FilledOn(), x.EmptiedOn()
			if start.IsZero() {
				continue
			}
			if end.IsZero() || end.After(to) {
				end = to
			}
			if start.Before(from) {
				start = from
			}
			if !end.After(start) {
				continue
			}
			u.Crops++
			spans = append(spans, Gap{From: start, To: end})
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i].From.Before(spans[j].From) })
		for _, s := range spans {
			if n := len(u.Spans); n > 0 && !s.From.After(u.Spans[n-1].To) {
				if s.To.After(u.Spans[n-1].To) {
					u.Spans[n-1].To = s.To
				}
				continue
			}
			if n := len(u.Spans); n > 0 {
				u.Gaps = append(u.Gaps, Gap{From: u.Spans[n-1].To, To: s.From})
			}
			u.Spans = append(u.Spans, s)
		}
		for _, s := range u.Spans {
			u.Full += s.Days()
		}
		u.Empty = days(from, to) - u.Full
		out = append(out, u)
	}
	return out
}

// First is the earliest day a fill went in, and the zero time for a record with none.
func (f Farm) First() time.Time {
	var first time.Time
	for _, x := range f.Fills {
		if t := x.FilledOn(); !t.IsZero() && (first.IsZero() || t.Before(first)) {
			first = t
		}
	}
	return first
}

func days(from, to time.Time) int {
	return int(to.Sub(from).Hours()/24 + 0.5)
}

// Holding is the fill a room held on a day, and false where the record has none: the day
// is on or after its filling and before its emptying, or it is not yet emptied.
func (f Farm) Holding(room string, on time.Time) (Fill, bool) {
	for _, x := range f.FillsOf(room) {
		filled, emptied := x.FilledOn(), x.EmptiedOn()
		if filled.IsZero() || on.Before(filled) {
			continue
		}
		if emptied.IsZero() || on.Before(emptied) {
			return x, true
		}
	}
	return Fill{}, false
}

// FirstPick is the soonest a fill can be picked: its species' first flush at the quickest
// pace from the day it was filled. False for a fill whose species or day is not known.
func (x Fill) FirstPick() (time.Time, bool) {
	sp, err := species.Find(x.Species)
	if err != nil || x.FilledOn().IsZero() {
		return time.Time{}, false
	}
	c, err := crop.Plan(sp, "", x.FilledOn(), crop.Quick)
	if err != nil || len(c.Flushes()) == 0 {
		return time.Time{}, false
	}
	return c.Flushes()[0].Start, true
}
