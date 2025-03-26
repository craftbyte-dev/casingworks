package cli

import (
	"time"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
)

func init() {
	register("cycle", command{
		summary: "date a crop's stages and flushes from the day it is spawned or filled",
		usage:   "casingworks cycle --species S --start DATE [--from STAGE] [--pace quick|usual|steady] [--json|--csv|--markdown]",
		run:     cycleCommand,
	})
	examples["cycle"] = `casingworks cycle --species white --start 2025-04-01 --from "case run"`
}

const dateLayout = "2006-01-02"

// dateOption reads a date or a date and time.
func dateOption(flag, text string) (time.Time, error) {
	for _, l := range []string{dateLayout, timeLayout, "2006-01-02T15:04"} {
		if t, err := time.Parse(l, text); err == nil {
			return t, nil
		}
	}
	return time.Time{}, usagef("--%s: %q is not a date like 2025-04-01", flag, text)
}

func cycleCommand(e env, args []string) error {
	fs := flags("cycle")
	name := fs.String("species", "", "the species")
	startText := fs.String("start", "", "the day the crop starts")
	from := fs.String("from", "", "the stage the crop starts at; filled spawn-run compost starts at the case run")
	paceText := fs.String("pace", "usual", "where in each stage's usual span to plan: quick, usual or steady")
	out := outputFlags(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	if *name == "" || *startText == "" {
		return usagef("give the --species and the --start")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	start, err := dateOption("start", *startText)
	if err != nil {
		return err
	}
	pace, err := crop.PaceNamed(*paceText)
	if err != nil {
		return usagef("--pace: %v", err)
	}
	c, err := crop.Plan(sp, *from, start, pace)
	if err != nil {
		return usagef("--from: %v", err)
	}
	if *out.json {
		steps := make([]map[string]any, len(c.Steps))
		for i, s := range c.Steps {
			steps[i] = map[string]any{"step": s.Name, "start": s.Start.Format(timeLayout), "end": s.End.Format(timeLayout),
				"days": round(s.Days(), 2), "flush": s.Flush}
		}
		return writeJSON(e, map[string]any{"species": sp.Key, "start": c.Start().Format(timeLayout),
			"end": c.End().Format(timeLayout), "days": round(c.Days(), 2), "steps": steps})
	}
	sh := sheet{head: []string{"step", "from", "to", "days"}}
	for _, s := range c.Steps {
		sh.row(s.Name, s.Start.Format(timeLayout), s.End.Format(timeLayout), number(s.Days(), 1))
	}
	f := c.Flushes()
	sh.note("%s from %s, %s days until the room is free on %s.", sp.Name, c.Start().Format(dateLayout),
		number(c.Days(), 1), c.End().Format(dateLayout))
	sh.note("Picking from %s to %s over %s.", f[0].Start.Format(dateLayout), f[len(f)-1].End.Format(dateLayout), flushWord(len(f)))
	return out.write(e, sh)
}
