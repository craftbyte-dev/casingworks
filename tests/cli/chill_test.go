package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestChillComparesTheMethods(t *testing.T) {
	r := run("chill", "--species", "white", "--crop", "1616kg")
	code(t, r, cli.OK)
	contains(t, r, "method", "time", "heat out", "respired", "peak load", "water lost",
		"room    505 min", "forced  152 min", "vacuum  25 min", "38.3 kg (2.37%)", "24.39 kW",
		"1616 kg of White button from 18.0 C to 3.0 C, on air at 0.5 C.",
		"respires 167 mg of carbon dioxide a kilogram an hour picked, and 38 at the target.",
		"Within 4.0 hours: forced, vacuum.")
}

func TestChillOneSlowMethodIsAFinding(t *testing.T) {
	r := run("chill", "--species", "white", "--crop", "1616kg", "--method", "Room", "--units", "us")
	code(t, r, cli.Findings)
	contains(t, r, "26 876 btu/h", "8.4 lb", "Check: the crop takes longer than the 4.0 hours allowed to come down to 37.4 F.")
	lacks(t, r, "forced", "Within")
	r = run("chill", "--species", "white", "--crop", "1616kg", "--within", "20min")
	code(t, r, cli.Findings)
	contains(t, r, "Check: every way of cooling takes longer than the 0.3 hours")
	code(t, run("chill", "--species", "white", "--crop", "1616kg", "--method", "room", "--within", "9h"), cli.OK)
}

func TestChillJSON(t *testing.T) {
	var doc map[string]any
	r := run("chill", "--json", "--species", "oyster", "--crop", "300kg", "--method", "forced", "--picked", "16C", "--to", "4C", "--air", "1C")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	m := doc["methods"].([]any)[0].(map[string]any)
	// 0.9 log2(15/3) hours.
	if m["method"] != "forced" || m["hours"] != 2.09 || m["in_time"] != true || doc["species"] != "oyster" {
		t.Errorf("doc: %v", doc)
	}
}

func TestChillRefusals(t *testing.T) {
	refused(t, run("chill"), "give the --species and the --crop")
	refused(t, run("chill", "--species", "truffle", "--crop", "1t"), "--species")
	refused(t, run("chill", "--species", "white", "--crop", "0kg"), "--crop")
	refused(t, run("chill", "--species", "white", "--crop", "1t", "--to", "warm"), "--to")
	refused(t, run("chill", "--species", "white", "--crop", "1t", "--method", "ice"), "--method")
	refused(t, run("chill", "--species", "white", "--crop", "1t", "--air", "4C"), "air must be colder")
	refused(t, run("chill", "--species", "white", "--crop", "1t", "--to", "-2C", "--air", "-3C"), "starts to freeze at -0.9")
	refused(t, run("chill", "--species", "white", "--crop", "1t", "--within", "0h"), "--within")
	refused(t, run("chill", "--species", "white", "--crop", "1t", "extra"), "takes no file")
}
