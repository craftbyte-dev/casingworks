package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestDiseaseListsTheCatalogue(t *testing.T) {
	r := run("disease")
	code(t, r, cli.OK)
	contains(t, r, "disease", "agent", "kind", "favoured by", "dry-bubble", "Lecanicillium fungicola",
		"15 to 24 C, humidity 85% and over", "14 to 25 C, humidity 92% and over, wet caps", "any climate",
		"7 diseases of mushroom crops.")
}

func TestDiseaseOfASpecies(t *testing.T) {
	r := run("disease", "--species", "oyster")
	code(t, r, cli.OK)
	contains(t, r, "cobweb", "green-mould", "blotch", "3 diseases of Oyster.")
	lacks(t, r, "dry-bubble", "virus")
	r = run("disease", "--species", "shiitake", "--units", "us")
	contains(t, r, "72 to 90 F", "1 disease of Shiitake.")
}

func TestDiseaseShowsOne(t *testing.T) {
	r := run("disease", "bacterial", "blotch")
	code(t, r, cli.OK)
	contains(t, r, "Pseudomonas tolaasii, a bacterium", "compost, oyster, king, enoki", "wet caps",
		"let caps dry within two or three hours of watering", "avoid cooling the air fast")
	var doc map[string]any
	r = run("disease", "--json", "cobweb")
	decode(t, r, &doc)
	if doc["key"] != "cobweb" || len(doc["controls"].([]any)) != 3 || doc["favoured_by"] != "14 to 25 C, humidity 92% and over, wet caps" {
		t.Errorf("doc %v", doc)
	}
	var list []map[string]any
	r = run("disease", "--json", "--species", "white")
	decode(t, r, &list)
	if len(list) != 7 {
		t.Errorf("%d for white", len(list))
	}
}

func TestDiseaseRefusals(t *testing.T) {
	refused(t, run("disease", "rust"), `"rust" is not a disease`)
	refused(t, run("disease", "cobweb", "--species", "white"), "not both")
	refused(t, run("disease", "--species", "truffle"), "--species")
}
