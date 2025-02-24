package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestAirFromAPsychrometer(t *testing.T) {
	r := run("air", "--dry", "17C", "--wet", "15.7C")
	code(t, r, cli.OK)
	contains(t, r, "dry bulb", "17.0 C", "wet bulb", "15.7 C", "relative humidity", "87.",
		"dew point", "14.9 C", "g/kg dry air", "101 325 Pa")
}

func TestAirInBandAndOutOfBand(t *testing.T) {
	r := run("air", "--dry", "17C", "--humidity", "88%", "--species", "white", "--stage", "cropping")
	code(t, r, cli.OK)
	contains(t, r, "In band for White button cropping.")
	r = run("air", "--dry", "21C", "--humidity", "96%", "--species", "white", "--stage", "pinning")
	code(t, r, cli.Findings)
	contains(t, r, "Check: the air at 21.0 C is outside 16 to 18 C for White button pinning.",
		"Check: the humidity of 96.0% is outside 88% to 92%")
}

func TestAirFindsAWetSurface(t *testing.T) {
	r := run("air", "--dry", "17C", "--wet", "15.7C", "--species", "white", "--stage", "cropping", "--surface", "14.5C")
	code(t, r, cli.Findings)
	contains(t, r, "a surface at 14.5 C is below the dew point of 14.9 C and will run wet")
	r = run("air", "--dry", "17C", "--humidity", "80%", "--surface", "16C")
	code(t, r, cli.OK)
	contains(t, r, "A surface at 16.0 C stays dry, 2.5 C above the dew point.")
}

func TestAirFromADewPointAtAltitude(t *testing.T) {
	r := run("air", "--dry", "62.6F", "--dew", "57.2F", "--altitude", "1000m", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "62.6 F", "57.2 F", "89 875 Pa")
	r = run("air", "--dry", "17C", "--humidity", "88%", "--pressure", "950 hPa", "--altitude", "1000m")
	code(t, r, cli.OK)
	contains(t, r, "95 000 Pa")
}

func TestAirAStillWetBulbReadsDrier(t *testing.T) {
	var vent, still map[string]any
	decode(t, run("air", "--json", "--dry", "17C", "--wet", "15.7C"), &vent)
	decode(t, run("air", "--json", "--dry", "17C", "--wet", "15.7C", "--still"), &still)
	if still["humidity"].(float64) >= vent["humidity"].(float64) {
		t.Errorf("still %v, ventilated %v", still["humidity"], vent["humidity"])
	}
}

func TestAirJSON(t *testing.T) {
	var doc map[string]any
	r := run("air", "--json", "--dry", "17C", "--humidity", "88%", "--surface", "14C")
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	if doc["surface_wet"] != true || doc["dew"].(float64) != 15 || len(doc["findings"].([]any)) != 1 {
		t.Errorf("got %v", doc)
	}
	if doc["moisture_g_kg"].(float64) < 10.6 || doc["moisture_g_kg"].(float64) > 10.7 {
		t.Errorf("moisture: %v", doc["moisture_g_kg"])
	}
	var plain map[string]any
	r = run("air", "--json", "--dry", "17C", "--humidity", "88%")
	decode(t, r, &plain)
	if _, ok := plain["surface_wet"]; ok || len(plain["findings"].([]any)) != 0 {
		t.Errorf("no surface given, none reported: %v", plain)
	}
}

func TestAirRefusals(t *testing.T) {
	refused(t, run("air", "--humidity", "88%"), "give the --dry")
	refused(t, run("air", "--dry", "17C"), "one of --wet, --humidity and --dew")
	refused(t, run("air", "--dry", "17C", "--wet", "15C", "--humidity", "80%"), "one of --wet")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--still"), "--still describes a wet bulb")
	refused(t, run("air", "--dry", "17C", "--wet", "18C"), "cannot read above")
	refused(t, run("air", "--dry", "17C", "--dew", "18C"), "cannot sit above")
	refused(t, run("air", "--dry", "17", "--humidity", "80%"), "has no unit")
	refused(t, run("air", "--dry", "17C", "--humidity", "lots"), "not a share")
	refused(t, run("air", "--dry", "17C", "--humidity", "0%"), "not between 0 and 100")
	refused(t, run("air", "--dry", "17C", "--wet", "x"), "--wet")
	refused(t, run("air", "--dry", "17C", "--dew", "x"), "--dew")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--surface", "cold"), "--surface")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--altitude", "9000m"), "not where a farm stands")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--altitude", "high"), "--altitude")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--pressure", "-1 Pa"), "more than zero")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--species", "white"), "both --species and --stage")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--species", "truffle", "--stage", "x"), "--species")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--species", "white", "--stage", "fruiting"), "--stage")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "room4.csv"), "takes no file")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--csv", "--json"), "only one of")
	refused(t, run("air", "--dry", "17C", "--humidity", "80%", "--units", "x"), "no unit system")
	refused(t, run("air", "--bogus"), "not defined")
}
