// Package species is a catalogue of the mushrooms grown under cover, with the conditions
// each wants at every stage of its crop.
//
// The figures are the bands commercial growers work to, gathered from growing guides and
// spawn makers' sheets. They are a starting point for a farm's own setpoints: a strain can
// sit a degree or two either side, and the record of what a room did is the better guide
// once a farm has one.
package species

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Substrate is what a species grows on.
type Substrate string

const (
	// Compost is phase II or III straw and manure compost under a casing layer.
	Compost Substrate = "compost"
	// Blocks are sterilised bags or bottles of hardwood sawdust, straw or cobs with a
	// supplement.
	Blocks Substrate = "blocks"
)

// Stage is one stretch of a crop with the conditions it is kept at.
type Stage struct {
	Name string
	// AirLow and AirHigh bound the room air, C.
	AirLow, AirHigh float64
	// BedLow and BedHigh bound the compost or substrate, C; NaN where only the air is set.
	BedLow, BedHigh float64
	// HumidityLow and HumidityHigh bound the relative humidity, as fractions.
	HumidityLow, HumidityHigh float64
	// CO2Max is the most carbon dioxide the stage tolerates, ppm.
	CO2Max float64
	// DaysLow and DaysHigh are how long the stage usually lasts.
	DaysLow, DaysHigh float64
	// Light is whether the stage needs light to form well.
	Light bool
}

// Species is one mushroom the catalogue knows.
type Species struct {
	Key       string
	Name      string
	Latin     string
	Substrate Substrate
	Stages    []Stage
	// EfficiencyLow and EfficiencyHigh bound the biological efficiency, fresh mushrooms
	// over dry substrate, as fractions.
	EfficiencyLow, EfficiencyHigh float64
	// Flushes is how many flushes are picked, and FlushDays the days between them.
	Flushes   int
	FlushDays float64
	Notes     string
}

var none = math.NaN()

// compostStages are the stages of a crop on compost under casing.
func compostStages(cropAir float64) []Stage {
	return []Stage{
		{"spawn run", 22, 25, 24, 27, 0.90, 0.95, 15000, 14, 17, false},
		{"case run", 22, 24, 24, 26, 0.90, 0.95, 10000, 7, 9, false},
		{"pinning", cropAir - 1, cropAir + 1, 19, 21, 0.88, 0.92, 1200, 7, 10, false},
		{"cropping", cropAir - 1, cropAir + 1, 18, 20, 0.85, 0.90, 1500, 21, 28, false},
	}
}

