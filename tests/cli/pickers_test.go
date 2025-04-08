package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestPickersFromTheExampleSheet(t *testing.T) {
	r := run("pickers", picks, "--rate", "20kg")
	code(t, r, cli.Findings)
	contains(t, r, "picker", "crop", "hours", "rate", "share", "Dara", "1955 kg", "103.8", "18.8 kg/h", "21.2%",
		"5 pickers picked 9234 kg in 392.4 hours, 23.5 kg/h on the hours kept.",
		"The busiest day, 2025-04-18, took 5 pickers 70.5 hours for 1616 kg.",
		"Check: Dara picked 18.8 kg/h, under the 20.0 kg/h asked.")
	lacks(t, r, "Check: Chen")
	code(t, run("pickers", picks), cli.OK)
}

func TestPickersByDayInPounds(t *testing.T) {
	r := run("pickers", picks, "--days", "--flush", "2", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "date", "2025-04-25", "2025-04-28", "lb/h")
	lacks(t, r, "2025-04-17", "Dara")
}

func TestPickersWithoutHours(t *testing.T) {
	sheet := writeTemp(t, "nohours.csv", "date,room,flush,picker,grade,kg\n2025-04-17,4,1,Ana,closed,100\n")
	r := run("pickers", sheet, "--rate", "20kg")
	code(t, r, cli.OK)
	contains(t, r, "no hours", "1 picker picked 100 kg in 0.0 hours")
	var doc map[string]any
	r = run("pickers", "--json", sheet)
	decode(t, r, &doc)
	if _, ok := doc["kg_per_hour"]; ok {
		t.Error("no rate without hours")
	}
}

func TestPickersJSON(t *testing.T) {
	var doc map[string]any
	r := run("pickers", "--json", picks, "--room", "4")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["kg_per_hour"] != 23.53 || len(doc["pickers"].([]any)) != 5 || len(doc["days"].([]any)) != 12 {
		t.Errorf("doc: %v %v", doc["kg_per_hour"], doc["days"])
	}
	first := doc["pickers"].([]any)[0].(map[string]any)
	if first["picker"] != "Dara" || first["kg_per_hour"] != 18.84 {
		t.Errorf("first: %v", first)
	}
}

func TestPickersRefusals(t *testing.T) {
	refused(t, run("pickers"), "give one pick sheet")
	refused(t, run("pickers", picks, "--rate", "0kg"), "--rate")
	refused(t, run("pickers", picks, "--flush", "x"), "not a flush")
	refused(t, run("pickers", picks, "--flush", "5"), "no picks for flush 5")
}

func TestCrewFromASpeciesAndALearnedShape(t *testing.T) {
	r := run("crew", "--species", "white", "--substrate", "32t", "--from", picks, "--rate", "24kg")
	code(t, r, cli.OK)
	contains(t, r, "flush", "day", "pickers", "1619 kg", "67.4",
		"From White button's usual crop, spread by the shape of the flushes in",
		"Each picker picks 24.0 kg/h for 8.0 hours a day.",
		"The peak is day 2 of flush 1: 9 pickers for 1619 kg.")
	if n := strings.Count(r.out, "\n  3      "); n != 4 {
		t.Errorf("flush 3 has %d days\n%s", n, r.out)
	}
}

func TestCrewFromAGivenCrop(t *testing.T) {
	r := run("crew", "--crop", "4600kg,3100kg", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "4057 lb", "83.6", "48.5 lb/h", "a flush that peaks a third of the way through",
		"The peak is day 2 of flush 1: 11 pickers")
	r = run("crew", "--crop", "1000kg", "--shape", "50%,50%", "--shift", "5h", "--rate", "25kg")
	code(t, r, cli.OK)
	contains(t, r, "500 kg", "20.0", "From the crop given, spread by the shape given.")
	r = run("crew", "--crop", "1000kg", "--days", "1")
	contains(t, r, "1000 kg", "45.5", "6")
}

func TestCrewJSON(t *testing.T) {
	var doc map[string]any
	r := run("crew", "--json", "--crop", "2300kg", "--shape", "1,2,1", "--rate", "25kg", "--shift", "8h")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	days := doc["days"].([]any)
	mid := days[1].(map[string]any)
	if len(days) != 3 || mid["kg"] != 1150.0 || mid["hours"] != 46.0 || mid["pickers"] != 6.0 || doc["peak_pickers"] != 6.0 {
		t.Errorf("doc: %v", doc)
	}
}

func TestCrewRefusals(t *testing.T) {
	refused(t, run("crew"), "give the --crop flushes")
	refused(t, run("crew", "--crop", "1t", "--species", "white"), "not both")
	refused(t, run("crew", "--species", "truffle", "--substrate", "1t"), "--species")
	refused(t, run("crew", "--crop", "1t,lots"), "--crop flush 2")
	refused(t, run("crew", "--crop", "1t", "--shift", "20h"), "longer than a picking day")
	refused(t, run("crew", "--crop", "1t", "--rate", "-2kg"), "--rate")
	refused(t, run("crew", "--crop", "1t", "--shape", "1,x"), "--shape day 2")
	refused(t, run("crew", "--crop", "1t", "--shape", "0,0"), "come to nothing")
	refused(t, run("crew", "--crop", "1t", "--shape", "1", "--from", picks), "not both")
	refused(t, run("crew", "--crop", "1t", "--days", "0"), "1 to 14 days")
	code(t, run("crew", "--crop", "1t", "--from", "missing.csv"), cli.Failed)
}
