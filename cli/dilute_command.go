package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/casingworks/hygiene"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("dilute", command{
		summary: "make up a disinfectant from its concentrate, or set and check a dosing pump",
		usage: "casingworks dilute [--product P (--use U | --strength S) [--make V] [--concentrate S] | --ratio 1:N]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: diluteCommand,
	})
	examples["dilute"] = `casingworks dilute --product hypochlorite --use footbath --make 50L`
}

// liquid writes a volume of liquid: litres or millilitres, or US gallons or fluid ounces.
func liquid(sys units.System, m3 float64) string {
	if sys.Name == "us" {
		if gal := m3 / units.USGallon; gal >= 1 {
			return number(gal, 2) + " gal"
		}
		return number(m3/(units.USGallon/128), 1) + " fl oz"
	}
	if m3 >= 0.001 {
		return number(m3*1000, 2) + " L"
	}
	return number(m3*1e6, 0) + " mL"
}

// ppm writes a strength.
func ppm(v float64) string {
	if v >= 10000 {
		return number(v/1e4, 1) + "%"
	}
	return units.Grouped(v) + " ppm"
}

// ratioOption reads a pump's ratio, written 1:500, 1/500 or 500.
func ratioOption(text string) (float64, error) {
	t := strings.TrimSpace(text)
	for _, sep := range []string{":", "/"} {
		if a, b, ok := strings.Cut(t, sep); ok && strings.TrimSpace(a) == "1" {
			t = b
		}
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
	if err != nil || !(v >= 1) || math.IsInf(v, 0) {
		return 0, usagef("--ratio: %q is not a pump ratio such as 1:500", text)
	}
	return v, nil
}

func diluteCommand(e env, args []string) error {
	fs := flags("dilute")
	name := fs.String("product", "", "the disinfectant")
	useKey := fs.String("use", "", "the job it is made up for")
	strengthText := fs.String("strength", "", "a strength of your own, such as 200ppm or 0.5%")
	concText := fs.String("concentrate", "", "the concentrate's strength, where the label differs")
	makeText := fs.String("make", "", "the batch to make up, such as 50L")
	ratioText := fs.String("ratio", "", "check the strength a dosing pump at this ratio gives")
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
	if *name == "" {
		if *useKey != "" || *strengthText != "" || *makeText != "" || *ratioText != "" || *concText != "" {
			return usagef("give the --product")
		}
		return listProducts(e, out)
	}
	p, err := hygiene.Find(*name)
	if err != nil {
		return usagef("--product: %v", err)
	}
	conc := p.Strength
	if *concText != "" {
		if conc, err = positive("concentrate", *concText, units.Concentration); err != nil {
			return err
		}
	}
	var use hygiene.Use
	want := 0.0
	switch {
	case *useKey != "" && *strengthText != "":
		return usagef("give the --use or a --strength, not both")
	case *useKey != "":
		if use, err = p.Use(*useKey); err != nil {
			return usagef("--use: %v", err)
		}
		want = use.Strength
	case *strengthText != "":
		if want, err = positive("strength", *strengthText, units.Concentration); err != nil {
			return err
		}
	case *ratioText == "":
		return usagef("give the --use, a --strength or a pump --ratio to check")
	}
	sh := sheet{head: []string{"measure", "value"}}
	doc := map[string]any{"product": p.Key, "concentrate_ppm": conc}
	findings := []string{}
	if *ratioText != "" {
		ratio, err := ratioOption(*ratioText)
		if err != nil {
			return err
		}
		got, err := hygiene.Strength(conc, ratio)
		if err != nil {
			return usagef("--ratio: %v", err)
		}
		sh.row("pump at", "1:"+units.Grouped(ratio))
		sh.row("gives", ppm(got))
		doc["ratio"], doc["gives_ppm"] = ratio, round(got, 1)
		if want > 0 {
			sh.row("wanted", ppm(want))
			if off := got/want - 1; math.Abs(off) > 0.2 {
				word := "strong"
				if off < 0 {
					word = "weak"
				}
				findings = append(findings, fmt.Sprintf("the pump gives %s, %s too %s; set it to 1:%s",
					ppm(got), percent(math.Abs(off), 0), word, units.Grouped(math.Round(conc/want))))
			}
		}
	}
	if want > 0 && *ratioText == "" {
		volume := 0.0
		if *makeText != "" {
			if volume, err = positive("make", *makeText, units.Volume); err != nil {
				return err
			}
		}
		b, err := hygiene.Make(conc, want, math.Max(volume, 1e-3))
		if err != nil {
			return usagef("%v", err)
		}
		if volume > 0 {
			sh.row("concentrate", liquid(sys, b.Concentrate))
			sh.row("water", liquid(sys, b.Water))
			sh.row("makes", liquid(sys, volume))
			doc["concentrate_l"], doc["water_l"] = round(b.Concentrate*1000, 4), round(b.Water*1000, 3)
		}
		sh.row("strength", ppm(want))
		sh.row("pump ratio", "1:"+units.Grouped(math.Round(b.Ratio)))
		doc["strength_ppm"], doc["ratio"] = want, round(b.Ratio, 1)
	}
	if use.Contact > 0 {
		sh.row("keep wet", number(use.Contact, 0)+" min")
		doc["contact_min"] = use.Contact
	}
	doc["findings"] = findings
	if *out.json {
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh.note("%s at %s %s as bought.", p.Name, ppm(conc), p.Active)
		if use.Note != "" {
			sh.note("For %s: %s.", use.Key, use.Note)
		}
		sh.note("Take care: %s.", p.Warning)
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

func listProducts(e env, out output) error {
	if *out.json {
		var docs []map[string]any
		for _, p := range hygiene.All() {
			uses := map[string]float64{}
			for _, u := range p.Uses {
				uses[u.Key] = u.Strength
			}
			docs = append(docs, map[string]any{"product": p.Key, "name": p.Name, "concentrate_ppm": p.Strength, "uses_ppm": uses})
		}
		return writeJSON(e, docs)
	}
	sh := sheet{head: []string{"product", "as bought", "use", "strength", "keep wet"}}
	for _, p := range hygiene.All() {
		for i, u := range p.Uses {
			first, bought := "", ""
			if i == 0 {
				first, bought = p.Key, ppm(p.Strength)
			}
			wet := ""
			if u.Contact > 0 {
				wet = number(u.Contact, 0) + " min"
			}
			sh.row(first, bought, u.Key, ppm(u.Strength), wet)
		}
	}
	sh.note("Give a --product and its --use to make a batch up.")
	return out.write(e, sh)
}
