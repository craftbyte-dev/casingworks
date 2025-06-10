package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestDryALoad(t *testing.T) {
	r := run("dry", "--fresh", "600kg", "--species", "shiitake", "--air", "55C", "--slice", "6mm", "--trays", "24m2")
	code(t, r, cli.OK)
	contains(t, r, "dried             80.0 kg (13.3% of the fresh)", "water driven off  520 kg", "heat burned       764 kWh",
		"a load            192 kg in 16.1 h", "loads             4",
		"600 kg of Shiitake at 88% water, dried to 10% on air at 55 C, slices 6 mm thick.",
		"It takes 7.5 fresh to one dried, and 9.55 kWh of heat for each kg dried.")
	lacks(t, r, "Check:")
	// A moisture given stands in for the species'.
	r = run("dry", "--fresh", "100kg", "--moisture", "90%")
	code(t, r, cli.OK)
	contains(t, r, "11.1 kg", "100 kg of the crop at 90% water")
}

func TestDryFindings(t *testing.T) {
	r := run("dry", "--fresh", "600kg", "--species", "white", "--air", "65C", "--target", "14%", "--units", "us")
	code(t, r, cli.Findings)
	contains(t, r, "slices 0.20 in thick", "6.50 kWh of heat for each lb dried",
		"Check: air at 149 F darkens the caps and hardens them outside; keep it to 140 F.",
		"Check: dried to 14% the crop will mould in store; take it to 12% or under.")
	code(t, run("dry", "--fresh", "600kg", "--species", "white", "--air", "60C", "--target", "12%"), cli.OK)
	var doc map[string]any
	r = run("dry", "--json", "--fresh", "600kg", "--species", "shiitake", "--trays", "24m2")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["dried_kg"] != 80.0 || doc["loads"] != 4.0 || doc["moisture"] != 0.88 || len(doc["findings"].([]any)) != 0 {
		t.Errorf("doc %v", doc)
	}
}

func TestDryRefusals(t *testing.T) {
	refused(t, run("dry"), "give the --fresh crop")
	refused(t, run("dry", "--fresh", "10kg"), "give the --species or its --moisture")
	refused(t, run("dry", "--fresh", "10kg", "--species", "truffle"), "--species")
	refused(t, run("dry", "--fresh", "10", "--species", "white"), "--fresh")
	refused(t, run("dry", "--fresh", "10kg", "--moisture", "x"), "--moisture")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--target", "x"), "--target")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--air", "50"), "--air")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--slice", "x"), "--slice")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--trays", "12"), "--trays")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--load", "-1"), "--load")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--efficiency", "x"), "--efficiency")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "--air", "95C"), "30 to 90 C")
	refused(t, run("dry", "--fresh", "10kg", "--species", "white", "extra"), "")
}
