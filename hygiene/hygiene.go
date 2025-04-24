// Package hygiene holds the disinfectants a mushroom farm keeps and the strengths each is
// used at, and works out how to make a batch up or set a dosing pump.
//
// Strengths are parts per million of the active: milligrams a litre. A concentrate's
// strength on its label is a percentage by weight in volume, so 12.5% is 125,000 ppm.
package hygiene

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Use is a job a product is made up for.
type Use struct {
	Key      string
	Strength float64 // ppm of the active
	Contact  float64 // minutes the surface must stay wet, zero where it is not wiped
	Note     string
}

// Product is a disinfectant concentrate.
type Product struct {
	Key, Name, Active string
	Strength          float64 // ppm of the active as bought
	Uses              []Use
	Warning           string
}

var all = []Product{
	{
		Key: "hypochlorite", Name: "Sodium hypochlorite", Active: "available chlorine", Strength: 125000,
		Uses: []Use{
			{Key: "watering", Strength: 150, Note: "in the watering of a crop at risk of blotch"},
			{Key: "surfaces", Strength: 500, Contact: 10, Note: "trays, shelves, floors and walls once washed"},
			{Key: "footbath", Strength: 1000, Note: "changed daily, and more often when muddy"},
		},
		Warning: "never mix with acids or ammonia; it loses strength in the sun and with age",
	},
	{
		Key: "peracetic", Name: "Peracetic acid", Active: "peracetic acid", Strength: 150000,
		Uses: []Use{
			{Key: "surfaces", Strength: 2000, Contact: 5, Note: "rooms and gear after the cook-out"},
			{Key: "tools", Strength: 1000, Contact: 5, Note: "knives and picking trays between rooms"},
			{Key: "fogging", Strength: 3000, Contact: 30, Note: "an empty room, sealed"},
		},
		Warning: "wear eye protection and a mask; it corrodes copper and soft metals",
	},
	{
		Key: "quat", Name: "Quaternary ammonium", Active: "quaternary ammonium", Strength: 100000,
		Uses: []Use{
			{Key: "surfaces", Strength: 1000, Contact: 10, Note: "walls, doors and corridors"},
			{Key: "footbath", Strength: 2000, Note: "changed daily"},
			{Key: "hands", Strength: 200, Note: "a dip for pickers' gloved hands between rooms"},
		},
		Warning: "soap and soil take its strength away; wash first and rinse well",
	},
	{
		Key: "peroxide", Name: "Hydrogen peroxide", Active: "hydrogen peroxide", Strength: 350000,
		Uses: []Use{
			{Key: "surfaces", Strength: 30000, Contact: 10, Note: "where no chlorine may be left behind"},
			{Key: "watering", Strength: 100, Note: "in the watering, breaking down to water and oxygen"},
		},
		Warning: "the concentrate burns skin and feeds fires; store it cool and vented",
	},
}

// All returns every product.
func All() []Product { return append([]Product(nil), all...) }

// Find finds a product by its key or name, ignoring case.
func Find(name string) (Product, error) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, p := range all {
		if p.Key == want || strings.ToLower(p.Name) == want {
			return p, nil
		}
	}
	keys := make([]string, len(all))
	for i, p := range all {
		keys[i] = p.Key
	}
	sort.Strings(keys)
	return Product{}, fmt.Errorf("%q is not a product here; give one of %s", name, strings.Join(keys, ", "))
}

// Use finds a product's use by its key.
func (p Product) Use(key string) (Use, error) {
	var keys []string
	for _, u := range p.Uses {
		if u.Key == strings.ToLower(strings.TrimSpace(key)) {
			return u, nil
		}
		keys = append(keys, u.Key)
	}
	return Use{}, fmt.Errorf("%s is not used for %q here; give one of %s", p.Name, key, strings.Join(keys, ", "))
}

// Batch is a batch made up.
type Batch struct {
	Concentrate, Water float64 // volumes, in the unit the batch was asked in
	// Ratio is the parts of the made-up batch to one of concentrate: a dosing pump set to
	// 1 in Ratio.
	Ratio float64
}

// Make works out a batch of a volume at a strength from a concentrate.
func Make(concentrate, strength, volume float64) (Batch, error) {
	if !(concentrate > 0) || math.IsInf(concentrate, 0) {
		return Batch{}, errors.New("the concentrate's strength must be above zero")
	}
	if !(strength > 0) || !(strength <= concentrate) {
		return Batch{}, errors.New("the strength wanted must be above zero and no more than the concentrate's")
	}
	if !(volume > 0) || math.IsInf(volume, 0) {
		return Batch{}, errors.New("the batch must be above zero")
	}
	c := volume * strength / concentrate
	return Batch{Concentrate: c, Water: volume - c, Ratio: concentrate / strength}, nil
}

// Strength is what a dosing pump set to 1 in ratio gives from a concentrate.
func Strength(concentrate, ratio float64) (float64, error) {
	if !(ratio >= 1) || math.IsInf(ratio, 0) {
		return 0, errors.New("a pump doses 1 part in 1 or more")
	}
	return concentrate / ratio, nil
}
