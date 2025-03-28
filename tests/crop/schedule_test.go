package crop_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
)

func TestSharesAddToOne(t *testing.T) {
	for _, s := range species.All() {
		shares := crop.Shares(s)
		if len(shares) != s.Flushes {
			t.Errorf("%s: %d shares for %d flushes", s.Key, len(shares), s.Flushes)
		}
		total := 0.0
		for i, x := range shares {
			total += x
			if i > 0 && x >= shares[i-1] {
				t.Errorf("%s: each flush gives less than the one before: %v", s.Key, shares)
			}
		}
		if math.Abs(total-1) > 1e-12 {
			t.Errorf("%s: shares add to %v", s.Key, total)
		}
	}
	white := crop.Shares(find(t, "white"))
	if white[0] != 0.5 {
		t.Errorf("white button's first flush is half: %v", white)
	}
	if crop.Shares(species.Species{}) != nil {
		t.Error("no flushes, no shares")
	}
}

func TestSixRoomsTakeTurns(t *testing.T) {
	until := spawned.Add(120 * 24 * time.Hour)
	fills, interval, err := crop.Rotate(find(t, "white"), "case run", spawned, crop.Usual, 6, until)
	if err != nil {
		t.Fatal(err)
	}
	// a 43 day crop over six rooms is a fill every 8 days
	if interval != 8 {
		t.Errorf("interval: %v", interval)
	}
	if fills[0].Room != 1 || fills[1].Room != 2 || !fills[1].Cycle.Start().Equal(spawned.Add(8*24*time.Hour)) {
		t.Errorf("the first fills: %v %v", fills[0].Room, fills[1].Cycle.Start())
	}
	for i := 1; i < len(fills); i++ {
		if fills[i].Cycle.Start().Before(fills[i-1].Cycle.Start()) {
			t.Fatalf("fills out of order at %d", i)
		}
	}
	// no room starts a crop before its last is out
	last := map[int]time.Time{}
	for _, f := range fills {
		if end, ok := last[f.Room]; ok && f.Cycle.Start().Before(end) {
			t.Errorf("room %d filled at %v before it was free at %v", f.Room, f.Cycle.Start(), end)
		}
		last[f.Room] = f.Cycle.End()
		if !f.Cycle.Start().Before(until) {
			t.Errorf("a fill after the end: %v", f.Cycle.Start())
		}
	}
	if len(fills) != 15 {
		t.Errorf("%d fills in 120 days", len(fills))
	}
}

func TestWeeklySpreadsEachCrop(t *testing.T) {
	until := spawned.Add(70 * 24 * time.Hour)
	fills, _, _ := crop.Rotate(find(t, "white"), "case run", spawned, crop.Usual, 1, until)
	weeks := crop.Weekly(fills, 10000, spawned, until)
	if len(weeks) != 10 {
		t.Fatalf("%d weeks", len(weeks))
	}
	total := 0.0
	for _, w := range weeks {
		total += w.Picked
	}
	// the second fill starts on day 43 and is cut off on day 70 before its last flush ends
	if total < 10000 || total > 20000 {
		t.Errorf("total: %v", total)
	}
	if weeks[0].Picked != 0 || weeks[0].Rooms != 0 {
		t.Errorf("nothing is picked in the case run: %+v", weeks[0])
	}
	if weeks[3].Rooms != 1 || weeks[3].Picked <= 0 {
		t.Errorf("week four picks: %+v", weeks[3])
	}
}

func TestRotateRefusals(t *testing.T) {
	white := find(t, "white")
	if _, _, err := crop.Rotate(white, "", spawned, crop.Usual, 0, spawned.Add(time.Hour)); err == nil {
		t.Error("no rooms")
	}
	if _, _, err := crop.Rotate(white, "", spawned, crop.Usual, 2, spawned); err == nil {
		t.Error("no time")
	}
	if _, _, err := crop.Rotate(white, "", spawned, crop.Usual, 2, spawned.Add(6*366*24*time.Hour)); err == nil {
		t.Error("too far ahead")
	}
	if _, _, err := crop.Rotate(white, "fruiting", spawned, crop.Usual, 2, spawned.Add(time.Hour)); err == nil {
		t.Error("a stage the species lacks")
	}
}
