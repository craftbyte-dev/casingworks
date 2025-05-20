package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestWaterForAForecastCrop(t *testing.T) {
	r := run("water", "--area", "336m2", "--species", "white", "--substrate", "32t", "--air", "17C", "--humidity", "88%")
	code(t, r, cli.OK)
	contains(t, r, "flush", "crop", "in the mushrooms", "to the air", "a square metre", "waterings",
		"1      4480 kg  4122 L            1164 L      15.73 L/m2      11",
		"From White button's usual crop; 11737 L of water in all.",
		"The beds lose 0.50 L/m2 a day to air at 17.0 C and 88% moving at 0.20 m/s.",
		"A casing takes 1.50 L/m2 at a watering")
}

func TestWaterForAGivenCropInGallons(t *testing.T) {
	r := run("water", "--area", "336m2", "--crop", "4600kg", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "10141 lb", "1118 gal", "39.42 gal/100 sq ft", "From the crop given; 1426 gal")
	r = run("water", "--area", "336m2", "--crop", "4600kg", "--humidity", "95%", "--days", "3d")
	contains(t, r, "208 L", "0.21 L/m2 a day")
}

func TestWaterJSON(t *testing.T) {
	var doc map[string]any
	r := run("water", "--json", "--area", "100m2", "--crop", "1000kg,500kg", "--speed", "0m/s", "--humidity", "100%")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	list := doc["flushes"].([]any)
	first := list[0].(map[string]any)
	if len(list) != 2 || first["in_crop_l"] != 920.0 || first["evaporated_l"] != 0.0 || first["per_m2_l"] != 9.2 ||
		first["waterings"] != 7.0 || doc["total_l"] != 1380.0 {
		t.Errorf("doc %v", doc)
	}
}

func TestWaterRefusals(t *testing.T) {
	refused(t, run("water", "--crop", "1t"), "give the bed --area")
	refused(t, run("water", "--area", "0m2", "--crop", "1t"), "--area")
	refused(t, run("water", "--area", "336m2"), "give the --crop flushes")
	refused(t, run("water", "--area", "336m2", "--crop", "1t", "--days", "60d"), "1 to 30 days")
	refused(t, run("water", "--area", "336m2", "--crop", "1t", "--humidity", "wet"), "--humidity")
	refused(t, run("water", "--area", "336m2", "--crop", "1t", "--speed", "fast"), "--speed")
	refused(t, run("water", "--area", "336m2", "--crop", "1t", "--speed", "9m/s"), "a speed a room has")
	refused(t, run("water", "--area", "336m2", "--crop", "1t", "--air", "hot"), "--air")
}
