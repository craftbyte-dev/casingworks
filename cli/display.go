package cli

// How results are written: as a lined-up table by default, or as CSV, Markdown or JSON
// when asked, in the units asked for and never as -0.

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/casingworks/units"
)

// output is the form a command writes its results in.
type output struct {
	json, csv, markdown *bool
	units               *string
}

// outputFlags adds --json, --csv, --markdown and --units to a command.
func outputFlags(fs *flag.FlagSet) output {
	return output{
		json:     fs.Bool("json", false, "write the results as JSON"),
		csv:      fs.Bool("csv", false, "write the table as CSV"),
		markdown: fs.Bool("markdown", false, "write the table as Markdown"),
		units:    fs.String("units", "", "write results in metric or us units"),
	}
}

// check refuses more than one of the forms at once.
func (o output) check() error {
	n := 0
	for _, b := range []*bool{o.json, o.csv, o.markdown} {
		if *b {
			n++
		}
	}
	if n > 1 {
		return usagef("give only one of --json, --csv and --markdown")
	}
	return nil
}

// system reads the --units option, metric when it is empty.
func (o output) system() (units.System, error) {
	if *o.units == "" {
		return units.Metric, nil
	}
	s, err := units.SystemNamed(*o.units)
	if err != nil {
		return units.System{}, usagef("--units: %v", err)
	}
	return s, nil
}

// sheet is a table of results with lines of text after it.
type sheet struct {
	head  []string
	rows  [][]string
	notes []string
}

func (s *sheet) row(cells ...string) { s.rows = append(s.rows, cells) }

func (s *sheet) note(format string, a ...any) { s.notes = append(s.notes, fmt.Sprintf(format, a...)) }

// write writes a sheet in the form asked for; CSV carries the table alone.
func (o output) write(e env, s sheet) error {
	switch {
	case *o.csv:
		w := csv.NewWriter(e.stdout)
		if err := w.Write(s.head); err != nil {
			return err
		}
		if err := w.WriteAll(s.rows); err != nil {
			return err
		}
		return nil
	case *o.markdown:
		fmt.Fprintf(e.stdout, "| %s |\n|%s\n", strings.Join(escape(s.head), " | "), strings.Repeat("---|", len(s.head)))
		for _, r := range s.rows {
			fmt.Fprintf(e.stdout, "| %s |\n", strings.Join(escape(r), " | "))
		}
		if len(s.notes) > 0 {
			fmt.Fprintln(e.stdout)
			for _, n := range s.notes {
				fmt.Fprintln(e.stdout, n)
			}
		}
		return nil
	}
	if len(s.head) > 0 {
		t := newTable(e.stdout, s.head...)
		for _, r := range s.rows {
			t.row(r...)
		}
		t.flush()
	}
	if len(s.notes) > 0 {
		if len(s.head) > 0 {
			fmt.Fprintln(e.stdout)
		}
		for _, n := range s.notes {
			fmt.Fprintln(e.stdout, n)
		}
	}
	return nil
}

func escape(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = strings.ReplaceAll(c, "|", `\|`)
	}
	return out
}

// number writes a plain number to the given decimals, never as -0.
func number(v float64, decimals int) string { return units.Number(v, decimals) }

// percent writes a fraction as a percentage.
func percent(f float64, decimals int) string { return units.Number(f*100, decimals) + "%" }

// round rounds a value for JSON output.
func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 || math.IsNaN(r) || math.IsInf(r, 0) {
		return 0
	}
	return r
}

// table lines up rows of cells under a header. Lines are trimmed of the padding an empty
// last cell leaves, so output pastes cleanly into a document.
type table struct {
	w   *tabwriter.Writer
	buf bytes.Buffer
	out io.Writer
}

func newTable(out io.Writer, header ...string) *table {
	t := &table{out: out}
	t.w = tabwriter.NewWriter(&t.buf, 0, 0, 2, ' ', 0)
	t.row(header...)
	return t
}

func (t *table) row(cells ...string) { fmt.Fprintln(t.w, "  "+strings.Join(cells, "\t")) }

func (t *table) flush() {
	t.w.Flush()
	for _, line := range strings.SplitAfter(t.buf.String(), "\n") {
		if line != "" {
			fmt.Fprint(t.out, strings.TrimRight(strings.TrimSuffix(line, "\n"), " ")+"\n")
		}
	}
	t.buf.Reset()
}

// writeJSON writes a document indented, as every --json option does.
func writeJSON(e env, doc any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// writeFile writes a drawing or report a command was asked to save, naming the path with
// forward slashes on every system.
func writeFile(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("could not write %s: %w", filepath.ToSlash(path), err)
	}
	return nil
}
