package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

var newFarm = []string{"new", "--name", "Kestrel Bank", "--rooms", "4", "--length", "22m", "--width", "6.4m", "--height", "4.6m"}

func TestNewWritesARecordThatLintsClean(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kestrel.json")
	r := run(append(newFarm, "--out", path)...)
	code(t, r, cli.OK)
	if r.out != "Wrote "+path+" with 4 rooms.\n" {
		t.Errorf("out %q", r.out)
	}
	r = run("lint", "--strict", path)
	code(t, r, cli.OK)
	r = run("info", path)
	contains(t, r, "Kestrel Bank: 4 rooms and 0 fills", "4     336 m2  0")
	r = run("record", "fill", "--room", "2", "--species", "white", "--filled", "2025-06-02", "--substrate", "32t", path)
	code(t, r, cli.OK)
	refused(t, run(append(newFarm, "--out", path)...), "give --force to write over it")
	code(t, run(append(newFarm, "--out", path, "--force")...), cli.OK)
}

func TestNewToTheScreenInFeet(t *testing.T) {
	r := run("new", "--name", "K", "--rooms", "2", "--first", "7", "--length", "72ft", "--width", "21ft", "--height", "15ft")
	code(t, r, cli.OK)
	var doc map[string]any
	decode(t, r, &doc)
	rooms := doc["rooms"].([]any)
	first := rooms[0].(map[string]any)
	if first["name"] != "7" || first["length_m"] != 21.946 || first["height_m"] != 4.572 || len(doc["fills"].([]any)) != 0 {
		t.Errorf("doc %v", doc)
	}
	if rooms[1].(map[string]any)["name"] != "8" {
		t.Errorf("second room %v", rooms[1])
	}
}

func TestNewRefusals(t *testing.T) {
	refused(t, run("new", "--rooms", "2"), "give the farm's --name")
	refused(t, run("new", "--name", "K", "--rooms", "0"), "1 to 200 rooms")
	refused(t, run("new", "--name", "K", "--rooms", "2", "--first", "-1"), "--first")
	refused(t, run("new", "--name", "K", "--rooms", "2"), "give the room's --length")
	refused(t, run("new", "--name", "K", "--rooms", "2", "--length", "22m", "--width", "2m", "--height", "4.6m"), "fill a room")
	refused(t, run(append(newFarm, "extra")...), "takes no file")
	code(t, run(append(newFarm, "--out", filepath.Join(t.TempDir(), "no", "dir.json"))...), cli.Failed)
}

func TestSchema(t *testing.T) {
	r := run("schema")
	code(t, r, cli.OK)
	var doc map[string]any
	decode(t, r, &doc)
	if doc["title"] != "casingworks farm record" {
		t.Errorf("doc %v", doc["title"])
	}
	path := filepath.Join(t.TempDir(), "farm.schema.json")
	r = run("schema", "--out", path)
	code(t, r, cli.OK)
	data, err := os.ReadFile(path)
	if err != nil || !json.Valid(data) || !strings.HasSuffix(string(data), "}\n") {
		t.Errorf("%v %q", err, data[len(data)-5:])
	}
	refused(t, run("schema", "extra"), "takes no file")
	code(t, run("schema", "--out", filepath.Join(t.TempDir(), "no", "s.json")), cli.Failed)
}
