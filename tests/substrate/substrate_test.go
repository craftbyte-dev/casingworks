package substrate_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func material(t *testing.T, key string) substrate.Material {
	t.Helper()
	m, err := substrate.FindMaterial(key)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func shiitakeRecipe(t *testing.T) substrate.Recipe {
	return substrate.Recipe{Base: material(t, "hardwood"), Supplement: material(t, "bran"),
		Wet: 2.5, Moisture: 0.58, Share: 0.18, Gypsum: 0.01}
}

func TestABlockAddsUpToItsWetWeight(t *testing.T) {
	r := shiitakeRecipe(t)
	b, err := substrate.Make(r)
	if err != nil {
		t.Fatal(err)
	}
	near(t, b.Dry, 1.05, 1e-12, "dry matter")
	near(t, b.Supplement, 1.05*0.18/0.88, 1e-12, "bran")
	near(t, b.GypsumWeight, 1.05*0.01/0.98, 1e-12, "gypsum")
	near(t, b.Base, 1.05*0.81/0.90, 1e-12, "sawdust")
	near(t, b.Base+b.Supplement+b.GypsumWeight+b.Water, 2.5, 1e-12, "the whole block")
	// the water in the block, counting what the materials brought, is 58 percent
	inMaterials := b.Base*0.10 + b.Supplement*0.12 + b.GypsumWeight*0.02
	near(t, (b.Water+inMaterials)/2.5, 0.58, 1e-12, "moisture")
}

func TestWetSawdustNeedsLessWaterAndTooWetIsRefused(t *testing.T) {
	r := shiitakeRecipe(t)
	dry, _ := substrate.Make(r)
	r.Base = material(t, "oak")
	wet, err := substrate.Make(r)
	if err != nil {
		t.Fatal(err)
	}
	if wet.Water >= dry.Water {
		t.Errorf("fresh oak brings its own water: %v against %v", wet.Water, dry.Water)
	}
	r.Moisture = 0.35
	if _, err := substrate.Make(r); err == nil || !strings.Contains(err.Error(), "already wetter") {
		t.Errorf("fresh oak at 40%% water cannot make a 35%% block: %v", err)
	}
}

func TestMakeRefusesImpossibleRecipes(t *testing.T) {
	base := shiitakeRecipe(t)
	bad := []func(*substrate.Recipe){
		func(r *substrate.Recipe) { r.Wet = 0 },
		func(r *substrate.Recipe) { r.Wet = 40 },
		func(r *substrate.Recipe) { r.Wet = math.NaN() },
		func(r *substrate.Recipe) { r.Moisture = 0 },
		func(r *substrate.Recipe) { r.Moisture = 0.95 },
		func(r *substrate.Recipe) { r.Share = -0.1 },
		func(r *substrate.Recipe) { r.Share, r.Gypsum = 0.7, 0.3 },
		func(r *substrate.Recipe) { r.Base.DryMatter = 0 },
		func(r *substrate.Recipe) { r.Supplement.DryMatter = 1.2 },
	}
	for i, change := range bad {
		r := base
		change(&r)
		if _, err := substrate.Make(r); err == nil {
			t.Errorf("case %d should be refused: %+v", i, r)
		}
	}
}

func TestCheckHoldsARecipeToItsSpecies(t *testing.T) {
	shiitake, _ := species.Find("shiitake")
	r := shiitakeRecipe(t)
	if got := substrate.Check(r, shiitake); len(got) != 0 {
		t.Errorf("an in-band recipe: %v", got)
	}
	r.Share, r.Moisture = 0.3, 0.66
	got := strings.Join(substrate.Check(r, shiitake), "; ")
	for _, want := range []string{"supplement of 30% is outside the 10% to 20% Shiitake takes", "moisture of 66% is outside the 55% to 60%"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q: %s", want, got)
		}
	}
	white, _ := species.Find("white")
	if got := substrate.Check(r, white); len(got) != 1 || !strings.Contains(got[0], "grows on compost") {
		t.Errorf("white button: %v", got)
	}
}

func TestEveryBlockSpeciesHasAHabit(t *testing.T) {
	for _, s := range species.All() {
		_, ok := substrate.Habits[s.Key]
		if ok != (s.Substrate == species.Blocks) {
			t.Errorf("%s on %s: habit %v", s.Key, s.Substrate, ok)
		}
	}
	for key, h := range substrate.Habits {
		if h.SupplementLow > h.SupplementHigh || h.MoistureLow > h.MoistureHigh || h.MoistureHigh > 0.7 {
			t.Errorf("%s: %+v", key, h)
		}
	}
}

func TestCropFollowsEfficiency(t *testing.T) {
	oyster, _ := species.Find("oyster")
	low, high := substrate.Crop(100, oyster)
	near(t, low, 75, 1e-12, "low")
	near(t, high, 125, 1e-12, "high")
}

func TestFindMaterial(t *testing.T) {
	if m := material(t, "Soybean Hulls"); m.Key != "soyhulls" {
		t.Errorf("by name: %v", m)
	}
	_, err := substrate.FindMaterial("peat")
	if err == nil || !strings.Contains(err.Error(), "bran, cobs, gypsum") {
		t.Errorf("unknown: %v", err)
	}
}
