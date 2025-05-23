package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestSpentFromTheRecord(t *testing.T) {
	r := run("spent", "--record", hollowLane, "--year", "2025")
	code(t, r, cli.OK)
	contains(t, r, "spent compost      760 t", "heaped             1382 m3", "nitrogen           5322 kg",
		"land to spread on  31.3 ha", "From 18 fills in ../../examples/hollow-lane.json filled in 2025;",
		"at 170 kg a hectare a year.")
	refused(t, run("spent", "--record", hollowLane, "--year", "2024"), "no fills in 2024")
	r = run("spent", "--record", hollowLane)
	contains(t, r, "From 18 fills in ../../examples/hollow-lane.json;")
}

func TestSpentFromFillsInUSUnits(t *testing.T) {
	r := run("spent", "--fills", "52", "--substrate", "32t", "--area", "336m2", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "2421 short tons", "141033 cu ft", "33897 lb", "223.5 acres", "From 52 fills of 35.3 short tons;")
	var doc map[string]any
	r = run("spent", "--json", "--fills", "1", "--substrate", "1t", "--limit", "90")
	decode(t, r, &doc)
	if doc["tonnes"] != 0.9 || doc["n_kg"] != 6.0 || doc["hectares"] != 0.1 {
		t.Errorf("doc %v", doc)
	}
}

func TestSpentRefusals(t *testing.T) {
	refused(t, run("spent"), "give the --fills and the --substrate")
	refused(t, run("spent", "--record", hollowLane, "--fills", "2"), "not both")
	refused(t, run("spent", "--fills", "2", "--substrate", "x"), "--substrate")
	refused(t, run("spent", "--fills", "2", "--substrate", "1t", "--area", "x"), "--area")
	refused(t, run("spent", "--fills", "-2", "--substrate", "1t"), "1 to 10000 fills")
	refused(t, run("spent", "--fills", "2", "--substrate", "1t", "--limit", "x"), "--limit")
	code(t, run("spent", "--record", "missing.json"), cli.Failed)
}