var catalogue = []Species{
	{
		Key: "white", Name: "White button", Latin: "Agaricus bisporus", Substrate: Compost,
		Stages: compostStages(17), EfficiencyLow: 0.75, EfficiencyHigh: 1.0, Flushes: 3, FlushDays: 7,
		Notes: "picked closed; airing down to pin is the step that sets the crop",
	},
	{
		Key: "brown", Name: "Chestnut", Latin: "Agaricus bisporus (brown)", Substrate: Compost,
		Stages: compostStages(18), EfficiencyLow: 0.70, EfficiencyHigh: 0.95, Flushes: 3, FlushDays: 8,
		Notes: "slower to pin than white; grown on for portobello flats",
	},
	{
		Key: "oyster", Name: "Oyster", Latin: "Pleurotus ostreatus", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 20, 24, 24, 28, 0.85, 0.95, 20000, 12, 21, false},
			{"primordia", 10, 16, none, none, 0.95, 1.0, 1000, 3, 5, true},
			{"fruiting", 10, 21, none, none, 0.85, 0.90, 1000, 4, 7, true},
		},
		EfficiencyLow: 0.75, EfficiencyHigh: 1.25, Flushes: 3, FlushDays: 12,
		Notes: "long stems and small caps mean too little fresh air",
	},
	{
		Key: "king", Name: "King oyster", Latin: "Pleurotus eryngii", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 20, 25, 22, 26, 0.85, 0.95, 15000, 25, 35, false},
			{"primordia", 10, 15, none, none, 0.85, 0.90, 2000, 4, 7, true},
			{"fruiting", 15, 18, none, none, 0.85, 0.90, 2000, 7, 10, true},
		},
		EfficiencyLow: 0.40, EfficiencyHigh: 0.60, Flushes: 1, FlushDays: 0,
		Notes: "a carbon dioxide level above other oysters thickens the stem",
	},
	{
		Key: "shiitake", Name: "Shiitake", Latin: "Lentinula edodes", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 21, 27, 21, 27, 0.80, 0.95, 10000, 60, 90, true},
			{"primordia", 10, 16, none, none, 0.85, 0.90, 1000, 5, 7, true},
			{"fruiting", 16, 21, none, none, 0.75, 0.85, 1000, 5, 8, true},
		},
		EfficiencyLow: 0.75, EfficiencyHigh: 1.0, Flushes: 4, FlushDays: 18,
		Notes: "blocks brown over in incubation; soak and cold shock to start each flush",
	},
	{
		Key: "lionsmane", Name: "Lion's mane", Latin: "Hericium erinaceus", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 21, 24, 21, 24, 0.90, 0.95, 5000, 10, 14, false},
			{"primordia", 10, 16, none, none, 0.95, 1.0, 1000, 3, 5, true},
			{"fruiting", 18, 24, none, none, 0.90, 0.95, 1000, 4, 5, true},
		},
		EfficiencyLow: 0.50, EfficiencyHigh: 0.75, Flushes: 2, FlushDays: 14,
		Notes: "spines turn coral-like in stale air and yellow in dry air",
	},
	{
		Key: "enoki", Name: "Enoki", Latin: "Flammulina filiformis", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 22, 25, 22, 26, 0.65, 0.70, 10000, 20, 30, false},
			{"primordia", 10, 13, none, none, 0.85, 0.95, 2000, 7, 10, false},
			{"fruiting", 3, 8, none, none, 0.80, 0.85, 5000, 14, 18, false},
		},
		EfficiencyLow: 0.80, EfficiencyHigh: 1.0, Flushes: 1, FlushDays: 0,
		Notes: "grown cold in the dark with carbon dioxide held up to draw the stems long",
	},
	{
		Key: "nameko", Name: "Nameko", Latin: "Pholiota microspora", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 20, 24, 20, 24, 0.65, 0.75, 10000, 40, 60, false},
			{"primordia", 10, 16, none, none, 0.95, 1.0, 1000, 5, 7, true},
			{"fruiting", 10, 16, none, none, 0.90, 0.95, 1000, 5, 7, true},
		},
		EfficiencyLow: 0.50, EfficiencyHigh: 0.80, Flushes: 2, FlushDays: 21,
		Notes: "the caps' slime dries off below ninety percent humidity",
	},
	{
		Key: "maitake", Name: "Maitake", Latin: "Grifola frondosa", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 21, 24, 21, 24, 0.65, 0.75, 10000, 30, 45, false},
			{"primordia", 10, 15, none, none, 0.95, 1.0, 1000, 10, 14, true},
			{"fruiting", 13, 18, none, none, 0.85, 0.95, 1000, 10, 14, true},
		},
		EfficiencyLow: 0.30, EfficiencyHigh: 0.60, Flushes: 1, FlushDays: 0,
		Notes: "slow and particular; one flush is the rule",
	},
	{
		Key: "pioppino", Name: "Pioppino", Latin: "Cyclocybe aegerita", Substrate: Blocks,
		Stages: []Stage{
			{"incubation", 21, 27, 21, 27, 0.90, 0.95, 10000, 20, 30, false},
			{"primordia", 10, 16, none, none, 0.95, 1.0, 2000, 5, 10, true},
			{"fruiting", 13, 18, none, none, 0.90, 0.95, 2000, 5, 8, true},
		},
		EfficiencyLow: 0.50, EfficiencyHigh: 0.75, Flushes: 2, FlushDays: 14,
		Notes: "sold in clusters; picked as the veils start to break",
	},
}

// All lists the catalogue in order of key.
func All() []Species {
	out := append([]Species(nil), catalogue...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func fold(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("'", "", "-", " ", "_", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// Find looks a species up by key, common name or Latin name, ignoring case, apostrophes
// and hyphens.
func Find(name string) (Species, error) {
	want := fold(name)
	if want == "" {
		return Species{}, fmt.Errorf("give a species, one of %s", strings.Join(Keys(), ", "))
	}
	for _, s := range catalogue {
		if want == fold(s.Key) || want == fold(s.Name) || want == fold(s.Latin) || strings.ReplaceAll(want, " ", "") == s.Key {
			return s, nil
		}
	}
	return Species{}, fmt.Errorf("no species %q; the catalogue has %s", name, strings.Join(Keys(), ", "))
}

// Keys lists every species' key, in order.
func Keys() []string {
	out := make([]string, len(catalogue))
	for i, s := range catalogue {
		out[i] = s.Key
	}
	sort.Strings(out)
	return out
}

// Stage finds one of a species' stages by name.
func (s Species) Stage(name string) (Stage, error) {
	want := fold(name)
	names := make([]string, len(s.Stages))
	for i, st := range s.Stages {
		if fold(st.Name) == want {
			return st, nil
		}
		names[i] = st.Name
	}
	return Stage{}, fmt.Errorf("%s has no stage %q; its stages are %s", s.Name, name, strings.Join(names, ", "))
}

// CycleDays is the shortest and longest a crop takes from spawning to its last pick.
func (s Species) CycleDays() (low, high float64) {
	for _, st := range s.Stages {
		low += st.DaysLow
		high += st.DaysHigh
	}
	if s.Flushes > 1 && s.Substrate == Blocks {
		// the fruiting stage is one flush; each later flush rests and fruits again
		low += float64(s.Flushes-1) * s.FlushDays
		high += float64(s.Flushes-1) * s.FlushDays
	}
	return low, high
}
