package substrate

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Supplement is a protein meal mixed into compost at spawning or casing to lift the crop.
// A plain meal feeds the moulds and heats the compost as readily as it feeds the mushroom,
// so it is held to low rates; one treated to release its protein slowly can go in heavier.
type Supplement struct {
	Key, Name string
	// Nitrogen is its nitrogen over its dry weight, and Dry its dry share as bought.
	Nitrogen, Dry float64
	// MaxSpawning and MaxCasing are the most a careful grower adds, over the fresh compost.
	MaxSpawning, MaxCasing float64
	// Response is the extra mushrooms a kilogram of dry supplement gives, kg, at or under
	// the most.
	Response float64
	// HeatRise is how far a one per cent rate lifts the compost at its warmest, degrees.
	HeatRise float64
}

// Where a supplement goes in.
const (
	AtSpawning = "spawning"
	AtCasing   = "casing"
)

var supplements = []Supplement{
	{Key: "treated-soy", Name: "treated soybean meal", Nitrogen: 0.072, Dry: 0.9, MaxSpawning: 0.012, MaxCasing: 0.01, Response: 1.3, HeatRise: 1.5},
	{Key: "soy", Name: "soybean meal", Nitrogen: 0.075, Dry: 0.89, MaxSpawning: 0.006, MaxCasing: 0.004, Response: 0.9, HeatRise: 3.5},
	{Key: "cottonseed", Name: "cottonseed meal", Nitrogen: 0.066, Dry: 0.9, MaxSpawning: 0.006, MaxCasing: 0.004, Response: 0.8, HeatRise: 3.0},
	{Key: "corn-gluten", Name: "corn gluten meal", Nitrogen: 0.1, Dry: 0.9, MaxSpawning: 0.008, MaxCasing: 0.006, Response: 1.0, HeatRise: 2.5},
	{Key: "feather", Name: "feather meal", Nitrogen: 0.13, Dry: 0.92, MaxSpawning: 0.005, MaxCasing: 0.003, Response: 0.7, HeatRise: 2.0},
}

// Supplements lists the meals known, by key.
func Supplements() []Supplement {
	out := append([]Supplement(nil), supplements...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// FindSupplement finds a meal by its key or name.
func FindSupplement(name string) (Supplement, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, s := range supplements {
		if n == s.Key || n == s.Name {
			return s, nil
		}
	}
	keys := make([]string, len(supplements))
	for i, s := range Supplements() {
		keys[i] = s.Key
	}
	return Supplement{}, fmt.Errorf("no supplement %q; there are %s", name, strings.Join(keys, ", "))
}

// Most is the most of the meal a careful grower adds at a stage, over the fresh compost.
func (s Supplement) Most(at string) float64 {
	if at == AtCasing {
		return s.MaxCasing
	}
	return s.MaxSpawning
}

// Dose is a supplement worked out for a fill.
type Dose struct {
	Meal Supplement
	At   string
	// Kg is the meal to add as bought, and Nitrogen the nitrogen it brings, kg.
	Kg, Nitrogen float64
	// Before and After are the compost's nitrogen over its dry weight without and with it.
	Before, After float64
	// Extra is the extra crop it should give, kg; past the most the extra stops growing.
	Extra float64
	// Rise is how far it should lift the compost at its warmest, degrees.
	Rise float64

	rate float64
}

// Over is how far past the most the dose goes, as a share of the most; zero within it.
func (d Dose) Over() float64 {
	most := d.Meal.Most(d.At)
	if d.rate <= most {
		return 0
	}
	return d.rate/most - 1
}

// Dose works out a meal added at a rate over the fresh weight of compost, kg, whose own
// nitrogen is a share of its dry weight.
func (s Supplement) Dose(at string, compost, rate, nitrogen float64) (Dose, error) {
	if at != AtSpawning && at != AtCasing {
		return Dose{}, fmt.Errorf("a supplement goes in at %s or %s, not %q", AtSpawning, AtCasing, at)
	}
	if !(compost > 0) || math.IsInf(compost, 0) {
		return Dose{}, errors.New("the compost must be above zero")
	}
	if !(rate > 0) || rate > 0.05 {
		return Dose{}, errors.New("the rate must be above zero and no more than 5% of the compost")
	}
	if !(nitrogen > 0) || nitrogen > 0.05 {
		return Dose{}, errors.New("the compost's nitrogen must be above zero and no more than 5% of its dry weight")
	}
	kg := compost * rate
	dry := kg * s.Dry
	compostDry := compost * CompostDry
	d := Dose{Meal: s, At: at, Kg: kg, Nitrogen: dry * s.Nitrogen, Before: nitrogen, rate: rate}
	d.After = (compostDry*nitrogen + d.Nitrogen) / (compostDry + dry)
	useful := math.Min(rate, s.Most(at)) * compost * s.Dry
	d.Extra = useful * s.Response
	d.Rise = rate * 100 * s.HeatRise
	return d, nil
}
