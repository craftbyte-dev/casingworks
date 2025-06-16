package cli_test

import (
	"fmt"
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

// complete runs the bash completion on a command line whose last word is being typed,
// from an empty directory so no file names come back.
func complete(t *testing.T, script string, words ...string) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("no bash here that reads these paths")
	}
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = "'" + w + "'"
	}
	line := "source " + filepath.ToSlash(script) + "; COMP_WORDS=(casingworks " + strings.Join(quoted, " ") +
		"); COMP_CWORD=" + fmt.Sprint(len(words)) + `; _casingworks; printf '%s\n' "${COMPREPLY[@]}"`
	cmd := exec.Command(bash, "-c", line)
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", words, err, out)
	}
	return string(out)
}

func TestBashCompletesAnOptionForItsCommand(t *testing.T) {
	r := run("completion", "bash")
	code(t, r, cli.OK)
	script := writeTemp(t, "c.bash", r.out)
	if got := complete(t, script, "cycle", "--from", "ca"); !strings.Contains(got, "case") {
		t.Errorf("cycle --from: %q", got)
	}
	// To board, --from is a day; to steam, a temperature.
	for _, cmd := range []string{"board", "steam", "crew"} {
		if got := complete(t, script, cmd, "--from", ""); strings.TrimSpace(got) != "" {
			t.Errorf("%s --from offers %q", cmd, got)
		}
	}
	if got := complete(t, script, "supplement", "--meal", "tr"); strings.TrimSpace(got) != "treated-soy" {
		t.Errorf("supplement --meal: %q", got)
	}
	if got := complete(t, script, "orders", "--by", ""); strings.Fields(got)[0] != "day" {
		t.Errorf("orders --by: %q", got)
	}
	if got := complete(t, script, "chill", "--species", "shi"); strings.TrimSpace(got) != "shiitake" {
		t.Errorf("chill --species: %q", got)
	}
}

func TestZshAndFishCompleteAnOptionForItsCommand(t *testing.T) {
	for _, shell := range []string{"zsh", "fish"} {
		r := run("completion", shell)
		for _, line := range strings.Split(r.out, "\n") {
			isBoard := strings.Contains(line, "board) ") || strings.Contains(line, "subcommand_from board'")
			if isBoard && strings.Contains(line, "pinning") {
				t.Errorf("%s offers stages to board: %s", shell, line)
			}
			isCycle := strings.Contains(line, "cycle) ") || (strings.Contains(line, "subcommand_from cycle'") && strings.Contains(line, "-l from"))
			if isCycle && !strings.Contains(line, "pinning") {
				t.Errorf("%s offers no stages to cycle: %s", shell, line)
			}
		}
	}
}
