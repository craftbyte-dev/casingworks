package compost_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/compost"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func part(t *testing.T, key string, kg float64) compost.Part {
	t.Helper()
	in, err := compost.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	return compost.Part{Ingredient: in, Fresh: kg}
}

// a straw and chicken litter blend for about 55 tonnes on the yard
func strawAndChicken(t *testing.T, water float64) compost.Blend {
	t.Helper()
	b, err := compost.Mix([]compost.Part{
		part(t, "straw", 10000), part(t, "chicken", 7000), part(t, "gypsum", 600), part(t, "water", water),
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestABlendSumsItsParts(t *testing.T) {
	b := strawAndChicken(t, 37000)
	near(t, b.Fresh, 54600, 1e-9, "fresh")
	near(t, b.Dry, 8800+4900+588, 1e-9, "dry")
	near(t, b.Water, 54600-14288, 1e-9, "water")
	near(t, b.Nitrogen, 44+171.5, 1e-9, "nitrogen")
	near(t, b.Carbon, 4048+1617, 1e-9, "carbon")
	near(t, b.Moisture(), 0.7383, 0.0001, "moisture")
	near(t, b.NitrogenShare(), 0.01508, 0.00001, "nitrogen share")
	near(t, b.CarbonToNitrogen(), 26.29, 0.01, "C:N")
	near(t, b.GypsumShare(), 0.04115, 0.00001, "gypsum share")
	if got := b.Check(compost.PhaseOne); len(got) != 0 {
		t.Errorf("an in-band blend has findings: %v", got)
	}
}

func TestCheckNamesEachFault(t *testing.T) {
	dry := strawAndChicken(t, 20000)
	got := strings.Join(dry.Check(compost.PhaseOne), "; ")
	if !strings.Contains(got, "below 72.0%: the heap will not heat evenly") {
		t.Errorf("a dry blend: %s", got)
	}
	wet := strawAndChicken(t, 60000)
	if got := strings.Join(wet.Check(compost.PhaseOne), "; "); !strings.Contains(got, "will go anaerobic") {
		t.Errorf("a wet blend: %s", got)
	}
	lean, err := compost.Mix([]compost.Part{part(t, "straw", 10000), part(t, "water", 22000)})
	if err != nil {
		t.Fatal(err)
	}
	got = strings.Join(lean.Check(compost.PhaseOne), "; ")
	for _, want := range []string{"nitrogen 0.5% of the dry matter is below 1.5%", "ratio of 92.0 is outside 23 to 30", "gypsum 0.0%"} {
		if !strings.Contains(got, want) {
			t.Errorf("straw alone lacks %q: %s", want, got)
		}
	}
	rich, err := compost.Mix([]compost.Part{part(t, "straw", 10000), part(t, "urea", 300), part(t, "gypsum", 400), part(t, "water", 27000)})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rich.Check(compost.PhaseOne), "; "); !strings.Contains(got, "ammonia will linger") {
		t.Errorf("too much urea: %s", got)
	}
}

func TestFindByKeyOrName(t *testing.T) {
	for _, name := range []string{"horse", "Horse manure with straw bedding", " GYPSUM "} {
		if _, err := compost.Find(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
	_, err := compost.Find("sawdust")
	if err == nil || !strings.Contains(err.Error(), "ammonium, chicken, cobs") {
		t.Errorf("an unknown ingredient should list the table in order: %v", err)
	}
}

func TestEveryTableAnalysisPasses(t *testing.T) {
	for _, in := range compost.Ingredients {
		if err := in.Check(); err != nil {
			t.Error(err)
		}
	}
}

func TestImpossibleAnalysesAndAmountsAreRefused(t *testing.T) {
	bad := []compost.Ingredient{
		{Name: "a", DryMatter: 1.2},
		{Name: "b", DryMatter: 0.5, Nitrogen: -0.1},
		{Name: "c", DryMatter: 0.5, Carbon: math.NaN()},
		{Name: "d", DryMatter: 0.5, Nitrogen: 0.5, Carbon: 0.6},
		{Name: "e", DryMatter: 0, Nitrogen: 0.01},
	}
	for _, in := range bad {
		if _, err := compost.Mix([]compost.Part{{Ingredient: in, Fresh: 100}}); err == nil {
			t.Errorf("%s should be refused", in.Name)
		}
	}
	if _, err := compost.Mix(nil); err == nil {
		t.Error("an empty blend should be refused")
	}
	if _, err := compost.Mix([]compost.Part{part(t, "water", 1000)}); err == nil {
		t.Error("water alone has no dry matter")
	}
	for _, kg := range []float64{-5, math.NaN(), math.Inf(1)} {
		if _, err := compost.Mix([]compost.Part{part(t, "straw", kg)}); err == nil {
			t.Errorf("%v kg should be refused", kg)
		}
	}
}

func TestNoNitrogenIsAnInfiniteRatio(t *testing.T) {
	b, err := compost.Mix([]compost.Part{part(t, "gypsum", 100)})
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsInf(b.CarbonToNitrogen(), 1) {
		t.Errorf("got %v", b.CarbonToNitrogen())
	}
}

func TestWaterForReachesTheMoisture(t *testing.T) {
	b := strawAndChicken(t, 20000)
	add, err := compost.WaterFor(b, 0.74)
	if err != nil {
		t.Fatal(err)
	}
	wetter, err := compost.Mix(append(b.Parts, part(t, "water", add)))
	if err != nil {
		t.Fatal(err)
	}
	near(t, wetter.Moisture(), 0.74, 1e-12, "moisture after adding water")
	near(t, add, 14288/0.26-37600, 1e-6, "water to add")
	if _, err := compost.WaterFor(strawAndChicken(t, 60000), 0.74); err == nil || !strings.Contains(err.Error(), "add straw, not water") {
		t.Errorf("a wet blend: %v", err)
	}
	for _, m := range []float64{0, 1, -0.2} {
		if _, err := compost.WaterFor(b, m); err == nil {
			t.Errorf("a moisture of %v should be refused", m)
		}
	}
	exact, _ := compost.WaterFor(wetter, 0.74)
	near(t, exact, 0, 1e-9, "a blend already there")
}

func TestSupplementForReachesTheNitrogen(t *testing.T) {
	b, err := compost.Mix([]compost.Part{part(t, "straw", 10000), part(t, "gypsum", 500)})
	if err != nil {
		t.Fatal(err)
	}
	chicken, _ := compost.Find("chicken")
	add, err := compost.SupplementFor(b, chicken, 0.016)
	if err != nil {
		t.Fatal(err)
	}
	richer, _ := compost.Mix(append(b.Parts, compost.Part{Ingredient: chicken, Fresh: add}))
	near(t, richer.NitrogenShare(), 0.016, 1e-12, "nitrogen after the litter")
	straw, _ := compost.Find("straw")
	if _, err := compost.SupplementFor(b, straw, 0.016); err == nil || !strings.Contains(err.Error(), "cannot lift") {
		t.Errorf("straw cannot raise nitrogen: %v", err)
	}
	water, _ := compost.Find("water")
	if _, err := compost.SupplementFor(b, water, 0.016); err == nil {
		t.Error("water cannot raise nitrogen")
	}
	if _, err := compost.SupplementFor(richer, chicken, 0.012); err == nil || !strings.Contains(err.Error(), "dilute") {
		t.Errorf("a rich blend: %v", err)
	}
	for _, n := range []float64{0, 1.5} {
		if _, err := compost.SupplementFor(b, chicken, n); err == nil {
			t.Errorf("a nitrogen of %v should be refused", n)
		}
	}
}
