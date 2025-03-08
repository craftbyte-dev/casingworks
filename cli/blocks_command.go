package cli

import (
	"fmt"
	"strconv"

	"github.com/craftbyte-dev/casingworks/heat"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("blocks", command{
		summary: "make up a batch of sterilised blocks and what they should crop",
		usage: "casingworks blocks --species S [--bags N] [--wet W] [--moisture M] [--supplement S]\n" +
			"       [--base KEY] [--with KEY] [--gypsum G] [--units us] [--json|--csv|--markdown]",
		run: blocksCommand,
	})
	examples["blocks"] = `casingworks blocks --species shiitake --bags 1200 --wet 2.5kg --supplement 18%`
	register("sterilise", command{
		summary: "sum the F0 an autoclave run gave the core of its blocks",
		usage:   "casingworks sterilise [--series bed|air] [--target F0] [--units us] [--json] <autoclave.csv>",
		run:     steriliseCommand,
	})
	examples["sterilise"] = `casingworks sterilise --target 45min examples/autoclave-run.csv`
}

func blocksCommand(e env, args []string) error {
	fs := flags("blocks")
	name := fs.String("species", "", "the species the blocks are for")
	bags := fs.Int("bags", 1, "the blocks in the batch")
	wet := fs.String("wet", "2.5kg", "a block's weight filled")
	moisture := fs.String("moisture", "", "the block's water share; the middle of the species' band if not given")
	supplement := fs.String("supplement", "", "the supplement's share of the dry matter; the middle of the band if not given")
	base := fs.String("base", "hardwood", "the base material")
	with := fs.String("with", "bran", "the supplement")
	gypsum := fs.String("gypsum", "1%", "gypsum's share of the dry matter")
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
	if *name == "" {
		return usagef("give the --species")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	habit, ok := substrate.Habits[sp.Key]
	if !ok {
		return usagef("--species: %s grows on compost; see casingworks compost", sp.Name)
	}
	if *bags < 1 || *bags > 1000000 {
		return usagef("--bags: %d is not a batch", *bags)
	}
	r := substrate.Recipe{Moisture: (habit.MoistureLow + habit.MoistureHigh) / 2,
		Share: (habit.SupplementLow + habit.SupplementHigh) / 2}
	if r.Wet, err = positive("wet", *wet, units.Mass); err != nil {
		return err
	}
	if *moisture != "" {
		if r.Moisture, err = share("moisture", *moisture); err != nil {
			return err
		}
	}
	if *supplement != "" {
		if r.Share, err = share("supplement", *supplement); err != nil {
			return err
		}
	}
	if r.Gypsum, err = share("gypsum", *gypsum); err != nil {
		return err
	}
	if r.Base, err = substrate.FindMaterial(*base); err != nil {
		return usagef("--base: %v", err)
	}
	if r.Supplement, err = substrate.FindMaterial(*with); err != nil {
		return usagef("--with: %v", err)
	}
	b, err := substrate.Make(r)
	if err != nil {
		return usagef("%v", err)
	}
	n := float64(*bags)
	low, high := substrate.Crop(b.Dry*n, sp)
	findings := append([]string{}, substrate.Check(r, sp)...)
	if *out.json {
		if err := writeJSON(e, map[string]any{
			"species": sp.Key, "bags": *bags, "wet_kg": r.Wet, "moisture": round(r.Moisture, 4),
			"supplement": round(r.Share, 4), "dry_kg_each": round(b.Dry, 4),
			"each_kg": map[string]float64{r.Base.Key: round(b.Base, 4), r.Supplement.Key: round(b.Supplement, 4),
				"gypsum": round(b.GypsumWeight, 4), "water": round(b.Water, 4)},
			"crop_kg": []float64{round(low, 1), round(high, 1)}, "findings": findings,
		}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"material", "a block", "the batch"}}
		add := func(name string, kg float64) { sh.row(name, sys.Write(kg, units.Mass, 3), sys.Tonnage(kg*n, 2)) }
		add(r.Base.Name, b.Base)
		add(r.Supplement.Name, b.Supplement)
		if b.GypsumWeight > 0 {
			add("gypsum", b.GypsumWeight)
		}
		add("water", b.Water)
		sh.note("%s %s blocks of %s at %s moisture, %s %s in the dry matter.", strconv.Itoa(*bags), sp.Name,
			sys.Write(r.Wet, units.Mass, 2), percent(r.Moisture, 1), percent(r.Share, 1), r.Supplement.Name)
		sh.note("Dry matter %s a block; the batch should crop %s to %s over %s.", sys.Write(b.Dry, units.Mass, 2),
			sys.Tonnage(low, 2), sys.Tonnage(high, 2), flushWord(sp.Flushes))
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

func flushWord(n int) string {
	if n == 1 {
		return "one flush"
	}
	return strconv.Itoa(n) + " flushes"
}

func steriliseCommand(e env, args []string) error {
	fs := flags("sterilise")
	series := fs.String("series", "", "the column to judge by: bed (a probe in a block) or air (the chamber)")
	target := fs.String("target", "60min", "the F0 the core must reach")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	if *out.csv || *out.markdown {
		return usagef("sterilise writes a summary; use --json for figures")
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one autoclave log")
	}
	rule := heat.Sterilise
	if rule.Target, err = positive("target", *target, units.Duration); err != nil {
		return err
	}
	l, err := readLog(words[0])
	if err != nil {
		return err
	}
	col, err := pickSeries(l, *series)
	if err != nil {
		return err
	}
	res, err := heat.Sum(rule, l.Times, l.Series[col])
	if err != nil {
		return fmt.Errorf("%s: %w", words[0], err)
	}
	where := "the block core"
	if col != "bed" {
		where = "the chamber"
	}
	var findings []string
	if !res.Met() {
		findings = append(findings, fmt.Sprintf("an F0 of %s min at %s is short of %s min", number(res.Equivalent*60, 1), where, number(rule.Target*60, 0)))
	}
	if res.Gaps > 0.25 {
		findings = append(findings, fmt.Sprintf("%s min of readings are missing", number(res.Gaps*60, 0)))
	}
	if *out.json {
		doc := map[string]any{
			"series": col, "f0_min": round(res.Equivalent*60, 1), "target_min": round(rule.Target*60, 1),
			"met": res.Met(), "peak": temp(sys, res.Peak), "above_ref_min": round(res.Above*60, 1),
			"findings": append([]string{}, findings...), "temperature_unit": sys.Temperature,
		}
		if res.Met() {
			doc["reached_at"] = res.Reached.Format(timeLayout)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		w := e.stdout
		fmt.Fprintf(w, "Autoclave log %s, %s h at %s.\n", words[0], number(l.Span().Hours(), 1), where)
		fmt.Fprintf(w, "Peak %s; %s min at or above %s.\n", sys.Write(res.Peak, units.Temperature, 1),
			number(res.Above*60, 0), sys.Write(heat.Sterilise.Ref, units.Temperature, 1))
		fmt.Fprintf(w, "F0 %s min against a target of %s min", number(res.Equivalent*60, 1), number(rule.Target*60, 0))
		if res.Met() {
			fmt.Fprintf(w, ", reached at %s.\n", res.Reached.Format(timeLayout))
		} else {
			fmt.Fprintln(w, ", not reached.")
		}
		for _, f := range findings {
			fmt.Fprintf(w, "Check: %s.\n", f)
		}
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}
