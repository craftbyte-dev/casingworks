package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestBoardSumsEachRoom(t *testing.T) {
	r := run("board", "--from", "2025-03-01", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "days full", "longest turnaround", "1     2      75         4           94.9%     4 days",
		"From 2025-03-01 to 2025-05-19 the rooms held a crop 91.1% of the time.")
	lacks(t, r, "Check:")
	r = run("board", hollowLane)
	contains(t, r, "6     2      90         43          67.7%", "From 2025-01-06 to 2025-05-19")
}

func TestBoardFindsALongTurnaround(t *testing.T) {
	rec := lintRecord(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "emptied": "2025-02-20"},
		{"room": "1", "species": "white", "filled": "2025-03-10", "substrate_kg": 32000}`)
	r := run("board", "--to", "2025-04-01", rec)
	code(t, r, cli.Findings)
	contains(t, r, "Check: room 1 stood empty 18 days from 2025-02-20.", "1     2      67         18")
	code(t, run("board", "--idle", "3wk", "--to", "2025-04-01", rec), cli.OK)
	var doc struct {
		Occupied float64 `json:"occupied"`
		Rooms    []struct {
			Turnarounds []int `json:"turnarounds_days"`
		} `json:"rooms"`
		Findings []string `json:"findings"`
	}
	r = run("board", "--json", "--to", "2025-04-01", rec)
	decode(t, r, &doc)
	if len(doc.Findings) != 1 || len(doc.Rooms) != 1 || len(doc.Rooms[0].Turnarounds) != 1 || doc.Rooms[0].Turnarounds[0] != 18 {
		t.Errorf("%+v", doc)
	}
}

func TestBoardDrawsTheCrops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.svg")
	code(t, run("board", "--svg", path, hollowLane), cli.OK)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	if !strings.HasPrefix(doc, "<svg") || !strings.Contains(doc, "Hollow Lane") || strings.Count(doc, "<title>") < 17 ||
		!strings.Contains(doc, ">room 6<") {
		t.Errorf("drawing %.300s", doc)
	}
}

func TestBoardRefusals(t *testing.T) {
	refused(t, run("board"), "give one farm record")
	refused(t, run("board", "--idle", "x", hollowLane), "--idle")
	refused(t, run("board", "--from", "2025-13-01", hollowLane), "--from")
	refused(t, run("board", "--from", "2025-06-01", hollowLane), "--to must come after --from")
	empty := writeTemp(t, "empty.json", `{"farm": "Empty", "rooms": [], "fills": []}`)
	r := run("board", empty)
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "holds no fill") {
		t.Errorf("err %q", r.err)
	}
	code(t, run("board", "--svg", filepath.Join(t.TempDir(), "no", "such", "b.svg"), hollowLane), cli.Failed)
}
