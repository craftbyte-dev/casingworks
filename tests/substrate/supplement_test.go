package substrate_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/substrate"
)

func TestSupplementsAreSortedAndFound(t *testing.T) {
	ms := substrate.Supplements()
	for i := 1; i < len(ms); i++ {
		if ms[i-1].Key >= ms[i].Key {
			t.Errorf("%s before %s", ms[i-1].Key, ms[i].Key)
		}
	}
	for _, m := range ms {
		for _, name := range []string{m.Key, m.Name, " " + strings.ToUpper(m.Name) + " "} {
			got, err := substrate.FindSupplement(name)
			if err != nil || got.Key != m.Key {
				t.Errorf("%q: %v %v", name, got.Key, err)
			}
		}
		// A treated meal goes in heavier than a plain one heats.
		if !(m.MaxCasing < m.MaxSpawning) || !(m.Nitrogen > 0.05) || !(m.Dry > 0.85 && m.Dry < 0.95) {
			t.Errorf("%s looks wrong: %+v", m.Key, m)
		}
	}
	if _, err := substrate.FindSupplement("sawdust"); err == nil || !strings.Contains(err.Error(), "corn-gluten, cottonseed") {
		t.Errorf("err %v", err)
	}
	soy, _ := substrate.FindSupplement("soy")
	treated, _ := substrate.FindSupplement("treated-soy")
	if !(treated.MaxSpawning > soy.MaxSpawning) || !(treated.HeatRise < soy.HeatRise) || !(treated.Response > soy.Response) {
		t.Error("the treated meal should go in heavier, heat less and give more")
	}
}

func TestDoseFigures(t *testing.T) {
	treated, _ := substrate.FindSupplement("treated-soy")
	d, err := treated.Dose(substrate.AtSpawning, 32000, 0.01, 0.021)
	if err != nil {
		t.Fatal(err)
	}
	near := func(name string, got, want, tol float64) {
		t.Helper()
		if math.Abs(got-want) > tol {
			t.Errorf("%s %v, want %v", name, got, want)
		}
	}
	near("kg", d.Kg, 320, 1e-9)
	near("nitrogen", d.Nitrogen, 320*0.9*0.072, 1e-9)
	near("after", d.After, (32000*0.32*0.021+d.Nitrogen)/(32000*0.32+288), 1e-12)
	near("extra", d.Extra, 288*1.3, 1e-9)
	near("rise", d.Rise, 1.5, 1e-9)
	if d.Over() != 0 || d.Before != 0.021 || !(d.After > d.Before) {
		t.Errorf("%+v", d)
	}
}

func TestADoseOverTheMostBuysNoMoreCrop(t *testing.T) {
	soy, _ := substrate.FindSupplement("soy")
	most, _ := soy.Dose(substrate.AtCasing, 32000, soy.MaxCasing, 0.021)
	over, _ := soy.Dose(substrate.AtCasing, 32000, 2*soy.MaxCasing, 0.021)
	if math.Abs(over.Extra-most.Extra) > 1e-9 || math.Abs(over.Over()-1) > 1e-9 || most.Over() != 0 {
		t.Errorf("most %+v over %+v", most, over)
	}
	if !(over.Rise > most.Rise) || !(over.Nitrogen > most.Nitrogen) {
		t.Error("more meal must still bring more heat and nitrogen")
	}
	if soy.Most(substrate.AtCasing) != soy.MaxCasing || soy.Most(substrate.AtSpawning) != soy.MaxSpawning {
		t.Error("most")
	}
}

func TestDoseRefusals(t *testing.T) {
	soy, _ := substrate.FindSupplement("soy")
	for _, c := range []struct {
		at                      string
		compost, rate, nitrogen float64
		want                    string
	}{
		{"filling", 1000, 0.01, 0.02, "spawning or casing"},
		{substrate.AtSpawning, 0, 0.01, 0.02, "compost"},
		{substrate.AtSpawning, math.Inf(1), 0.01, 0.02, "compost"},
		{substrate.AtSpawning, 1000, 0, 0.02, "rate"},
		{substrate.AtSpawning, 1000, 0.06, 0.02, "rate"},
		{substrate.AtSpawning, 1000, math.NaN(), 0.02, "rate"},
		{substrate.AtSpawning, 1000, 0.01, 0, "nitrogen"},
		{substrate.AtSpawning, 1000, 0.01, 0.2, "nitrogen"},
	} {
		if _, err := soy.Dose(c.at, c.compost, c.rate, c.nitrogen); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}
