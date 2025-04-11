package store_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/store"
)

func TestRateIsOneAtTwoDegrees(t *testing.T) {
	near(t, white.Rate(2), 1, 1e-12, "at 2 C")
	near(t, white.Rate(12), 2.7, 1e-12, "ten degrees warmer")
	near(t, white.Rate(-8), 1/2.7, 1e-12, "ten degrees colder")
}

func TestFollowSpellsByBand(t *testing.T) {
	c, err := white.Follow(nil, nil, []store.Spell{{Hours: 24, C: 2}, {Hours: 12, C: 12}, {Hours: 6, C: 0}})
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Hours, 42, 0, "hours")
	near(t, c.Used, 1+0.5*2.7+0.25*white.Rate(0), 1e-12, "days used")
	for _, b := range c.Bands {
		switch b.Name {
		case "below 2 C":
			near(t, b.Hours, 6, 0, b.Name)
		case "2 to 4 C":
			near(t, b.UsedDays, 1, 1e-12, b.Name)
		case "12 C and over":
			near(t, b.Hours, 12, 0, b.Name)
		default:
			if b.Hours != 0 {
				t.Errorf("%s: %v hours", b.Name, b.Hours)
			}
		}
	}
	near(t, white.Left(c, 2), 7-c.Used, 1e-12, "left at 2 C")
	near(t, white.Left(c, 12), (7-c.Used)/2.7, 1e-12, "left at 12 C")
	spent, _ := white.Follow(nil, nil, []store.Spell{{Hours: 24 * 30, C: 2}})
	if white.Left(spent, 2) != 0 {
		t.Error("a month at 2 C leaves nothing")
	}
}

func TestFollowALogCountsTheMeanRateAndSkipsGaps(t *testing.T) {
	t0 := time.Date(2025, 4, 18, 0, 0, 0, 0, time.UTC)
	times := []time.Time{t0, t0.Add(time.Hour), t0.Add(2 * time.Hour), t0.Add(5 * time.Hour)}
	temps := []float64{2, 12, math.NaN(), 2}
	c, err := white.Follow(times, temps, []store.Spell{{Hours: 1, C: 2}})
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Gaps, 4, 1e-12, "the gaps either side of the missing reading")
	near(t, c.Hours, 2, 1e-12, "counted")
	near(t, c.Used, (1+2.7)/2/24+1.0/24, 1e-12, "the mean of the two ends' rates, then the spell")
	if c.Bands[2].Hours != 1 { // a mean of 7 C sits in 4 to 8
		t.Errorf("bands %+v", c.Bands)
	}
}

func TestFollowRefusals(t *testing.T) {
	t0 := time.Now()
	if _, err := white.Follow([]time.Time{t0}, nil, nil); err == nil {
		t.Error("unmatched")
	}
	if _, err := white.Follow(nil, nil, nil); err == nil {
		t.Error("no time")
	}
	for _, s := range []store.Spell{{Hours: 0, C: 2}, {Hours: 1, C: -5}, {Hours: 1, C: 50}, {Hours: 1, C: math.NaN()}} {
		if _, err := white.Follow(nil, nil, []store.Spell{s}); err == nil {
			t.Errorf("held %+v", s)
		}
	}
}
