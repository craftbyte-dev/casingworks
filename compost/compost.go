// Package compost works out the make-up of a mushroom compost blend at the start of
// phase I: its water, its nitrogen and its carbon to nitrogen ratio.
//
// Each ingredient is held by its dry matter, and by the nitrogen and carbon in that dry
// matter, so a blend's figures are sums of fresh weights. The default analyses are the
// middle of what feed and manure laboratories report; a farm that sends its own straw and
// manure for analysis should give those figures instead, since manure in particular varies
// by half either way with the bedding and the weather it was stored in.
package compost

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Ingredient is one material that goes into a compost.
type Ingredient struct {
	Key  string
	Name string
	// DryMatter is the share of the fresh weight left when the water is driven off.
	DryMatter float64
	// Nitrogen and Carbon are shares of the dry matter.
	Nitrogen, Carbon float64
	// Gypsum marks calcium sulphate, which the blend counts apart.
	Gypsum bool
}

// Ingredients is the table of common compost materials.
var Ingredients = []Ingredient{
	{Key: "straw", Name: "wheat straw", DryMatter: 0.88, Nitrogen: 0.005, Carbon: 0.46},
	{Key: "horse", Name: "horse manure with straw bedding", DryMatter: 0.40, Nitrogen: 0.013, Carbon: 0.42},
	{Key: "chicken", Name: "broiler chicken litter", DryMatter: 0.70, Nitrogen: 0.035, Carbon: 0.33},
	{Key: "layer", Name: "dried layer manure", DryMatter: 0.85, Nitrogen: 0.045, Carbon: 0.30},
	{Key: "hay", Name: "grass hay", DryMatter: 0.88, Nitrogen: 0.015, Carbon: 0.45},
	{Key: "cobs", Name: "ground corn cobs", DryMatter: 0.88, Nitrogen: 0.005, Carbon: 0.47},
	{Key: "grains", Name: "wet brewers' grains", DryMatter: 0.25, Nitrogen: 0.040, Carbon: 0.48},
	{Key: "cottonseed", Name: "cottonseed meal", DryMatter: 0.90, Nitrogen: 0.065, Carbon: 0.45},
	{Key: "soybean", Name: "soybean meal", DryMatter: 0.89, Nitrogen: 0.075, Carbon: 0.45},
	{Key: "urea", Name: "urea", DryMatter: 1.0, Nitrogen: 0.46, Carbon: 0.20},
	{Key: "ammonium", Name: "ammonium sulphate", DryMatter: 1.0, Nitrogen: 0.21, Carbon: 0},
	{Key: "gypsum", Name: "gypsum", DryMatter: 0.98, Nitrogen: 0, Carbon: 0, Gypsum: true},
	{Key: "water", Name: "water", DryMatter: 0, Nitrogen: 0, Carbon: 0},
}

// Find looks an ingredient up by its key or name, ignoring case.
func Find(name string) (Ingredient, error) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, in := range Ingredients {
		if want == in.Key || want == strings.ToLower(in.Name) {
			return in, nil
		}
	}
	keys := make([]string, len(Ingredients))
	for i, in := range Ingredients {
		keys[i] = in.Key
	}
	sort.Strings(keys)
	return Ingredient{}, fmt.Errorf("no ingredient %q; the table has %s", name, strings.Join(keys, ", "))
}

// Check refuses an analysis no material could have.
func (in Ingredient) Check() error {
	switch {
	case !inUnit(in.DryMatter):
		return fmt.Errorf("%s: a dry matter of %v is not a share", in.Name, in.DryMatter)
	case !inUnit(in.Nitrogen) || !inUnit(in.Carbon):
		return fmt.Errorf("%s: nitrogen and carbon are shares of the dry matter", in.Name)
	case in.Nitrogen+in.Carbon > 1:
		return fmt.Errorf("%s: nitrogen and carbon together pass the whole dry matter", in.Name)
	case in.DryMatter == 0 && (in.Nitrogen > 0 || in.Carbon > 0):
		return fmt.Errorf("%s: a material with no dry matter has no nitrogen or carbon", in.Name)
	}
	return nil
}

func inUnit(v float64) bool { return v >= 0 && v <= 1 && !math.IsNaN(v) }

// Part is an amount of one ingredient, by fresh weight in kilograms.
type Part struct {
	Ingredient
	Fresh float64
}

// Blend is a compost's ingredients and the sums of them.
type Blend struct {
	Parts                          []Part
	Fresh, Dry, Water              float64 // kg
	Nitrogen, Carbon, GypsumWeight float64 // kg
}

// Mix sums a blend's parts.
func Mix(parts []Part) (Blend, error) {
	if len(parts) == 0 {
		return Blend{}, fmt.Errorf("a blend needs at least one ingredient")
	}
	b := Blend{Parts: parts}
	for _, p := range parts {
		if err := p.Check(); err != nil {
			return Blend{}, err
		}
		if p.Fresh < 0 || math.IsNaN(p.Fresh) || math.IsInf(p.Fresh, 0) {
			return Blend{}, fmt.Errorf("%s: %v kg is not an amount", p.Name, p.Fresh)
		}
		dry := p.Fresh * p.DryMatter
		b.Fresh += p.Fresh
		b.Dry += dry
		b.Nitrogen += dry * p.Nitrogen
		b.Carbon += dry * p.Carbon
		if p.Gypsum {
			b.GypsumWeight += dry
		}
	}
	if b.Dry <= 0 {
		return Blend{}, fmt.Errorf("the blend has no dry matter")
	}
	b.Water = b.Fresh - b.Dry
	return b, nil
}

