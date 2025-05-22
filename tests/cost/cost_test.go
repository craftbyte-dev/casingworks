package cost_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/cost"
)

var crop = cost.Crop{Compost: 32, CompostPrice: 95, Casing: 17, CasingPrice: 38, Spawn: 192, SpawnPrice: 3.1,
	PickRate: 22, OtherHours: 60, Wage: 14, Energy: 2600, Power: 0.22, Packing: 0.05, Fixed: 400, Picked: 9200}

func TestWorkLineByLine(t *testing.T) {
	s, err := cost.Work(crop)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{"compost": 3040, "casing": 646, "spawn": 595.2, "picking": 9200.0 / 22 * 14,
		"other work": 840, "energy": 572, "packing": 460, "fixed": 400}
	sum := 0.0
	for _, l := range s.Lines {
		if math.Abs(l.Amount-want[l.Name]) > 1e-9 {
			t.Errorf("%s: %v, want %v", l.Name, l.Amount, want[l.Name])
		}
		sum += want[l.Name]
	}
	if len(s.Lines) != len(want) || math.Abs(s.Total-sum) > 1e-9 || math.Abs(s.PerKg-sum/9200) > 1e-12 {
		t.Errorf("total %v, a kg %v", s.Total, s.PerKg)
	}
	if b := s.Biggest(); b.Name != "picking" {
		t.Errorf("biggest %+v", b)
	}
}

func TestAFasterPickerCostsLess(t *testing.T) {
	slow, _ := cost.Work(crop)
	c := crop
	c.PickRate = 30
	fast, _ := cost.Work(c)
	if !(fast.PerKg < slow.PerKg) {
		t.Error("a faster picker costs less")
	}
	if b := (cost.Sheet{}).Biggest(); b.Name != "" {
		t.Errorf("an empty sheet's biggest %+v", b)
	}
}

func TestWorkRefusals(t *testing.T) {
	for _, change := range []func(*cost.Crop){
		func(c *cost.Crop) { c.Picked = 0 },
		func(c *cost.Crop) { c.Picked = math.Inf(1) },
		func(c *cost.Crop) { c.PickRate = 0 },
		func(c *cost.Crop) { c.Wage = -1 },
		func(c *cost.Crop) { c.Energy = math.NaN() },
		func(c *cost.Crop) { c.Fixed = math.Inf(1) },
	} {
		c := crop
		change(&c)
		if _, err := cost.Work(c); err == nil {
			t.Errorf("costed %+v", c)
		}
	}
}
