package farm

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/craftbyte-dev/casingworks/species"
)

// Problem is something wrong in a record, at a place in it such as fills[3].species.
type Problem struct {
	At, Message string
}

func (p Problem) String() string { return p.At + ": " + p.Message }

// Check lists every problem in a record, in the order the file holds them.
func (f Farm) Check() []Problem {
	var out []Problem
	add := func(at, format string, a ...any) { out = append(out, Problem{at, fmt.Sprintf(format, a...)}) }
	if f.Name == "" {
		add("farm", "the farm has no name")
	}
	if len(f.Rooms) == 0 {
		add("rooms", "the record has no rooms")
	}
	seen := map[string]int{}
	for i, r := range f.Rooms {
		at := fmt.Sprintf("rooms[%d]", i)
		if r.Name == "" {
			add(at+".name", "the room has no name")
		} else if j, dup := seen[r.Name]; dup {
			add(at+".name", "room %q is named again after rooms[%d]", r.Name, j)
		} else {
			seen[r.Name] = i
		}
		if err := r.Shelves().Check(); err != nil {
			add(at, "%v", err)
		}
	}
	for i, x := range f.Fills {
		at := fmt.Sprintf("fills[%d]", i)
		if _, ok := seen[x.Room]; !ok {
			add(at+".room", "there is no room %q", x.Room)
		}
		sp, err := species.Find(x.Species)
		if err != nil {
			add(at+".species", "%v", err)
		}
		filled, err := time.Parse(DateLayout, x.Filled)
		if err != nil {
			add(at+".filled", "%q is not a date like 2025-01-06", x.Filled)
		}
		if !(x.Substrate > 0) || x.Substrate > 1e6 || math.IsInf(x.Substrate, 0) {
			add(at+".substrate_kg", "%v kg is not a fill", x.Substrate)
		}
		for k, p := range x.Picks {
			if !(p >= 0) || p > 1e6 {
				add(fmt.Sprintf("%s.picks_kg[%d]", at, k), "%v kg is not a flush picked", p)
			}
		}
		if err == nil && sp.Key != "" && len(x.Picks) > sp.Flushes+1 {
			add(at+".picks_kg", "%d flushes from %s, which usually gives %d", len(x.Picks), sp.Name, sp.Flushes)
		}
		if x.Emptied != "" {
			emptied, err2 := time.Parse(DateLayout, x.Emptied)
			switch {
			case err2 != nil:
				add(at+".emptied", "%q is not a date like 2025-02-21", x.Emptied)
			case err == nil && !emptied.After(filled):
				add(at+".emptied", "the room was emptied on %s, not after it was filled", x.Emptied)
			}
		}
	}
	out = append(out, f.overlaps()...)
	return out
}

// overlaps finds a room filled again before the crop before was out.
func (f Farm) overlaps() []Problem {
	var out []Problem
	done := map[string]bool{}
	for _, r := range f.Rooms {
		if done[r.Name] {
			continue // a room named twice is a problem of its own
		}
		done[r.Name] = true
		var idx []int
		for i, x := range f.Fills {
			if x.Room == r.Name && !x.FilledOn().IsZero() {
				idx = append(idx, i)
			}
		}
		sort.SliceStable(idx, func(a, b int) bool { return f.Fills[idx[a]].Filled < f.Fills[idx[b]].Filled })
		for k := 1; k < len(idx); k++ {
			before, next := f.Fills[idx[k-1]], f.Fills[idx[k]]
			at := fmt.Sprintf("fills[%d].filled", idx[k])
			switch {
			case before.Emptied == "":
				out = append(out, Problem{at, fmt.Sprintf("room %s is filled again on %s while the crop filled on %s has no day it was emptied",
					r.Name, next.Filled, before.Filled)})
			case !before.EmptiedOn().IsZero() && next.FilledOn().Before(before.EmptiedOn()):
				out = append(out, Problem{at, fmt.Sprintf("room %s is filled on %s, before the crop before was emptied on %s",
					r.Name, next.Filled, before.Emptied)})
			}
		}
	}
	return out
}
