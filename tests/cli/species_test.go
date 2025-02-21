package cli_test

import (
	"encoding/csv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestSpeciesListsTheCatalogue(t *testing.T) {
	r := run("species")
	code(t, r, cli.OK)
	contains(t, r, "key", "white", "Agaricus bisporus", "compost", "75% to 100%",
		"shiitake", "124 to 159", "Efficiency is fresh mushrooms over dry substrate")
}

func TestSpeciesFiltersBySubstrate(t *testing.T) {
	r := run("species", "--substrate", "compost")
	code(t, r, cli.OK)
	contains(t, r, "white", "brown")
	lacks(t, r, "shiitake", "oyster")
	refused(t, run("species", "--substrate", "logs"), "neither compost nor blocks")
	refused(t, run("species", "--substrate", "compost", "white"), "not both")
}

func TestOneSpeciesShowsItsStages(t *testing.T) {
	r := run("species", "white", "button")
	code(t, r, cli.OK)
	contains(t, r, "spawn run", "22 to 25 C", "24 to 27 C", "90 to 95%", "15 000 ppm",
		"pinning", "16 to 18 C", "1200 ppm", "3 flushes about 7 days apart, 49 to 64 days",
		"Note: picked closed")
	r = run("species", "--units", "us", "Lion's mane")
	code(t, r, cli.OK)
	contains(t, r, "incubation", "70 to 75 F", "-", "yes", "2 flushes")
	r = run("species", "maitake")
	code(t, r, cli.OK)
	contains(t, r, "One flush, 50 to 73 days")
	refused(t, run("species", "truffle"), `no species "truffle"`)
}

func TestSpeciesJSON(t *testing.T) {
	var docs []map[string]any
	r := run("species", "--json", "--substrate", "blocks")
	code(t, r, cli.OK)
	decode(t, r, &docs)
	if len(docs) != 8 {
		t.Fatalf("%d species on blocks", len(docs))
	}
	var one map[string]any
	r = run("species", "--json", "--units", "us", "white")
	code(t, r, cli.OK)
	decode(t, r, &one)
	stages := one["stages"].([]any)
	run1 := stages[0].(map[string]any)
	if air := run1["air"].([]any); air[0].(float64) != 71.6 || run1["bed"] == nil {
		t.Errorf("spawn run in F: %v", run1)
	}
	if one["temperature_unit"] != "F" || one["flushes"].(float64) != 3 {
		t.Errorf("got %v", one)
	}
	r = run("species", "--json", "enoki")
	decode(t, r, &one)
	fruit := one["stages"].([]any)[2].(map[string]any)
	if _, ok := fruit["bed"]; ok {
		t.Errorf("a stage without a bed band should leave it out: %v", fruit)
	}
}

func TestSpeciesCSVAndMarkdown(t *testing.T) {
	r := run("species", "--csv", "shiitake")
	code(t, r, cli.OK)
	rows, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
	if err != nil || len(rows) != 4 || rows[0][0] != "stage" || rows[1][0] != "incubation" {
		t.Fatalf("csv: %v %v", rows, err)
	}
	lacks(t, r, "Note:")
	r = run("species", "--markdown", "oyster")
	code(t, r, cli.OK)
	contains(t, r, "| stage | air |", "|---|---|", "| primordia |", "Note: long stems")
}
