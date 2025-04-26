package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const hollowLane = examples + "hollow-lane.json"

func TestInfoSumsUpTheExampleFarm(t *testing.T) {
	r := run("info", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "room", "beds", "fills", "picked", "efficiency", "now",
		"1     336 m2  3      22.6 t  87.6%       white, day 36", "brown, day 1",
		"Hollow Lane: 6 rooms and 18 fills, 117.3 t picked.",
		"Efficiency is over the crops emptied; now is as of 2025-05-19.")
	lacks(t, r, "problem")
}

func TestInfoOnADayInUSUnits(t *testing.T) {
	r := run("info", hollowLane, "--on", "2025-03-01", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "3617 sq ft", "24.9 short tons", "white, day 6", "empty", "brown, day 20", "as of 2025-03-01.")
	r = run("info", hollowLane, "--on", "2024-12-01")
	if strings.Count(r.out, "empty") != 6 {
		t.Errorf("before the first fill every room is empty:\n%s", r.out)
	}
}

func TestInfoNotesProblems(t *testing.T) {
	rec := writeTemp(t, "farm.json", `{"farm": "Test", "rooms": [{"name": "1", "length_m": 22, "width_m": 6.4,
		"height_m": 4.6, "rows": 2, "tiers": 6, "bed_width_m": 1.4, "bed_length_m": 20, "floor_m": 0.3, "gap_m": 0.62}],
		"fills": [{"room": "2", "species": "white", "filled": "2025-01-06", "substrate_kg": 1000}]}`)
	r := run("info", rec)
	code(t, r, cli.OK)
	contains(t, r, "1 room and 1 fill, 0.0 t picked.", "The record has 1 problem; casingworks lint lists them.")
}

func TestInfoJSON(t *testing.T) {
	var doc map[string]any
	r := run("info", "--json", hollowLane)
	code(t, r, cli.OK)
	decode(t, r, &doc)
	rooms := doc["rooms"].([]any)
	six := rooms[5].(map[string]any)
	now := six["now"].(map[string]any)
	if doc["farm"] != "Hollow Lane" || doc["fills"] != 18.0 || doc["problems"] != 0.0 || now["species"] != "brown" || now["day"] != 1.0 {
		t.Errorf("doc %v", doc)
	}
	if e := six["efficiency"].(float64); e < 0.8 || e > 0.95 {
		t.Errorf("efficiency %v", e)
	}
}

func TestInfoRefusals(t *testing.T) {
	refused(t, run("info"), "give one farm record")
	refused(t, run("info", hollowLane, "--on", "May"), "--on")
	bad := writeTemp(t, "bad.json", "{\n\"farm\": \"A\",\n\"room\": []}")
	r := run("info", bad)
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, `bad.json: json: unknown field "room"`) {
		t.Errorf("err %s", r.err)
	}
	code(t, run("info", "missing.json"), cli.Failed)
}
