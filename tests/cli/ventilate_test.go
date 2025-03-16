package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestVentilateACroppingRoom(t *testing.T) {
	r := run("ventilate", "--species", "white", "--stage", "cropping", "--substrate", "32t", "--volume", "546m3", "--fan", "1500m3/h")
	code(t, r, cli.OK)
	contains(t, r, "32.0 t", "80 g CO2 a tonne an hour", "2.56 kg an hour", "1500 ppm against 420 ppm outside",
		"1282 m3/h", "40.1 m3/h", "2.35 an hour", "White button cropping, the room at 17.0 C.")
}

func TestVentilateFindsAShortFan(t *testing.T) {
	r := run("ventilate", "--species", "white", "--stage", "pinning", "--substrate", "32t", "--setpoint", "1000ppm", "--fan", "800cfm")
	code(t, r, cli.Findings)
	contains(t, r, "Check: the fan's 1359 m3/h is short of the", "the room will sit at")
}

func TestVentilateOptionsAndJSON(t *testing.T) {
	var a, b map[string]any
	decode(t, run("ventilate", "--json", "--species", "white", "--stage", "spawn run", "--substrate", "32t"), &a)
	decode(t, run("ventilate", "--json", "--species", "white", "--stage", "spawn run", "--substrate", "32t", "--altitude", "1500m", "--air", "26C"), &b)
	if b["fresh_m3_h"].(float64) <= a["fresh_m3_h"].(float64) {
		t.Errorf("thinner air carries less carbon dioxide a cubic metre: %v against %v", b["fresh_m3_h"], a["fresh_m3_h"])
	}
	if _, ok := a["changes_per_h"]; ok {
		t.Errorf("no volume, no changes: %v", a)
	}
	r := run("ventilate", "--units", "us", "--species", "white", "--stage", "cropping", "--substrate", "35 short tons", "--outside", "0.05%")
	code(t, r, cli.OK)
	contains(t, r, "35.0 short tons", "cfm", "against 500 ppm outside", "62.6 F")
}

func TestVentilateRefusals(t *testing.T) {
	base := []string{"ventilate", "--species", "white", "--stage", "cropping", "--substrate", "32t"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	refused(t, run("ventilate", "--species", "white", "--stage", "cropping"), "give the --substrate")
	refused(t, run("ventilate", "--substrate", "32t"), "both --species and --stage")
	refused(t, run("ventilate", "--species", "white", "--substrate", "32t"), "both --species and --stage")
	refused(t, run("ventilate", "--species", "white", "--stage", "cropping", "--substrate", "0t"), "more than zero")
	refused(t, run(with("--setpoint", "x")...), "--setpoint")
	refused(t, run(with("--setpoint", "300ppm")...), "must sit above")
	refused(t, run(with("--outside", "x")...), "--outside")
	refused(t, run(with("--air", "x")...), "--air")
	refused(t, run(with("--volume", "0m3")...), "more than zero")
	refused(t, run(with("--fan", "x")...), "--fan")
	refused(t, run(with("--pressure", "x")...), "--pressure")
	refused(t, run(with("--json", "--csv")...), "only one of")
	refused(t, run(with("--units", "x")...), "no unit system")
	refused(t, run(with("room4")...), "takes no file")
}
