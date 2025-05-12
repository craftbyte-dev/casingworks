package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestExplainListsTheTerms(t *testing.T) {
	r := run("explain")
	code(t, r, cli.OK)
	if !strings.HasPrefix(r.out, "Terms: airing, biological efficiency, block,") || !strings.Contains(r.out, "F0, flat") {
		t.Errorf("out %q", r.out)
	}
}

func TestExplainATerm(t *testing.T) {
	for _, words := range [][]string{{"Biological", "Efficiency"}, {"biological efficiency"}} {
		r := run(append([]string{"explain"}, words...)...)
		code(t, r, cli.OK)
		contains(t, r, "Biological efficiency: the fresh mushrooms picked over the dry weight",
			"See casingworks yield, casingworks yields.")
		// Asked twice in one run, the commands are named once each.
		lacks(t, r, "casingworks casingworks")
	}
	r := run("explain", "cook", "out")
	contains(t, r, "Cook-out: steaming a spent room to 70 C", "See casingworks cookout.")
	r = run("explain", "f0")
	contains(t, r, "F0: minutes at 121.1 C")
}

func TestExplainSuggests(t *testing.T) {
	refused(t, run("explain", "cup"), `no term "cup"; perhaps closed cup, open cup`)
	refused(t, run("explain", "compost"), "perhaps phase one, phase two, phase three, spawn")
	refused(t, run("explain", "zebra"), "casingworks explain lists them")
}

func TestEveryTermPointsToACommand(t *testing.T) {
	r := run("explain")
	list := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(r.out), "Terms: "), ".")
	for _, name := range strings.Split(list, ", ") {
		r := run("explain", name)
		code(t, r, cli.OK)
		see := r.out[strings.Index(r.out, "See ")+4:]
		for _, c := range strings.Split(strings.TrimSuffix(strings.TrimSpace(see), "."), ", ") {
			c = strings.TrimPrefix(c, "casingworks ")
			if h := run("help", c); h.code != cli.OK {
				t.Errorf("%s points to %q, which is not a command", name, c)
			}
		}
	}
}
