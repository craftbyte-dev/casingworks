package cli

import (
	"strconv"

	"github.com/craftbyte-dev/casingworks/substrate"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("spent", command{
		summary: "the spent compost a farm sends out, the nutrients in it and the land it can go on",
		usage: "casingworks spent (--fills N --substrate W [--area A] | --record FARM.json [--year Y]) [--limit N]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: spentCommand,
	})
	examples["spent"] = `casingworks spent --record examples/hollow-lane.json --year 2025`
}

func spentCommand(e env, args []string) error {
	fs := flags("spent")
	fills := fs.Int("fills", 0, "the fills in a year")
	sub := fs.String("substrate", "", "the compost each fill")
	areaText := fs.String("area", "0m2", "the bed area each fill, for its casing")
	recPath := fs.String("record", "", "take the fills from a farm record")
	year := fs.Int("year", 0, "the year of the record's fills to count; every fill if not given")
	limitText := fs.String("limit", "170", "the nitrogen the land may take, kg a hectare a year")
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
	limit, err := numberOption("limit", *limitText)
	if err != nil {
		return err
	}
	var n int
	var compost, area float64
	source := ""
	switch {
	case *recPath != "" && (*fills != 0 || *sub != ""):
		return usagef("give the --fills and --substrate or a --record, not both")
	case *recPath != "":
		rec, err := readFarm(*recPath)
		if err != nil {
			return err
		}
		var total, beds float64
		for _, x := range rec.Fills {
			if *year != 0 && x.FilledOn().Year() != *year {
				continue
			}
			n++
			total += x.Substrate
			if r, ok := rec.Room(x.Room); ok {
				beds += r.Shelves().BedArea()
			}
		}
		if n == 0 {
			return usagef("the record has no fills in %d", *year)
		}
		compost, area = total/float64(n), beds/float64(n)
		source = plural(n, "fill") + " in " + *recPath
		if *year != 0 {
			source += " filled in " + strconv.Itoa(*year)
		}
	default:
		if *fills == 0 || *sub == "" {
			return usagef("give the --fills and the --substrate each, or a --record")
		}
		n = *fills
		if compost, err = positive("substrate", *sub, units.Mass); err != nil {
			return err
		}
		if area, err = quantity("area", *areaText, units.Area); err != nil {
			return err
		}
		source = plural(n, "fill") + " of " + sys.Tonnage(compost, 1)
	}
	s, err := substrate.SpentFrom(n, compost, area, limit)
	if err != nil {
		return usagef("%v", err)
	}
	if *out.json {
		return writeJSON(e, map[string]any{"fills": n, "tonnes": round(s.Tonnes, 1), "volume_m3": round(s.Volume, 0),
			"n_kg": round(s.N, 0), "p2o5_kg": round(s.P2O5, 0), "k2o_kg": round(s.K2O, 0), "hectares": round(s.Hectares, 1)})
	}
	sh := sheet{head: []string{"measure", "value"}}
	sh.row("spent compost", sys.Tonnage(s.Tonnes*1000, 0))
	sh.row("heaped", sys.Write(s.Volume, units.Volume, 0))
	sh.row("nitrogen", sys.Write(s.N, units.Mass, 0))
	sh.row("phosphate", sys.Write(s.P2O5, units.Mass, 0))
	sh.row("potash", sys.Write(s.K2O, units.Mass, 0))
	land := number(s.Hectares, 1) + " ha"
	if sys.Name == "us" {
		land = number(s.Hectares*2.4710538, 1) + " acres"
	}
	sh.row("land to spread on", land)
	sh.note("From %s; a tenth of the compost goes to the crop and the air, and the casing goes out with the rest.", source)
	sh.note("The land is what takes the nitrogen at %s kg a hectare a year.", number(limit, 0))
	return out.write(e, sh)
}
