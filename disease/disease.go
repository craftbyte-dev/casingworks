// Package disease holds the diseases and moulds that take mushroom crops, the climate each
// is favoured by and the hygiene that keeps it out, and reads a room log for the hours the
// room spent in that climate.
//
// The climates are those the growing literature gives for each agent at its worst, set
// above the usual cropping climate where an agent is always present but held back by a
// cool room. A room spending time in one does not mean the disease is there; it means the
// room is doing the disease's work for it if it ever arrives.
package disease

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/casingworks/species"
)

// Climate is the room climate a disease is favoured by. A zero bound does not count.
type Climate struct {
	TempLow, TempHigh float64 // the air, °C
	Humidity          float64 // the air at or above this relative humidity, a fraction
	// WetCaps is a disease spread by water standing on the caps: condensation as the air
	// cools, or air too damp for a cap to dry.
	WetCaps bool
}

// Any reports whether the climate says anything at all.
func (c Climate) Any() bool { return c.TempHigh > 0 || c.Humidity > 0 || c.WetCaps }

// Disease is one disease or competitor mould.
type Disease struct {
	Key, Name, Agent string
	Kind             string // fungus, bacterium, virus or mould
	// Hosts are the species it takes: species keys, or a substrate for every species on it.
	Hosts    []string
	Signs    string
	Spread   string
	Favours  Climate
	Controls []string
}

var all = []Disease{
	{
		Key: "dry-bubble", Name: "Dry bubble", Agent: "Lecanicillium fungicola", Kind: "fungus",
		Hosts:   []string{"white", "brown"},
		Signs:   "spotted caps, bent and split stems, and dry onion-like masses in place of mushrooms",
		Spread:  "flies, pickers' hands and water splash from the casing",
		Favours: Climate{TempLow: 18, TempHigh: 24, Humidity: 0.85},
		Controls: []string{"keep the flies out with fine screens and traps",
			"cover a patch with salt or a damp cloth before picking round it",
			"pick infected rooms last and wash between rooms", "cook out at the end of every crop"},
	},
	{
		Key: "wet-bubble", Name: "Wet bubble", Agent: "Mycogone perniciosa", Kind: "fungus",
		Hosts:   []string{"white", "brown"},
		Signs:   "soft white masses in place of mushrooms, weeping amber drops and smelling foul",
		Spread:  "the casing, its water and the soil it was dug from",
		Favours: Climate{TempLow: 20, TempHigh: 28, Humidity: 0.9},
		Controls: []string{"use casing from a clean source and keep it off the floor",
			"cover patches before they weep", "cook out at the end of every crop"},
	},
	{
		Key: "cobweb", Name: "Cobweb", Agent: "Cladobotryum mycophilum", Kind: "fungus",
		Hosts:   []string{"white", "brown", "oyster", "king"},
		Signs:   "a fine grey-white web over the casing and the mushrooms, turning pink, and brown spots on caps",
		Spread:  "dry spores lifted by watering, picking and air movement",
		Favours: Climate{TempLow: 14, TempHigh: 25, Humidity: 0.92, WetCaps: true},
		Controls: []string{"cover a patch with damp paper before it is disturbed",
			"keep the air from sitting saturated and avoid condensation",
			"water gently and never over a patch"},
	},
	{
		Key: "green-mould", Name: "Green mould", Agent: "Trichoderma aggressivum and kin", Kind: "mould",
		Hosts:   []string{string(species.Compost), string(species.Blocks)},
		Signs:   "white mycelium in the substrate turning dark green, and bare patches where nothing crops",
		Spread:  "dust, spawning and filling gear, pickers and flies",
		Favours: Climate{TempLow: 22, TempHigh: 32},
		Controls: []string{"clean and disinfect the filling and spawning gear",
			"keep the spawn run from overheating", "keep supplement off the surface",
			"check block bags for pinholes before they go in"},
	},
	{
		Key: "blotch", Name: "Bacterial blotch", Agent: "Pseudomonas tolaasii", Kind: "bacterium",
		Hosts:   []string{string(species.Compost), "oyster", "king", "enoki"},
		Signs:   "yellow to brown sunken spots on caps that spread when the caps stay wet",
		Spread:  "water, pickers, flies and the casing",
		Favours: Climate{WetCaps: true},
		Controls: []string{"let caps dry within two or three hours of watering",
			"keep the air moving over the beds", "avoid cooling the air fast in a humid room"},
	},
	{
		Key: "virus", Name: "Mushroom virus X and La France", Agent: "viruses carried in the mycelium", Kind: "virus",
		Hosts:  []string{"white", "brown"},
		Signs:  "a slow, patchy crop, long stems, early opening and brown caps out of place",
		Spread: "spores from mushrooms left to open, and mycelium left in the room or on gear",
		Controls: []string{"pick before the veils break so no spores are shed",
			"filter the air into rooms at spawning", "cook out and clean every crop without fail"},
	},
	{
		Key: "lipstick", Name: "Lipstick mould", Agent: "Sporendonema purpurascens", Kind: "mould",
		Hosts:    []string{"white", "brown"},
		Signs:    "white patches in the compost or casing turning pink to red",
		Spread:   "compost that ran too wet or too hot in phase two",
		Favours:  Climate{TempLow: 20, TempHigh: 30},
		Controls: []string{"pasteurise and condition the compost fully", "keep the spawn run within its band"},
	},
}

// All returns every disease in the catalogue.
func All() []Disease { return append([]Disease(nil), all...) }

// Takes reports whether a disease takes a species.
func (d Disease) Takes(s species.Species) bool {
	for _, h := range d.Hosts {
		if h == s.Key || h == string(s.Substrate) {
			return true
		}
	}
	return false
}

// Of returns the diseases that take a species.
func Of(s species.Species) []Disease {
	var out []Disease
	for _, d := range all {
		if d.Takes(s) {
			out = append(out, d)
		}
	}
	return out
}

// Find finds a disease by its key, its name or its agent, ignoring case, spaces and
// hyphens.
func Find(name string) (Disease, error) {
	want := fold(name)
	if want == "" {
		return Disease{}, fmt.Errorf("give a disease, one of %s", strings.Join(Keys(), ", "))
	}
	for _, d := range all {
		if fold(d.Key) == want || fold(d.Name) == want || fold(d.Agent) == want {
			return d, nil
		}
	}
	return Disease{}, fmt.Errorf("%q is not a disease here; give one of %s", name, strings.Join(Keys(), ", "))
}

// Keys returns every disease's key, sorted.
func Keys() []string {
	out := make([]string, len(all))
	for i, d := range all {
		out[i] = d.Key
	}
	sort.Strings(out)
	return out
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r != ' ' && r != '-' && r != '\'' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
