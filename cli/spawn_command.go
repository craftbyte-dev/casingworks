package cli

import (
	"fmt"
	"strconv"

	"github.com/craftbyte-dev/casingworks/spawn"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("spawn", command{
		summary: "work out the spawn a fill takes, what it costs and how long it will run",
		usage: "casingworks spawn --species S --fill W [--rate R] [--bed T] [--bag W] [--price P]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: spawnCommand,
	})
	examples["spawn"] = `casingworks spawn --species white --fill 24t --rate 0.6% --bed 24C --price 3.10`
}

func spawnCommand(e env, args []string) error {
	fs := flags("spawn")
	name := fs.String("species", "", "the species spawned")
	fill := fs.String("fill", "", "the wet compost or substrate spawned")
	rate := fs.String("rate", "", "spawn as a share of the fill; the species' usual rate if not given")
	bed := fs.String("bed", "", "the substrate temperature through the run; the species' best if not given")
	bag := fs.String("bag", "10kg", "the weight of a bag of spawn")
	price := fs.String("price", "0", "the price of a kilogram of spawn")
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
	if *name == "" || *fill == "" {
		return usagef("give the --species and the --fill")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	h, err := spawn.For(sp)
	if err != nil {
		return usagef("--species: %v", err)
	}
	substrate, err := positive("fill", *fill, units.Mass)
	if err != nil {
		return err
	}
	r := h.Rate
	if *rate != "" {
		if r, err = share("rate", *rate); err != nil {
			return err
		}
	}
	t := h.Best
	if *bed != "" {
		if t, err = quantity("bed", *bed, units.Temperature); err != nil {
			return err
		}
	}
	size, err := positive("bag", *bag, units.Mass)
	if err != nil {
		return err
	}
	cost, err := strconv.ParseFloat(*price, 64)
	if err != nil {
		return usagef("--price: %q is not a number", *price)
	}
	p, err := spawn.Need(h, substrate, r, t, size, cost)
	if err != nil {
		return usagef("%v", err)
	}
	var findings []string
	if r < h.RateLow || r > h.RateHigh {
		findings = append(findings, fmt.Sprintf("a rate of %s is outside the %s to %s %s is spawned at",
			percent(r, 2), percent(h.RateLow, 1), percent(h.RateHigh, 1), sp.Name))
	}
	if speed := h.Speed(t); speed < 0.5 {
		findings = append(findings, fmt.Sprintf("at %s the mycelium runs at %s of its best", sys.Write(t, units.Temperature, 1), percent(speed, 0)))
	}
	if *out.json {
		if err := writeJSON(e, map[string]any{
			"species": sp.Key, "fill_kg": round(substrate, 1), "rate": round(r, 5), "spawn_kg": round(p.Spawn, 2),
			"bags": p.Bags, "days": round(p.Days, 1), "cost": round(p.Cost, 2), "speed": round(h.Speed(t), 3),
			"findings": append([]string{}, findings...),
		}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"quantity", "value"}}
		sh.row("fill", sys.Tonnage(substrate, 2))
		sh.row("spawn rate", percent(r, 2))
		sh.row("spawn", sys.Write(p.Spawn, units.Mass, 1))
		sh.row("bags", fmt.Sprintf("%d of %s", p.Bags, sys.Write(size, units.Mass, 1)))
		if cost > 0 {
			sh.row("cost", number(p.Cost, 2))
		}
		sh.row("substrate temperature", sys.Write(t, units.Temperature, 1))
		sh.row("run", number(p.Days, 1)+" days")
		sh.note("%s runs fastest at %s; at %s it runs at %s of that.", sp.Name, sys.Write(h.Best, units.Temperature, 0),
			sys.Write(t, units.Temperature, 1), percent(h.Speed(t), 0))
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
