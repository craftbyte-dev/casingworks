package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/substrate"
	"github.com/craftbyte-dev/casingworks/units"
)

// The compost at its warmest above this kills the mycelium that should be eating it.
const myceliumDies = 30.0

func init() {
	register("supplement", command{
		summary: "work out a protein supplement for a fill: the meal, the nitrogen it adds, the crop it buys and the heat it brings",
		usage: "casingworks supplement [--compost W --meal M --at spawning|casing --rate SHARE --nitrogen SHARE --bed T]\n" +
			"       [--price COST --sell PRICE] [--units us] [--json|--csv|--markdown]",
		run: supplementCommand,
	})
	examples["supplement"] = `casingworks supplement --compost 32t --meal treated-soy --at spawning --rate 1% --price 0.9 --sell 2.4`
}

func supplementCommand(e env, args []string) error {
	fs := flags("supplement")
	compostText := fs.String("compost", "", "the fresh compost in the fill; without it the meals are listed")
	mealText := fs.String("meal", "treated-soy", "the supplement: "+supplementKeys())
	at := fs.String("at", substrate.AtSpawning, "where it goes in: spawning or casing")
	rateText := fs.String("rate", "", "the meal over the fresh compost; the most a careful grower adds if not given")
	nitrogenText := fs.String("nitrogen", "2.1%", "the compost's nitrogen over its dry weight")
	bedText := fs.String("bed", "25C", "the compost's temperature without the supplement")
	priceText := fs.String("price", "", "what a kilogram of the meal costs")
	sellText := fs.String("sell", "", "what a kilogram of mushrooms fetches")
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
	if *compostText == "" {
		return listSupplements(e, out)
	}
	compost, err := positive("compost", *compostText, units.Mass)
	if err != nil {
		return err
	}
	meal, err := substrate.FindSupplement(*mealText)
	if err != nil {
		return usagef("--meal: %v", err)
	}
	rate := meal.Most(*at)
	if *rateText != "" {
		if rate, err = share("rate", *rateText); err != nil {
			return err
		}
	}
	nitrogen, err := share("nitrogen", *nitrogenText)
	if err != nil {
		return err
	}
	bed, err := quantity("bed", *bedText, units.Temperature)
	if err != nil {
		return err
	}
	var price, sell float64
	priced := *priceText != "" && *sellText != ""
	if (*priceText != "") != (*sellText != "") {
		return usagef("give --price and --sell together")
	}
	if priced {
		if price, err = numberOption("price", *priceText); err != nil {
			return err
		}
		if sell, err = numberOption("sell", *sellText); err != nil {
			return err
		}
	}
	d, err := meal.Dose(*at, compost, rate, nitrogen)
	if err != nil {
		return usagef("%v", err)
	}
	warmest := bed + d.Rise
	findings := []string{}
	if d.Over() > 0 {
		findings = append(findings, fmt.Sprintf("%s at %s is over the %s a careful grower adds at %s; past it the meal feeds the moulds, not the crop",
			meal.Name, percent(rate, 2), percent(meal.Most(*at), 2), *at))
	}
	if warmest > myceliumDies {
		findings = append(findings, fmt.Sprintf("the compost should reach %s, over the %s the mycelium stands",
			sys.Write(warmest, units.Temperature, 1), sys.Write(myceliumDies, units.Temperature, 0)))
	}
	cost, gain := d.Kg*price, d.Extra*sell
	if *out.json {
		doc := map[string]any{"meal": meal.Key, "at": d.At, "rate": round(rate, 5), "meal_kg": round(d.Kg, 1),
			"nitrogen_kg": round(d.Nitrogen, 2), "nitrogen_before": round(d.Before, 5), "nitrogen_after": round(d.After, 5),
			"extra_crop_kg": round(d.Extra, 1), "rise_c": round(d.Rise, 2), "warmest_c": round(warmest, 2), "findings": findings}
		if priced {
			doc["cost"], doc["return"] = round(cost, 2), round(gain, 2)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"measure", "value"}}
		sh.row("meal", sys.Write(d.Kg, units.Mass, 0))
		sh.row("nitrogen added", sys.Write(d.Nitrogen, units.Mass, 1))
		sh.row("compost nitrogen", fmt.Sprintf("%s to %s of dry", percent(d.Before, 2), percent(d.After, 2)))
		sh.row("extra crop", sys.Write(d.Extra, units.Mass, 0))
		sh.row("compost at its warmest", fmt.Sprintf("%s (up %s)", sys.Write(warmest, units.Temperature, 1), sys.Degrees(d.Rise, 1)))
		if priced {
			sh.row("meal costs", number(cost, 2))
			sh.row("extra crop fetches", number(gain, 2))
		}
		sh.note("%s of compost at %s, %s at %s.", sys.Tonnage(compost, 1), *at, meal.Name, percent(rate, 2))
		if priced && cost > 0 {
			sh.note("Each unit spent on the meal brings back %s.", number(gain/cost, 2))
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

func supplementKeys() string {
	s := ""
	for i, m := range substrate.Supplements() {
		if i > 0 {
			s += ", "
		}
		s += m.Key
	}
	return s
}

func listSupplements(e env, out output) error {
	ms := substrate.Supplements()
	if *out.json {
		list := make([]map[string]any, len(ms))
		for i, m := range ms {
			list[i] = map[string]any{"key": m.Key, "name": m.Name, "nitrogen": m.Nitrogen, "most_at_spawning": m.MaxSpawning,
				"most_at_casing": m.MaxCasing, "response": m.Response}
		}
		return writeJSON(e, list)
	}
	sh := sheet{head: []string{"meal", "name", "nitrogen", "most at spawning", "most at casing", "crop a kg"}}
	for _, m := range ms {
		sh.row(m.Key, m.Name, percent(m.Nitrogen, 1), percent(m.MaxSpawning, 1), percent(m.MaxCasing, 1),
			number(m.Response, 1)+" kg")
	}
	sh.note("The most is over the fresh compost; crop a kg is the extra mushrooms a dry kilogram gives within it.")
	return out.write(e, sh)
}
