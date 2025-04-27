// Package substrate works out the make-up of the sterilised bags and blocks the specialty
// mushrooms grow on: how much sawdust, supplement and water go into each, and what a
// batch of them should crop.
//
// A block is made to a wet weight, a moisture and a supplement share of its dry matter.
// The bran or hulls in it feed the crop but also feed the moulds, so the supplement is
// held to the band the species takes, and a block wetter than about two thirds water
// drains to the bottom of the bag and goes sour there.
package substrate

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/craftbyte-dev/casingworks/species"
)

// Material is a dry ingredient of a block.
type Material struct {
	Key, Name string
	// DryMatter is the share of the delivered weight that is not water.
	DryMatter float64
}

// Materials is the table of what blocks are made from, as delivered.
var Materials = []Material{
	{"hardwood", "kiln-dried hardwood sawdust", 0.90},
	{"pellets", "hardwood fuel pellets", 0.93},
	{"oak", "fresh oak sawdust", 0.60},
	{"straw", "chopped wheat straw", 0.88},
	{"cobs", "ground corn cobs", 0.88},
	{"bran", "wheat bran", 0.88},
	{"soyhulls", "soybean hulls", 0.90},
	{"ricebran", "rice bran", 0.90},
	{"millet", "millet", 0.89},
	{"gypsum", "gypsum", 0.98},
}

// FindMaterial looks a material up by its key or name.
func FindMaterial(name string) (Material, error) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, m := range Materials {
		if want == m.Key || want == strings.ToLower(m.Name) {
			return m, nil
		}
	}
	keys := make([]string, len(Materials))
	for i, m := range Materials {
		keys[i] = m.Key
	}
	sort.Strings(keys)
	return Material{}, fmt.Errorf("no material %q; the table has %s", name, strings.Join(keys, ", "))
}

// Habit is the band of supplement and moisture a species' blocks are made to.
type Habit struct {
	SupplementLow, SupplementHigh float64 // shares of the dry matter
	MoistureLow, MoistureHigh     float64
}

// Habits are the usual bands for each species grown on blocks.
var Habits = map[string]Habit{
	"oyster":    {0.05, 0.20, 0.60, 0.65},
	"king":      {0.15, 0.30, 0.60, 0.65},
	"shiitake":  {0.10, 0.20, 0.55, 0.60},
	"lionsmane": {0.15, 0.25, 0.60, 0.65},
	"enoki":     {0.20, 0.35, 0.62, 0.66},
	"nameko":    {0.10, 0.20, 0.60, 0.65},
	"maitake":   {0.10, 0.20, 0.58, 0.62},
	"pioppino":  {0.15, 0.25, 0.60, 0.65},
}

// CompostDry is the dry share of phase III compost as filled.
const CompostDry = 0.32

// DryShare is the dry part of a species' substrate as filled: the middle of its blocks'
// moisture band, or compost's for a species grown on compost.
func DryShare(sp species.Species) float64 {
	if h, ok := Habits[sp.Key]; ok {
		return 1 - (h.MoistureLow+h.MoistureHigh)/2
	}
	return CompostDry
}

// Recipe is what a block is made to.
type Recipe struct {
	Base, Supplement Material
	// Wet is a block's weight filled, kg; Moisture its water share; Share the supplement's
	// part of the dry matter; Gypsum the gypsum's part of it.
	Wet, Moisture, Share, Gypsum float64
}

// Block is how one block is made up, in kilograms as delivered.
type Block struct {
	Dry                     float64
	Base, Supplement, Water float64
	GypsumWeight            float64
}

// Make works out one block of a recipe.
func Make(r Recipe) (Block, error) {
	switch {
	case !(r.Wet > 0) || r.Wet > 25:
		return Block{}, fmt.Errorf("a block of %v kg is not one a bag holds", r.Wet)
	case !(r.Moisture > 0) || r.Moisture >= 0.9:
		return Block{}, fmt.Errorf("a moisture of %v is not one a block holds", r.Moisture)
	case !(r.Share >= 0) || !(r.Gypsum >= 0) || r.Share+r.Gypsum >= 1:
		return Block{}, fmt.Errorf("the supplement and gypsum must leave room for the base")
	case !(r.Base.DryMatter > 0) || r.Base.DryMatter > 1 || r.Supplement.DryMatter <= 0 || r.Supplement.DryMatter > 1:
		return Block{}, fmt.Errorf("a material's dry matter must be a share above zero")
	}
	gypsum, _ := FindMaterial("gypsum")
	b := Block{Dry: r.Wet * (1 - r.Moisture)}
	b.Supplement = b.Dry * r.Share / r.Supplement.DryMatter
	b.GypsumWeight = b.Dry * r.Gypsum / gypsum.DryMatter
	b.Base = b.Dry * (1 - r.Share - r.Gypsum) / r.Base.DryMatter
	b.Water = r.Wet - b.Base - b.Supplement - b.GypsumWeight
	if b.Water < -1e-9 {
		return Block{}, fmt.Errorf("%s at %.0f%% water is already wetter than a block at %.0f%%: dry it or lower the moisture",
			r.Base.Name, (1-r.Base.DryMatter)*100, r.Moisture*100)
	}
	b.Water = math.Max(b.Water, 0)
	return b, nil
}

// Check lists where a recipe sits outside its species' habit.
func Check(r Recipe, s species.Species) []string {
	h, ok := Habits[s.Key]
	if !ok {
		return []string{fmt.Sprintf("%s grows on compost, not on blocks", s.Name)}
	}
	var out []string
	if r.Share < h.SupplementLow || r.Share > h.SupplementHigh {
		out = append(out, fmt.Sprintf("a supplement of %.0f%% is outside the %.0f%% to %.0f%% %s takes",
			r.Share*100, h.SupplementLow*100, h.SupplementHigh*100, s.Name))
	}
	if r.Moisture < h.MoistureLow || r.Moisture > h.MoistureHigh {
		out = append(out, fmt.Sprintf("a moisture of %.0f%% is outside the %.0f%% to %.0f%% %s takes",
			r.Moisture*100, h.MoistureLow*100, h.MoistureHigh*100, s.Name))
	}
	return out
}

// Crop is the fresh weight a batch of blocks should give, from the species' band of
// biological efficiency, kg.
func Crop(dry float64, s species.Species) (low, high float64) {
	return dry * s.EfficiencyLow, dry * s.EfficiencyHigh
}
