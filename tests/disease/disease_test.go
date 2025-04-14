package disease_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/disease"
	"github.com/craftbyte-dev/casingworks/species"
)

func TestTheCatalogueHoldsTogether(t *testing.T) {
	keys := map[string]bool{}
	for _, k := range species.Keys() {
		keys[k] = true
	}
	keys[string(species.Compost)] = true
	keys[string(species.Blocks)] = true
	seen := map[string]bool{}
	for _, d := range disease.All() {
		if seen[d.Key] {
			t.Errorf("%s twice", d.Key)
		}
		seen[d.Key] = true
		if d.Name == "" || d.Agent == "" || d.Signs == "" || d.Spread == "" || len(d.Controls) == 0 || len(d.Hosts) == 0 {
			t.Errorf("%s is missing a field", d.Key)
		}
		for _, h := range d.Hosts {
			if !keys[h] {
				t.Errorf("%s takes %q, which is no species or substrate", d.Key, h)
			}
		}
		c := d.Favours
		if c.TempHigh > 0 && c.TempLow >= c.TempHigh || c.Humidity < 0 || c.Humidity >= 1 {
			t.Errorf("%s favoured by %+v", d.Key, c)
		}
		switch d.Kind {
		case "fungus", "mould", "bacterium", "virus":
		default:
			t.Errorf("%s is a %q", d.Key, d.Kind)
		}
	}
}

func TestOfASpecies(t *testing.T) {
	names := func(s string) string {
		sp, err := species.Find(s)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, d := range disease.Of(sp) {
			out = append(out, d.Key)
		}
		return strings.Join(out, " ")
	}
	if got := names("white"); got != "dry-bubble wet-bubble cobweb green-mould blotch virus lipstick" {
		t.Errorf("white: %s", got)
	}
	if got := names("oyster"); got != "cobweb green-mould blotch" {
		t.Errorf("oyster: %s", got)
	}
	// Shiitake is on blocks and takes the moulds of blocks, but no casing disease.
	if got := names("shiitake"); got != "green-mould" {
		t.Errorf("shiitake: %s", got)
	}
}

func TestFind(t *testing.T) {
	for _, name := range []string{"cobweb", "Cob Web", "cladobotryum mycophilum", "DRY-BUBBLE", "dry bubble", "Bacterial blotch"} {
		if _, err := disease.Find(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, name := range []string{"", "rust", "  "} {
		if _, err := disease.Find(name); err == nil || !strings.Contains(err.Error(), "cobweb") {
			t.Errorf("%q: %v", name, err)
		}
	}
	if k := disease.Keys(); k[0] != "blotch" || len(k) != len(disease.All()) {
		t.Errorf("keys %v", k)
	}
}

func TestClimateAny(t *testing.T) {
	v, _ := disease.Find("virus")
	b, _ := disease.Find("blotch")
	if v.Favours.Any() || !b.Favours.Any() {
		t.Error("a virus has no climate; blotch has wet caps")
	}
	all := disease.All()
	all[0].Name = "changed"
	if disease.All()[0].Name == "changed" {
		t.Error("All hands out the catalogue itself")
	}
}
