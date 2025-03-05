package cli

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/craftbyte-dev/casingworks/heat"
	"github.com/craftbyte-dev/casingworks/sensorlog"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("pasteur", command{
		summary: "check a phase II tunnel log for its pasteurising peak and conditioning",
		usage: "casingworks pasteur [--series bed|air] [--target HOURS] [--condition LOW,HIGH] [--overheat T]\n" +
			"       [--units us] [--json] <tunnel.csv>",
		run: pasteurCommand,
	})
	examples["pasteur"] = `casingworks pasteur examples/tunnel-2.csv`
}

const timeLayout = "2006-01-02 15:04"

func pasteurCommand(e env, args []string) error {
	fs := flags("pasteur")
	series := fs.String("series", "", "the column to judge by: bed (the compost) or air; bed when the log has it")
	target := fs.String("target", "6h", "the time at 57 C the peak must be worth")
	condition := fs.String("condition", "45C,50C", "the band conditioning holds the compost in")
	overheat := fs.String("overheat", "62C", "compost above this kills the microbes that condition it")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	if *out.csv || *out.markdown {
		return usagef("pasteur writes a summary; use --json for figures")
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one tunnel log")
	}
	rule := heat.Pasteurise
	if rule.Target, err = positive("target", *target, units.Duration); err != nil {
		return err
	}
	low, high, err := tempBand("condition", *condition)
	if err != nil {
		return err
	}
	hot, err := quantity("overheat", *overheat, units.Temperature)
	if err != nil {
		return err
	}
	l, err := readLog(words[0])
	if err != nil {
		return err
	}
	col, err := pickSeries(l, *series)
	if err != nil {
		return err
	}
	temps := l.Series[col]
	res, err := heat.Sum(rule, l.Times, temps)
	if err != nil {
		return fmt.Errorf("%s: %w", words[0], err)
	}
	conditioning := 0.0
	if res.Met() {
		// conditioning is counted after the peak, not on the way up to it
		after := 0
		for after < len(l.Times) && l.Times[after].Before(res.PeakAt) {
			after++
		}
		conditioning = heat.Within(l.Times[after:], temps[after:], low, high)
	}
	overheated := hoursOver(l, temps, hot)
	var findings []string
	if !res.Met() {
		findings = append(findings, fmt.Sprintf("the peak is worth %s h at 57 C, short of %s h", number(res.Equivalent, 1), number(rule.Target, 1)))
	}
	if overheated > 1 {
		findings = append(findings, fmt.Sprintf("the %s was above %s for %s h", seriesName(col), sys.Write(hot, units.Temperature, 0), number(overheated, 1)))
	}
	if res.Gaps > 1 {
		findings = append(findings, fmt.Sprintf("%s h of readings are missing and count for nothing", number(res.Gaps, 1)))
	}
	if *out.json {
		doc := map[string]any{
			"series": col, "peak": temp(sys, res.Peak), "peak_at": res.PeakAt.Format(timeLayout),
			"equivalent_h": round(res.Equivalent, 2), "target_h": rule.Target, "met": res.Met(),
			"above_57_h": round(res.Above, 2), "longest_above_57_h": round(res.Longest, 2),
			"conditioning_h": round(conditioning, 1), "overheated_h": round(overheated, 1),
			"gaps_h": round(res.Gaps, 1), "findings": append([]string{}, findings...),
			"temperature_unit": sys.Temperature,
		}
		if res.Met() {
			doc["reached_at"] = res.Reached.Format(timeLayout)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		w := e.stdout
		fmt.Fprintf(w, "Tunnel log %s, %s h of %s readings from %s.\n", words[0], number(l.Span().Hours(), 0),
			seriesName(col), l.Times[0].Format(timeLayout))
		fmt.Fprintf(w, "Peak %s at %s.\n", sys.Write(res.Peak, units.Temperature, 1), res.PeakAt.Format(timeLayout))
		fmt.Fprintf(w, "At or above %s for %s h, the longest unbroken stretch %s h.\n",
			sys.Write(57, units.Temperature, 1), number(res.Above, 1), number(res.Longest, 1))
		fmt.Fprintf(w, "Worth %s h at %s against a target of %s h", number(res.Equivalent, 1),
			sys.Write(57, units.Temperature, 1), number(rule.Target, 1))
		if res.Met() {
			fmt.Fprintf(w, ", reached at %s.\n", res.Reached.Format(timeLayout))
			fmt.Fprintf(w, "Conditioned for %s h between %s and %s after the peak.\n", number(conditioning, 0),
				sys.Write(low, units.Temperature, 0), sys.Write(high, units.Temperature, 0))
		} else {
			fmt.Fprintln(w, ", not reached.")
		}
		for _, f := range findings {
			fmt.Fprintf(w, "Check: %s.\n", f)
		}
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}

// readLog opens and reads a sensor log, naming the file in any error.
func readLog(path string) (sensorlog.Log, error) {
	f, err := os.Open(path)
	if err != nil {
		return sensorlog.Log{}, err
	}
	defer f.Close()
	l, err := sensorlog.Read(f)
	if err != nil {
		return sensorlog.Log{}, fmt.Errorf("%s: %w", path, err)
	}
	return l, nil
}

// pickSeries finds the temperature column to judge by: the one asked for, or the compost
// when the log has it and the air when it does not.
func pickSeries(l sensorlog.Log, asked string) (string, error) {
	switch asked {
	case "":
		if l.Has(sensorlog.Bed) {
			return sensorlog.Bed, nil
		}
		if l.Has(sensorlog.Air) {
			return sensorlog.Air, nil
		}
		return "", fmt.Errorf("the log has no compost or air temperature")
	case sensorlog.Bed, sensorlog.Air:
		if !l.Has(asked) {
			return "", fmt.Errorf("the log has no %s column", asked)
		}
		return asked, nil
	}
	return "", usagef("--series: %q is neither bed nor air", asked)
}

func seriesName(s string) string {
	if s == sensorlog.Bed {
		return "compost"
	}
	return "air"
}

// tempBand reads LOW,HIGH temperatures.
func tempBand(flag, text string) (float64, float64, error) {
	a, b, ok := strings.Cut(text, ",")
	if !ok {
		return 0, 0, usagef("--%s: %q is not LOW,HIGH such as 45C,50C", flag, text)
	}
	low, err := quantity(flag, a, units.Temperature)
	if err != nil {
		return 0, 0, err
	}
	high, err := quantity(flag, b, units.Temperature)
	if err != nil {
		return 0, 0, err
	}
	if low >= high {
		return 0, 0, usagef("--%s: %s is not below %s", flag, a, b)
	}
	return low, high, nil
}

// hoursOver is the hours a series spent above a line, each reading held until the next;
// an interval with a missing reading at either end counts nothing.
func hoursOver(l sensorlog.Log, temps []float64, line float64) float64 {
	total := 0.0
	for i := 1; i < len(temps); i++ {
		if t := temps[i-1]; !math.IsNaN(t) && !math.IsNaN(temps[i]) && t > line {
			total += l.Times[i].Sub(l.Times[i-1]).Hours()
		}
	}
	return total
}
