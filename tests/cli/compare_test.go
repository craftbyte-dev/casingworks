package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestCompareRanksTheRooms(t *testing.T) {
	r := run("compare", "--behind", "3%", hollowLane)
	code(t, r, cli.Findings)
	contains(t, r, "room", "crops", "efficiency", "against the farm", "picked in all",
		"2     2      92.3%       +4.5", "4     2      83.9%       -3.9", "The farm averages 87.9% over 12 crops emptied.",
		"Check: room 4 runs 3.9 points behind the farm over 2 crops.")
	if strings.Index(r.out, "92.3%") > strings.Index(r.out, "83.9%") {
		t.Error("best first")
	}
	r = run("compare", hollowLane)
	code(t, r, cli.OK)
	lacks(t, r, "Check:")
}

func TestCompareJSON(t *testing.T) {
	var doc map[string]any
	r := run("compare", "--json", "--behind", "1%", hollowLane)
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	rooms := doc["rooms"].([]any)
	last := rooms[len(rooms)-1].(map[string]any)
	if len(rooms) != 6 || last["room"] != "4" || doc["farm_efficiency"] != 0.8785 || len(doc["findings"].([]any)) != 2 {
		t.Errorf("doc %v", doc)
	}
}

func TestCompareRefusals(t *testing.T) {
	refused(t, run("compare"), "give one farm record")
	refused(t, run("compare", hollowLane, "--behind", "x"), "--behind")
	rec := lintRecord(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000}`)
	refused(t, run("compare", rec), "no crop emptied to compare")
	code(t, run("compare", "missing.json"), cli.Failed)
}
