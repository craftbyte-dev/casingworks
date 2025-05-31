package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
	"github.com/craftbyte-dev/casingworks/version"
)

// sample is one command shown in the README with the output it shows.
type sample struct {
	args []string
	want string
}

func readme(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// readmeSamples finds each command line in the README's code blocks, marked with a dollar
// sign, and the lines that follow it up to the end of the block.
func readmeSamples(t *testing.T) []sample {
	t.Helper()
	var out []sample
	lines := strings.Split(readme(t), "\n")
	for i := 0; i < len(lines); i++ {
		cmd, ok := strings.CutPrefix(lines[i], "$ casingworks ")
		if !ok {
			continue
		}
		var want []string
		j := i + 1
		for ; j < len(lines) && lines[j] != "```"; j++ {
			want = append(want, lines[j])
		}
		out = append(out, sample{args: splitArgs(cmd), want: strings.Join(want, "\n") + "\n"})
		i = j
	}
	return out
}

func TestReadmeSamplesPrintWhatTheyShow(t *testing.T) {
	samples := readmeSamples(t)
	if len(samples) < 4 {
		t.Fatalf("only %d samples", len(samples))
	}
	wd, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	for _, s := range samples {
		r := run(s.args...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%v: exit %d %q", s.args, r.code, r.err)
		}
		if r.out != s.want {
			t.Errorf("%v printed\n%s\nbut the README shows\n%s", s.args, r.out, s.want)
		}
	}
}

func TestReadmeTableHoldsTheHelpGroups(t *testing.T) {
	text := readme(t)
	groups := cli.Groups()
	placed := map[string]bool{}
	for name, cmds := range groups {
		quoted := make([]string, len(cmds))
		for i, c := range cmds {
			quoted[i] = "`" + c + "`"
			placed[c] = true
		}
		row := "| " + name + " | " + strings.Join(quoted, ", ") + " |"
		if !strings.Contains(text, row) {
			t.Errorf("the README's table lacks the row %q", row)
		}
	}
	for _, n := range cli.Commands() {
		if !placed[n] {
			t.Errorf("%s is in no group", n)
		}
	}
}

func TestReadmeGivesTheExitCodes(t *testing.T) {
	text := readme(t)
	for _, want := range []string{"exits 0", "3 when it has a finding", "exits 2", "1 when a"} {
		if !strings.Contains(text, want) {
			t.Errorf("the README does not say %q", want)
		}
	}
	if cli.OK != 0 || cli.Failed != 1 || cli.Usage != 2 || cli.Findings != 3 {
		t.Error("the exit codes the README gives have moved")
	}
}

func TestSplitArgs(t *testing.T) {
	got := splitArgs(`grade sheet.csv --seconds "open cup,flat"  --share 25%`)
	if strings.Join(got, "|") != "grade|sheet.csv|--seconds|open cup,flat|--share|25%" {
		t.Fatalf("got %q", got)
	}
}

func TestTheReleaseIsTheOneTagged(t *testing.T) {
	// The second release: water, steam, ducts, costs, spent substrate and the farm compared
	// and put on a board.
	if version.Number != "0.2.0" {
		t.Errorf("version %s", version.Number)
	}
}
