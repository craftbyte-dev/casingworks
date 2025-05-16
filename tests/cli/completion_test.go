package cli_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestCompletionScripts(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		r := run("completion", shell)
		code(t, r, cli.OK)
		for _, n := range cli.Commands() {
			if !strings.Contains(r.out, n) {
				t.Fatalf("%s completion lacks %s", shell, n)
			}
		}
		for _, want := range []string{"lionsmane", "hypochlorite", "footbath", "sciarid", "vacuum", "substrate", "dry-run", "fill pick empty"} {
			if !strings.Contains(r.out, want) {
				t.Fatalf("%s completion lacks %s", shell, want)
			}
		}
	}
	r := run("completion", "bash")
	contains(t, r, `spawn\\ run`, "biological-efficiency", "complete -o filenames -F _casingworks casingworks")
	r = run("completion", "fish")
	contains(t, r, "spawn_run", "biological-efficiency", "cook-out")
	// Each completed term reads back as the term.
	for _, term := range []string{"biological-efficiency", "spawn-run", "half-cooling-time"} {
		code(t, run("explain", term), cli.OK)
	}
}

func TestBashCompletionParses(t *testing.T) {
	if runtime.GOOS == "windows" {
		// the bash on a Windows runner may be the Linux subsystem's, which cannot read the path
		t.Skip("bash on Windows may not see Windows paths")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash here")
	}
	r := run("completion", "bash")
	code(t, r, cli.OK)
	path := writeTemp(t, "c.bash", r.out)
	out, err := exec.Command(bash, "-n", filepath.Clean(path)).CombinedOutput()
	if err != nil {
		t.Fatalf("bash -n: %v\n%s", err, out)
	}
}

func TestCompletionMistakes(t *testing.T) {
	refused(t, run("completion"), "name one shell")
	refused(t, run("completion", "tcsh"), `no completion for "tcsh"`)
	refused(t, run("completion", "bash", "zsh"), "name one shell")
}
