package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
	"github.com/craftbyte-dev/casingworks/svg"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("schedule", command{
		summary: "stagger crops through a farm's rooms and total the pick week by week",
		usage: "casingworks schedule --species S --rooms N --start DATE [--weeks N] [--from STAGE] [--pace P]\n" +
			"       [--substrate W] [--yield KG/T] [--fills] [--svg FILE] [--units us] [--json|--csv|--markdown]",
		run: scheduleCommand,
	})
	examples["schedule"] = `casingworks schedule --species white --rooms 6 --start 2025-04-01 --from "case run" --substrate 32t --weeks 16`
}

// CompostDry is the dry share of compost as filled.
const compostDry = 0.32

// expectedCrop is a fill's crop, kg: the species' middle efficiency over its dry matter.
func expectedCrop(sp species.Species, wet float64) float64 {
	dry := compostDry
	if h, ok := substrate.Habits[sp.Key]; ok {
		dry = 1 - (h.MoistureLow+h.MoistureHigh)/2
	}
	return wet * dry * (sp.EfficiencyLow + sp.EfficiencyHigh) / 2
}

func scheduleCommand(e env, args []string) error {
	fs := flags("schedule")
	name := fs.String("species", "", "the species")
	rooms := fs.Int("rooms", 0, "the rooms in the rotation")
	startText := fs.String("start", "", "the day the first room starts")
	weeks := fs.Int("weeks", 12, "the weeks to plan")
	from := fs.String("from", "", "the stage each crop starts at")
	paceText := fs.String("pace", "usual", "quick, usual or steady")
	sub := fs.String("substrate", "", "the wet compost or substrate in each room, for the crop")
	yield := fs.String("yield", "", "the crop a tonne of substrate gives, such as 330kg/t; from the species if not given")
	showFills := fs.Bool("fills", false, "list the fills room by room instead of the weekly pick")
	drawing := fs.String("svg", "", "draw the rooms' crops as bars into this SVG file")
	out := outputFlags(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	if *name == "" || *rooms == 0 || *startText == "" {
		return usagef("give the --species, the --rooms and the --start")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	start, err := dateOption("start", *startText)
	if err != nil {
		return err
	}
	if *weeks < 1 || *weeks > 260 {
		return usagef("--weeks: %d is not between 1 and 260", *weeks)
	}
	pace, err := crop.PaceNamed(*paceText)
	if err != nil {
		return usagef("--pace: %v", err)
	}
	until := start.AddDate(0, 0, 7**weeks)
	fills, interval, err := crop.Rotate(sp, *from, start, pace, *rooms, until)
	if err != nil {
		return usagef("%v", err)
	}
	perFill := 0.0
	if *sub != "" {
		wet, err := positive("substrate", *sub, units.Mass)
		if err != nil {
			return err
		}
		perFill = expectedCrop(sp, wet)
		if *yield != "" {
			y, err := units.Per(*yield, units.Mass, units.Mass)
			if err != nil || !(y > 0) || y >= 2 {
				return usagef("--yield: %q is not a crop a tonne, such as 330kg/t", *yield)
			}
			perFill = wet * y
		}
	} else if *yield != "" {
		return usagef("--yield needs the --substrate in each room")
	}
	ws := crop.Weekly(fills, perFill, start, until)
	if *drawing != "" {
		doc, err := rotationChart(sp, *rooms, fills).Render()
		if err != nil {
			return err
		}
		if err := writeFile(*drawing, doc); err != nil {
			return err
		}
	}
	if *out.json {
		fd := make([]map[string]any, len(fills))
		for i, f := range fills {
			fd[i] = map[string]any{"room": f.Room, "start": f.Cycle.Start().Format(dateLayout),
				"first_pick": f.Cycle.Flushes()[0].Start.Format(dateLayout), "free": f.Cycle.End().Format(dateLayout)}
		}
		wd := make([]map[string]any, len(ws))
		for i, w := range ws {
			wd[i] = map[string]any{"week": w.Start.Format(dateLayout), "picked_kg": round(w.Picked, 1), "rooms": w.Rooms}
		}
		return writeJSON(e, map[string]any{"species": sp.Key, "interval_days": interval, "crop_per_fill_kg": round(perFill, 1),
			"fills": fd, "weeks": wd})
	}
	var sh sheet
	if *showFills {
		sh.head = []string{"room", "starts", "first pick", "free"}
		for _, f := range fills {
			sh.row(fmt.Sprint(f.Room), f.Cycle.Start().Format(dateLayout), f.Cycle.Flushes()[0].Start.Format(dateLayout),
				f.Cycle.End().Format(dateLayout))
		}
	} else {
		sh.head = []string{"week of", "rooms picking"}
		if perFill > 0 {
			sh.head = append(sh.head, "picked")
		}
		for _, w := range ws {
			cells := []string{w.Start.Format(dateLayout), fmt.Sprint(w.Rooms)}
			if perFill > 0 {
				cells = append(cells, sys.Write(w.Picked, units.Mass, 0))
			}
			sh.row(cells...)
		}
	}
	sh.note("%s in %d rooms, one starting every %s days: %s in %d weeks.", sp.Name, *rooms, number(interval, 0),
		plural(len(fills), "crop"), *weeks)
	if perFill > 0 {
		sh.note("Each crop is reckoned at %s.", sys.Write(perFill, units.Mass, 0))
	}
	return out.write(e, sh)
}

// rotationChart draws each room's crops as bars: growing stages in grey, flushes in green
// and the turnaround in brown.
func rotationChart(sp species.Species, rooms int, fills []crop.Fill) svg.Gantt {
	g := svg.Gantt{Title: fmt.Sprintf("%s in %d rooms", sp.Name, rooms), Rows: make([]svg.Row, rooms)}
	for i := range g.Rows {
		g.Rows[i].Label = fmt.Sprintf("room %d", i+1)
	}
	for _, f := range fills {
		last := len(f.Cycle.Steps) - 1
		for i, s := range f.Cycle.Steps {
			c := "#8c9aa6"
			switch {
			case s.Flush > 0:
				c = "#2e8b57"
			case i == last || (sp.Substrate == species.Compost && i == last-1):
				c = "#a0785a"
			}
			g.Rows[f.Room-1].Bars = append(g.Rows[f.Room-1].Bars, svg.Bar{Label: s.Name, Start: s.Start, End: s.End, Colour: c})
		}
	}
	return g
}
