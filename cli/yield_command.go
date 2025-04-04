package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("yield", command{
		summary: "judge a crop by its picks: efficiency, crop a tonne and a square metre, and where it is heading",
		usage: "casingworks yield --species S --substrate W --picked KG,KG... [--dry SHARE] [--area A]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: yieldCommand,
	})
	examples["yield"] = `casingworks yield --species white --substrate 32t --picked 4600kg,3100kg --area 336m2`
}

// dryShare is the dry part of a species' substrate as filled.
func dryShare(sp species.Species) float64 {
	if h, ok := substrate.Habits[sp.Key]; ok {
		return 1 - (h.MoistureLow+h.MoistureHigh)/2
	}
	return compostDry
}

func yieldCommand(e env, args []string) error {
	fs := flags("yield")
	name := fs.String("species", "", "the species")
	sub := fs.String("substrate", "", "the wet compost or substrate filled")
	picked := fs.String("picked", "", "each flush's pick so far, in order, such as 4600kg,3100kg")
	dryText := fs.String("dry", "", "the substrate's dry share as filled; the species' usual if not given")
	area := fs.String("area", "", "the bed area, for the crop a square metre")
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
	if *name == "" || *sub == "" || *picked == "" {
		return usagef("give the --species, the --substrate and the --picked flushes")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	wet, err := positive("substrate", *sub, units.Mass)
	if err != nil {
		return err
	}
	dry := dryShare(sp)
	if *dryText != "" {
		if dry, err = share("dry", *dryText); err != nil {
			return err
		}
	}
	var picks []float64
	for i, p := range strings.Split(*picked, ",") {
		kg, err := units.Parse(strings.TrimSpace(p), units.Mass)
		if err != nil {
			return usagef("--picked flush %d: %v", i+1, err)
		}
		picks = append(picks, kg)
	}
	y, err := crop.Assess(sp, wet, dry, picks)
	if err != nil {
		return usagef("%v", err)
	}
	bed := 0.0
	if *area != "" {
		if bed, err = positive("area", *area, units.Area); err != nil {
			return err
		}
	}
	findings := []string{}
	if y.ProjectedEfficiency < sp.EfficiencyLow {
		verb := "points to"
		if y.Done(sp) {
			verb = "came to"
		}
		findings = append(findings, fmt.Sprintf("the crop %s an efficiency of %s, under the %s %s usually gives",
			verb, percent(y.ProjectedEfficiency, 0), percent(sp.EfficiencyLow, 0), sp.Name))
	}
	if *out.json {
		doc := map[string]any{
			"species": sp.Key, "picked_kg": round(y.Picked, 1), "flushes": y.Flushes, "done": y.Done(sp),
			"efficiency": round(y.Efficiency, 4), "per_tonne_kg": round(y.PerTonne, 1), "projected_kg": round(y.Projected, 1),
			"projected_efficiency": round(y.ProjectedEfficiency, 4), "findings": findings,
		}
		if bed > 0 {
			doc["per_m2_kg"] = round(y.Picked/bed, 2)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"measure", "so far", "whole crop"}}
		sh.row("crop", sys.Write(y.Picked, units.Mass, 0), sys.Write(y.Projected, units.Mass, 0))
		sh.row("efficiency", percent(y.Efficiency, 1), percent(y.ProjectedEfficiency, 1))
		sh.row("a tonne", sys.PerTonne(y.PerTonne, 0), sys.PerTonne(y.Projected/wet*1000, 0))
		if bed > 0 {
			sh.row("a square metre", sys.PerArea(y.Picked/bed, 1), sys.PerArea(y.Projected/bed, 1))
		}
		if y.Done(sp) {
			sh.note("All %s of %s are in.", flushWord(sp.Flushes), sp.Name)
		} else {
			sh.note("%s of %s in; the whole crop is projected from %s's usual flush shares.",
				capital(flushWord(y.Flushes)), number(float64(sp.Flushes), 0), sp.Name)
		}
		sh.note("%s usually gives %s to %s.", sp.Name, percent(sp.EfficiencyLow, 0), percent(sp.EfficiencyHigh, 0))
		for _, f := range findings {
			sh.note("Check: %s.", f)
		}
		if err := out.write(e, sh); err != nil {
			return err
		}
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}
