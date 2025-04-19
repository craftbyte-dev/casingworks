package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/casingworks/pest"
	"github.com/craftbyte-dev/casingworks/sensorlog"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("pests", command{
		summary: "count how fast the flies breed in a room from its log or a held temperature",
		usage: "casingworks pests [ROOM.csv | --temp T --for D] [--pest P] [--units us]\n" +
			"       [--json|--csv|--markdown]",
		run: pestsCommand,
	})
	examples["pests"] = `casingworks pests --temp 19C --for 5wk`
}

func pestsCommand(e env, args []string) error {
	fs := flags("pests")
	tempText := fs.String("temp", "", "a temperature held, in place of a log")
	forText := fs.String("for", "", "the time it is held for, such as 35d")
	only := fs.String("pest", "", "only this pest, with its harm and controls")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	list := pest.All()
	if *only != "" {
		p, err := pest.Find(*only)
		if err != nil {
			return usagef("--pest: %v", err)
		}
		list = []pest.Pest{p}
	}
	held := *tempText != "" || *forText != ""
	switch {
	case len(words) > 1:
		return usagef("give at most one room log")
	case len(words) == 1 && held:
		return usagef("give a room log or a --temp held --for a time, not both")
	case len(words) == 0 && !(*tempText != "" && *forText != ""):
		return usagef("give a room log, or a --temp held --for a time")
	}
	type count struct {
		p          pest.Pest
		dd, missed float64
	}
	var counts []count
	var mean, days float64
	source := ""
	if held {
		if mean, err = quantity("temp", *tempText, units.Temperature); err != nil {
			return err
		}
		hours, err := positive("for", *forText, units.Duration)
		if err != nil {
			return err
		}
		days = hours / 24
		for _, p := range list {
			counts = append(counts, count{p: p, dd: p.Rate(mean) * days})
		}
		source = fmt.Sprintf("%s held for %s days", sys.Write(mean, units.Temperature, 1), number(days, 1))
	} else {
		l, err := readLog(words[0])
		if err != nil {
			return err
		}
		series := sensorlog.Bed
		if !l.Has(series) {
			series = sensorlog.Air
		}
		if !l.Has(series) {
			return fmt.Errorf("%s: the log has no compost or air temperature", words[0])
		}
		s, err := l.Summarise(series)
		if err != nil {
			return fmt.Errorf("%s: %w", words[0], err)
		}
		mean, days = s.Mean, l.Span().Hours()/24
		for _, p := range list {
			dd, missed, err := p.DegreeDays(l.Times, l.Series[series])
			if err != nil {
				return err
			}
			counts = append(counts, count{p, dd, missed})
		}
		where := "the compost"
		if series == sensorlog.Air {
			where = "the air"
		}
		source = fmt.Sprintf("%s over %s days of %s, at %s on average", where, number(days, 1), words[0],
			sys.Write(mean, units.Temperature, 1))
	}
	findings := []string{}
	for _, c := range counts {
		if c.p.Modelled() && c.dd >= c.p.Generation {
			findings = append(findings, fmt.Sprintf("%s could breed %s in the room",
				strings.ToLower(c.p.Name[:1])+c.p.Name[1:], plural(int(c.dd/c.p.Generation), "generation")))
		}
	}
	if *out.json {
		rows := []map[string]any{}
		for _, c := range counts {
			row := map[string]any{"pest": c.p.Key, "modelled": c.p.Modelled()}
			if c.p.Modelled() {
				row["degree_days"] = round(c.dd, 1)
				row["generations"] = round(c.dd/c.p.Generation, 2)
				if d := c.p.Days(mean); !math.IsInf(d, 1) {
					row["generation_days"] = round(d, 1)
				}
			}
			rows = append(rows, row)
		}
		if err := writeJSON(e, map[string]any{"days": round(days, 2), "mean_c": round(mean, 2), "pests": rows, "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"pest", "grows above", "a generation", "degree days", "generations", "at the mean"}}
		for _, c := range counts {
			if !c.p.Modelled() {
				sh.row(c.p.Key, "", "", "", "", "no model")
				continue
			}
			at := "never"
			if d := c.p.Days(mean); !math.IsInf(d, 1) {
				at = number(d, 0) + " d each"
			}
			sh.row(c.p.Key, sys.Write(c.p.Base, units.Temperature, 0), number(c.p.Generation, 0)+" dd",
				number(c.dd, 0), number(c.dd/c.p.Generation, 2), at)
		}
		sh.note("Counted from %s.", source)
		if sys.Name == "us" {
			sh.note("Degree days are counted in Celsius, as the figures for each fly are given.")
		}
		if c := counts[0]; len(counts) == 1 {
			sh.note("%s: %s.", c.p.Name, c.p.Harm)
			for _, k := range c.p.Controls {
				sh.note("Control: %s.", k)
			}
		}
		for _, c := range counts {
			if c.missed > 0 {
				sh.note("The log had no reading across %s hours; they are not counted.", number(c.missed, 1))
				break
			}
		}
		for _, f := range findings {
			sh.note("Check: %s.", f)
		}
		if err := out.write(e, sh); err != nil {
			return err
		}
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}
