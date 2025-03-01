package cli

import (
	"strconv"
	"strings"

	"github.com/craftbyte-dev/casingworks/compost"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("compost", command{
		summary: "sum a phase I compost blend and work out the water and nitrogen it needs",
		usage: "casingworks compost [--analysis key=dry,n,c]... [--moisture M] [--nitrogen N --with KEY]\n" +
			"       [--units us] [--json|--csv|--markdown] <key=amount>...",
		run: compostCommand,
	})
	examples["compost"] = `casingworks compost --moisture 74% --nitrogen 1.6% --with chicken straw=10t chicken=6t gypsum=600kg water=30t`
}

// repeated is an option that may be given more than once.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, " ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

func compostCommand(e env, args []string) error {
	fs := flags("compost")
	var analyses repeated
	fs.Var(&analyses, "analysis", "a laboratory's analysis, key=dry matter,nitrogen,carbon; may be repeated")
	moisture := fs.String("moisture", "", "work out the water that brings the blend to this moisture")
	nitrogen := fs.String("nitrogen", "", "work out the supplement that brings the nitrogen to this share of the dry matter")
	with := fs.String("with", "", "the supplement for --nitrogen")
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
	table := map[string]compost.Ingredient{}
	for _, a := range analyses {
		in, err := analysis(a)
		if err != nil {
			return err
		}
		table[in.Key] = in
	}
	if len(words) == 0 {
		return usagef("give the blend as key=amount, such as straw=10t chicken=6t")
	}
	var parts []compost.Part
	for _, w := range words {
		key, amount, ok := strings.Cut(w, "=")
		if !ok {
			return usagef("%q is not key=amount", w)
		}
		in, err := ingredient(table, key)
		if err != nil {
			return err
		}
		kg, err := units.Positive(amount, units.Mass)
		if err != nil {
			return usagef("%s: %v", key, err)
		}
		parts = append(parts, compost.Part{Ingredient: in, Fresh: kg})
	}
	b, err := compost.Mix(parts)
	if err != nil {
		return usagef("%v", err)
	}
	if (*nitrogen == "") != (*with == "") {
		return usagef("give --nitrogen and --with together")
	}
	var water, supplement float64
	var sup compost.Ingredient
	if *moisture != "" {
		m, err := share("moisture", *moisture)
		if err != nil {
			return err
		}
		if water, err = compost.WaterFor(b, m); err != nil {
			return err
		}
	}
	if *nitrogen != "" {
		n, err := share("nitrogen", *nitrogen)
		if err != nil {
			return err
		}
		if sup, err = ingredient(table, *with); err != nil {
			return err
		}
		if supplement, err = compost.SupplementFor(b, sup, n); err != nil {
			return err
		}
	}
	findings := b.Check(compost.PhaseOne)
	if *out.json {
		doc := map[string]any{
			"fresh_kg": round(b.Fresh, 1), "dry_kg": round(b.Dry, 1), "water_kg": round(b.Water, 1),
			"moisture": round(b.Moisture(), 4), "nitrogen": round(b.NitrogenShare(), 5),
			"c_to_n": round(b.CarbonToNitrogen(), 2), "gypsum": round(b.GypsumShare(), 4),
			"findings": append([]string{}, findings...),
		}
		if *moisture != "" {
			doc["add_water_kg"] = round(water, 1)
		}
		if *nitrogen != "" {
			doc["add_supplement_kg"] = round(supplement, 1)
			doc["supplement"] = sup.Key
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"ingredient", "fresh", "dry", "nitrogen", "carbon"}}
		for _, p := range b.Parts {
			dry := p.Fresh * p.DryMatter
			sh.row(p.Name, sys.Tonnage(p.Fresh, 2), sys.Tonnage(dry, 2), sys.Write(dry*p.Nitrogen, units.Mass, 0),
				sys.Write(dry*p.Carbon, units.Mass, 0))
		}
		sh.row("blend", sys.Tonnage(b.Fresh, 2), sys.Tonnage(b.Dry, 2), sys.Write(b.Nitrogen, units.Mass, 0),
			sys.Write(b.Carbon, units.Mass, 0))
		sh.note("Moisture %s, nitrogen %s of the dry matter, C:N %s, gypsum %s of the dry matter.",
			percent(b.Moisture(), 1), percent(b.NitrogenShare(), 2), number(b.CarbonToNitrogen(), 1), percent(b.GypsumShare(), 1))
		if *moisture != "" {
			sh.note("Add %s of water to reach %s moisture.", sys.Tonnage(water, 2), *moisture)
		}
		if *nitrogen != "" {
			sh.note("Add %s of %s to reach %s nitrogen.", sys.Tonnage(supplement, 2), sup.Name, *nitrogen)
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

// ingredient finds a material in a farm's own analyses first, then in the table.
func ingredient(table map[string]compost.Ingredient, key string) (compost.Ingredient, error) {
	if in, ok := table[strings.ToLower(strings.TrimSpace(key))]; ok {
		return in, nil
	}
	in, err := compost.Find(key)
	if err != nil {
		return compost.Ingredient{}, usagef("%v", err)
	}
	return in, nil
}

// analysis reads key=dry,n,c, each a percentage or a share, into an ingredient that takes
// the table's name when the key is one it knows.
func analysis(text string) (compost.Ingredient, error) {
	key, figures, ok := strings.Cut(text, "=")
	key = strings.ToLower(strings.TrimSpace(key))
	f := strings.Split(figures, ",")
	if !ok || key == "" || len(f) != 3 {
		return compost.Ingredient{}, usagef("--analysis: %q is not key=dry matter,nitrogen,carbon", text)
	}
	var v [3]float64
	for i, s := range f {
		x, err := fraction(s)
		if err != nil {
			return compost.Ingredient{}, usagef("--analysis %s: %v", key, err)
		}
		v[i] = x
	}
	in := compost.Ingredient{Key: key, Name: key, DryMatter: v[0], Nitrogen: v[1], Carbon: v[2]}
	if known, err := compost.Find(key); err == nil {
		in.Name, in.Gypsum = known.Name, known.Gypsum
	}
	if err := in.Check(); err != nil {
		return compost.Ingredient{}, usagef("--analysis: %v", err)
	}
	return in, nil
}

// fraction reads a share that is always a percentage when it carries a %, and a fraction
// when it is a bare number at or under one: nitrogen is 1.2% or 0.012, never 1.2.
func fraction(s string) (float64, error) {
	t := strings.TrimSpace(s)
	if strings.HasSuffix(t, "%") {
		return units.Fraction(t)
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || v < 0 || v > 1 {
		return 0, usagef("%q is not a share: write 1.2%% or 0.012", s)
	}
	return v, nil
}
