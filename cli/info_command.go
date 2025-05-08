package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("info", command{
		summary: "sum up a farm record: each room's fills, its crop and what is in it now",
		usage:   "casingworks info FARM.json [--on DATE] [--units us] [--json|--csv|--markdown]",
		run:     infoCommand,
	})
	examples["info"] = `casingworks info examples/hollow-lane.json`
}

// readFarm opens and reads a farm record, naming the file in any error.
func readFarm(path string) (farm.Farm, error) {
	f, err := os.Open(path)
	if err != nil {
		return farm.Farm{}, err
	}
	defer f.Close()
	rec, err := farm.Read(f)
	if err != nil {
		return farm.Farm{}, fmt.Errorf("%s: %w", path, err)
	}
	return rec, nil
}

// lastDay is the latest day a record mentions, the day it was last kept.
func lastDay(rec farm.Farm) time.Time {
	var last time.Time
	for _, x := range rec.Fills {
		for _, t := range []time.Time{x.FilledOn(), x.EmptiedOn()} {
			if t.After(last) {
				last = t
			}
		}
	}
	return last
}

// efficiency is a fill's crop over its dry substrate, NaN for a species not known.
func efficiency(x farm.Fill) (float64, bool) {
	sp, err := species.Find(x.Species)
	if err != nil || !(x.Substrate > 0) {
		return 0, false
	}
	return x.Picked() / (x.Substrate * dryShare(sp)), true
}

func infoCommand(e env, args []string) error {
	fs := flags("info")
	onText := fs.String("on", "", "the day to say what is in each room; the last day the record mentions if not given")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	on := lastDay(rec)
	if *onText != "" {
		if on, err = dateOption("on", *onText); err != nil {
			return err
		}
	}
	rows, total := roomSummaries(rec, on)
	problems := rec.Check()
	if *out.json {
		list := []map[string]any{}
		for _, s := range rows {
			row := map[string]any{"room": s.room.Name, "bed_area_m2": round(s.room.Shelves().BedArea(), 1), "fills": s.fills,
				"picked_kg": round(s.picked, 1)}
			if s.effN > 0 {
				row["efficiency"] = round(s.effSum/float64(s.effN), 4)
			}
			if s.nowSpecies != "" {
				row["now"] = map[string]any{"species": s.nowSpecies, "day": s.nowDay}
			}
			list = append(list, row)
		}
		return writeJSON(e, map[string]any{"farm": rec.Name, "on": on.Format(dateLayout), "rooms": list,
			"fills": len(rec.Fills), "picked_kg": round(total, 1), "problems": len(problems)})
	}
	return out.write(e, infoSheet(rec, rows, total, on, sys, len(problems)))
}

// roomSummary is a room of a record as info sums it up.
type roomSummary struct {
	room           farm.Room
	fills          int
	picked, effSum float64
	effN           int
	now            string
	nowSpecies     string
	nowDay         int
}

// roomSummaries sums up each room of a record as of a day, and the farm's whole crop.
func roomSummaries(rec farm.Farm, on time.Time) ([]roomSummary, float64) {
	var rows []roomSummary
	total := 0.0
	for _, r := range rec.Rooms {
		s := roomSummary{room: r, now: "empty"}
		for _, x := range rec.FillsOf(r.Name) {
			s.fills++
			s.picked += x.Picked()
			if !x.EmptiedOn().IsZero() {
				if eff, ok := efficiency(x); ok {
					s.effSum += eff
					s.effN++
				}
			}
			filled := x.FilledOn()
			if !filled.IsZero() && !filled.After(on) && (x.EmptiedOn().IsZero() || x.EmptiedOn().After(on)) {
				s.nowSpecies, s.nowDay = x.Species, int(on.Sub(filled).Hours()/24)+1
				s.now = fmt.Sprintf("%s, day %d", x.Species, s.nowDay)
			}
		}
		total += s.picked
		rows = append(rows, s)
	}
	return rows, total
}

// infoSheet is the table info writes.
func infoSheet(rec farm.Farm, rows []roomSummary, total float64, on time.Time, sys units.System, problems int) sheet {
	sh := sheet{head: []string{"room", "beds", "fills", "picked", "efficiency", "now"}}
	for _, s := range rows {
		eff := ""
		if s.effN > 0 {
			eff = percent(s.effSum/float64(s.effN), 1)
		}
		sh.row(s.room.Name, sys.Write(s.room.Shelves().BedArea(), units.Area, 0), number(float64(s.fills), 0),
			sys.Tonnage(s.picked, 1), eff, s.now)
	}
	sh.note("%s: %s and %s, %s picked.", rec.Name, plural(len(rec.Rooms), "room"), plural(len(rec.Fills), "fill"),
		sys.Tonnage(total, 1))
	sh.note("Efficiency is over the crops emptied; now is as of %s.", on.Format(dateLayout))
	if problems > 0 {
		sh.note("The record has %s; casingworks lint lists them.", plural(problems, "problem"))
	}
	return sh
}
