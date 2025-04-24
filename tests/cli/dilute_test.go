package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestDiluteListsTheProducts(t *testing.T) {
	r := run("dilute")
	code(t, r, cli.OK)
	contains(t, r, "product", "as bought", "use", "strength", "keep wet", "hypochlorite  12.5%", "footbath  1000 ppm",
		"35.0%", "surfaces  3.0%      10 min")
	var list []map[string]any
	decode(t, run("dilute", "--json"), &list)
	if len(list) != 4 || list[0]["uses_ppm"].(map[string]any)["watering"] != 150.0 {
		t.Errorf("list %v", list)
	}
}

func TestDiluteMakesABatch(t *testing.T) {
	r := run("dilute", "--product", "hypochlorite", "--use", "footbath", "--make", "50L")
	code(t, r, cli.OK)
	contains(t, r, "concentrate  400 mL", "water        49.60 L", "makes        50.00 L", "pump ratio   1:125",
		"Sodium hypochlorite at 12.5% available chlorine as bought.", "For footbath: changed daily",
		"Take care: never mix with acids")
	r = run("dilute", "--product", "peracetic", "--strength", "0.2%", "--make", "2gal", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "3.4 fl oz", "1.97 gal", "2000 ppm", "1:75")
	lacks(t, r, "For ")
	r = run("dilute", "--product", "hypochlorite", "--use", "surfaces", "--concentrate", "5%", "--make", "10L")
	contains(t, r, "100 mL", "1:100", "keep wet     10 min", "at 5.0% available chlorine")
}

func TestDiluteChecksAPump(t *testing.T) {
	r := run("dilute", "--product", "hypochlorite", "--use", "watering", "--ratio", "1:500")
	code(t, r, cli.Findings)
	contains(t, r, "pump at  1:500", "gives    250 ppm", "wanted   150 ppm",
		"Check: the pump gives 250 ppm, 67% too strong; set it to 1:833.")
	r = run("dilute", "--product", "hypochlorite", "--use", "watering", "--ratio", "1/2000")
	code(t, r, cli.Findings)
	contains(t, r, "gives    63 ppm", "58% too weak")
	code(t, run("dilute", "--product", "hypochlorite", "--use", "watering", "--ratio", "1/1000"), cli.OK)
	code(t, run("dilute", "--product", "hypochlorite", "--use", "watering", "--ratio", "800"), cli.OK)
	r = run("dilute", "--product", "quat", "--ratio", "1:50")
	code(t, r, cli.OK)
	contains(t, r, "2000 ppm")
	lacks(t, r, "wanted")
}

func TestDiluteJSON(t *testing.T) {
	var doc map[string]any
	r := run("dilute", "--json", "--product", "peracetic", "--use", "tools", "--make", "20L")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["concentrate_l"] != 0.1333 || doc["water_l"] != 19.867 || doc["ratio"] != 150.0 || doc["contact_min"] != 5.0 {
		t.Errorf("doc %v", doc)
	}
}

func TestDiluteRefusals(t *testing.T) {
	refused(t, run("dilute", "--use", "footbath"), "give the --product")
	refused(t, run("dilute", "--product", "bleach"), "--product")
	refused(t, run("dilute", "--product", "quat"), "give the --use, a --strength or a pump --ratio")
	refused(t, run("dilute", "--product", "quat", "--use", "fogging"), "--use")
	refused(t, run("dilute", "--product", "quat", "--use", "hands", "--strength", "1%"), "not both")
	refused(t, run("dilute", "--product", "quat", "--strength", "20%"), "no more than the concentrate's")
	refused(t, run("dilute", "--product", "quat", "--use", "hands", "--make", "0L"), "--make")
	refused(t, run("dilute", "--product", "quat", "--ratio", "1:0.5"), "--ratio")
	refused(t, run("dilute", "--product", "quat", "--ratio", "fast"), "--ratio")
	refused(t, run("dilute", "--product", "quat", "--concentrate", "0%", "--use", "hands"), "--concentrate")
}
