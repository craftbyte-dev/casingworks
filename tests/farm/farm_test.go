package farm_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/farm"
)

func example(t *testing.T) farm.Farm {
	t.Helper()
	f, err := os.Open("../../examples/hollow-lane.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rec, err := farm.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

const room1 = `{"name": "1", "length_m": 22, "width_m": 6.4, "height_m": 4.6, "rows": 2, "tiers": 6,
 "bed_width_m": 1.4, "bed_length_m": 20, "floor_m": 0.3, "gap_m": 0.62}`

func record(t *testing.T, fills string) farm.Farm {
	t.Helper()
	rec, err := farm.Read(strings.NewReader(`{"farm": "Test", "rooms": [` + room1 + `], "fills": [` + fills + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestReadTheExample(t *testing.T) {
	rec := example(t)
	if rec.Name != "Hollow Lane" || len(rec.Rooms) != 6 || len(rec.Fills) != 18 {
		t.Fatalf("%s: %d rooms, %d fills", rec.Name, len(rec.Rooms), len(rec.Fills))
	}
	if p := rec.Check(); len(p) != 0 {
		t.Errorf("the example has problems: %v", p)
	}
	if r, ok := rec.Room("4"); !ok || math.Abs(r.Shelves().BedArea()-336) > 1e-9 {
		t.Errorf("room 4 %+v", r)
	}
	if _, ok := rec.Room("9"); ok {
		t.Error("room 9")
	}
	fills := rec.FillsOf("1")
	if len(fills) != 3 || fills[0].Filled != "2025-01-06" || fills[0].Picked() != 4564+3044+1509 {
		t.Errorf("room 1 %+v", fills)
	}
	if !fills[2].EmptiedOn().IsZero() || fills[2].FilledOn().Format(farm.DateLayout) != "2025-04-14" {
		t.Errorf("the last fill %+v", fills[2])
	}
}

func TestFillsOfSortsByDay(t *testing.T) {
	rec := record(t, `{"room": "1", "species": "white", "filled": "2025-03-01", "substrate_kg": 1},
		{"room": "1", "species": "white", "filled": "2025-01-01", "substrate_kg": 1, "emptied": "2025-02-01"}`)
	if f := rec.FillsOf("1"); f[0].Filled != "2025-01-01" {
		t.Errorf("%+v", f)
	}
}

func TestReadRefusals(t *testing.T) {
	cases := map[string]string{
		"":                                 "empty",
		"  \n":                             "empty",
		`{"farm": "A",`:                    "ends part way",
		"{\n\"farm\": \"A\"\n,,}":          "line 3",
		`{"farm": "A", "room": []}`:        `unknown field "room"`,
		"{\"farm\": \"A\",\n\"rooms\": 3}": "line 2: rooms must be a []farm.Room, not a JSON number",
		`{"farm": "A"} {"farm": "B"}`:      "more than one JSON value",
		`{"fills": [{"picks_kg": ["a"]}]}`: "fills.picks_kg must be a float64, not a JSON string",
	}
	for text, want := range cases {
		_, err := farm.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", text, err, want)
		}
	}
	big := strings.NewReader(`{"farm": "` + strings.Repeat("a", farm.MaxBytes) + `"}`)
	if _, err := farm.Read(big); err == nil || !strings.Contains(err.Error(), "larger than 8 MB") {
		t.Errorf("big: %v", err)
	}
}

func TestCheckFindsEachProblemWhereItIs(t *testing.T) {
	rec := record(t, `{"room": "9", "species": "truffle", "filled": "6 Jan", "substrate_kg": 0, "picks_kg": [-1]},
		{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 1000, "picks_kg": [1, 1, 1, 1, 1], "emptied": "2025-01-01"},
		{"room": "1", "species": "white", "filled": "2025-02-01", "substrate_kg": 1000, "emptied": "Feb"},
		{"room": "1", "species": "white", "filled": "2025-01-20", "substrate_kg": 1000}`)
	rec.Name = ""
	rec.Rooms = append(rec.Rooms, rec.Rooms[0], farm.Room{})
	var got []string
	for _, p := range rec.Check() {
		got = append(got, p.String())
	}
	want := []string{
		"farm: the farm has no name",
		`rooms[1].name: room "1" is named again after rooms[0]`,
		"rooms[2].name: the room has no name",
		"rooms[2]: a length of 0 m",
		`fills[0].room: there is no room "9"`,
		`fills[0].species: no species "truffle"`,
		`fills[0].filled: "6 Jan" is not a date`,
		"fills[0].substrate_kg: 0 kg is not a fill",
		"fills[0].picks_kg[0]: -1 kg",
		"fills[1].picks_kg: 5 flushes from White button, which usually gives 3",
		"fills[1].emptied: the room was emptied on 2025-01-01, not after it was filled",
		`fills[2].emptied: "Feb" is not a date`,
		"fills[2].filled: room 1 is filled again on 2025-02-01 while the crop filled on 2025-01-20 has no day it was emptied",
	}
	if len(got) != len(want) {
		t.Fatalf("%d problems, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("problem %d: got %q, want it to start %q", i, got[i], want[i])
		}
	}
}

func TestCheckARoomFilledBeforeItWasEmptied(t *testing.T) {
	rec := record(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 1000, "emptied": "2025-02-21"},
		{"room": "1", "species": "white", "filled": "2025-02-20", "substrate_kg": 1000}`)
	p := rec.Check()
	if len(p) != 1 || p[0].String() != "fills[1].filled: room 1 is filled on 2025-02-20, before the crop before was emptied on 2025-02-21" {
		t.Errorf("%v", p)
	}
	rec.Fills[1].Filled = "2025-02-21"
	if p := rec.Check(); len(p) != 0 {
		t.Errorf("filled the day it was emptied: %v", p)
	}
}

func TestFillEfficiency(t *testing.T) {
	x := farm.Fill{Species: "white", Substrate: 32000, Picks: []float64{4600, 3100, 1500}}
	if eff, ok := x.Efficiency(); !ok || math.Abs(eff-9200/(32000*0.32)) > 1e-12 {
		t.Errorf("%v %v", eff, ok)
	}
	for _, bad := range []farm.Fill{{Species: "truffle", Substrate: 1}, {Species: "white"}} {
		if _, ok := bad.Efficiency(); ok {
			t.Errorf("an efficiency for %+v", bad)
		}
	}
}
