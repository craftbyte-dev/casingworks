package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("forecast", command{
		summary: "forecast each flush of one fill: when it is picked and how much it gives",
		usage: "casingworks forecast --species S --start DATE --substrate W [--from STAGE] [--pace P] [--area A]\n" +
			"       [--yield KG/T] [--units us] [--json|--csv|--markdown]",
		run: forecastCommand,
	})
	examples["forecast"] = `casingworks forecast --species white --start 2025-04-01 --from "case run" --substrate 32t --area 336m2`
}

func forecastCommand(e env, args []string) error {
	fs := flags("forecast")
	name := fs.String("species", "", "the species")
	startText := fs.String("start", "", "the day the crop starts")
	from := fs.String("from", "", "the stage the crop starts at")
	paceText := fs.String("pace", "usual", "quick, usual or steady")
	sub := fs.String("substrate", "", "the wet compost or substrate filled")
	area := fs.String("area", "", "the bed area, for the crop a square metre")
	yield := fs.String("yield", "", "the crop a tonne of substrate gives, such as 330kg/t; from the species if not given")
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
	if *name == "" || *startText == "" || *sub == "" {
		return usagef("give the --species, the --start and the --substrate")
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
	wet, err := positive("substrate", *sub, units.Mass)
	if err != nil {
		return err
	}
	total := crop.Expected(sp, wet)
	if *yield != "" {
		y, err := units.Per(*yield, units.Mass, units.Mass)
		if err != nil || !(y > 0) || y >= 2 {
			return usagef("--yield: %q is not a crop a tonne, such as 330kg/t", *yield)
		}
		total = wet * y
	}
	bed := 0.0
	if *area != "" {
		if bed, err = positive("area", *area, units.Area); err != nil {
			return err
		}
	}
	c, err := crop.Plan(sp, *from, start, pace)
	if err != nil {
		return usagef("--from: %v", err)
	}
	shares := crop.Shares(sp)
	flushes := c.Flushes()
	if *out.json {
		fd := make([]map[string]any, len(flushes))
		for i, f := range flushes {
			kg := total * shares[f.Flush-1]
			fd[i] = map[string]any{"flush": f.Flush, "start": f.Start.Format(dateLayout), "end": f.End.Format(dateLayout),
				"kg": round(kg, 1), "kg_per_day": round(kg/f.Days(), 1)}
			if bed > 0 {
				fd[i]["kg_per_m2"] = round(kg/bed, 2)
			}
		}
		return writeJSON(e, map[string]any{"species": sp.Key, "crop_kg": round(total, 1), "per_tonne_kg": round(total/wet*1000, 1),
			"flushes": fd})
	}
	head := []string{"flush", "from", "to", "crop", "a day"}
	if bed > 0 {
		head = append(head, "a square metre")
	}
	sh := sheet{head: head}
	busiest, peak := 0.0, ""
	for _, f := range flushes {
		kg := total * shares[f.Flush-1]
		cells := []string{fmt.Sprint(f.Flush), f.Start.Format(dateLayout), f.End.Format(dateLayout),
			sys.Write(kg, units.Mass, 0), sys.Write(kg/f.Days(), units.Mass, 0)}
		if bed > 0 {
			cells = append(cells, sys.PerArea(kg/bed, 1))
		}
		sh.row(cells...)
		if kg/f.Days() > busiest {
			busiest, peak = kg/f.Days(), f.Start.Format(dateLayout)
		}
	}
	sh.note("%s from %s of substrate: %s, %s.", sp.Name, sys.Tonnage(wet, 1), sys.Write(total, units.Mass, 0),
		sys.PerTonne(total/wet*1000, 0))
	if bed > 0 {
		sh.note("That is %s over %s of bed.", sys.PerArea(total/bed, 1), sys.Write(bed, units.Area, 0))
	}
	sh.note("The busiest picking starts %s at %s a day.", peak, sys.Write(busiest, units.Mass, 0))
	return out.write(e, sh)
}
