package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestCycleFromTheCaseRun(t *testing.T) {
	r := run("cycle", "--species", "white", "--start", "2025-04-01", "--from", "case run")
	code(t, r, cli.OK)
	contains(t, r, "case run        2025-04-01 00:00  2025-04-09 00:00  8.0", "flush 1", "flush 3", "cook-out", "empty and wash",
		"White button from 2025-04-01, 43.0 days until the room is free on 2025-05-14.",
		"Picking from 2025-04-17 to 2025-05-12 over 3 flushes.")
	lacks(t, r, "spawn run")
}

func TestCycleOfBlocksAtAPace(t *testing.T) {
	r := run("cycle", "--species", "oyster", "--start", "2025-04-01 08:00", "--pace", "quick")
	code(t, r, cli.OK)
	contains(t, r, "incubation", "rest before flush 2", "flush 3", "clear and clean", "over 3 flushes")
	r = run("cycle", "--species", "maitake", "--start", "2025-04-01T08:00", "--pace", "steady")
	code(t, r, cli.OK)
	contains(t, r, "over one flush")
}

func TestCycleJSONAndCSV(t *testing.T) {
	var doc map[string]any
	r := run("cycle", "--json", "--species", "white", "--start", "2025-04-01")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	steps := doc["steps"].([]any)
	if len(steps) != 8 || doc["days"].(float64) != 58.5 || steps[3].(map[string]any)["flush"].(float64) != 1 {
		t.Errorf("got %v", doc)
	}
	r = run("cycle", "--csv", "--species", "white", "--start", "2025-04-01")
	contains(t, r, "step,from,to,days\nspawn run,2025-04-01 00:00,")
}

func TestCycleRefusals(t *testing.T) {
	refused(t, run("cycle", "--species", "white"), "give the --species and the --start")
	refused(t, run("cycle", "--species", "truffle", "--start", "2025-04-01"), "--species")
	refused(t, run("cycle", "--species", "white", "--start", "April"), "not a date")
	refused(t, run("cycle", "--species", "white", "--start", "2025-04-01", "--pace", "frantic"), "--pace")
	refused(t, run("cycle", "--species", "white", "--start", "2025-04-01", "--from", "fruiting"), "--from")
	refused(t, run("cycle", "--species", "white", "--start", "2025-04-01", "--json", "--csv"), "only one of")
	refused(t, run("cycle", "--species", "white", "--start", "2025-04-01", "room4"), "takes no file")
}
