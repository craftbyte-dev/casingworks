package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/cost"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("cost", command{
		summary: "what a crop costs to grow, line by line and a kilogram picked, against the price it sells at",
		usage: "casingworks cost --substrate W (--picked KG | --species S) [--compost P] [--casing V --casing-price P]\n" +
			"       [--spawn-rate R --spawn-price P] [--wage P] [--pick-rate KG] [--hours H] [--energy KWH --power P]\n" +
			"       [--packing P] [--fixed P] [--price P] [--units us] [--json|--csv|--markdown]",
		run: costCommand,
	})
	examples["cost"] = `casingworks cost --substrate 32t --picked 9200kg --compost 95 --casing 17m3 --casing-price 38 --wage 14 --energy 2600 --power 0.22 --price 2.6`
}

func costCommand(e env, args []string) error {
	fs := flags("cost")
	sub := fs.String("substrate", "", "the compost filled")
	pickedText := fs.String("picked", "", "the crop picked; the species' usual crop if not given")
	name := fs.String("species", "", "the species, for its usual crop")
	compost := fs.String("compost", "0", "the compost's price a tonne")
	casingText := fs.String("casing", "0m3", "the casing laid")
	casingPrice := fs.String("casing-price", "0", "the casing's price a cubic metre")
	spawnRate := fs.String("spawn-rate", "0.6%", "the spawn mixed in, a share of the compost's weight")
	spawnPrice := fs.String("spawn-price", "0", "the spawn's price a kilogram")
	wage := fs.String("wage", "0", "the cost of an hour's work")
	pickRate := fs.String("pick-rate", "22kg", "the kilograms a picker picks an hour")
	hours := fs.String("hours", "60h", "the work besides picking: filling, casing, watering and emptying")
	energy := fs.String("energy", "0", "the kWh the crop's room takes")
	power := fs.String("power", "0", "the price of a kWh")
	packing := fs.String("packing", "0", "the cost of packing a kilogram")
	fixed := fs.String("fixed", "0", "the room's share of rent, repairs and the rest, a crop")
	priceText := fs.String("price", "", "the price a kilogram sells at; a cost above it is a finding")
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
	if *sub == "" {
		return usagef("give the --substrate filled")
	}
	var c cost.Crop
	wet, err := positive("substrate", *sub, units.Mass)
	if err != nil {
		return err
	}
	c.Compost = wet / 1000
	switch {
	case *pickedText != "" && *name != "":
		return usagef("give the crop --picked or the --species for its usual crop, not both")
	case *pickedText != "":
		if c.Picked, err = positive("picked", *pickedText, units.Mass); err != nil {
			return err
		}
	case *name != "":
		flushes, _, err := cropOf("", *name, *sub)
		if err != nil {
			return err
		}
		for _, f := range flushes {
			c.Picked += f
		}
	default:
		return usagef("give the crop --picked or the --species for its usual crop")
	}
	if c.Casing, err = quantity("casing", *casingText, units.Volume); err != nil {
		return err
	}
	rate, err := share("spawn-rate", *spawnRate)
	if err != nil {
		return err
	}
	c.Spawn = wet * rate
	if c.PickRate, err = positive("pick-rate", *pickRate, units.Mass); err != nil {
		return err
	}
	if c.OtherHours, err = quantity("hours", *hours, units.Duration); err != nil {
		return err
	}
	for _, n := range []struct {
		flag, text string
		to         *float64
	}{{"compost", *compost, &c.CompostPrice}, {"casing-price", *casingPrice, &c.CasingPrice}, {"spawn-price", *spawnPrice, &c.SpawnPrice},
		{"wage", *wage, &c.Wage}, {"energy", *energy, &c.Energy}, {"power", *power, &c.Power}, {"packing", *packing, &c.Packing},
		{"fixed", *fixed, &c.Fixed}} {
		if *n.to, err = numberOption(n.flag, n.text); err != nil {
			return err
		}
	}
	price := 0.0
	if *priceText != "" {
		if price, err = numberOption("price", *priceText); err != nil {
			return err
		}
	}
	s, err := cost.Work(c)
	if err != nil {
		return usagef("%v", err)
	}
	findings := []string{}
	if price > 0 && s.PerKg > price {
		findings = append(findings, fmt.Sprintf("the crop costs %s a kilogram, over the %s it sells at", number(s.PerKg, 2), number(price, 2)))
	}
	if *out.json {
		lines := map[string]float64{}
		for _, l := range s.Lines {
			lines[l.Name] = round(l.Amount, 2)
		}
		doc := map[string]any{"lines": lines, "total": round(s.Total, 2), "per_kg": round(s.PerKg, 4), "picked_kg": round(c.Picked, 1),
			"findings": findings}
		if price > 0 {
			doc["margin"] = round((price-s.PerKg)*c.Picked, 2)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"line", "cost", "share", "a kilogram"}}
		for _, l := range s.Lines {
			if l.Amount == 0 {
				continue
			}
			sh.row(l.Name, number(l.Amount, 0), percent(l.Amount/s.Total, 1), number(l.Amount/c.Picked, 3))
		}
		sh.row("all", number(s.Total, 0), "100%", number(s.PerKg, 3))
		sh.note("%s picked from %s of compost.", sys.Write(c.Picked, units.Mass, 0), sys.Tonnage(wet, 1))
		if b := s.Biggest(); b.Amount > 0 {
			sh.note("The biggest cost is %s, at %s of the whole.", b.Name, percent(b.Amount/s.Total, 0))
		}
		if price > 0 && s.PerKg <= price {
			sh.note("At %s a kilogram the crop clears %s.", number(price, 2), number((price-s.PerKg)*c.Picked, 0))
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
