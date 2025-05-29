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
