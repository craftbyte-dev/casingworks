package pest_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/pest"
)

func sciarid(t *testing.T) pest.Pest {
	t.Helper()
	p, err := pest.Find("Sciarid fly")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTheCatalogue(t *testing.T) {
	modelled := 0
	for _, p := range pest.All() {
		if p.Name == "" || p.Latin == "" || p.Harm == "" || len(p.Controls) == 0 {
			t.Errorf("%s is missing a field", p.Key)
		}
		if p.Modelled() {
			modelled++
			if p.Base <= 0 || p.Upper <= p.Base+10 {
				t.Errorf("%s grows from %v to %v", p.Key, p.Base, p.Upper)
			}
		}
	}
	if modelled != 3 {
		t.Errorf("%d flies modelled", modelled)
	}
	for _, n := range []string{"sciarid", "PHORID", "Megaselia halterata", " mites "} {
		if _, err := pest.Find(n); err != nil {
			t.Error(err)
		}
	}
	if _, err := pest.Find("aphid"); err == nil {
		t.Error("aphid")
	}
}

func TestRateAndDays(t *testing.T) {
	p := sciarid(t)
	if p.Rate(20) != 14 || p.Rate(5) != 0 || p.Rate(35) != 22 {
		t.Errorf("rates %v %v %v", p.Rate(20), p.Rate(5), p.Rate(35))
	}
	if math.Abs(p.Days(20)-340.0/14) > 1e-12 || !math.IsInf(p.Days(6), 1) {
		t.Errorf("days %v %v", p.Days(20), p.Days(6))
	}
	// Warmer flies breed faster, until the upper temperature.
	if !(p.Days(15) > p.Days(20) && p.Days(20) > p.Days(25) && p.Days(28) == p.Days(32)) {
		t.Error("development by temperature")
	}
}

func TestDegreeDaysOverALog(t *testing.T) {
	p := sciarid(t)
	t0 := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
	times := []time.Time{t0, t0.Add(12 * time.Hour), t0.Add(24 * time.Hour), t0.Add(36 * time.Hour), t0.Add(48 * time.Hour)}
	temps := []float64{20, 20, 4, math.NaN(), 20}
	dd, missed, err := p.DegreeDays(times, temps)
	if err != nil {
		t.Fatal(err)
	}
	// Half a day at 14, then half a day from 14 to 0 counted at 7.
	if math.Abs(dd-(7+3.5)) > 1e-12 || missed != 24 {
		t.Errorf("dd %v, missed %v", dd, missed)
	}
	if _, _, err := p.DegreeDays(times, temps[:2]); err == nil {
		t.Error("unmatched")
	}
}
