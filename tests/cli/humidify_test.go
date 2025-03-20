package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

var winter = []string{"humidify", "--outside", "2C", "--outside-humidity", "80%", "--room", "17C", "--humidity", "88%", "--fresh", "1300m3/h"}

func humidify(extra ...string) []string { return append(append([]string{}, winter...), extra...) }

func TestHumidifyWinterAir(t *testing.T) {
	r := run(humidify("--recirculate", "6000m3/h")...)
	code(t, r, cli.OK)
	contains(t, r, "kg an hour", "kg a day", "steam humidifier", "kW", "supply before the humidifier",
		"Fresh air at 2.0 C and 80% holds 3.49 g a kg; the room at 17.0 C and 88% holds 10.65.")
}

func TestHumidifyWetAirAndJSON(t *testing.T) {
	r := run("humidify", "--outside", "22C", "--outside-humidity", "95%", "--room", "17C", "--humidity", "88%", "--fresh", "1300m3/h")
	code(t, r, cli.OK)
	contains(t, r, "it needs drying, not wetting", "0.00 kg an hour")
	var doc map[string]any
	r = run(humidify("--json")...)
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if w := doc["water_kg_h"].(float64); w < 11 || w > 13 || doc["supply"].(float64) != 2 {
		t.Errorf("got %v", doc)
	}
	r = run(humidify("--units", "us", "--altitude", "800m")...)
	code(t, r, cli.OK)
	contains(t, r, "lb an hour", "btu/h", "35.6 F")
}

func TestHumidifyRefusals(t *testing.T) {
	refused(t, run("humidify", "--outside", "2C"), "give --outside, --outside-humidity")
	refused(t, run(humidify("--outside", "x")...), "--outside")
	refused(t, run(humidify("--outside-humidity", "x")...), "--outside humidity")
	refused(t, run(humidify("--room", "95C")...), "--room")
	refused(t, run(humidify("--fresh", "0m3/h")...), "more than zero")
	refused(t, run(humidify("--recirculate", "x")...), "--recirculate")
	refused(t, run(humidify("--recirculate", "-5m3/h")...), "must be flows")
	refused(t, run(humidify("--altitude", "x")...), "--altitude")
	refused(t, run(humidify("--json", "--csv")...), "only one of")
	refused(t, run(humidify("--units", "x")...), "no unit system")
	refused(t, run(humidify("extra")...), "takes no file")
	refused(t, run("humidify", "--outside", "35C", "--outside-humidity", "95%", "--room", "-10C", "--humidity", "95%",
		"--fresh", "1000m3/h", "--recirculate", "1000m3/h"), "fog")
}
