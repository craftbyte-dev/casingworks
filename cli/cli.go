// Package cli is the casingworks command line: each command reads its options and files,
// works, and writes to the output it is given, so tests can drive it as a grower would.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"

	"github.com/craftbyte-dev/casingworks/version"
)

// The exit codes every command uses.
const (
	OK       = 0
	Failed   = 1 // an input could not be read or a result could not be found
	Usage    = 2 // the command line could not be run
	Findings = 3 // the command ran and found something wanting
)

// errFindings is returned by a command that ran and found something to look at.
var errFindings = errors.New("findings")

type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

type command struct {
	summary string
	usage   string
	run     func(e env, args []string) error
}

var (
	commands = map[string]command{}
	// examples is a command line for each command, shown by help and run by the tests
	examples = map[string]string{}
)

func register(name string, c command) { commands[name] = c }

// Run runs one command line and returns its exit code.
func Run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := env{stdin: stdin, stdout: stdout, stderr: stderr}
	if len(argv) == 0 {
		fmt.Fprint(stderr, overview())
		return Usage
	}
	name, rest := argv[0], argv[1:]
	switch name {
	case "--version", "version":
		fmt.Fprintf(stdout, "casingworks %s\n", version.Number)
		return OK
	case "help", "--help", "-h":
		return help(e, rest)
	}
	c, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "casingworks: no command %q\n\n%s", name, overview())
		return Usage
	}
	err := c.run(e, rest)
	var ue usageError
	switch {
	case err == nil:
		return OK
	case errors.Is(err, errFindings):
		return Findings
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(stdout, "usage: %s\n", c.usage)
		return OK
	case errors.As(err, &ue):
		fmt.Fprintf(stderr, "casingworks %s: %s\nusage: %s\n", name, err, c.usage)
		return Usage
	}
	fmt.Fprintf(stderr, "casingworks %s: %s\n", name, err)
	return Failed
}

// Examples is each command's example line, shown by help, so tests can run every one.
func Examples() map[string]string {
	out := make(map[string]string, len(examples))
	for k, v := range examples {
		out[k] = v
	}
	return out
}

// Commands lists every command's name, in order.
func Commands() []string {
	out := make([]string, 0, len(commands))
	for n := range commands {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// groups sorts the commands for the overview by the work they serve.
var groups = []struct {
	name     string
	commands []string
}{
	{"the crop", []string{"species", "spawn", "cycle", "schedule", "forecast", "water", "yield"}},
	{"compost and substrate", []string{"compost", "supplement", "pasteur", "casing", "blocks", "sterilise", "spent"}},
	{"rooms and air", []string{"room", "air", "ventilate", "duct", "cooling", "humidify", "log"}},
	{"picking and the cold store", []string{"grade", "pickers", "crew", "chill", "shelf", "dry", "orders", "trace"}},
	{"disease and hygiene", []string{"disease", "risk", "pests", "cookout", "steam", "dilute"}},
	{"the farm record", []string{"new", "record", "info", "lint", "yields", "compare", "board", "cost", "report", "schema"}},
	{"help", []string{"explain", "completion"}},
}

// Groups lists the overview's groups and their commands, so tests can hold every command
// to a group.
func Groups() map[string][]string {
	out := map[string][]string{}
	for _, g := range groups {
		out[g.name] = append([]string(nil), g.commands...)
	}
	return out
}

func overview() string {
	var b strings.Builder
	b.WriteString("usage: casingworks <command> [options] [files]\n\n")
	placed := map[string]bool{}
	for _, g := range groups {
		fmt.Fprintf(&b, "%s:\n", g.name)
		for _, n := range g.commands {
			if c, ok := commands[n]; ok {
				fmt.Fprintf(&b, "  %-12s %s\n", n, c.summary)
				placed[n] = true
			}
		}
		b.WriteString("\n")
	}
	var rest []string
	for _, n := range Commands() {
		if !placed[n] {
			rest = append(rest, n)
		}
	}
	if len(rest) > 0 {
		b.WriteString("other:\n")
		for _, n := range rest {
			fmt.Fprintf(&b, "  %-12s %s\n", n, commands[n].summary)
		}
		b.WriteString("\n")
	}
	b.WriteString("casingworks help <command> shows a command's options and an example.\n")
	return b.String()
}

func help(e env, rest []string) int {
	if len(rest) == 0 {
		fmt.Fprint(e.stdout, overview())
		return OK
	}
	c, ok := commands[rest[0]]
	if !ok {
		fmt.Fprintf(e.stderr, "casingworks help: no command %q\n", rest[0])
		return Usage
	}
	fmt.Fprintf(e.stdout, "%s\n\nusage: %s\n", c.summary, c.usage)
	if ex, ok := examples[rest[0]]; ok {
		fmt.Fprintf(e.stdout, "example: %s\n", ex)
	}
	if opts := optionsOf(rest[0]); len(opts) > 0 {
		fmt.Fprintln(e.stdout, "\noptions:")
		for _, f := range opts {
			line := "  --" + f.Name
			if f.DefValue != "" && f.DefValue != "false" {
				line += " " + f.DefValue
			}
			fmt.Fprintf(e.stdout, "%-24s %s\n", line, f.Usage)
		}
	}
	return OK
}

// defined keeps the last flag set each command made, so help can list a command's
// options without each command listing them twice.
var defined = struct {
	sync.Mutex
	sets map[string]*flag.FlagSet
}{sets: map[string]*flag.FlagSet{}}

// flags makes a flag set whose errors come back as usage errors rather than printing.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	defined.Lock()
	defined.sets[name] = fs
	defined.Unlock()
	return fs
}

// optionsOf runs a command for its help alone, which defines its options and stops, and
// returns them in order of name.
func optionsOf(name string) []*flag.Flag {
	c := commands[name]
	_ = c.run(env{stdin: strings.NewReader(""), stdout: io.Discard, stderr: io.Discard}, []string{"-h"})
	defined.Lock()
	fs := defined.sets[name]
	defined.Unlock()
	var out []*flag.Flag
	if fs != nil {
		fs.VisitAll(func(f *flag.Flag) { out = append(out, f) })
	}
	return out
}

// manyFiles reads options and returns the words left among them, in order. Options may
// come after the files too, as people type them.
func manyFiles(fs *flag.FlagSet, args []string) ([]string, error) {
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usagef("%v", err)
		}
		args = fs.Args()
		if len(args) == 0 {
			return words, nil
		}
		words = append(words, args[0])
		args = args[1:]
	}
}

// noFiles reads options for a command that takes no file.
func noFiles(fs *flag.FlagSet, args []string) error {
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(words) > 0 {
		return usagef("the %s command takes no file, but was given %s", fs.Name(), strings.Join(words, " "))
	}
	return nil
}
