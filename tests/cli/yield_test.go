package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestYieldPartWayThrough(t *testing.T) {
	r := run("yield", "--species", "white", "--substrate", "32t", "--picked", "4600kg,3100kg", "--area", "336m2")
	code(t, r, cli.OK)
	contains(t, r, "measure", "so far", "whole crop", "7700 kg", "9240 kg", "75.2%", "90.2%", "241 kg/t",
		"22.9 kg/m2", "27.5 kg/m2", "2 flushes of 3 in; the whole crop is projected", "White button usually gives 75% to 100%.")
}

func TestYieldDoneAndShort(t *testing.T) {
	r := run("yield", "--species", "white", "--substrate", "32t", "--picked", "3800kg, 2300kg, 1100kg")
	code(t, r, cli.Findings)
	contains(t, r, "All 3 flushes of White button are in.", "Check: the crop came to an efficiency of 70%, under the 75%")
	lacks(t, r, "square metre")
	r = run("yield", "--species", "white", "--substrate", "32t", "--picked", "3000kg")
	code(t, r, cli.Findings)
	contains(t, r, "Check: the crop points to an efficiency of 59%")
}

func TestYieldOnBlocksAndJSON(t *testing.T) {
	var doc map[string]any
	r := run("yield", "--json", "--species", "oyster", "--substrate", "2000kg", "--picked", "500kg", "--area", "40m2")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["done"] != false || doc["per_m2_kg"].(float64) != 12.5 || doc["flushes"].(float64) != 1 {
		t.Errorf("got %v", doc)
	}
	r = run("yield", "--units", "us", "--species", "white", "--substrate", "35 short tons", "--picked", "10000lb", "--dry", "30%")
	code(t, r, cli.OK)
	contains(t, r, "lb/short ton")
}

func TestYieldRefusals(t *testing.T) {
	base := []string{"yield", "--species", "white", "--substrate", "32t", "--picked", "4600kg"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	refused(t, run("yield", "--species", "white"), "give the --species, the --substrate and the --picked")
	refused(t, run("yield", "--species", "x", "--substrate", "32t", "--picked", "1kg"), "--species")
	refused(t, run("yield", "--species", "white", "--substrate", "0t", "--picked", "1kg"), "more than zero")
	refused(t, run("yield", "--species", "white", "--substrate", "32t", "--picked", "1kg,lots"), "--picked flush 2")
	refused(t, run("yield", "--species", "white", "--substrate", "32t", "--picked", "1kg,1kg,1kg,1kg"), "gives 3 flushes")
	refused(t, run("yield", "--species", "white", "--substrate", "32t", "--picked", "-1kg"), "not a pick")
	refused(t, run(with("--dry", "x")...), "--dry")
	refused(t, run(with("--area", "0m2")...), "more than zero")
	refused(t, run(with("--json", "--csv")...), "only one of")
	refused(t, run(with("--units", "x")...), "no unit system")
	refused(t, run(with("room")...), "takes no file")
}
