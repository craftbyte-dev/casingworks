package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestPestsHeldThroughACrop(t *testing.T) {
	r := run("pests", "--temp", "19C", "--for", "5wk")
	code(t, r, cli.Findings)
	contains(t, r, "pest", "grows above", "a generation", "degree days", "generations", "at the mean",
		"sciarid    6 C          340 dd        455          1.34         26 d each", "no model",
		"Counted from 19.0 C held for 35.0 days.",
		"Check: sciarid fly could breed 1 generation in the room.",
		"Check: cecid fly could breed 3 generations in the room.")
	r = run("pests", "--temp", "19C", "--for", "10d")
	code(t, r, cli.OK)
	r = run("pests", "--temp", "5C", "--for", "10d", "--pest", "sciarid")
	contains(t, r, "never", "Sciarid fly: larvae eat the mycelium", "Control: cook out every room.")
}

func TestPestsFromALog(t *testing.T) {
	r := run("pests", examples+"room4-cropping.csv", "--pest", "phorid")
	code(t, r, cli.OK)
	contains(t, r, "Counted from the compost over 3.0 days", "at 19.2 C on average.", "Phorid fly")
	lacks(t, r, "sciarid")
	r = run("pests", damp, "--units", "us")
	contains(t, r, "Counted from the air over 2.0 days", "Degree days are counted in Celsius", "43 F")
	gap := writeTemp(t, "gap.csv", "time,air (C)\n2025-05-12 00:00,20\n2025-05-12 01:00,\n2025-05-12 02:00,20\n2025-05-12 03:00,20\n")
	r = run("pests", gap)
	contains(t, r, "The log had no reading across 2.0 hours")
}

func TestPestsJSON(t *testing.T) {
	var doc map[string]any
	r := run("pests", "--json", "--temp", "20C", "--for", "34d")
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	first := doc["pests"].([]any)[0].(map[string]any)
	if first["pest"] != "sciarid" || first["degree_days"] != 476.0 || first["generations"] != 1.4 || first["generation_days"] != 24.3 {
		t.Errorf("first %v", first)
	}
	last := doc["pests"].([]any)[4].(map[string]any)
	if last["modelled"] != false || last["degree_days"] != nil {
		t.Errorf("last %v", last)
	}
}

func TestPestsRefusals(t *testing.T) {
	refused(t, run("pests"), "give a room log, or a --temp")
	refused(t, run("pests", "--temp", "19C"), "give a room log, or a --temp")
	refused(t, run("pests", damp, "--temp", "19C"), "not both")
	refused(t, run("pests", damp, damp), "at most one")
	refused(t, run("pests", "--temp", "19C", "--for", "0d"), "--for")
	refused(t, run("pests", "--temp", "hot", "--for", "1d"), "--temp")
	refused(t, run("pests", "--temp", "19C", "--for", "1d", "--pest", "aphid"), "--pest")
	rh := writeTemp(t, "rh.csv", "time,rh (%)\n2025-05-12 00:00,90\n2025-05-12 01:00,90\n")
	code(t, run("pests", rh), cli.Failed)
}
