package cli_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const cookout = examples + "room4-cookout.csv"

func TestCookoutOfTheExampleRoom(t *testing.T) {
	r := run("cookout", cookout)
	code(t, r, cli.OK)
	contains(t, r, "series", "peak", "came up in", "at or above", "longest", "worth", "met at",
		"compost  71.0 C  8.3 h       13.8 h       13.8 h   19.8 h  2025-05-08 22:41",
		"air      72.8 C  3.8 h", "Worth is hours at 70 C, counting z of 6.3 C and nothing under 60 C; the target is 12.0 h.",
		"The compost came up 4.5 h after the air.")
	if strings.Index(r.out, "compost") > strings.Index(r.out, "air      ") {
		t.Error("the compost is judged first")
	}
}

func TestCookoutShortAndInFahrenheit(t *testing.T) {
	r := run("cookout", cookout, "--target", "24h", "--units", "us")
	code(t, r, cli.Findings)
	contains(t, r, "159.8 F", "not met", "nothing under 140 F",
		"Check: the compost's hold is worth 19.8 h at 158 F, short of 24.0 h.")
	r = run("cookout", cookout, "--ref", "72C")
	code(t, r, cli.Findings)
	contains(t, r, "never", "not met")
}

func TestCookoutOnAirAloneAndWithGaps(t *testing.T) {
	var b strings.Builder
	b.WriteString("time,air (C)\n")
	for h := 0; h < 24; h++ {
		v := "75"
		if h == 10 || h == 11 {
			v = ""
		}
		fmt.Fprintf(&b, "2025-05-08 %02d:00,%s\n", h, v)
	}
	r := run("cookout", writeTemp(t, "air.csv", b.String()))
	code(t, r, cli.Findings)
	contains(t, r, "Check: the log has no compost temperature", "Check: 3.0 h of readings are missing")
	lacks(t, r, "came up 0")
}

func TestCookoutJSON(t *testing.T) {
	var doc map[string]any
	r := run("cookout", "--json", cookout)
	code(t, r, cli.OK)
	decode(t, r, &doc)
	list := doc["series"].([]any)
	bed := list[0].(map[string]any)
	if len(list) != 2 || bed["series"] != "compost" || bed["met"] != true || bed["came_up_h"] != 8.33 || bed["reached_at"] != "2025-05-08 22:41" {
		t.Errorf("doc %v", doc)
	}
	if doc["ref"] != 70.0 || doc["target_h"] != 12.0 {
		t.Errorf("ref %v target %v", doc["ref"], doc["target_h"])
	}
}

func TestCookoutRefusals(t *testing.T) {
	refused(t, run("cookout"), "give one cook-out log")
	refused(t, run("cookout", cookout, "--target", "0h"), "--target")
	refused(t, run("cookout", cookout, "--ref", "50C"), "from 60 to 100 C")
	refused(t, run("cookout", cookout, "--ref", "warm"), "--ref")
	rh := writeTemp(t, "rh.csv", "time,rh (%)\n2025-05-12 00:00,90\n2025-05-12 01:00,90\n")
	code(t, run("cookout", rh), cli.Failed)
	code(t, run("cookout", "missing.csv"), cli.Failed)
}
