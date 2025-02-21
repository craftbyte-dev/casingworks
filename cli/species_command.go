package cli

import (
	"math"
	"strings"

	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("species", command{
		summary: "list the mushrooms grown under cover, or show one's stages and conditions",
		usage:   "casingworks species [--substrate compost|blocks] [--units us] [--json|--csv|--markdown] [name]",
		run:     speciesCommand,
	})
	examples["species"] = `casingworks species "lion's mane"`
}

func speciesCommand(e env, args []string) error {
	fs := flags("species")
	substrate := fs.String("substrate", "", "list only the species on compost or on blocks")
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
	if len(words) > 0 {
		if *substrate != "" {
			return usagef("give a species or --substrate, not both")
		}
		s, err := species.Find(strings.Join(words, " "))
		if err != nil {
			return usagef("%v", err)
		}
		return oneSpecies(e, out, sys, s)
	}
	var list []species.Species
	for _, s := range species.All() {
		switch *substrate {
		case "", string(s.Substrate):
			list = append(list, s)
		case string(species.Compost), string(species.Blocks):
		default:
			return usagef("--substrate: %q is neither compost nor blocks", *substrate)
		}
	}
	if *out.json {
		docs := make([]map[string]any, len(list))
		for i, s := range list {
			docs[i] = speciesDoc(s, sys)
		}
		return writeJSON(e, docs)
	}
	sh := sheet{head: []string{"key", "name", "latin", "on", "efficiency", "flushes", "days"}}
	for _, s := range list {
		low, high := s.CycleDays()
		sh.row(s.Key, s.Name, s.Latin, string(s.Substrate),
			percent(s.EfficiencyLow, 0)+" to "+percent(s.EfficiencyHigh, 0),
			number(float64(s.Flushes), 0), number(low, 0)+" to "+number(high, 0))
	}
	sh.note("Efficiency is fresh mushrooms over dry substrate; days run from spawning to the last pick.")
	return out.write(e, sh)
}

func oneSpecies(e env, out output, sys units.System, s species.Species) error {
	if *out.json {
		return writeJSON(e, speciesDoc(s, sys))
	}
	sh := sheet{head: []string{"stage", "air", "bed", "humidity", "co2 at most", "days", "light"}}
	for _, st := range s.Stages {
		bed := "-"
		if !math.IsNaN(st.BedLow) {
			bed = band(sys, st.BedLow, st.BedHigh)
		}
		light := "no"
		if st.Light {
			light = "yes"
		}
		sh.row(st.Name, band(sys, st.AirLow, st.AirHigh), bed,
			number(st.HumidityLow*100, 0)+" to "+percent(st.HumidityHigh, 0),
			units.Grouped(st.CO2Max)+" ppm", number(st.DaysLow, 0)+" to "+number(st.DaysHigh, 0), light)
	}
	low, high := s.CycleDays()
	sh.note("%s, %s, grown on %s.", s.Name, s.Latin, s.Substrate)
	if s.Flushes > 1 {
		sh.note("%d flushes about %s days apart, %s to %s days from spawning to the last pick.",
			s.Flushes, number(s.FlushDays, 0), number(low, 0), number(high, 0))
	} else {
		sh.note("One flush, %s to %s days from spawning to the pick.", number(low, 0), number(high, 0))
	}
	sh.note("Biological efficiency %s to %s.", percent(s.EfficiencyLow, 0), percent(s.EfficiencyHigh, 0))
	sh.note("Note: %s.", s.Notes)
	return out.write(e, sh)
}

// band writes a range of temperatures in the system's unit.
func band(sys units.System, low, high float64) string {
	l, _ := units.In(low, units.Temperature, sys.Temperature)
	h, _ := units.In(high, units.Temperature, sys.Temperature)
	return number(l, 0) + " to " + number(h, 0) + " " + sys.Temperature
}

func speciesDoc(s species.Species, sys units.System) map[string]any {
	stages := make([]map[string]any, len(s.Stages))
	for i, st := range s.Stages {
		doc := map[string]any{
			"name": st.Name, "air": []float64{temp(sys, st.AirLow), temp(sys, st.AirHigh)},
			"humidity": []float64{st.HumidityLow, st.HumidityHigh}, "co2_max_ppm": st.CO2Max,
			"days": []float64{st.DaysLow, st.DaysHigh}, "light": st.Light,
		}
		if !math.IsNaN(st.BedLow) {
			doc["bed"] = []float64{temp(sys, st.BedLow), temp(sys, st.BedHigh)}
		}
		stages[i] = doc
	}
	low, high := s.CycleDays()
	return map[string]any{
		"key": s.Key, "name": s.Name, "latin": s.Latin, "substrate": s.Substrate,
		"efficiency": []float64{s.EfficiencyLow, s.EfficiencyHigh}, "flushes": s.Flushes,
		"flush_days": s.FlushDays, "cycle_days": []float64{low, high}, "stages": stages,
		"temperature_unit": sys.Temperature,
	}
}

// temp converts a temperature for JSON in the system's unit.
func temp(sys units.System, c float64) float64 {
	v, _ := units.In(c, units.Temperature, sys.Temperature)
	return round(v, 1)
}
