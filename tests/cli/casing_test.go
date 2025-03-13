package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestCasingARoom(t *testing.T) {
	r := run("casing", "--area", "336m2", "--depth", "50mm", "--lime", "20%", "--delivered", "55%", "--target", "80%", "--bale", "6m3")
	code(t, r, cli.OK)
	contains(t, r, "peat", "15.5 m3", "lime", "3.9 m3", "water", "casing", "19.3 m3",
		"A 50 mm layer over 336 m2, mixed 15% loose, the peat at 80% water.",
		"Each square metre of bed carries", "The peat is 2.6 bales of 6m3.")
}

func TestCasingJSONAndUS(t *testing.T) {
	var doc map[string]any
	r := run("casing", "--json", "--area", "100m2", "--lime", "0%", "--delivered", "80%")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["water_kg"].(float64) != 0 || doc["lime_kg"].(float64) != 0 || doc["loose_m3"].(float64) != 5.75 {
		t.Errorf("got %v", doc)
	}
	if _, ok := doc["bales"]; ok {
		t.Errorf("no bale size, no bales: %v", doc)
	}
	r = run("casing", "--json", "--area", "100m2", "--bale", "5m3")
	decode(t, r, &doc)
	if doc["bales"].(float64) != 0.92 {
		t.Errorf("bales: %v", doc["bales"])
	}
	r = run("casing", "--units", "us", "--area", "3600sq ft", "--depth", "2in", "--peat", "26lb/cu ft")
	code(t, r, cli.OK)
	contains(t, r, "cu ft", "short tons", "A 2 in layer over 3600 sq ft", "lb of wet casing")
}

func TestCasingRefusals(t *testing.T) {
	refused(t, run("casing"), "give the --area")
	refused(t, run("casing", "--area", "0m2"), "more than zero")
	refused(t, run("casing", "--area", "336m2", "--depth", "x"), "--depth")
	refused(t, run("casing", "--area", "336m2", "--depth", "200mm"), "outside 20 to 100 mm")
	refused(t, run("casing", "--area", "336m2", "--lime", "x"), "--lime")
	refused(t, run("casing", "--area", "336m2", "--delivered", "x"), "--delivered")
	refused(t, run("casing", "--area", "336m2", "--target", "x"), "--target")
	refused(t, run("casing", "--area", "336m2", "--delivered", "90%"), "already wetter")
	refused(t, run("casing", "--area", "336m2", "--peat", "heavy"), "--peat")
	refused(t, run("casing", "--area", "336m2", "--bale", "0m3"), "more than zero")
	refused(t, run("casing", "--area", "336m2", "--settle", "3"), "settling factor")
	refused(t, run("casing", "--area", "336m2", "--json", "--csv"), "only one of")
	refused(t, run("casing", "--area", "336m2", "--units", "x"), "no unit system")
	refused(t, run("casing", "--area", "336m2", "peat"), "takes no file")
}
