package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/store"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("dry", command{
		summary: "dry a crop on trays: the dried weight, the water driven off, the heat it burns and the hours a load takes",
		usage: "casingworks dry --fresh W [--species S | --moisture SHARE] [--target SHARE] [--air T] [--slice MM]\n" +
			"       [--trays AREA --load KG/M2] [--efficiency SHARE] [--units us] [--json|--csv|--markdown]",
		run: dryCommand,
	})
	examples["dry"] = `casingworks dry --fresh 600kg --species shiitake --air 55C --slice 6mm --trays 24m2`
}

func dryCommand(e env, args []string) error {
	fs := flags("dry")
	freshText := fs.String("fresh", "", "the fresh crop to dry")
	name := fs.String("species", "", "the mushroom, for its moisture as picked")
	moistureText := fs.String("moisture", "", "the fresh crop's water over its weight; the species' if not given")
	targetText := fs.String("target", "10%", "the dried crop's water over its weight")
	airText := fs.String("air", "50C", "the drying air")
	sliceText := fs.String("slice", "5mm", "how thick the slices are")
	traysText := fs.String("trays", "12m2", "the drier's tray area")
	loadText := fs.String("load", "8", "fresh kilograms a square metre of tray")
	effText := fs.String("efficiency", "45%", "of the heat burned, the share that takes water off")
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
	if *freshText == "" {
		return usagef("give the --fresh crop")
	}
	var spec store.DryingSpec
	if spec.Fresh, err = positive("fresh", *freshText, units.Mass); err != nil {
		return err
	}
	label := "the crop"
	switch {
	case *moistureText != "":
		if spec.Moisture, err = share("moisture", *moistureText); err != nil {
			return err
		}
	case *name != "":
		sp, err := species.Find(*name)
		if err != nil {
			return usagef("--species: %v", err)
		}
		spec.Moisture, label = store.Crops[sp.Key].Moisture, sp.Name
	default:
		return usagef("give the --species or its --moisture")
	}
	if spec.Target, err = share("target", *targetText); err != nil {
		return err
	}
	if spec.Air, err = quantity("air", *airText, units.Temperature); err != nil {
		return err
	}
	if spec.Slice, err = positive("slice", *sliceText, units.Length); err != nil {
		return err
	}
	if spec.TrayArea, err = positive("trays", *traysText, units.Area); err != nil {
		return err
	}
	if spec.Load, err = numberOption("load", *loadText); err != nil {
		return err
	}
	if spec.Efficiency, err = share("efficiency", *effText); err != nil {
		return err
	}
	d, err := store.Dry(spec)
	if err != nil {
		return usagef("%v", err)
	}
	findings := []string{}
	if spec.Air > store.Scorches {
		findings = append(findings, fmt.Sprintf("air at %s darkens the caps and hardens them outside; keep it to %s",
			sys.Write(spec.Air, units.Temperature, 0), sys.Write(store.Scorches, units.Temperature, 0)))
	}
	if spec.Target > store.KeepsDry {
		findings = append(findings, fmt.Sprintf("dried to %s the crop will mould in store; take it to %s or under",
			percent(spec.Target, 0), percent(store.KeepsDry, 0)))
	}
	if *out.json {
		if err := writeJSON(e, map[string]any{"fresh_kg": round(spec.Fresh, 1), "moisture": round(spec.Moisture, 4),
			"dried_kg": round(d.Dried, 1), "water_kg": round(d.Water, 1), "energy_kwh": round(d.Energy, 1),
			"hours": round(d.Hours, 2), "loads": d.Loads, "per_load_kg": round(d.PerLoad, 1), "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"measure", "value"}}
		sh.row("dried", fmt.Sprintf("%s (%s of the fresh)", sys.Write(d.Dried, units.Mass, 1), percent(d.Dried/spec.Fresh, 1)))
		sh.row("water driven off", sys.Write(d.Water, units.Mass, 0))
		sh.row("heat burned", number(d.Energy, 0)+" kWh")
		sh.row("a load", fmt.Sprintf("%s in %s", sys.Write(d.PerLoad, units.Mass, 0), number(d.Hours, 1)+" h"))
		sh.row("loads", number(float64(d.Loads), 0))
		thin, perMass := 0, 1.0
		if sys.Mass != "kg" {
			thin, perMass = 2, units.Pound
		}
		sh.note("%s of %s at %s water, dried to %s on air at %s, slices %s thick.", sys.Write(spec.Fresh, units.Mass, 0),
			label, percent(spec.Moisture, 0), percent(spec.Target, 0), sys.Write(spec.Air, units.Temperature, 0),
			sys.ShortLength(spec.Slice, thin))
		sh.note("It takes %s fresh to one dried, and %s of heat for each %s dried.", number(spec.Fresh/d.Dried, 1),
			number(d.Energy/d.Dried*perMass, 2)+" kWh", sys.Mass)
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
