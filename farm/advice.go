package farm

import (
	"fmt"
	"sort"
	"time"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
)

// Density is the compost density the record's fills are taken at, kg a cubic metre.
const Density = 450.0

// Turnaround is the least days between emptying a room and filling it again: the
// cook-out, the emptying and the clean.
const Turnaround = crop.CookOutDays + crop.EmptyDays + crop.CleanDays

// Advise lists what in a sound record looks wrong for the crop without being an error:
// rooms that will cost a crop, crops that came in short, rooms turned round too fast and
// crops left in the record long after they must have ended. The day is the one the
// record was last kept, for the crops still in.
func (f Farm) Advise(on time.Time) []Problem {
	var out []Problem
	add := func(at, format string, a ...any) { out = append(out, Problem{at, fmt.Sprintf(format, a...)}) }
	for i, x := range f.Fills {
		where := fmt.Sprintf("fills[%d]", i)
		r, ok := f.Room(x.Room)
		sp, err := species.Find(x.Species)
		if !ok || err != nil || x.FilledOn().IsZero() || !(x.Substrate > 0) {
			continue // a problem Check reports
		}
		if sp.Substrate == species.Compost && r.Shelves().Check() == nil && r.Shelves().BedArea() > 0 {
			fill, err := r.Shelves().Filled(x.Substrate/r.Shelves().BedArea(), Density)
			if err != nil {
				add(where+".substrate_kg", "%v", err)
			} else {
				for _, msg := range r.Shelves().Findings(fill) {
					add(where, "room %s: %s", r.Name, msg)
				}
			}
		}
		done := !x.EmptiedOn().IsZero()
		if done {
			if eff := x.Picked() / (x.Substrate * substrate.DryShare(sp)); eff < sp.EfficiencyLow {
				add(where+".picks_kg", "the crop came to an efficiency of %.0f%%, under the %.0f%% %s usually gives",
					eff*100, sp.EfficiencyLow*100, sp.Name)
			}
		}
		if !done && !on.IsZero() {
			_, high := sp.CycleDays()
			if days := on.Sub(x.FilledOn()).Hours() / 24; days > high+14 {
				add(where+".emptied", "the crop has been in %.0f days by %s, past the %.0f %s takes; was it emptied?",
					days, on.Format(DateLayout), high, sp.Name)
			}
		}
	}
	// Rooms turned round too fast, in the order the rooms are listed.
	seen := map[string]bool{}
	for _, r := range f.Rooms {
		if seen[r.Name] {
			continue
		}
		seen[r.Name] = true
		var idx []int
		for i, x := range f.Fills {
			if x.Room == r.Name && !x.FilledOn().IsZero() {
				idx = append(idx, i)
			}
		}
		sort.SliceStable(idx, func(a, b int) bool { return f.Fills[idx[a]].Filled < f.Fills[idx[b]].Filled })
		for k := 1; k < len(idx); k++ {
			before, next := f.Fills[idx[k-1]], f.Fills[idx[k]]
			if before.EmptiedOn().IsZero() {
				continue
			}
			gap := next.FilledOn().Sub(before.EmptiedOn()).Hours() / 24
			if gap >= 0 && gap < Turnaround {
				add(fmt.Sprintf("fills[%d].filled", idx[k]), "room %s is filled %.0f days after it was emptied, short of the %.0f to cook out, empty and clean it",
					r.Name, gap, Turnaround)
			}
		}
	}
	return out
}
