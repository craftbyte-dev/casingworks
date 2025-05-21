package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

var steamRoom = []string{"steam", "--substrate", "32t", "--length", "22m", "--width", "6.4m", "--height", "4.6m"}

func TestSteamForACookOut(t *testing.T) {
	r := run(append(steamRoom, "--outside", "5C")...)
	code(t, r, cli.OK)
	contains(t, r, "warming the room   1394.4 kWh", "through the walls  207.5 kWh", "steam              2420 kg",
		"boiler             181.71 kW", "to hold            18.7 kg/h",
		"28800 kg of spent compost and 1690 kg of racks brought from 18 C to 70 C in 8.0 hours and held 12.0 hours.",
		"Each kilogram of steam gives 0.7 kWh")
}

func TestSteamWithItsOptions(t *testing.T) {
	r := run(append(steamRoom, "--racks", "3t", "--u", "0", "--rise", "4h", "--for", "0h", "--hold", "65C")...)
	code(t, r, cli.OK)
	contains(t, r, "through the walls  0.0 kWh", "3000 kg of racks", "to 65 C in 4.0 hours and held 0.0 hours")
	r = run(append(steamRoom, "--units", "us")...)
	contains(t, r, "btu/h", "lb/h", "158 F")
	var doc map[string]any
	r = run(append(steamRoom, "--json")...)
	decode(t, r, &doc)
	// At the usual 10 C outside: less through the walls than at 5 C, the same warming.
	if doc["steam_kg"] != 2392.0 || doc["warming_kwh"] != 1394.4 || doc["lost_kwh"] != 188.5 || doc["hold_kg_per_h"] != 17.2 {
		t.Errorf("doc %v", doc)
	}
}

func TestSteamRefusals(t *testing.T) {
	refused(t, run("steam", "--substrate", "32t"), "give the --substrate and the room's")
	refused(t, run(append(steamRoom, "--u", "warm")...), "--u")
	refused(t, run(append(steamRoom, "--u", "-1")...), "--u")
	refused(t, run(append(steamRoom, "--hold", "15C")...), "above the room's temperature")
	refused(t, run(append(steamRoom, "--rise", "0h")...), "--rise")
	refused(t, run(append(steamRoom, "--for", "soon")...), "--for")
	refused(t, run(append(steamRoom, "--racks", "x")...), "--racks")
	refused(t, run(append(steamRoom, "--outside", "x")...), "--outside")
	refused(t, run("steam", "--substrate", "0t", "--length", "22m", "--width", "6.4m", "--height", "4.6m"), "--substrate")
	refused(t, run("steam", "--substrate", "32t", "--length", "0m", "--width", "6.4m", "--height", "4.6m"), "--length")
}
