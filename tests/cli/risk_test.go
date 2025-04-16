package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const damp = examples + "room2-damp.csv"

func TestRiskOfAHealthyRoom(t *testing.T) {
	r := run("risk", examples+"room4-cropping.csv", "--species", "white")
	code(t, r, cli.OK)
	contains(t, r, "disease", "favoured by", "risk", "not by climate", "71.3 hours read for White button.")
	lacks(t, r, "moderate", "high", "Check:")
}

func TestRiskOfADampRoom(t *testing.T) {
	r := run("risk", damp, "--species", "white")
	code(t, r, cli.Findings)
	contains(t, r, "6.2    12.8%  6.2 h    moderate", "10.8   22.6%  10.8 h   high", "48.0 hours read",
		"Caps count as wet at 95% humidity and over, or when the air falls more than 0.5 C in a reading at 90% and over.",
		"Check: the room spent 10.8 hours in the climate Cobweb likes, 10.8 of them unbroken.",
		"Check: the room spent 10.8 hours in the climate Bacterial blotch likes")
	r = run("risk", damp, "--species", "shiitake", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "72 to 90 F", "Shiitake", "0.9 F")
	lacks(t, r, "blotch")
}

func TestRiskJSON(t *testing.T) {
	var doc map[string]any
	r := run("risk", "--json", damp, "--species", "oyster")
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	list := doc["diseases"].([]any)
	first := list[0].(map[string]any)
	if len(list) != 3 || first["disease"] != "cobweb" || first["level"] != "high" || doc["hours_read"] != 48.0 {
		t.Errorf("doc %v", doc)
	}
	if len(doc["findings"].([]any)) != 2 {
		t.Errorf("findings %v", doc["findings"])
	}
}

func TestRiskRefusals(t *testing.T) {
	refused(t, run("risk", "--species", "white"), "give one room log")
	refused(t, run("risk", damp), "give the --species")
	refused(t, run("risk", damp, "--species", "truffle"), "--species")
	dry := writeTemp(t, "dry.csv", "time,air (C)\n2025-05-12 00:00,17\n2025-05-12 01:00,17\n")
	r := run("risk", dry, "--species", "white")
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "needs both the air temperature and the humidity") {
		t.Errorf("err: %s", r.err)
	}
	gap := writeTemp(t, "gap.csv", "time,air (C),rh (%)\n2025-05-12 00:00,17,\n2025-05-12 01:00,17,90\n")
	code(t, run("risk", gap, "--species", "white"), cli.Failed)
}
