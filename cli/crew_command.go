package cli

import (
	"strconv"
	"strings"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/harvest"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("crew", command{
		summary: "plan the pickers each day of a crop needs, from its flushes and a picking rate",
		usage: "casingworks crew (--crop KG,KG... | --species S --substrate W) [--days N | --shape S,S... | --from SHEET.csv]\n" +
			"       [--rate KG] [--shift H] [--units us] [--json|--csv|--markdown]",
		run: crewCommand,
	})
	examples["crew"] = `casingworks crew --species white --substrate 32t --from examples/room4-picks.csv --rate 24kg`
}

// cropOf reads a crop's flushes, given or forecast from a species and its substrate.
func cropOf(given, name, sub string) ([]float64, string, error) {
	if given != "" {
		if name != "" || sub != "" {
			return nil, "", usagef("give the --crop or the --species and --substrate, not both")
		}
		var out []float64
		for i, p := range strings.Split(given, ",") {
			kg, err := units.Parse(strings.TrimSpace(p), units.Mass)
			if err != nil || !(kg >= 0) {
				return nil, "", usagef("--crop flush %d: %q is not a crop", i+1, strings.TrimSpace(p))
			}
			out = append(out, kg)
		}
		return out, "the crop given", nil
	}
	if name == "" || sub == "" {
		return nil, "", usagef("give the --crop flushes, or the --species and the --substrate")
	}
	sp, err := species.Find(name)
	if err != nil {
		return nil, "", usagef("--species: %v", err)
	}
	wet, err := positive("substrate", sub, units.Mass)
	if err != nil {
		return nil, "", err
	}
	kg := crop.Expected(sp, wet)
	var out []float64
	for _, s := range crop.Shares(sp) {
		out = append(out, kg*s)
	}
	return out, sp.Name + "'s usual crop", nil
}

func crewCommand(e env, args []string) error {
	fs := flags("crew")
	given := fs.String("crop", "", "each flush's crop, such as 4600kg,3100kg,1500kg")
	name := fs.String("species", "", "the species, to forecast the crop")
	sub := fs.String("substrate", "", "the wet compost or substrate filled, to forecast the crop")
	daysN := fs.Int("days", 4, "the days a flush is picked over")
	shapeText := fs.String("shape", "", "each picking day's share of a flush, such as 32,36,22,10")
	from := fs.String("from", "", "learn the shape of a flush from this pick sheet")
	rateText := fs.String("rate", "22kg", "the kilograms a picker picks an hour")
	shiftText := fs.String("shift", "8h", "the hours a picker picks a day")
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
	flushes, source, err := cropOf(*given, *name, *sub)
	if err != nil {
		return err
	}
	rate, err := positive("rate", *rateText, units.Mass)
	if err != nil {
		return err
	}
	shift, err := positive("shift", *shiftText, units.Duration)
	if err != nil {
		return err
	}
	if shift > 16 {
		return usagef("--shift: %s is longer than a picking day", *shiftText)
	}
	var shares []float64
	shapeFrom := "a flush that peaks a third of the way through"
	switch {
	case *shapeText != "" && *from != "":
		return usagef("give the --shape or a sheet to learn it --from, not both")
	case *shapeText != "":
		for i, p := range strings.Split(*shapeText, ",") {
			v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(p), "%")), 64)
			if err != nil || !(v >= 0) {
				return usagef("--shape day %d: %q is not a share", i+1, strings.TrimSpace(p))
			}
			shares = append(shares, v)
		}
		shapeFrom = "the shape given"
	case *from != "":
		picks, err := readPicks(*from)
		if err != nil {
			return err
		}
		shares = harvest.Shape(picks)
		shapeFrom = "the shape of the flushes in " + *from
	default:
		if *daysN < 1 || *daysN > 14 {
			return usagef("--days: a flush is picked over 1 to 14 days")
		}
		shares = harvest.DayShares(*daysN)
	}
	days, err := harvest.Plan(flushes, shares, rate, shift)
	if err != nil {
		return usagef("%v", err)
	}
	peak := harvest.Peak(days)
	if *out.json {
		list := []map[string]any{}
		for _, d := range days {
			list = append(list, map[string]any{"flush": d.Flush, "day": d.Day, "kg": round(d.Kg, 1),
				"hours": round(d.Hours, 1), "pickers": d.Pickers})
		}
		return writeJSON(e, map[string]any{"days": list, "peak_pickers": peak.Pickers,
			"kg_per_hour": round(rate, 2), "shift_hours": round(shift, 2)})
	}
	sh := sheet{head: []string{"flush", "day", "crop", "hours", "pickers"}}
	for _, d := range days {
		sh.row(number(float64(d.Flush), 0), number(float64(d.Day), 0), sys.Write(d.Kg, units.Mass, 0),
			number(d.Hours, 1), number(float64(d.Pickers), 0))
	}
	sh.note("From %s, spread by %s.", source, shapeFrom)
	sh.note("Each picker picks %s for %s hours a day.", perHour(sys, rate), number(shift, 1))
	sh.note("The peak is day %d of flush %d: %s for %s.", peak.Day, peak.Flush,
		plural(peak.Pickers, "picker"), sys.Write(peak.Kg, units.Mass, 0))
	return out.write(e, sh)
}
