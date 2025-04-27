package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const lintRoom = `{"name": "1", "length_m": 22, "width_m": 6.4, "height_m": 4.6, "rows": 2, "tiers": 6,
	"bed_width_m": 1.4, "bed_length_m": 20, "floor_m": 0.3, "gap_m": 0.62}`

func lintRecord(t *testing.T, fills string) string {
	return writeTemp(t, "farm.json", `{"farm": "Test", "rooms": [`+lintRoom+`], "fills": [`+fills+`]}`)
}

func TestLintACleanRecord(t *testing.T) {
	r := run("lint", "--strict", hollowLane)
	code(t, r, cli.OK)
	if r.out != "../../examples/hollow-lane.json: no problems and no warnings.\n" {
		t.Errorf("out %q", r.out)
	}
	r = run("lint", "--csv", hollowLane)
	code(t, r, cli.OK)
	if r.out != "at,kind,message\n" {
		t.Errorf("csv %q", r.out)
	}
}

func TestLintWarningsCountOnlyWhenStrict(t *testing.T) {
	r := run("lint", hollowLane, "--on", "2025-09-01")
	code(t, r, cli.OK)
	contains(t, r, "fills[17].emptied  warning  the crop has been in 105 days by 2025-09-01, past the 64 Chestnut takes",
		"no problems, 6 warnings.")
	code(t, run("lint", "--strict", hollowLane, "--on", "2025-09-01"), cli.Findings)
}

func TestLintProblemsHoldTheWarningsBack(t *testing.T) {
	rec := lintRecord(t, `{"room": "2", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "picks_kg": [100]},
		{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "picks_kg": [100], "emptied": "2025-02-20"}`)
	r := run("lint", rec)
	code(t, r, cli.Findings)
	contains(t, r, `fills[0].room  problem  there is no room "2"`, "1 problem; the warnings wait until they are put right.")
	lacks(t, r, "efficiency")
	var doc map[string]any
	decode(t, run("lint", "--json", rec), &doc)
	if len(doc["problems"].([]any)) != 1 || len(doc["warnings"].([]any)) != 0 {
		t.Errorf("doc %v", doc)
	}
}

func TestLintJSONWarnings(t *testing.T) {
	rec := lintRecord(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "picks_kg": [100], "emptied": "2025-02-20"}`)
	var doc map[string]any
	r := run("lint", "--json", "--strict", rec)
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	w := doc["warnings"].([]any)
	first := w[0].(map[string]any)
	if len(w) != 1 || first["at"] != "fills[0].picks_kg" || !strings.Contains(first["message"].(string), "efficiency of 1%") {
		t.Errorf("doc %v", doc)
	}
}

func TestLintRefusals(t *testing.T) {
	refused(t, run("lint"), "give one farm record")
	refused(t, run("lint", hollowLane, "--on", "soon"), "--on")
	code(t, run("lint", writeTemp(t, "x.json", "[]")), cli.Failed)
}
