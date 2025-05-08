package cli

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("yields", command{
		summary: "list every crop in a farm record with its efficiency and crop a square metre, best or worst first",
		usage: "casingworks yields FARM.json [--room R] [--species S] [--done] [--sort filled|efficiency|area]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: yieldsCommand,
	})
	examples["yields"] = `casingworks yields --done --sort efficiency examples/hollow-lane.json`
}

// cropLine is one fill of a record as the yields reckon it.
type cropLine struct {
	fill       farm.Fill
	sp         species.Species
	efficiency float64
	perM2      float64
	perTonne   float64
}

func cropLines(rec farm.Farm, room, name string, done bool) ([]cropLine, error) {
	var want species.Species
	if name != "" {
		sp, err := species.Find(name)
		if err != nil {
			return nil, usagef("--species: %v", err)
		}
		want = sp
	}
	if room != "" {
		if _, ok := rec.Room(room); !ok {
			return nil, usagef("--room: the record has no room %q", room)
		}
	}
	var out []cropLine
	for _, x := range rec.Fills {
		sp, err := species.Find(x.Species)
		if err != nil || room != "" && x.Room != room || want.Key != "" && sp.Key != want.Key || done && x.Emptied == "" {
			continue
		}
		c := cropLine{fill: x, sp: sp, efficiency: x.Picked() / (x.Substrate * substrate.DryShare(sp)),
			perTonne: x.Picked() / x.Substrate * 1000, perM2: math.NaN()}
		if r, ok := rec.Room(x.Room); ok {
			if a := r.Shelves().BedArea(); a > 0 {
				c.perM2 = x.Picked() / a
			}
		}
		out = append(out, c)
	}
	return out, nil
}

func yieldsCommand(e env, args []string) error {
	fs := flags("yields")
	room := fs.String("room", "", "only this room's crops")
	name := fs.String("species", "", "only this species' crops")
	done := fs.Bool("done", false, "only the crops emptied")
	by := fs.String("sort", "filled", "the order: filled, efficiency or area, the best first")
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
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	lines, err := cropLines(rec, *room, *name, *done)
	if err != nil {
		return err
	}
	switch *by {
	case "filled":
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].fill.Filled < lines[j].fill.Filled })
	case "efficiency":
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].efficiency > lines[j].efficiency })
	case "area":
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].perM2 > lines[j].perM2 })
	default:
		return usagef("--sort: %q is not filled, efficiency or area", *by)
	}
	if len(lines) == 0 {
		return usagef("the record has no crops to list")
	}
	sumPicked, sumDry := cropSums(lines)
	if *out.json {
		list := []map[string]any{}
		for _, c := range lines {
			row := map[string]any{"room": c.fill.Room, "species": c.sp.Key, "filled": c.fill.Filled, "emptied": c.fill.Emptied,
				"flushes": len(c.fill.Picks), "picked_kg": round(c.fill.Picked(), 1), "efficiency": round(c.efficiency, 4),
				"per_tonne_kg": round(c.perTonne, 1)}
			if !math.IsNaN(c.perM2) {
				row["per_m2_kg"] = round(c.perM2, 2)
			}
			list = append(list, row)
		}
		return writeJSON(e, map[string]any{"crops": list, "picked_kg": round(sumPicked, 1), "efficiency": round(sumPicked/sumDry, 4)})
	}
	return out.write(e, yieldsSheet(lines, sys, *done, *by == "efficiency"))
}

// yieldsSheet is the table yields writes; best tells it the lines run best first.
func yieldsSheet(lines []cropLine, sys units.System, done, best bool) sheet {
	sumPicked, sumDry := cropSums(lines)
	sh := sheet{head: []string{"room", "species", "filled", "emptied", "flushes", "picked", "efficiency", "a tonne", "a square metre"}}
	for _, c := range lines {
		emptied := c.fill.Emptied
		if emptied == "" {
			emptied = "in"
		}
		area := ""
		if !math.IsNaN(c.perM2) {
			area = sys.PerArea(c.perM2, 1)
		}
		sh.row(c.fill.Room, c.sp.Key, c.fill.Filled, emptied, number(float64(len(c.fill.Picks)), 0),
			sys.Write(c.fill.Picked(), units.Mass, 0), percent(c.efficiency, 1), sys.PerTonne(c.perTonne, 0), area)
	}
	sh.note("%s, %s picked at %s over all.", capital(plural(len(lines), "crop")), sys.Tonnage(sumPicked, 1),
		percent(sumPicked/sumDry, 1))
	if !done {
		sh.note("Crops still in count what is picked so far; --done lists only those emptied.")
	}
	if len(lines) > 1 && best {
		best, worst := lines[0], lines[len(lines)-1]
		sh.note("%s.", fmt.Sprintf("The best crop, room %s filled on %s, beat the worst, room %s filled on %s, by %s points",
			best.fill.Room, best.fill.Filled, worst.fill.Room, worst.fill.Filled, number((best.efficiency-worst.efficiency)*100, 1)))
	}
	return sh
}

// cropSums is the crop picked over every line and the dry substrate it came from.
func cropSums(lines []cropLine) (picked, dry float64) {
	for _, c := range lines {
		picked += c.fill.Picked()
		dry += c.fill.Substrate * substrate.DryShare(c.sp)
	}
	return picked, dry
}
