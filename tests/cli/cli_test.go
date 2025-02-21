package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
	"github.com/craftbyte-dev/casingworks/version"
)

func TestNoArgumentsShowsTheCommands(t *testing.T) {
	r := run()
	if r.code != cli.Usage || !strings.Contains(r.err, "species") || !strings.Contains(r.err, "the crop:") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestVersion(t *testing.T) {
	for _, a := range []string{"version", "--version"} {
		r := run(a)
		code(t, r, cli.OK)
		if r.out != "casingworks "+version.Number+"\n" {
			t.Fatalf("got %q", r.out)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	r := run("forage")
	if r.code != cli.Usage || !strings.Contains(r.err, `no command "forage"`) {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestHelp(t *testing.T) {
	for _, h := range []string{"help", "--help", "-h"} {
		r := run(h)
		code(t, r, cli.OK)
		contains(t, r, "the crop:", "species", "casingworks help <command>")
	}
	r := run("help", "species")
	code(t, r, cli.OK)
	contains(t, r, "usage: casingworks species", "example: casingworks species", "--units", "--json",
		"--substrate", "options:")
	r = run("help", "nothing")
	if r.code != cli.Usage || !strings.Contains(r.err, `no command "nothing"`) {
		t.Fatalf("got %d", r.code)
	}
	r = run("species", "-h")
	code(t, r, cli.OK)
	contains(t, r, "usage: casingworks species")
}

func TestEveryCommandIsInAGroupAndHasAnExample(t *testing.T) {
	placed := map[string]bool{}
	for _, names := range cli.Groups() {
		for _, n := range names {
			placed[n] = true
		}
	}
	examples := cli.Examples()
	for _, n := range cli.Commands() {
		if !placed[n] {
			t.Errorf("%s is in no group", n)
		}
		ex, ok := examples[n]
		if !ok || !strings.HasPrefix(ex, "casingworks "+n) {
			t.Errorf("%s has no example of itself: %q", n, ex)
		}
	}
}

func TestABadOptionIsAUsageError(t *testing.T) {
	refused(t, run("species", "--colour", "red"), "flag provided but not defined")
	refused(t, run("species", "--json", "--csv"), "only one of")
	refused(t, run("species", "--units", "cubits"), "no unit system")
}
