package cli

import (
	"strings"

	"github.com/craftbyte-dev/casingworks/disease"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("disease", command{
		summary: "list the diseases and moulds of a crop, or show one's signs, climate and controls",
		usage:   "casingworks disease [--species S] [--units us] [--json|--csv|--markdown] [name]",
		run:     diseaseCommand,
	})
	examples["disease"] = `casingworks disease cobweb`
}

// climateText says what climate a disease is favoured by.
func climateText(sys units.System, c disease.Climate) string {
	var parts []string
	if c.TempHigh > 0 {
		parts = append(parts, band(sys, c.TempLow, c.TempHigh))
	}
	if c.Humidity > 0 {
		parts = append(parts, "humidity "+percent(c.Humidity, 0)+" and over")
	}
	if c.WetCaps {
		parts = append(parts, "wet caps")
	}
	if len(parts) == 0 {
		return "any climate"
	}
	return strings.Join(parts, ", ")
}

func diseaseDoc(sys units.System, d disease.Disease) map[string]any {
	doc := map[string]any{"key": d.Key, "name": d.Name, "agent": d.Agent, "kind": d.Kind, "hosts": d.Hosts,
		"signs": d.Signs, "spread": d.Spread, "favoured_by": climateText(sys, d.Favours), "controls": d.Controls}
	return doc
}

func diseaseCommand(e env, args []string) error {
	fs := flags("disease")
	name := fs.String("species", "", "list only the diseases of this species")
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
		if *name != "" {
			return usagef("give a disease or --species, not both")
		}
		d, err := disease.Find(strings.Join(words, " "))
		if err != nil {
			return usagef("%v", err)
		}
		if *out.json {
			return writeJSON(e, diseaseDoc(sys, d))
		}
		sh := sheet{head: []string{"field", "value"}}
		sh.row("name", d.Name)
		sh.row("agent", d.Agent+", a "+d.Kind)
		sh.row("takes", strings.Join(d.Hosts, ", "))
		sh.row("signs", d.Signs)
		sh.row("spread by", d.Spread)
		sh.row("favoured by", climateText(sys, d.Favours))
		for i, c := range d.Controls {
			label := ""
			if i == 0 {
				label = "controls"
			}
			sh.row(label, c)
		}
		return out.write(e, sh)
	}
	list := disease.All()
	scope := "mushroom crops"
	if *name != "" {
		sp, err := species.Find(*name)
		if err != nil {
			return usagef("--species: %v", err)
		}
		list = disease.Of(sp)
		scope = sp.Name
	}
	if *out.json {
		docs := make([]map[string]any, len(list))
		for i, d := range list {
			docs[i] = diseaseDoc(sys, d)
		}
		return writeJSON(e, docs)
	}
	sh := sheet{head: []string{"disease", "agent", "kind", "favoured by"}}
	for _, d := range list {
		sh.row(d.Key, d.Agent, d.Kind, climateText(sys, d.Favours))
	}
	sh.note("%s of %s. Give one's name for its signs and controls.", capital(plural(len(list), "disease")), scope)
	return out.write(e, sh)
}
