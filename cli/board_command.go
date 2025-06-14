package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/svg"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("board", command{
		summary: "show how full each room of a farm has been kept and draw its crops on a board",
		usage: "casingworks board FARM.json [--idle DAYS] [--from DATE] [--to DATE] [--svg FILE]\n" +
			"       [--json|--csv|--markdown]",
		run: boardCommand,
	})
	examples["board"] = `casingworks board --from 2025-03-01 examples/hollow-lane.json`
}

// speciesColours tells the crops apart on the board, in the order species.Keys gives.
var speciesColours = []string{"#2e8b57", "#a0785a", "#4682b4", "#b8860b", "#8b4789", "#cd5c5c", "#5f9ea0", "#708090"}

func boardCommand(e env, args []string) error {
	fs := flags("board")
	idleText := fs.String("idle", "10d", "a room empty longer than this between two crops is a finding")
	fromText := fs.String("from", "", "the first day to count; the first fill if not given")
	toText := fs.String("to", "", "the last day to count; the last day the record mentions if not given")
	drawing := fs.String("svg", "", "draw each room's crops as bars into this SVG file")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	idle, err := positive("idle", *idleText, units.Duration)
	if err != nil {
		return err
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	from, to := rec.First(), lastDay(rec)
	if *fromText != "" {
		if from, err = dateOption("from", *fromText); err != nil {
			return err
		}
	}
	if *toText != "" {
		if to, err = dateOption("to", *toText); err != nil {
			return err
		}
	}
	if from.IsZero() {
		return fmt.Errorf("%s holds no fill to put on a board", words[0])
	}
	if !to.After(from) {
		return usagef("--to must come after --from")
	}
	uses := rec.Usage(from, to)
	if *drawing != "" {
		doc, err := boardChart(rec, from, to).Render()
		if err != nil {
			return err
		}
		if err := writeFile(*drawing, doc); err != nil {
			return err
		}
	}
	findings, share := boardFindings(uses, idle)
	if *out.json {
		rooms := make([]map[string]any, len(uses))
		for i, u := range uses {
			gaps := []int{}
			for _, g := range u.Gaps {
				gaps = append(gaps, g.Days())
			}
			rooms[i] = map[string]any{"room": u.Room, "crops": u.Crops, "full_days": u.Full, "empty_days": u.Empty,
				"occupied": round(u.Occupied(), 4), "turnarounds_days": gaps}
		}
		if err := writeJSON(e, map[string]any{"from": from.Format(dateLayout), "to": to.Format(dateLayout),
			"occupied": round(share, 4), "rooms": rooms, "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := boardSheet(uses, from, to, share, findings)
		if err := out.write(e, sh); err != nil {
			return err
		}
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}

// boardFindings finds each turnaround longer than idle hours, and the share of the days
// the rooms held a crop.
func boardFindings(uses []farm.Use, idle float64) ([]string, float64) {
	limit := int(idle/24 + 0.5)
	findings := []string{}
	full, all := 0, 0
	for _, u := range uses {
		full += u.Full
		all += u.Full + u.Empty
		for _, g := range u.Gaps {
			if g.Days() > limit {
				findings = append(findings, fmt.Sprintf("room %s stood empty %s from %s", u.Room, plural(g.Days(), "day"),
					g.From.Format(dateLayout)))
			}
		}
	}
	if all == 0 {
		return findings, 0
	}
	return findings, float64(full) / float64(all)
}

// boardSheet is the table board writes.
func boardSheet(uses []farm.Use, from, to time.Time, share float64, findings []string) sheet {
	sh := sheet{head: []string{"room", "crops", "days full", "days empty", "occupied", "longest turnaround"}}
	for _, u := range uses {
		longest := ""
		if g, ok := u.Longest(); ok {
			longest = plural(g.Days(), "day")
		}
		sh.row(u.Room, number(float64(u.Crops), 0), number(float64(u.Full), 0), number(float64(u.Empty), 0),
			percent(u.Occupied(), 1), longest)
	}
	sh.note("From %s to %s the rooms held a crop %s of the time.", from.Format(dateLayout), to.Format(dateLayout),
		percent(share, 1))
	for _, f := range findings {
		sh.note("Check: %s.", f)
	}
	return sh
}

// boardChart draws each room's crops as bars coloured by species, a crop still in running
// to the last day.
func boardChart(rec farm.Farm, from, to time.Time) svg.Gantt {
	colour := map[string]string{}
	for i, k := range species.Keys() {
		colour[k] = speciesColours[i%len(speciesColours)]
	}
	g := svg.Gantt{Title: rec.Name}
	for _, r := range rec.Rooms {
		row := svg.Row{Label: "room " + r.Name}
		for _, x := range rec.FillsOf(r.Name) {
			start, end := x.FilledOn(), x.EmptiedOn()
			if start.IsZero() || start.After(to) {
				continue
			}
			if end.IsZero() || end.After(to) {
				end = to
			}
			if start.Before(from) {
				start = from
			}
			if end.Before(start) {
				continue
			}
			c, ok := colour[x.Species]
			if !ok {
				c = "#999999"
			}
			row.Bars = append(row.Bars, svg.Bar{Label: x.Species, Start: start, End: end, Colour: c})
		}
		g.Rows = append(g.Rows, row)
	}
	return g
}
