package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestCompostSumsABlend(t *testing.T) {
	r := run("compost", "straw=10t", "chicken=7t", "gypsum=600kg", "water=37t")
	code(t, r, cli.OK)
	contains(t, r, "wheat straw", "10.00 t", "8.80 t", "broiler chicken litter", "blend", "54.60 t",
		"Moisture 73.8%, nitrogen 1.51% of the dry matter, C:N 26.3, gypsum 4.1% of the dry matter.")
	lacks(t, r, "Check:")
}

func TestCompostSolvesWaterAndNitrogen(t *testing.T) {
	r := run("compost", "--moisture", "74%", "--nitrogen", "1.6%", "--with", "chicken",
		"straw=10t", "chicken=6t", "gypsum=600kg", "water=30t")
	code(t, r, cli.Findings)
	contains(t, r, "Add 5.66 t of water to reach 74% moisture.",
		"Add 1.99 t of broiler chicken litter to reach 1.6% nitrogen.", "Check: moisture")
}

func TestCompostFindingsExitThree(t *testing.T) {
	r := run("compost", "straw=10t", "water=22t")
	code(t, r, cli.Findings)
	contains(t, r, "Check: nitrogen 0.5% of the dry matter is below 1.5%", "Check: gypsum")
}

func TestCompostTakesALaboratoryAnalysis(t *testing.T) {
	r := run("compost", "--analysis", "horse=35%,1.1%,40%", "--analysis", "mine=0.9,0.02,0.4",
		"horse=20t", "mine=1t", "gypsum=400kg")
	contains(t, r, "horse manure with straw bedding", "7.00 t", "mine")
	if r.code != cli.Findings && r.code != cli.OK {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
}

func TestCompostInUSUnitsAndJSON(t *testing.T) {
	r := run("compost", "--units", "us", "straw=10t", "chicken=7t", "gypsum=600kg", "water=37t")
	code(t, r, cli.OK)
	contains(t, r, "11.02 short tons", "475 lb")
	var doc map[string]any
	r = run("compost", "--json", "--moisture", "74%", "--nitrogen", "1.6%", "--with", "chicken",
		"straw=10t", "chicken=7t", "gypsum=600kg", "water=37t")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["moisture"].(float64) != 0.7383 || doc["supplement"] != "chicken" || doc["add_water_kg"].(float64) <= 0 {
		t.Errorf("got %v", doc)
	}
	if len(doc["findings"].([]any)) != 0 {
		t.Errorf("findings: %v", doc["findings"])
	}
}

func TestCompostRefusals(t *testing.T) {
	refused(t, run("compost"), "give the blend")
	refused(t, run("compost", "straw"), "is not key=amount")
	refused(t, run("compost", "sawdust=3t"), `no ingredient "sawdust"`)
	refused(t, run("compost", "straw=3"), "has no unit")
	refused(t, run("compost", "straw=0t"), "more than zero")
	refused(t, run("compost", "water=3t"), "no dry matter")
	refused(t, run("compost", "--nitrogen", "1.6%", "straw=3t"), "--nitrogen and --with together")
	refused(t, run("compost", "--nitrogen", "1.6%", "--with", "sawdust", "straw=3t"), "no ingredient")
	refused(t, run("compost", "--nitrogen", "lots", "--with", "urea", "straw=3t"), "--nitrogen")
	refused(t, run("compost", "--moisture", "lots", "straw=3t"), "--moisture")
	refused(t, run("compost", "--analysis", "horse", "straw=3t"), "is not key=dry matter")
	refused(t, run("compost", "--analysis", "horse=1,2", "straw=3t"), "is not key=dry matter")
	refused(t, run("compost", "--analysis", "horse=35%,1.2,40%", "straw=3t"), "write 1.2% or 0.012")
	refused(t, run("compost", "--analysis", "horse=35%,70%,40%", "straw=3t"), "pass the whole dry matter")
	refused(t, run("compost", "--analysis", "x=1%,1%,140%", "straw=3t"), "not between")
	refused(t, run("compost", "--json", "--markdown", "straw=3t"), "only one of")
	refused(t, run("compost", "--units", "x", "straw=3t"), "no unit system")
	refused(t, run("compost", "--bogus"), "not defined")
}

func TestCompostReportsAnImpossibleSolve(t *testing.T) {
	r := run("compost", "--moisture", "60%", "straw=10t", "water=40t")
	code(t, r, cli.Failed)
	if r.err == "" {
		t.Fatal("no message")
	}
	r = run("compost", "--nitrogen", "1.6%", "--with", "straw", "straw=10t", "water=20t")
	code(t, r, cli.Failed)
}
