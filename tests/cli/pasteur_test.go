package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

const examples = "../../examples/"

// writeTemp writes a file into a test's own folder and returns its path.
func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// tunnel writes an hourly compost log of the given temperatures.
func tunnel(t *testing.T, temps ...string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("time,compost\n")
	for i, v := range temps {
		fmt.Fprintf(&b, "2025-03-04 %02d:00,%s\n", i, v)
	}
	return writeTemp(t, "tunnel.csv", b.String())
}

func TestPasteurPassesTheExampleTunnel(t *testing.T) {
	r := run("pasteur", examples+"tunnel-2.csv")
	code(t, r, cli.OK)
	contains(t, r, "143 h of compost readings", "Peak 59.0 C at 2025-03-04 15:00",
		"At or above 57.0 C for 12.3 h", "reached at 2025-03-04 13:44", "Conditioned for 78 h between 45 C and 50 C")
	lacks(t, r, "Check:")
}

func TestPasteurFindsAShortPeak(t *testing.T) {
	p := tunnel(t, "50", "55", "57.5", "56", "50")
	r := run("pasteur", p)
	code(t, r, cli.Findings)
	contains(t, r, "not reached", "Check: the peak is worth", "short of 6.0 h")
	lacks(t, r, "Conditioned")
	r = run("pasteur", "--target", "30 min", p)
	code(t, r, cli.OK)
}

func TestPasteurFindsOverheatingAndGaps(t *testing.T) {
	p := tunnel(t, "58", "63", "64", "63", "", "", "58", "47")
	r := run("pasteur", p)
	code(t, r, cli.Findings)
	contains(t, r, "Check: the compost was above 62 C for 2.0 h", "Check: 3.0 h of readings are missing")
	r = run("pasteur", "--overheat", "66C", p)
	lacks(t, r, "above 66 C")
}

func TestPasteurJudgesByTheAirWhenAsked(t *testing.T) {
	var doc map[string]any
	r := run("pasteur", "--json", "--series", "air", examples+"tunnel-2.csv")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["series"] != "air" || doc["met"] != true || doc["reached_at"] == nil || doc["peak"].(float64) != 56.8 {
		t.Errorf("got %v", doc)
	}
	r = run("pasteur", "--json", tunnel(t, "50", "51"))
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	if doc["met"] != false {
		t.Errorf("got %v", doc)
	}
	airOnly := writeTemp(t, "air.csv", "time,air\n2025-03-04 00:00,58\n2025-03-04 08:00,58\n")
	r = run("pasteur", "--units", "us", airOnly)
	code(t, r, cli.OK)
	contains(t, r, "8 h of air readings", "136.4 F", "134.6 F")
}

func TestPasteurRefusals(t *testing.T) {
	p := tunnel(t, "58", "58")
	refused(t, run("pasteur"), "give one tunnel log")
	refused(t, run("pasteur", p, p), "give one tunnel log")
	refused(t, run("pasteur", "--csv", p), "use --json")
	refused(t, run("pasteur", "--target", "0h", p), "more than zero")
	refused(t, run("pasteur", "--condition", "45C", p), "LOW,HIGH")
	refused(t, run("pasteur", "--condition", "50C,45C", p), "not below")
	refused(t, run("pasteur", "--condition", "x,45C", p), "--condition")
	refused(t, run("pasteur", "--condition", "40C,x", p), "--condition")
	refused(t, run("pasteur", "--overheat", "hot", p), "--overheat")
	refused(t, run("pasteur", "--series", "co2", p), "neither bed nor air")
	refused(t, run("pasteur", "--json", "--markdown", p), "only one of")
	refused(t, run("pasteur", "--units", "x", p), "no unit system")
	if r := run("pasteur", "--series", "air", p); r.code != cli.Failed || !strings.Contains(r.err, "no air column") {
		t.Errorf("got %d %s", r.code, r.err)
	}
	co2 := writeTemp(t, "co2.csv", "time,co2\n2025-03-04 00:00,900\n2025-03-04 01:00,900\n")
	if r := run("pasteur", co2); r.code != cli.Failed || !strings.Contains(r.err, "no compost or air") {
		t.Errorf("got %d %s", r.code, r.err)
	}
	if r := run("pasteur", "missing.csv"); r.code != cli.Failed {
		t.Errorf("a missing file: %d", r.code)
	}
	bad := writeTemp(t, "bad.csv", "time,compost\nnoon,58\n")
	if r := run("pasteur", bad); r.code != cli.Failed || !strings.Contains(r.err, "bad.csv: line 2") {
		t.Errorf("got %d %s", r.code, r.err)
	}
	single := tunnel(t, "58")
	if r := run("pasteur", single); r.code != cli.Failed || !strings.Contains(r.err, "two readings") {
		t.Errorf("got %d %s", r.code, r.err)
	}
}
