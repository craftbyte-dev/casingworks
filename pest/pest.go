// Package pest holds the flies, mites and nematodes of a mushroom farm and counts how
// fast the flies breed in a room by degree days.
//
// A fly's egg grows into a fly that lays again after a fixed sum of degrees above a base
// temperature below which it does not grow at all. Each hour at 20 °C gives a fly with a
// base of 6 °C fourteen degree hours; a generation is complete when the sum reaches its
// figure. Above an upper temperature it grows no faster. The larvae live in the compost
// and casing, so the bed's temperature is the one to count where it is logged.
package pest

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Pest is a pest of the growing rooms.
type Pest struct {
	Key, Name, Latin string
	// Base is the temperature below which it does not develop, °C; Upper the one above
	// which it develops no faster.
	Base, Upper float64
	// Generation is the degree days from egg to egg-laying adult; zero where no model is
	// given here.
	Generation float64
	Harm       string
	Controls   []string
}

var all = []Pest{
	{
		Key: "sciarid", Name: "Sciarid fly", Latin: "Lycoriella ingenua", Base: 6, Upper: 28, Generation: 340,
		Harm: "larvae eat the mycelium and tunnel the stems; adults carry dry bubble and mites",
		Controls: []string{"screen the inlets and doors finely", "hang yellow sticky traps and count them weekly",
			"keep the compost hot enough in phase two to kill eggs", "cook out every room"},
	},
	{
		Key: "phorid", Name: "Phorid fly", Latin: "Megaselia halterata", Base: 10, Upper: 30, Generation: 210,
		Harm: "larvae feed on the spawn run mycelium; adults carry dry bubble from room to room",
		Controls: []string{"keep rooms closed through the spawn run, when the flies are drawn in",
			"trap with lights at the doors", "fill and spawn quickly with the doors shut"},
	},
	{
		Key: "cecid", Name: "Cecid fly", Latin: "Heteropeza pygmaea", Base: 8, Upper: 28, Generation: 120,
		Harm:     "larvae breed without adults and turn the stems and gills brown and wet",
		Controls: []string{"keep the casing clean and off the floor", "cook out and wash the trays"},
	},
	{
		Key: "mites", Name: "Mushroom mites", Latin: "Tarsonemus myceliophagus",
		Harm:     "eat the mycelium at the stem base and leave caps rusty and stems hollow",
		Controls: []string{"keep sciarids down, as they carry the mites in", "pasteurise the compost fully"},
	},
	{
		Key: "nematodes", Name: "Mycophagous nematodes", Latin: "Ditylenchus myceliophagus",
		Harm:     "eat the mycelium, so the compost turns wet and sour and crops in patches",
		Controls: []string{"pasteurise compost and casing at their full temperatures", "keep water from the floor off the beds"},
	},
}

// All returns every pest.
func All() []Pest { return append([]Pest(nil), all...) }

// Find finds a pest by its key or name, ignoring case.
func Find(name string) (Pest, error) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, p := range all {
		if p.Key == want || strings.ToLower(p.Name) == want || strings.ToLower(p.Latin) == want {
			return p, nil
		}
	}
	keys := make([]string, len(all))
	for i, p := range all {
		keys[i] = p.Key
	}
	sort.Strings(keys)
	return Pest{}, fmt.Errorf("%q is not a pest here; give one of %s", name, strings.Join(keys, ", "))
}

// Modelled reports whether a pest's breeding is counted here.
func (p Pest) Modelled() bool { return p.Generation > 0 }

// Rate is the degree days a day at a temperature gives.
func (p Pest) Rate(c float64) float64 {
	return math.Max(0, math.Min(c, p.Upper)-p.Base)
}

// Days is the days a generation takes held at a temperature, +Inf at or below the base.
func (p Pest) Days(c float64) float64 {
	r := p.Rate(c)
	if r == 0 {
		return math.Inf(1)
	}
	return p.Generation / r
}

// DegreeDays sums a pest's degree days over a log, each interval at the mean of its ends'
// rates. An interval with a reading missing at either end is left out, and its hours are
// returned too.
func (p Pest) DegreeDays(times []time.Time, temps []float64) (dd, missed float64, err error) {
	if len(times) != len(temps) {
		return 0, 0, errors.New("a temperature for every time")
	}
	for i := 1; i < len(times); i++ {
		h := times[i].Sub(times[i-1]).Hours()
		if math.IsNaN(temps[i-1]) || math.IsNaN(temps[i]) {
			missed += h
			continue
		}
		dd += h / 24 * (p.Rate(temps[i-1]) + p.Rate(temps[i])) / 2
	}
	return dd, missed, nil
}
