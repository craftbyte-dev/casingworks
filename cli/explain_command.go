package cli

import (
	"fmt"
	"sort"
	"strings"
)

func init() {
	register("explain", command{
		summary: "explain a word of the trade, and the command that works with it",
		usage:   "casingworks explain [term]",
		run:     explainCommand,
	})
	examples["explain"] = `casingworks explain "biological efficiency"`
}

type term struct {
	name, meaning string
	see           []string
}

var glossary = []term{
	{"phase one", "the outdoor or bunker stage of making compost: straw, manure, gypsum and water wetted, stacked and turned until it is dark, soft and smells of ammonia", []string{"compost"}},
	{"phase two", "the tunnel stage: the compost is pasteurised at 57 to 60 C and then held at 45 to 50 C while microbes turn the ammonia into protein the mushroom can eat", []string{"pasteur"}},
	{"phase three", "compost spawned and run through in the tunnel, delivered to the farm already white with mycelium", []string{"spawn", "cycle"}},
	{"spawn", "grain carrying the mushroom's mycelium, mixed through the compost at a rate by weight", []string{"spawn"}},
	{"supplement", "a protein meal mixed into compost at spawning or casing, or into a block's sawdust, to give the mushroom more to eat", []string{"supplement", "blocks"}},
	{"spawn run", "the two to three weeks the mycelium takes to grow through the compost, kept warm and with carbon dioxide high", []string{"spawn", "cycle"}},
	{"casing", "the layer of wet peat and lime laid over the run compost; mushrooms will not form without it", []string{"casing"}},
	{"case run", "the week or so the mycelium takes to grow up into the casing", []string{"cycle"}},
	{"ruffling", "raking the casing part way through the case run so the mycelium grows through it evenly", []string{"cycle"}},
	{"airing", "dropping the room's temperature and carbon dioxide at the end of the case run, which tells the mycelium to form pins", []string{"ventilate", "cycle"}},
	{"pinning", "the days when pinheads, the first knots of mushrooms, form on the casing", []string{"cycle"}},
	{"flush", "one wave of mushrooms; a crop of white button gives three, the first the heaviest", []string{"forecast", "yield", "grade"}},
	{"biological efficiency", "the fresh mushrooms picked over the dry weight of the substrate they grew on; 100% means as many kilograms picked as there were dry kilograms filled", []string{"yield", "yields"}},
	{"closed cup", "a white button picked before the veil under the cap has started to tear; the top grade", []string{"grade"}},
	{"open cup", "a mushroom picked after the veil has torn, showing the gills; sold for less", []string{"grade"}},
	{"flat", "a mushroom picked fully open, the cap flat or turned up; the lowest grade", []string{"grade"}},
	{"upgrading", "sending a better grade than the one ordered when the ordered grade runs short; the customer is kept and the farm gives the difference away", []string{"orders"}},
	{"half cooling time", "the time picked mushrooms take to come halfway from their picked temperature to the air on them", []string{"chill"}},
	{"case hardening", "a dried crust on a mushroom dried too hot, which darkens it and holds the water in under it", []string{"dry"}},
	{"shelf life", "the days a crop keeps before it browns, opens or softens; it is used up faster the warmer the crop is held", []string{"shelf"}},
	{"cook-out", "steaming a spent room to 70 C before it is emptied, killing every pest and disease in it", []string{"cookout"}},
	{"degree days", "the sum of each day's degrees above a base temperature; a fly lays again once its sum is reached", []string{"pests"}},
	{"lethality", "how much killing a run of temperatures has done, counted as the time at a reference temperature it is worth", []string{"pasteur", "sterilise", "cookout"}},
	{"F0", "minutes at 121.1 C with a z of ten degrees; the measure of an autoclave run", []string{"sterilise"}},
	{"block", "a bag of sterilised sawdust or straw with supplement, the substrate for oyster, shiitake and the other wood lovers", []string{"blocks"}},
	{"dew point", "the temperature below which the air's water condenses; a cap colder than it wets", []string{"air"}},
	{"wet bulb", "the reading of a thermometer kept wet in moving air; with the dry bulb it gives the humidity", []string{"air"}},
	{"ppm", "parts per million: milligrams a litre of a disinfectant, or of carbon dioxide in the air", []string{"dilute", "ventilate"}},
	{"turnaround", "the days a room stands empty between emptying one crop and filling the next, for the cook-out, the wash and the refill", []string{"board", "lint"}},
	{"occupancy", "the share of the days a room holds a crop; the rooms are what a farm pays for, so it wants them full", []string{"board"}},
	{"spent substrate", "the compost or blocks left when a crop is done, sold on to gardeners and growers as a soil conditioner", []string{"spent"}},
	{"watering", "wetting the casing between flushes to make up the water the mushrooms took and the air dried off", []string{"water"}},
	{"duct", "the perforated sleeve along a room that blows the cooled air out evenly over the beds", []string{"duct"}},
}

// fold makes a term comparable: lower case, hyphens and spaces alike.
func fold(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(s), "-", " ")), " ")
}

func explainCommand(e env, args []string) error {
	fs := flags("explain")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		names := make([]string, len(glossary))
		for i, t := range glossary {
			names[i] = t.name
		}
		sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
		fmt.Fprintf(e.stdout, "Terms: %s.\n", strings.Join(names, ", "))
		return nil
	}
	want := fold(strings.Join(words, " "))
	var near []string
	for _, t := range glossary {
		if fold(t.name) == want {
			fmt.Fprintf(e.stdout, "%s: %s.\n", capital(t.name), t.meaning)
			see := make([]string, len(t.see))
			for i, c := range t.see {
				see[i] = "casingworks " + c
			}
			fmt.Fprintf(e.stdout, "See %s.\n", strings.Join(see, ", "))
			return nil
		}
		if strings.Contains(fold(t.name), want) {
			near = append(near, t.name)
		}
	}
	if len(near) == 0 {
		// No name holds the word: offer the terms whose meaning does.
		for _, t := range glossary {
			if strings.Contains(fold(t.meaning), want) {
				near = append(near, t.name)
			}
		}
	}
	if len(near) > 0 {
		return usagef("no term %q; perhaps %s", strings.Join(words, " "), strings.Join(near, ", "))
	}
	return usagef("no term %q; casingworks explain lists them", strings.Join(words, " "))
}
