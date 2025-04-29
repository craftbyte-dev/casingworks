package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const roomLog = examples + "room4-cropping.csv"

func TestLogHoldsTheExampleRoomToItsBands(t *testing.T) {
	r := run("log", "--species", "white", "--stage", "cropping", roomLog)
	code(t, r, cli.Findings)
	contains(t, r, "air             16.5 C", "16.0 C to 18.0 C", "compost", "100.0%", "humidity", "85.0% to 90.0%",
		"carbon dioxide  897 ppm", "up to 1500 ppm", "2.5 h",
		"White button cropping, 71.8 h from 2025-03-21 00:00.",
		"Air over from 2025-03-22 15:00 for 0.5 h, at worst 18.3 C.",
		"Carbon dioxide over from 2025-03-22 13:00 for 2.5 h, at worst 2414 ppm.",
		"Check: the carbon dioxide was over its band for 2.5 h from 2025-03-22 13:00.")
}

func TestLogThresholdsMoveTheFindings(t *testing.T) {
	r := run("log", "--species", "white", "--stage", "cropping", "--alarm", "3h", "--tolerate", "1h", roomLog)
	code(t, r, cli.OK)
	lacks(t, r, "Air over", "Check:")
	contains(t, r, "Humidity under from 2025-03-22 13:50")
	r = run("log", "--species", "white", "--stage", "cropping", "--alarm", "3h", "--inside", "99%", roomLog)
	code(t, r, cli.Findings)
	contains(t, r, "Check: the humidity was in band 97% of the time, under 99%")
}

func TestLogAgainstAnotherStageAndInUSUnits(t *testing.T) {
	r := run("log", "--species", "oyster", "--stage", "fruiting", "--units", "us", roomLog)
	code(t, r, cli.Findings)
	contains(t, r, "50.0 F to 69.8 F", "up to 1000 ppm")
	lacks(t, r, "compost")
}

func TestLogJSONAndMarkdown(t *testing.T) {
	var doc map[string]any
	r := run("log", "--json", "--species", "white", "--stage", "cropping", roomLog)
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	series := doc["series"].([]any)
	if len(series) != 4 || doc["hours"].(float64) != 71.83 {
		t.Fatalf("got %v", doc)
	}
	co2 := series[3].(map[string]any)
	if co2["excursions"].(float64) != 1 || len(co2["listed"].([]any)) != 1 || co2["max"].(float64) != 2414 {
		t.Errorf("carbon dioxide: %v", co2)
	}
	for _, s := range series {
		if l, ok := s.(map[string]any)["listed"].([]any); !ok || l == nil {
			t.Errorf("a series lists its excursions as a list, even an empty one: %v", s)
		}
	}
	hum := series[2].(map[string]any)
	if hum["missing"].(float64) <= 0 {
		t.Errorf("two humidity readings are missing: %v", hum)
	}
	r = run("log", "--markdown", "--species", "white", "--stage", "cropping", roomLog)
	contains(t, r, "| series | least |", "| air |")
}

func TestLogRefusalsAndFailures(t *testing.T) {
	refused(t, run("log", "--species", "white", "--stage", "cropping"), "give one room log")
	refused(t, run("log", roomLog), "both --species and --stage")
	refused(t, run("log", "--species", "white", "--stage", "cropping", "--tolerate", "x", roomLog), "--tolerate")
	refused(t, run("log", "--species", "white", "--stage", "cropping", "--alarm", "0h", roomLog), "more than zero")
	refused(t, run("log", "--species", "white", "--stage", "cropping", "--inside", "x", roomLog), "--inside")
	refused(t, run("log", "--species", "white", "--stage", "cropping", "--csv", "--json", roomLog), "only one of")
	refused(t, run("log", "--species", "white", "--stage", "cropping", "--units", "x", roomLog), "no unit system")
	if r := run("log", "--species", "white", "--stage", "cropping", "none.csv"); r.code != cli.Failed {
		t.Errorf("a missing file: %d", r.code)
	}
	bedOnly := writeTemp(t, "bed.csv", "time,compost\n2025-03-21 00:00,19\n2025-03-21 01:00,19\n")
	if r := run("log", "--species", "oyster", "--stage", "fruiting", bedOnly); r.code != cli.Failed {
		t.Errorf("a log with nothing the stage bands: %d %s", r.code, r.err)
	}
	gone := writeTemp(t, "gone.csv", "time,air,co2\n2025-03-21 00:00,,900\n2025-03-21 01:00,,900\n")
	if r := run("log", "--species", "white", "--stage", "cropping", gone); r.code != cli.Failed {
		t.Errorf("every air reading missing: %d %s", r.code, r.err)
	}
}

func TestLogDrawsTheBands(t *testing.T) {
	out := filepath.Join(t.TempDir(), "room4.svg")
	r := run("log", "--species", "white", "--stage", "cropping", "--svg", out, roomLog)
	code(t, r, cli.Findings)
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{"<svg", "White button cropping", "temperature, C", "humidity, %", "carbon dioxide, ppm",
		"<title>compost</title>", "#dff0d8", "</svg>"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the drawing lacks %q", want)
		}
	}
	r = run("log", "--species", "white", "--stage", "cropping", "--units", "us", "--svg", out, roomLog)
	code(t, r, cli.Findings)
	b, _ = os.ReadFile(out)
	if !strings.Contains(string(b), "temperature, F") {
		t.Error("the drawing should follow --units")
	}
	r = run("log", "--species", "white", "--stage", "cropping", "--svg", filepath.Join(t.TempDir(), "no", "such", "x.svg"), roomLog)
	if r.code != cli.Failed || !strings.Contains(r.err, "could not write") {
		t.Errorf("an unwritable path: %d %s", r.code, r.err)
	}
	co2 := writeTemp(t, "co2.csv", "time,co2\n2025-03-21 00:00,900\n2025-03-21 01:00,950\n")
	r = run("log", "--species", "white", "--stage", "cropping", "--svg", out, co2)
	code(t, r, cli.OK)
	b, _ = os.ReadFile(out)
	if strings.Contains(string(b), "temperature") {
		t.Error("a log without temperatures draws no temperature panel")
	}
}
