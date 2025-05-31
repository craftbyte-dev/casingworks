package cli_test

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

// inExamples runs the test from a copy of the examples, so an example that writes a file
// writes it there.
func inExamples(t *testing.T) {
	t.Helper()
	dir := copyExamples(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

func exampleArgs(t *testing.T, name string) []string {
	t.Helper()
	words := splitArgs(cli.Examples()[name])
	if len(words) < 2 || words[0] != "casingworks" || words[1] != name {
		t.Fatalf("the example of %s is %q", name, cli.Examples()[name])
	}
	return words[1:]
}

// usageOf is the usage line help gives for a command, which names the forms it writes;
// the options list under it names every flag, even one the command refuses.
func usageOf(t *testing.T, name string) string {
	t.Helper()
	out := run("help", name).out
	at := strings.Index(out, "example:")
	if at < 0 {
		t.Fatalf("help %s gives no example", name)
	}
	return out[:at]
}

func TestEveryExampleRuns(t *testing.T) {
	inExamples(t)
	for _, name := range cli.Commands() {
		r := run(exampleArgs(t, name)...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Errorf("%s: exit %d\n%s", name, r.code, r.err)
			continue
		}
		if strings.TrimSpace(r.out) == "" {
			t.Errorf("%s writes nothing", name)
		}
		if r.err != "" {
			t.Errorf("%s writes to stderr on success: %s", name, r.err)
		}
	}
}

func TestEveryExampleWritesEachForm(t *testing.T) {
	inExamples(t)
	for _, name := range cli.Commands() {
		usage := usageOf(t, name)
		if !strings.Contains(usage, "--json") {
			continue
		}
		args := exampleArgs(t, name)
		plain := run(args...)
		var doc any
		r := run(append([]string{name, "--json"}, args[1:]...)...)
		if r.code != plain.code {
			t.Errorf("%s --json: exit %d, not %d\n%s", name, r.code, plain.code, r.err)
		} else if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
			t.Errorf("%s --json: %v", name, err)
		}
		if !strings.Contains(usage, "--csv") {
			continue
		}
		r = run(append([]string{name, "--csv"}, args[1:]...)...)
		records, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
		if err != nil || len(records) == 0 {
			t.Errorf("%s --csv: %v %q", name, err, r.out)
		}
		for i, rec := range records {
			if len(rec) != len(records[0]) {
				t.Errorf("%s --csv: row %d has %d cells of %d", name, i, len(rec), len(records[0]))
			}
		}
		r = run(append([]string{name, "--markdown"}, args[1:]...)...)
		if r.code != plain.code || !strings.Contains(r.out, "| ") || !strings.Contains(r.out, "---") {
			t.Errorf("%s --markdown: exit %d %q", name, r.code, r.out)
		}
	}
}

func TestEveryExampleWritesUSUnits(t *testing.T) {
	inExamples(t)
	for _, name := range cli.Commands() {
		if !strings.Contains(usageOf(t, name), "--units") {
			continue
		}
		args := exampleArgs(t, name)
		plain := run(args...)
		r := run(append([]string{name, "--units", "us"}, args[1:]...)...)
		if r.code != plain.code {
			t.Errorf("%s --units us: exit %d, not %d\n%s", name, r.code, plain.code, r.err)
		}
	}
}
