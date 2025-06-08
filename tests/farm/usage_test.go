package farm_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/farm"
)

func TestUsageCountsFullAndEmptyDays(t *testing.T) {
	rec := farm.Farm{Rooms: []farm.Room{{Name: "1"}, {Name: "2"}}, Fills: []farm.Fill{
		{Room: "1", Filled: "2025-01-10", Emptied: "2025-02-09"},
		{Room: "1", Filled: "2025-02-20", Emptied: "2025-03-01"},
		{Room: "1", Filled: "2025-03-05"},
		{Room: "2", Filled: "not a day"},
	}}
	if got := rec.First(); !got.Equal(day("2025-01-10")) {
		t.Errorf("first %v", got)
	}
	uses := rec.Usage(day("2025-01-01"), day("2025-03-15"))
	one, two := uses[0], uses[1]
	// 30 + 9 + 10 days full of the 73.
	if one.Crops != 3 || one.Full != 49 || one.Empty != 24 || len(one.Gaps) != 2 {
		t.Fatalf("room 1 %+v", one)
	}
	if g, ok := one.Longest(); !ok || g.Days() != 11 || !g.From.Equal(day("2025-02-09")) {
		t.Errorf("longest %+v", g)
	}
	if one.Gaps[1].Days() != 4 || len(one.Spans) != 3 {
		t.Errorf("gaps %+v spans %+v", one.Gaps, one.Spans)
	}
	if two.Crops != 0 || two.Full != 0 || two.Empty != 73 || two.Occupied() != 0 {
		t.Errorf("room 2 %+v", two)
	}
	if _, ok := two.Longest(); ok {
		t.Error("a turnaround in an empty room")
	}
	if (farm.Use{}).Occupied() != 0 {
		t.Error("nothing occupied")
	}
}

func TestUsageClipsAndRunsTouchingCropsTogether(t *testing.T) {
	rec := farm.Farm{Rooms: []farm.Room{{Name: "1"}}, Fills: []farm.Fill{
		{Room: "1", Filled: "2025-03-01", Emptied: "2025-03-20"},
		{Room: "1", Filled: "2024-12-01", Emptied: "2025-01-20"},
		{Room: "1", Filled: "2025-01-20", Emptied: "2025-02-10"},
		{Room: "1", Filled: "2025-02-05", Emptied: "2025-02-15"},
		{Room: "1", Filled: "2025-04-01"},
	}}
	u := rec.Usage(day("2025-01-01"), day("2025-03-10"))[0]
	// The crop before the first day is cut at it, the last ends at the last day and the
	// one after the last day is left out.
	if u.Crops != 4 || len(u.Spans) != 2 || len(u.Gaps) != 1 {
		t.Fatalf("%+v", u)
	}
	if !u.Spans[0].From.Equal(day("2025-01-01")) || !u.Spans[0].To.Equal(day("2025-02-15")) ||
		!u.Spans[1].To.Equal(day("2025-03-10")) {
		t.Errorf("spans %+v", u.Spans)
	}
	if u.Full != 45+9 || u.Empty != 14 || u.Gaps[0].Days() != 14 {
		t.Errorf("%+v", u)
	}
}

func TestTheExampleFarmIsKeptFull(t *testing.T) {
	rec := example(t)
	for _, u := range rec.Usage(day("2025-03-01"), day("2025-05-19")) {
		if u.Occupied() < 0.89 {
			t.Errorf("room %s at %v", u.Room, u.Occupied())
		}
		for _, g := range u.Gaps {
			if g.Days() != 4 {
				t.Errorf("room %s turned round in %d days", u.Room, g.Days())
			}
		}
	}
}

func TestHolding(t *testing.T) {
	rec := farm.Farm{Rooms: []farm.Room{{Name: "1"}}, Fills: []farm.Fill{
		{Room: "1", Filled: "2025-01-10", Emptied: "2025-02-09"},
		{Room: "1", Filled: "2025-02-20"},
		{Room: "1", Filled: "bad"},
	}}
	for on, want := range map[string]string{"2025-01-09": "", "2025-01-10": "2025-01-10", "2025-02-08": "2025-01-10",
		"2025-02-09": "", "2025-02-19": "", "2025-02-20": "2025-02-20", "2026-01-01": "2025-02-20"} {
		x, ok := rec.Holding("1", day(on))
		if ok != (want != "") || x.Filled != want {
			t.Errorf("%s: %+v %v, want %q", on, x, ok, want)
		}
	}
	if _, ok := rec.Holding("2", day("2025-02-20")); ok {
		t.Error("a room the record does not have")
	}
}

func TestFirstPick(t *testing.T) {
	white := farm.Fill{Species: "white", Filled: "2025-03-17"}
	first, ok := white.FirstPick()
	// White button at the quickest crops 28 days from spawning.
	if !ok || !first.Equal(day("2025-04-14")) {
		t.Errorf("%v %v", first, ok)
	}
	for _, x := range []farm.Fill{{Species: "truffle", Filled: "2025-03-17"}, {Species: "white", Filled: "soon"}} {
		if _, ok := x.FirstPick(); ok {
			t.Errorf("a first pick for %+v", x)
		}
	}
	// Every pick in the example sheet that the record places is on or after it.
	rec := example(t)
	x, ok := rec.Holding("4", day("2025-04-17"))
	if f, _ := x.FirstPick(); !ok || day("2025-04-17").Before(f) {
		t.Errorf("room 4 %+v %v", x, f)
	}
}
