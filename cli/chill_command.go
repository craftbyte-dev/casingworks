package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/store"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("chill", command{
		summary: "bring a day's pick down to store temperature: the time, the heat and the water lost",
		usage: "casingworks chill --species S --crop KG [--picked T] [--to T] [--air T] [--method room|forced|vacuum]\n" +
			"       [--within H] [--units us] [--json|--csv|--markdown]",
		run: chillCommand,
	})
	examples["chill"] = `casingworks chill --species white --crop 1616kg --picked 18C --to 3C --air 0.5C`
}

// kwh writes an amount of heat in kilowatt hours.
func kwh(j float64) string { return number(j/3.6e6, 1) + " kWh" }

func chillCommand(e env, args []string) error {
	fs := flags("chill")
	name := fs.String("species", "", "the species picked")
	cropText := fs.String("crop", "", "the crop to cool, such as a day's pick")
	pickedText := fs.String("picked", "18C", "the crop's temperature off the beds")
	toText := fs.String("to", "3C", "the temperature it must come down to")
	airText := fs.String("air", "0.5C", "the temperature of the air on it")
	method := fs.String("method", "", "room, forced or vacuum; all three if not given")
	withinText := fs.String("within", "4h", "a crop taking longer than this to come down is a finding")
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
	if *name == "" || *cropText == "" {
		return usagef("give the --species and the --crop to cool")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	p := store.Crops[sp.Key]
	kg, err := positive("crop", *cropText, units.Mass)
	if err != nil {
		return err
	}
	var load store.Load
	load.Kg = kg
	for _, t := range []struct {
		flag, text string
		into       *float64
	}{{"picked", *pickedText, &load.Picked}, {"to", *toText, &load.Target}, {"air", *airText, &load.Air}} {
		if *t.into, err = quantity(t.flag, t.text, units.Temperature); err != nil {
			return err
		}
	}
	within, err := positive("within", *withinText, units.Duration)
	if err != nil {
		return err
	}
	methods := store.Methods
	if *method != "" {
		m, err := store.FindMethod(strings.ToLower(*method))
		if err != nil {
			return usagef("--method: %v", err)
		}
		methods = []store.Method{m}
	}
	type done struct {
		m store.Method
		r store.Result
	}
	var results []done
	for _, m := range methods {
		r, err := store.Cool(p, m, load)
		if err != nil {
			return usagef("%v", err)
		}
		results = append(results, done{m, r})
	}
	findings := []string{}
	var inTime []string
	for _, d := range results {
		if d.r.Hours <= within {
			inTime = append(inTime, d.m.Key)
		}
	}
	if len(inTime) == 0 {
		what := "the crop takes"
		if len(results) > 1 {
			what = "every way of cooling takes"
		}
		findings = append(findings, fmt.Sprintf("%s longer than the %s hours allowed to come down to %s",
			what, number(within, 1), sys.Write(load.Target, units.Temperature, 1)))
	}
	if *out.json {
		list := []map[string]any{}
		for _, d := range results {
			row := map[string]any{"method": d.m.Key, "hours": round(d.r.Hours, 2), "heat_kwh": round((d.r.Sensible+d.r.Respired)/3.6e6, 2),
				"respired_kwh": round(d.r.Respired/3.6e6, 2), "peak_w": round(d.r.Peak, 0), "water_lost_kg": round(d.r.WaterLost, 2),
				"in_time": d.r.Hours <= within}
			list = append(list, row)
		}
		if err := writeJSON(e, map[string]any{"species": sp.Key, "kg": round(kg, 1), "methods": list, "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"method", "time", "heat out", "respired", "peak load", "water lost"}}
		for _, d := range results {
			sh.row(d.m.Key, number(d.r.Hours*60, 0)+" min", kwh(d.r.Sensible+d.r.Respired), kwh(d.r.Respired),
				watts(sys, d.r.Peak), sys.Write(d.r.WaterLost, units.Mass, 1)+" ("+percent(d.r.WaterLost/kg, 2)+")")
		}
		sh.note("%s of %s from %s to %s, on air at %s.", sys.Write(kg, units.Mass, 0), sp.Name,
			sys.Write(load.Picked, units.Temperature, 1), sys.Write(load.Target, units.Temperature, 1),
			sys.Write(load.Air, units.Temperature, 1))
		sh.note("%s respires %s mg of carbon dioxide a kilogram an hour picked, and %s at the target.", sp.Name,
			number(p.RespirationAt(load.Picked), 0), number(p.RespirationAt(load.Target), 0))
		if len(inTime) > 0 && len(inTime) < len(results) {
			sh.note("Within %s hours: %s.", number(within, 1), strings.Join(inTime, ", "))
		}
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