// Moisture is the share of the blend's fresh weight that is water.
func (b Blend) Moisture() float64 { return b.Water / b.Fresh }

// NitrogenShare is the nitrogen as a share of the dry matter.
func (b Blend) NitrogenShare() float64 { return b.Nitrogen / b.Dry }

// CarbonToNitrogen is the ratio of carbon to nitrogen; infinite with no nitrogen.
func (b Blend) CarbonToNitrogen() float64 {
	if b.Nitrogen == 0 {
		return math.Inf(1)
	}
	return b.Carbon / b.Nitrogen
}

// GypsumShare is the gypsum as a share of the dry matter.
func (b Blend) GypsumShare() float64 { return b.GypsumWeight / b.Dry }

// Targets are the bands a phase I blend is made to.
type Targets struct {
	MoistureLow, MoistureHigh float64
	NitrogenLow, NitrogenHigh float64
	RatioLow, RatioHigh       float64
	GypsumLow, GypsumHigh     float64
}

// PhaseOne is the usual band for a straw and manure blend going onto the yard: wet enough
// to heat through, with the nitrogen to feed the heat and no more.
var PhaseOne = Targets{
	MoistureLow: 0.72, MoistureHigh: 0.76,
	NitrogenLow: 0.015, NitrogenHigh: 0.018,
	RatioLow: 23, RatioHigh: 30,
	GypsumLow: 0.02, GypsumHigh: 0.06,
}

// Check lists what in a blend falls outside the targets, in words.
func (b Blend) Check(t Targets) []string {
	var out []string
	pct := func(v float64) string { return fmt.Sprintf("%.1f%%", v*100) }
	if m := b.Moisture(); m < t.MoistureLow {
		out = append(out, fmt.Sprintf("moisture %s is below %s: the heap will not heat evenly", pct(m), pct(t.MoistureLow)))
	} else if m > t.MoistureHigh {
		out = append(out, fmt.Sprintf("moisture %s is above %s: the heap will go anaerobic", pct(m), pct(t.MoistureHigh)))
	}
	if n := b.NitrogenShare(); n < t.NitrogenLow {
		out = append(out, fmt.Sprintf("nitrogen %s of the dry matter is below %s", pct(n), pct(t.NitrogenLow)))
	} else if n > t.NitrogenHigh {
		out = append(out, fmt.Sprintf("nitrogen %s of the dry matter is above %s: ammonia will linger into phase II", pct(n), pct(t.NitrogenHigh)))
	}
	if r := b.CarbonToNitrogen(); r < t.RatioLow || r > t.RatioHigh {
		out = append(out, fmt.Sprintf("a carbon to nitrogen ratio of %.1f is outside %.0f to %.0f", r, t.RatioLow, t.RatioHigh))
	}
	if g := b.GypsumShare(); g < t.GypsumLow || g > t.GypsumHigh {
		out = append(out, fmt.Sprintf("gypsum %s of the dry matter is outside %s to %s", pct(g), pct(t.GypsumLow), pct(t.GypsumHigh)))
	}
	return out
}

// WaterFor is the water to add, kg, to bring a blend to a moisture share. A blend already
// wetter than that can only be dried by adding dry material, so it is refused.
func WaterFor(b Blend, moisture float64) (float64, error) {
	if moisture <= 0 || moisture >= 1 {
		return 0, fmt.Errorf("a moisture of %v is not a share below the whole", moisture)
	}
	add := b.Dry/(1-moisture) - b.Fresh
	if add < -1e-9 {
		return 0, fmt.Errorf("the blend is already at %.1f%% moisture, above %.1f%%: add straw, not water",
			b.Moisture()*100, moisture*100)
	}
	return math.Max(add, 0), nil
}

// SupplementFor is the fresh weight of a supplement, kg, that brings a blend's nitrogen to
// a share of its dry matter. The supplement must itself be richer than the target.
func SupplementFor(b Blend, s Ingredient, nitrogen float64) (float64, error) {
	if nitrogen <= 0 || nitrogen >= 1 {
		return 0, fmt.Errorf("a nitrogen of %v is not a share of the dry matter", nitrogen)
	}
	if s.DryMatter == 0 || s.Nitrogen <= nitrogen {
		return 0, fmt.Errorf("%s at %.1f%% nitrogen cannot lift a blend to %.1f%%", s.Name, s.Nitrogen*100, nitrogen*100)
	}
	need := nitrogen*b.Dry - b.Nitrogen
	if need < -1e-9 {
		return 0, fmt.Errorf("the blend already has %.2f%% nitrogen, above %.2f%%: add straw to dilute it",
			b.NitrogenShare()*100, nitrogen*100)
	}
	return math.Max(need, 0) / (s.DryMatter * (s.Nitrogen - nitrogen)), nil
}
