package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestReportOfTheExample(t *testing.T) {
	r := run("report", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "# Hollow Lane\n\nAs of 2025-05-19, from ../../examples/hollow-lane.json.",
		"## Rooms", "| 1 | 336 m2 | 3 | 22.6 t | 87.6% | white, day 36 |",
		"## Crops emptied", "| 2 | white | 2025-01-13 | 2025-02-27 | 3 | 9463 kg | 92.4% | 296 kg/t | 28.2 kg/m2 |",
		"The best crop, room 2 filled on 2025-01-13", "## Findings\n\nNo problems and no warnings.")
	lacks(t, r, "casingworks lint lists them", "--done lists")
	if i, j := strings.Index(r.out, "## Rooms"), strings.Index(r.out, "## Crops emptied"); i < 0 || j < i {
		t.Error("the rooms come before the crops")
	}
}

func TestReportLateAndInPoundsIntoAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "season.md")
	r := run("report", hollowLane, "--on", "2025-09-01", "--units", "us", "--out", path)
	code(t, r, cli.OK)
	if !strings.HasPrefix(r.out, "Wrote ") {
		t.Errorf("out %q", r.out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"3617 sq ft", "lb/short ton", "| fills[17].emptied | warning | the crop has been in 105 days",
		"no problems, 6 warnings."} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q", want)
		}
	}
}

func TestReportBeforeAnyCropIsOutAndWithProblems(t *testing.T) {
	rec := lintRecord(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "picks_kg": [4000]}`)
	r := run("report", rec)
	code(t, r, cli.OK)
	contains(t, r, "No crop has been emptied yet.", "No problems and no warnings.")
	bad := lintRecord(t, `{"room": "2", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000}`)
	r = run("report", bad)
	code(t, r, cli.OK)
	contains(t, r, `| fills[0].room | problem | there is no room "2" |`, "1 problem; the warnings wait")
}

func TestReportRefusals(t *testing.T) {
	refused(t, run("report"), "give one farm record")
	refused(t, run("report", hollowLane, "--on", "soon"), "--on")
	refused(t, run("report", hollowLane, "--units", "cubits"), "--units")
	code(t, run("report", hollowLane, "--out", filepath.Join(t.TempDir(), "no", "such", "dir.md")), cli.Failed)
	code(t, run("report", "missing.json"), cli.Failed)
}
