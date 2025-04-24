package hygiene_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/hygiene"
)

func TestTheProducts(t *testing.T) {
	for _, p := range hygiene.All() {
		if p.Name == "" || p.Active == "" || p.Warning == "" || len(p.Uses) == 0 {
			t.Errorf("%s is missing a field", p.Key)
		}
		for _, u := range p.Uses {
			if !(u.Strength > 0 && u.Strength < p.Strength) || u.Note == "" {
				t.Errorf("%s for %s: %+v", p.Key, u.Key, u)
			}
		}
	}
	p, err := hygiene.Find("Sodium Hypochlorite")
	if err != nil || p.Strength != 125000 {
		t.Fatalf("%+v %v", p, err)
	}
	if u, err := p.Use(" Footbath"); err != nil || u.Strength != 1000 {
		t.Errorf("%+v %v", u, err)
	}
	if _, err := p.Use("fogging"); err == nil {
		t.Error("hypochlorite is not fogged here")
	}
	if _, err := hygiene.Find("bleach powder"); err == nil {
		t.Error("an unknown product")
	}
}

func TestMakeABatch(t *testing.T) {
	b, err := hygiene.Make(125000, 1000, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(b.Concentrate-0.0004) > 1e-15 || math.Abs(b.Water-0.0496) > 1e-15 || b.Ratio != 125 {
		t.Errorf("%+v", b)
	}
	// The strength in the batch is what was asked: C1 V1 over the whole volume.
	if got := 125000 * b.Concentrate / (b.Concentrate + b.Water); math.Abs(got-1000) > 1e-9 {
		t.Errorf("strength %v", got)
	}
	whole, _ := hygiene.Make(1000, 1000, 1)
	if whole.Water != 0 || whole.Ratio != 1 {
		t.Errorf("neat: %+v", whole)
	}
	for _, bad := range [][3]float64{{0, 1, 1}, {100, 200, 1}, {100, 0, 1}, {100, 10, 0}, {math.NaN(), 1, 1}, {100, 10, math.Inf(1)}} {
		if _, err := hygiene.Make(bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("made %v", bad)
		}
	}
}

func TestStrengthFromAPump(t *testing.T) {
	if s, err := hygiene.Strength(125000, 500); err != nil || s != 250 {
		t.Errorf("%v %v", s, err)
	}
	if _, err := hygiene.Strength(125000, 0.5); err == nil {
		t.Error("a pump ratio under 1")
	}
}
