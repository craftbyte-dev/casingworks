package cli

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/craftbyte-dev/casingworks/farm"
)

func init() {
	register("report", command{
		summary: "write a farm record up as a Markdown report: rooms, crops, the best and worst, and what to check",
		usage:   "casingworks report FARM.json [--on DATE] [--out FILE] [--units us]",
		run:     reportCommand,
	})
	examples["report"] = `casingworks report examples/hollow-lane.json`
}

// markdown writes a sheet as Markdown into a buffer.
func markdown(b *bytes.Buffer, sh sheet) error {
	yes, no, metric := true, false, ""
	o := output{json: &no, csv: &no, markdown: &yes, units: &metric}
	return o.write(env{stdout: b}, sh)
}

// The report holds the rooms to compare's and board's own defaults: five points behind the
// farm, and ten days between crops.
const (
	reportBehind = 0.05
	reportIdle   = 10 * 24.0
)

func reportCommand(e env, args []string) error {
	fs := flags("report")
	onText := fs.String("on", "", "the day the report is written as of; the last day the record mentions if not given")
	outPath := fs.String("out", "", "write the report into this file instead of to the screen")
	unitsText := fs.String("units", "", "write results in metric or us units")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	o := output{units: unitsText}
	sys, err := o.system()
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	on := lastDay(rec)
	if *onText != "" {
		if on, err = dateOption("on", *onText); err != nil {
			return err
		}
	}
	problems := rec.Check()
	var warnings []farm.Problem
	if len(problems) == 0 {
		warnings = rec.Advise(on)
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s\n\nAs of %s, from %s.\n\n## Rooms\n\n", rec.Name, on.Format(dateLayout), words[0])
	rows, total := roomSummaries(rec, on)
	if err := markdown(&b, infoSheet(rec, rows, total, on, sys, 0)); err != nil {
		return err
	}
	lines, err := cropLines(rec, "", "", true)
	if err != nil {
		return err
	}
	b.WriteString("\n## Crops emptied\n\n")
	if len(lines) == 0 {
		b.WriteString("No crop has been emptied yet.\n")
	} else {
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].efficiency > lines[j].efficiency })
		if err := markdown(&b, yieldsSheet(lines, sys, true, true)); err != nil {
			return err
		}
	}
	b.WriteString("\n## Rooms compared\n\n")
	if c, ok := compareRooms(rec, reportBehind); ok {
		if err := markdown(&b, compareSheet(c, sys)); err != nil {
			return err
		}
	} else {
		b.WriteString("No crop has been emptied to compare the rooms by.\n")
	}
	b.WriteString("\n## Room use\n\n")
	if first := rec.First(); !first.IsZero() && on.After(first) {
		uses := rec.Usage(first, on)
		findings, share := boardFindings(uses, reportIdle)
		if err := markdown(&b, boardSheet(uses, first, on, share, findings)); err != nil {
			return err
		}
	} else {
		b.WriteString("No room has been filled before the day of the report.\n")
	}
	b.WriteString("\n## Findings\n\n")
	if len(problems)+len(warnings) == 0 {
		b.WriteString("No problems and no warnings.\n")
	} else if err := markdown(&b, lintSheet(words[0], problems, warnings)); err != nil {
		return err
	}
	if *outPath == "" {
		_, err := e.stdout.Write(b.Bytes())
		return err
	}
	if err := writeFile(*outPath, b.String()); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Wrote %s.\n", *outPath)
	return nil
}
