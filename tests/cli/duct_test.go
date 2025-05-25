package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestDuctForARoom(t *testing.T) {
	r := run("duct", "--flow", "6000m3/h", "--length", "20m")
	code(t, r, cli.OK)
	contains(t, r, "diameter         560 mm", "air in the duct  6.8 m/s", "holes            436 of 25 mm, in two rows",
		"along each row   every 92 mm", "holes to duct    87%", "pressure         93 Pa",
		"6000 m3/h along 20.0 m, leaving the holes at 12.0 m/s.", "blows evenly from end to end.")
}

func TestDuctFindings(t *testing.T) {
	r := run("duct", "--flow", "6000m3/h", "--length", "20m", "--hole", "50mm", "--jet", "8m/s", "--units", "us")
	code(t, r, cli.Findings)
	contains(t, r, "22 in", "1332.0 fpm", "164 of 2 in", "3531 cfm along 65.6 ft",
		"Check: the holes have 131% of the duct's cross section, so the far end blows harder; blow them faster or use a wider duct.")
	lacks(t, r, "evenly")
	r = run("duct", "--flow", "60000m3/h", "--length", "20m")
	code(t, r, cli.Findings)
	contains(t, r, "Check: no duct made carries 60000 m3/h at 8.0 m/s", "Check: holes every 9 mm leave too little duct")
}

func TestDuctJSON(t *testing.T) {
	var doc map[string]any
	r := run("duct", "--json", "--flow", "3000m3/h", "--length", "18m", "--hole", "30mm", "--jet", "14m/s")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["diameter_m"] != 0.4 || doc["even"] != true || doc["holes"] != 130.0 || doc["pressure_pa"] != 126.0 {
		t.Errorf("doc %v", doc)
	}
}

func TestDuctRefusals(t *testing.T) {
	refused(t, run("duct", "--flow", "6000m3/h"), "give the --flow and the duct's --length")
	refused(t, run("duct", "--flow", "fast", "--length", "20m"), "--flow")
	refused(t, run("duct", "--flow", "6000m3/h", "--length", "0m"), "--length")
	refused(t, run("duct", "--flow", "6000m3/h", "--length", "20m", "--velocity", "x"), "--velocity")
	refused(t, run("duct", "--flow", "6000m3/h", "--length", "20m", "--hole", "x"), "--hole")
	refused(t, run("duct", "--flow", "6000m3/h", "--length", "20m", "--jet", "x"), "--jet")
	refused(t, run("duct", "--flow", "6000m3/h", "--length", "300m"), "200 m long")
}
