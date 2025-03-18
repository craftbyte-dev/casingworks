package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

var roomFlags = []string{"--length", "22m", "--width", "5.4m", "--height", "4.6m"}

func cooling(extra ...string) []string {
	args := append([]string{"cooling", "--species", "white", "--stage", "cropping", "--substrate", "32t"}, roomFlags...)
	return append(args, extra...)
}

func TestCoolingASummerRoom(t *testing.T) {
	r := run(cooling("--outside", "28C", "--pickers", "6", "--equipment", "2.2kW")...)
	code(t, r, cli.OK)
	contains(t, r, "compost    7.55 kW", "fresh air  8.42 kW", "walls      1.89 kW", "pickers    0.90 kW",
		"total      20.96 kW", "White button cropping at 17.0 C and 87.5%, 1282 m3/h of fresh air from 28.0 C at 60%.",
		"Size the cooler at 24.10 kW (6.9 tons of refrigeration), with 15% spare.",
		"The cooler will take 5.4 kg of water an hour")
}

func TestCoolingInWinterAndInUSUnits(t *testing.T) {
	r := run(cooling("--outside", "0C", "--units", "us", "--fresh", "3000cfm")...)
	code(t, r, cli.OK)
	contains(t, r, "btu/h", "3000 cfm of fresh air from 32.0 F", "it wants heating, not cooling",
		"Size the cooler at 0 btu/h")
	lacks(t, r, "take", ".00 btu/h")
}

func TestCoolingJSON(t *testing.T) {
	var doc map[string]any
	r := run(cooling("--json", "--margin", "0%")...)
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["size_w"] != doc["total_w"] || doc["compost_w"].(float64) != 7554 || doc["fresh_m3_h"].(float64) != 1282 {
		t.Errorf("got %v", doc)
	}
}

func TestCoolingRefusals(t *testing.T) {
	refused(t, run("cooling", "--species", "white", "--stage", "cropping"), "give the --substrate")
	refused(t, run("cooling", "--substrate", "32t"), "both --species and --stage")
	refused(t, run(append([]string{"cooling", "--species", "white", "--stage", "cropping", "--substrate", "32t"}, "--length", "22m")...), "--length, --width and --height")
	refused(t, run(append([]string{"cooling", "--species", "white", "--stage", "cropping", "--substrate", "0t"}, roomFlags...)...), "more than zero")
	refused(t, run(cooling("--outside", "x")...), "--outside")
	refused(t, run(cooling("--outside", "95C")...), "--outside")
	refused(t, run(cooling("--outside-humidity", "x")...), "--outside-humidity")
	refused(t, run(cooling("--fresh", "x")...), "--fresh")
	refused(t, run(cooling("--fresh", "-3m3/h")...), "not one")
	refused(t, run(cooling("--equipment", "x")...), "--equipment")
	refused(t, run(cooling("--margin", "x")...), "--margin")
	refused(t, run(cooling("--u", "-1")...), "U value")
	refused(t, run(cooling("--json", "--csv")...), "only one of")
	refused(t, run(cooling("--units", "x")...), "no unit system")
	refused(t, run(cooling("room4")...), "takes no file")
}
