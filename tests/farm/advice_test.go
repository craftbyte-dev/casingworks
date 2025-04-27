package farm_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/farm"
)

func day(s string) time.Time {
	t, _ := time.Parse(farm.DateLayout, s)
	return t
}

func messages(ps []farm.Problem) string {
	var out []string
	for _, p := range ps {
		out = append(out, p.String())
	}
	return strings.Join(out, "\n")
}

func TestTheExampleTakesNoAdvice(t *testing.T) {
	if a := example(t).Advise(day("2025-05-19")); len(a) != 0 {
		t.Errorf("advice:\n%s", messages(a))
	}
	if farm.Turnaround != 4 {
		t.Errorf("turnaround %v", farm.Turnaround)
	}
}

func TestAdviseAShortCropAFastTurnAndAForgottenOne(t *testing.T) {
	rec := record(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "picks_kg": [4000, 2000, 1000], "emptied": "2025-02-20"},
		{"room": "1", "species": "white", "filled": "2025-02-22", "substrate_kg": 32000}`)
	got := messages(rec.Advise(day("2025-06-30")))
	for _, want := range []string{
		"fills[0].picks_kg: the crop came to an efficiency of 68%, under the 75% White button usually gives",
		"fills[1].emptied: the crop has been in 128 days by 2025-06-30, past the 64 White button takes; was it emptied?",
		"fills[1].filled: room 1 is filled 2 days after it was emptied, short of the 4 to cook out, empty and clean it",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if n := len(rec.Advise(time.Time{})); n != 2 {
		t.Errorf("with no day kept, nothing is forgotten: %d", n)
	}
}

func TestAdviseAnOverfilledRoom(t *testing.T) {
	rec := record(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 90000}`)
	got := messages(rec.Advise(day("2025-01-07")))
	// 648 cubic metres of room over 90 tonnes is still 7.2 a tonne, above the least.
	if got != "fills[0]: room 1: compost 595 mm deep leaves 25 mm over it on each tier" {
		t.Errorf("advice:\n%s", got)
	}
	rec.Fills[0].Substrate = 200000
	if got := messages(rec.Advise(time.Time{})); !strings.Contains(got, "fills[0].substrate_kg: a fill of") {
		t.Errorf("a fill no bed holds:\n%s", got)
	}
	// A species on blocks is not judged by the depth of compost.
	rec.Fills[0].Species = "oyster"
	if got := rec.Advise(time.Time{}); len(got) != 0 {
		t.Errorf("blocks: %s", messages(got))
	}
}
