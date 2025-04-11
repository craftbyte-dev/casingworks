package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const chain = examples + "pallet-coldchain.csv"

func TestShelfFollowsTheExampleChain(t *testing.T) {
	r := run("shelf", "--species", "white", chain)
	code(t, r, cli.OK)
	contains(t, r, "held", "hours", "life used", "2 to 4 C", "8 to 12 C", "12 C and over", "60.0",
		"White button keeps 7 days at 2 C.")
	lacks(t, r, "Check:", "no reading")
}

func TestShelfALongerHoldIsShort(t *testing.T) {
	r := run("shelf", "--species", "white", chain, "--held", "2d@5C", "--need", "2d")
	code(t, r, cli.Findings)
	contains(t, r, "4 to 8 C       50.2   2.83 d", "all            108.0  5.63 d",
		"Left: 1.4 days held at 2 C, or 0.9 days on a shelf at 6.0 C.",
		"Check: White button has 0.9 days left on a shelf at 6.0 C, short of the 2.0 needed.")
	code(t, run("shelf", "--species", "white", chain, "--held", "2d@5C", "--need", "12h"), cli.OK)
}

func TestShelfFromSpellsInFahrenheit(t *testing.T) {
	r := run("shelf", "--species", "white", "--held", "20h@2.5C, 1h@50F", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "36 F to 39 F", "46 F to 54 F", "0.97 d", "keeps 7 days at 36 F",
		"4.1 days on a shelf at 42.8 F")
}

func TestShelfCountsGapsAndJSON(t *testing.T) {
	log := writeTemp(t, "gap.csv", "time,air (C)\n2025-04-18 00:00,2\n2025-04-18 01:00,\n2025-04-18 02:00,2\n2025-04-18 03:00,2\n")
	r := run("shelf", "--species", "oyster", log)
	code(t, r, cli.OK)
	contains(t, r, "The log had no reading across 2.0 hours; they are not counted.")
	var doc map[string]any
	r = run("shelf", "--json", "--species", "oyster", log, "--held", "1d@2C")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["life_days"] != 6.0 || doc["hours"] != 25.0 || doc["gap_hours"] != 2.0 || len(doc["bands"].([]any)) != 1 {
		t.Errorf("doc: %v", doc)
	}
	if u := doc["used_days"].(float64); u < 1.04 || u > 1.05 {
		t.Errorf("used %v", u)
	}
}

func TestShelfRefusals(t *testing.T) {
	refused(t, run("shelf", chain), "give the --species")
	refused(t, run("shelf", "--species", "white"), "give a cold chain log")
	refused(t, run("shelf", "--species", "white", chain, chain), "at most one")
	refused(t, run("shelf", "--species", "truffle", chain), "--species")
	refused(t, run("shelf", "--species", "white", "--held", "20h"), "--held spell 1")
	refused(t, run("shelf", "--species", "white", "--held", "1h@2C,0h@2C"), "--held spell 2")
	refused(t, run("shelf", "--species", "white", "--held", "1h@cold"), "--held spell 1")
	refused(t, run("shelf", "--species", "white", "--held", "1h@60C"), "not a temperature to hold")
	refused(t, run("shelf", "--species", "white", "--held", "1h@2C", "--display", "x"), "--display")
	refused(t, run("shelf", "--species", "white", "--held", "1h@2C", "--need", "0d"), "--need")
	rh := writeTemp(t, "rh.csv", "time,rh (%)\n2025-04-18 00:00,90\n2025-04-18 01:00,90\n")
	code(t, run("shelf", "--species", "white", rh), cli.Failed)
}
