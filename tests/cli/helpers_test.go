package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

type result struct {
	code     int
	out, err string
}

// run runs a command line as the binary would.
func run(args ...string) result { return runIn("", args...) }

// runIn runs a command line with the given text on standard input.
func runIn(stdin string, args ...string) result {
	var out, errb bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errb)
	return result{code, out.String(), errb.String()}
}

func code(t *testing.T, r result, want int) {
	t.Helper()
	if r.code != want {
		t.Fatalf("exit %d, want %d\nout: %s\nerr: %s", r.code, want, r.out, r.err)
	}
}

func contains(t *testing.T, r result, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(r.out, p) {
			t.Errorf("output lacks %q:\n%s", p, r.out)
		}
	}
}

func lacks(t *testing.T, r result, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(r.out, p) {
			t.Errorf("output should not have %q:\n%s", p, r.out)
		}
	}
}

func refused(t *testing.T, r result, want string) {
	t.Helper()
	if r.code != cli.Usage || !strings.Contains(r.err, want) {
		t.Fatalf("exit %d, want a usage error saying %q\nerr: %s", r.code, want, r.err)
	}
}

func decode(t *testing.T, r result, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.out), into); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, r.out)
	}
}
