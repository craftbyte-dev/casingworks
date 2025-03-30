package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

var sixRooms = []string{"schedule", "--species", "white", "--rooms", "6", "--start", "2025-04-01", "--from", "case run"}

func schedule(extra ...string) []string { return append(append([]string{}, sixRooms...), extra...) }

func TestScheduleWeekByWeek(t *testing.T) {
	r := run(schedule("--substrate", "32t", "--weeks", "16")...)
	code(t, r, cli.OK)
	contains(t, r, "week of", "rooms picking", "picked", "2025-04-01", "2025-07-15",
		"White button in 6 rooms, one starting every 8 days: 14 crops in 16 weeks.",
		"Each crop is reckoned at 8960 kg.")
}

func TestScheduleFillsAndAGivenYield(t *testing.T) {
	r := run(schedule("--fills", "--weeks", "8")...)
	code(t, r, cli.OK)
	contains(t, r, "room", "starts", "first pick", "free", "2025-04-09", "2025-05-14")
	lacks(t, r, "picked", "reckoned")
	r = run(schedule("--substrate", "32t", "--yield", "330kg/t", "--units", "us")...)
	code(t, r, cli.OK)
	contains(t, r, "Each crop is reckoned at 23281 lb.")
}

func TestScheduleBlocksAndJSON(t *testing.T) {
	var doc map[string]any
	r := run("schedule", "--json", "--species", "oyster", "--rooms", "3", "--start", "2025-04-01", "--substrate", "5t")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if len(doc["weeks"].([]any)) != 12 || doc["crop_per_fill_kg"].(float64) != 1875 || len(doc["fills"].([]any)) == 0 {
		t.Errorf("got %v", doc)
	}
}

func TestScheduleRefusals(t *testing.T) {
	refused(t, run("schedule", "--species", "white"), "give the --species, the --rooms and the --start")
	refused(t, run("schedule", "--species", "truffle", "--rooms", "2", "--start", "2025-04-01"), "--species")
	refused(t, run("schedule", "--species", "white", "--rooms", "2", "--start", "x"), "not a date")
	refused(t, run(schedule("--weeks", "0")...), "not between 1 and 260")
	refused(t, run(schedule("--pace", "x")...), "--pace")
	refused(t, run("schedule", "--species", "white", "--rooms", "-2", "--start", "2025-04-01"), "not a farm")
	refused(t, run(schedule("--from", "fruiting")...), "no stage")
	refused(t, run(schedule("--substrate", "0t")...), "more than zero")
	refused(t, run(schedule("--substrate", "32t", "--yield", "lots")...), "--yield")
	refused(t, run(schedule("--substrate", "32t", "--yield", "3t/t")...), "--yield")
	refused(t, run(schedule("--yield", "330kg/t")...), "needs the --substrate")
	refused(t, run(schedule("--json", "--csv")...), "only one of")
	refused(t, run(schedule("--units", "x")...), "no unit system")
	refused(t, run(schedule("farm")...), "takes no file")
}

func TestScheduleDrawsTheRooms(t *testing.T) {
	out := filepath.Join(t.TempDir(), "rooms.svg")
	r := run(schedule("--svg", out, "--weeks", "10")...)
	code(t, r, cli.OK)
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{"White button in 6 rooms", "room 6", "#2e8b57", "#a0785a", "flush 3 ", "cook-out"} {
		if !strings.Contains(doc, want) {
			t.Errorf("lacks %q", want)
		}
	}
	r = run("schedule", "--species", "oyster", "--rooms", "2", "--start", "2025-04-01", "--svg", out)
	code(t, r, cli.OK)
	b, _ = os.ReadFile(out)
	if !strings.Contains(string(b), "clear and clean") {
		t.Error("blocks end with a clean")
	}
	r = run(schedule("--svg", filepath.Join(t.TempDir(), "no", "x.svg"))...)
	if r.code != cli.Failed {
		t.Errorf("an unwritable path: %d", r.code)
	}
}
