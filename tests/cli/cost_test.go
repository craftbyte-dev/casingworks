package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

var costed = []string{"cost", "--substrate", "32t", "--picked", "9200kg", "--compost", "95", "--casing", "17m3",
	"--casing-price", "38", "--wage", "14", "--energy", "2600", "--power", "0.22"}

func TestCostOfACrop(t *testing.T) {
	r := run(append(costed, "--price", "2.6")...)
	code(t, r, cli.OK)
	contains(t, r, "line", "cost", "share", "a kilogram", "compost     3040   27.8%  0.330", "picking     5855   53.5%  0.636",
		"all         10953  100%   1.190", "9200 kg picked from 32.0 t of compost.", "The biggest cost is picking, at 53% of the whole.",
		"At 2.60 a kilogram the crop clears 12967.")
	lacks(t, r, "spawn", "packing", "fixed")
}

func TestCostOverThePriceIsAFinding(t *testing.T) {
	r := run("cost", "--substrate", "32t", "--species", "white", "--compost", "95", "--wage", "14", "--spawn-price", "3.1", "--price", "0.8")
	code(t, r, cli.Findings)
	contains(t, r, "8960 kg picked", "spawn       595", "Check: the crop costs 1.14 a kilogram, over the 0.80 it sells at.")
	r = run(append(costed, "--units", "us")...)
	contains(t, r, "20283 lb picked from 35.3 short tons")
}

func TestCostJSON(t *testing.T) {
	var doc map[string]any
	r := run(append(costed, "--json", "--price", "2", "--fixed", "400", "--packing", "0.05")...)
	code(t, r, cli.OK)
	decode(t, r, &doc)
	lines := doc["lines"].(map[string]any)
	if lines["fixed"] != 400.0 || lines["packing"] != 460.0 || doc["total"] != 11812.55 || doc["margin"] != 6587.45 {
		t.Errorf("doc %v", doc)
	}
}

func TestCostRefusals(t *testing.T) {
	refused(t, run("cost", "--picked", "1t"), "give the --substrate")
	refused(t, run("cost", "--substrate", "32t"), "give the crop --picked or the --species")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--species", "white"), "not both")
	refused(t, run("cost", "--substrate", "32t", "--species", "truffle"), "--species")
	refused(t, run("cost", "--substrate", "32t", "--picked", "0kg"), "--picked")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--wage", "lots"), "--wage")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--price", "-1"), "--price")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--pick-rate", "0kg"), "--pick-rate")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--casing", "x"), "--casing")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--hours", "x"), "--hours")
	refused(t, run("cost", "--substrate", "32t", "--picked", "1t", "--spawn-rate", "x"), "--spawn-rate")
}
