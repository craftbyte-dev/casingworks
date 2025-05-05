package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestYieldsBestFirst(t *testing.T) {
	r := run("yields", "--done", "--sort", "efficiency", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "room", "species", "filled", "emptied", "flushes", "picked", "efficiency", "a tonne", "a square metre",
		"2     white    2025-01-13  2025-02-27  3        9463 kg  92.4%       296 kg/t  28.2 kg/m2",
		"12 crops, 108.0 t picked at 87.9% over all.",
		"The best crop, room 2 filled on 2025-01-13, beat the worst, room 4 filled on 2025-01-27, by 9.6 points.")
	lacks(t, r, " in ", "--done lists")
	if strings.Index(r.out, "92.4%") > strings.Index(r.out, "82.8%") {
		t.Error("best first")
	}
}

func TestYieldsOfOneRoomInPounds(t *testing.T) {
	r := run("yields", "--room", "1", "--units", "us", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "20100 lb", "570 lb/short ton", "5.6 lb/sq ft", "in          1        10304 lb",
		"3 crops, 24.9 short tons picked", "Crops still in count what is picked so far")
	r = run("yields", "--species", "chestnut", "--sort", "area", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "brown", "3 crops")
	lacks(t, r, "white")
}

func TestYieldsJSON(t *testing.T) {
	var doc map[string]any
	r := run("yields", "--json", "--room", "6", "--done", hollowLane)
	code(t, r, cli.OK)
	decode(t, r, &doc)
	crops := doc["crops"].([]any)
	first := crops[0].(map[string]any)
	if len(crops) != 2 || first["filled"] != "2025-02-10" || first["flushes"] != 3.0 || first["per_m2_kg"] != 26.59 {
		t.Errorf("doc %v", doc)
	}
	if doc["picked_kg"] != 17784.0 {
		t.Errorf("picked %v", doc["picked_kg"])
	}
}

func TestYieldsRefusals(t *testing.T) {
	refused(t, run("yields"), "give one farm record")
	refused(t, run("yields", "--room", "9", hollowLane), `no room "9"`)
	refused(t, run("yields", "--species", "truffle", hollowLane), "--species")
	refused(t, run("yields", "--sort", "size", hollowLane), "--sort")
	refused(t, run("yields", "--species", "oyster", hollowLane), "no crops to list")
	code(t, run("yields", "missing.json"), cli.Failed)
}
