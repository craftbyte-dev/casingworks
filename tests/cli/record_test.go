package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

// copyFarm copies the example record into a test's own folder.
func copyFarm(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(hollowLane)
	if err != nil {
		t.Fatal(err)
	}
	return writeTemp(t, "farm.json", string(data))
}

func TestRecordASeason(t *testing.T) {
	path := copyFarm(t)
	steps := []struct {
		args []string
		say  string
	}{
		{[]string{"record", "pick", "--room", "3", "--picked", "4520kg", path}, "Recorded flush 1 of room 3, 4520 kg picked."},
		{[]string{"record", "pick", "--room", "3", "--picked", "6600lb", path}, "Recorded flush 2 of room 3, 2994 kg picked."},
		{[]string{"record", "empty", "--room", "1", "--on", "2025-05-29", path}, "Recorded room 1 emptied on 2025-05-29."},
		{[]string{"record", "fill", path, "--room", "1", "--species", "Chestnut", "--filled", "2025-06-02", "--substrate", "31.5t"},
			"Recorded room 1 filled with 31500 kg of Chestnut on 2025-06-02."},
	}
	for _, s := range steps {
		r := run(s.args...)
		code(t, r, cli.OK)
		if strings.TrimSpace(r.out) != s.say {
			t.Errorf("%v: %q", s.args, r.out)
		}
	}
	r := run("lint", path)
	code(t, r, cli.OK)
	r = run("info", "--json", path)
	var doc map[string]any
	decode(t, r, &doc)
	if doc["fills"] != 19.0 {
		t.Errorf("fills %v", doc["fills"])
	}
	one := doc["rooms"].([]any)[0].(map[string]any)["now"].(map[string]any)
	if one["species"] != "brown" || one["day"] != 1.0 {
		t.Errorf("room 1 now %v", one)
	}
}

func TestRecordDryRunLeavesTheFile(t *testing.T) {
	path := copyFarm(t)
	before, _ := os.ReadFile(path)
	r := run("record", "pick", "--room", "3", "--picked", "4520kg", "--dry-run", path)
	code(t, r, cli.OK)
	if !strings.Contains(r.out, `"picks_kg": [`) || !strings.Contains(r.out, "4520") {
		t.Errorf("out %s", r.out)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("a dry run wrote the file")
	}
}

func TestRecordRefusals(t *testing.T) {
	path := copyFarm(t)
	refused(t, run("record"), "give what to record")
	refused(t, run("record", "--room", "1", path), "give what to record")
	refused(t, run("record", "harvest", "--room", "1", path), `"harvest" is not a thing to record`)
	refused(t, run("record", "pick", "--room", "1"), "give one farm record")
	refused(t, run("record", "pick", "--picked", "1kg", path), "give the --room")
	refused(t, run("record", "pick", "--room", "1", "--on", "2025-01-01", path), "record pick takes no --on")
	refused(t, run("record", "pick", "--room", "1", path), "give the flush --picked")
	refused(t, run("record", "pick", "--room", "1", "--picked", "lots", path), "--picked")
	refused(t, run("record", "pick", "--room", "1", "--picked", "-5kg", path), "not a flush picked")
	refused(t, run("record", "pick", "--room", "9", "--picked", "1kg", path), "room 9 has no crop")
	refused(t, run("record", "empty", "--room", "1", path), "give the day the room was emptied")
	refused(t, run("record", "empty", "--room", "1", "--on", "June", path), "--on")
	refused(t, run("record", "empty", "--room", "1", "--on", "2025-04-01", path), "that would leave the record wrong")
	refused(t, run("record", "fill", "--room", "1", path), "give the --species")
	refused(t, run("record", "fill", "--room", "2", "--species", "white", "--filled", "2025-06-02", "--substrate", "32t", path),
		"room 2 still holds the crop")
	refused(t, run("record", "fill", "--room", "1", "--species", "truffle", "--filled", "2025-06-02", "--substrate", "32t", path), "--species")
	refused(t, run("record", "fill", "--room", "1", "--species", "white", "--filled", "June", "--substrate", "32t", path), "--filled")
	refused(t, run("record", "fill", "--room", "1", "--species", "white", "--filled", "2025-06-02", "--substrate", "0t", path), "--substrate")
	bad := writeTemp(t, "bad.json", `{"farm": "", "rooms": [], "fills": []}`)
	r := run("record", "pick", "--room", "1", "--picked", "1kg", bad)
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "2 problems to put right first") {
		t.Errorf("err %s", r.err)
	}
	code(t, run("record", "pick", "--room", "1", "--picked", "1kg", "missing.json"), cli.Failed)
}
