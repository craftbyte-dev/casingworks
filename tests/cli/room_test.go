package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestRoomLaysOutADutchRoom(t *testing.T) {
	r := run("room", "--length", "22m", "--width", "5.4m", "--height", "4.6m", "--rows", "2", "--tiers", "6", "--fill", "95kg/m2")
	code(t, r, cli.OK)
	contains(t, r, "12 beds of 1.40 m by 20.0 m", "336 m2", "31.9 t at 95.0 kg/m2", "211 mm", "546 m3",
		"17.1 m3 a tonne", "0.87 m", "3.40 m, 1.20 m under the ceiling")
	lacks(t, r, "Check:")
}

func TestRoomInUSUnits(t *testing.T) {
	r := run("room", "--units", "us", "--length", "72ft", "--width", "18ft", "--height", "15ft",
		"--bed-width", "4.5ft", "--bed-length", "66ft", "--fill", "19.5lb/sq ft", "--density", "28lb/cu ft")
	code(t, r, cli.OK)
	contains(t, r, "12 beds of 4.50 ft by 66.0 ft", "3564 sq ft", "short tons at 19.5 lb/sq ft", "cu ft a short ton")
}

func TestRoomFindingsAndJSON(t *testing.T) {
	r := run("room", "--length", "22m", "--width", "5m", "--height", "2.6m", "--rows", "3", "--gap", "0.38m", "--fill", "120kg/m2", "--density", "400kg/m3")
	code(t, r, cli.Findings)
	contains(t, r, "Check: aisles of 0.20 m", "Check: the top bed is", "Check: tiers 0.38 m apart",
		"Check: compost 300 mm deep", "Check: 4.7 cubic metres of air a tonne")
	var doc map[string]any
	r = run("room", "--json", "--length", "22m", "--width", "5.4m", "--height", "4.6m")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["bed_area_m2"].(float64) != 336 || doc["compost_kg"].(float64) != 31920 || doc["headroom_m"].(float64) != 1.2 {
		t.Errorf("got %v", doc)
	}
	if len(doc["findings"].([]any)) != 0 {
		t.Errorf("findings: %v", doc["findings"])
	}
}

func TestRoomRefusals(t *testing.T) {
	base := []string{"room", "--length", "22m", "--width", "5.4m", "--height", "4.6m"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	refused(t, run("room", "--length", "22m"), "--length, --width and --height")
	refused(t, run(with("--length", "0m")...), "more than zero")
	refused(t, run(with("--width", "x")...), "--width")
	refused(t, run(with("--floor", "x")...), "--floor")
	refused(t, run(with("--bed-length", "0m")...), "--bed-length")
	refused(t, run(with("--bed-length", "30m")...), "do not fit")
	refused(t, run(with("--rows", "0")...), "not a shelf room")
	refused(t, run(with("--fill", "95kg")...), "--fill")
	refused(t, run(with("--fill", "900kg/m2")...), "not one a bed holds")
	refused(t, run(with("--density", "450")...), "--density")
	refused(t, run(with("--json", "--csv")...), "only one of")
	refused(t, run(with("--units", "x")...), "no unit system")
	refused(t, run(with("room4")...), "takes no file")
}
