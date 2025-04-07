package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const picks = examples + "room4-picks.csv"

func TestGradeSumsTheExampleSheet(t *testing.T) {
	r := run("grade", picks)
	code(t, r, cli.OK)
	contains(t, r, "grade", "flush 1", "flush 2", "flush 3", "all", "share",
		"closed cup", "2838 kg", "5687 kg", "61.6%", "9234 kg", "100%", "240 picks on 4 grades.")
	lacks(t, r, "lower", "Check:")
	if strings.Index(r.out, "closed cup") > strings.Index(r.out, "open cup") {
		t.Error("the heaviest grade comes first")
	}
}

func TestGradeLowerGradesOverTheShare(t *testing.T) {
	r := run("grade", picks, "--seconds", "Open cup, flat", "--share", "25%")
	code(t, r, cli.Findings)
	contains(t, r, "open cup (lower)", "flat (lower)", "The lower grades took 28.4% of the crop.",
		"Check: the lower grades took 28.4% of the crop, over the 25% allowed.")
	r = run("grade", picks, "--seconds", "open cup,flat", "--share", "30%")
	code(t, r, cli.OK)
}

func TestGradeOneFlushInPounds(t *testing.T) {
	r := run("grade", "--flush", "3", "--units", "us", "--markdown", picks, "--seconds", "flat")
	code(t, r, cli.OK)
	contains(t, r, "| grade | flush 3 | all | share |", "| flat (lower) | 349 lb |", "80 picks on 4 grades.")
	lacks(t, r, "flush 1")
}

func TestGradeJSONAndCSV(t *testing.T) {
	var doc map[string]any
	r := run("grade", "--json", picks, "--seconds", "flat")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["picks"] != 240.0 || doc["kg"] != 9233.7 {
		t.Errorf("totals: %v %v", doc["picks"], doc["kg"])
	}
	grades := doc["grades"].([]any)
	first := grades[0].(map[string]any)
	if first["grade"] != "closed cup" || first["lower"] != false || first["flushes"].(map[string]any)["1"] == nil {
		t.Errorf("first grade: %v", first)
	}
	if s := doc["lower_share"].(float64); s < 0.06 || s > 0.07 {
		t.Errorf("lower share %v", s)
	}
	r = run("grade", "--csv", picks)
	code(t, r, cli.OK)
	if !strings.HasPrefix(r.out, "grade,flush 1,flush 2,flush 3,all,share\n") || strings.Contains(r.out, "picks on") {
		t.Errorf("csv:\n%s", r.out)
	}
}

func TestGradeRefusals(t *testing.T) {
	refused(t, run("grade"), "give one pick sheet")
	refused(t, run("grade", picks, picks), "give one pick sheet")
	refused(t, run("grade", picks, "--room", "9"), "no picks for room 9")
	refused(t, run("grade", picks, "--room", "9", "--flush", "2"), "room 9 and flush 2")
	refused(t, run("grade", picks, "--flush", "0"), "not a flush")
	refused(t, run("grade", picks, "--seconds", "stalks"), `no grade "stalks"`)
	refused(t, run("grade", picks, "--share", "half"), "--share")
	r := run("grade", writeTemp(t, "bad.csv", "date,room,flush,picker,grade,kg\n2025-04-17,4,1,A,x,lots\n"))
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "bad.csv: line 2") {
		t.Errorf("err: %s", r.err)
	}
	code(t, run("grade", "no-such-sheet.csv"), cli.Failed)
}
