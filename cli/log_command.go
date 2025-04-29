package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/casingworks/sensorlog"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/svg"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("log", command{
		summary: "hold a room's sensor log to its crop stage's bands and list the excursions",
		usage: "casingworks log --species S --stage STAGE [--tolerate D] [--alarm D] [--inside SHARE] [--svg FILE]\n" +
			"       [--units us] [--json|--csv|--markdown] <room.csv>",
		run: logCommand,
	})
	examples["log"] = `casingworks log --species white --stage cropping examples/room4-cropping.csv`
}

// bandOf is the band a stage holds a series to, in base units.
func bandOf(st species.Stage, series string) (low, high float64, ok bool) {
	switch series {
	case sensorlog.Air:
		return st.AirLow, st.AirHigh, true
	case sensorlog.Bed:
		return st.BedLow, st.BedHigh, !math.IsNaN(st.BedLow)
	case sensorlog.Humidity:
		return st.HumidityLow, st.HumidityHigh, true
	}
	return 0, st.CO2Max, true
}

// reading writes a value of a series in the system's units.
func reading(sys units.System, series string, v float64) string {
	switch series {
	case sensorlog.Air, sensorlog.Bed:
		return sys.Write(v, units.Temperature, 1)
	case sensorlog.Humidity:
		return percent(v, 1)
	}
	return units.Grouped(v) + " ppm"
}

func logCommand(e env, args []string) error {
	fs := flags("log")
	name := fs.String("species", "", "the species growing in the room")
	stage := fs.String("stage", "", "the crop's stage through the log")
	tolerate := fs.String("tolerate", "30min", "list excursions at least this long")
	alarm := fs.String("alarm", "2h", "an excursion this long is a finding")
	insideText := fs.String("inside", "90%", "a series in band less of the time than this is a finding")
	drawing := fs.String("svg", "", "draw the log against its bands into this SVG file")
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
	if len(words) != 1 {
		return usagef("give one room log")
	}
	sp, st, ok, err := stageOf(*name, *stage)
	if err != nil {
		return err
	}
	if !ok {
		return usagef("give both --species and --stage")
	}
	tol, err := quantity("tolerate", *tolerate, units.Duration)
	if err != nil {
		return err
	}
	alarmH, err := positive("alarm", *alarm, units.Duration)
	if err != nil {
		return err
	}
	want, err := share("inside", *insideText)
	if err != nil {
		return err
	}
	l, err := readLog(words[0])
	if err != nil {
		return err
	}
	findings := []string{}
	sh := sheet{head: []string{"series", "least", "mean", "most", "band", "in band", "excursions", "longest"}}
	var docs []map[string]any
	for _, series := range []string{sensorlog.Air, sensorlog.Bed, sensorlog.Humidity, sensorlog.CO2} {
		low, high, banded := bandOf(st, series)
		if !l.Has(series) || !banded {
			continue
		}
		sum, err := l.Summarise(series)
		if err != nil {
			return fmt.Errorf("%s: %w", words[0], err)
		}
		b, err := l.Hold(series, low, high)
		if err != nil {
			return err
		}
		bandText := reading(sys, series, low) + " to " + reading(sys, series, high)
		if series == sensorlog.CO2 {
			bandText = "up to " + reading(sys, series, high)
		}
		listed := []map[string]any{}
		for _, x := range b.Excursions {
			if x.Hours() < tol {
				continue
			}
			side := "under"
			if x.High {
				side = "over"
			}
			sh.note("%s %s from %s for %s h, at worst %s.", capital(seriesWord(series)), side, x.Start.Format(timeLayout),
				number(x.Hours(), 1), reading(sys, series, x.Worst))
			listed = append(listed, map[string]any{"start": x.Start.Format(timeLayout), "hours": round(x.Hours(), 2),
				"worst": round(jsonReading(sys, series, x.Worst), 2), "high": x.High})
			if x.Hours() >= alarmH {
				findings = append(findings, fmt.Sprintf("the %s was %s its band for %s h from %s", seriesWord(series), side,
					number(x.Hours(), 1), x.Start.Format(timeLayout)))
			}
		}
		if b.Inside < want {
			findings = append(findings, fmt.Sprintf("the %s was in band %s of the time, under %s", seriesWord(series),
				percent(b.Inside, 0), percent(want, 0)))
		}
		sh.row(seriesWord(series), reading(sys, series, sum.Min), reading(sys, series, sum.Mean), reading(sys, series, sum.Max),
			bandText, percent(b.Inside, 1), number(float64(len(b.Excursions)), 0), number(b.Longest(), 1)+" h")
		docs = append(docs, map[string]any{
			"series": series, "min": round(jsonReading(sys, series, sum.Min), 3), "mean": round(jsonReading(sys, series, sum.Mean), 3),
			"max": round(jsonReading(sys, series, sum.Max), 3), "inside": round(b.Inside, 4), "missing": round(sum.Missing, 4),
			"excursions": len(b.Excursions), "longest_h": round(b.Longest(), 2), "listed": listed,
		})
	}
	if len(docs) == 0 {
		return fmt.Errorf("%s: the log has no series %s %s sets a band for", words[0], sp.Name, st.Name)
	}
	if *drawing != "" {
		doc, err := logChart(l, sys, sp, st).Render()
		if err != nil {
			return err
		}
		if err := writeFile(*drawing, doc); err != nil {
			return err
		}
	}
	if *out.json {
		if err := writeJSON(e, map[string]any{
			"species": sp.Key, "stage": st.Name, "from": l.Times[0].Format(timeLayout), "hours": round(l.Span().Hours(), 2),
			"series": docs, "findings": findings, "temperature_unit": sys.Temperature,
		}); err != nil {
			return err
		}
	} else {
		notes := sh.notes
		sh.notes = []string{fmt.Sprintf("%s %s, %s h from %s.", sp.Name, st.Name, number(l.Span().Hours(), 1), l.Times[0].Format(timeLayout))}
		sh.notes = append(sh.notes, notes...)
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

func seriesWord(series string) string {
	switch series {
	case sensorlog.Bed:
		return "compost"
	case sensorlog.CO2:
		return "carbon dioxide"
	}
	return series
}

// jsonReading converts a temperature for JSON in the system's unit and leaves the rest.
func jsonReading(sys units.System, series string, v float64) float64 {
	if series == sensorlog.Air || series == sensorlog.Bed {
		x, _ := units.In(v, units.Temperature, sys.Temperature)
		return x
	}
	return v
}

// capital puts a capital at the start of a phrase that opens a sentence.
func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// logChart draws a log in three panels, temperatures, humidity and carbon dioxide, each
// over the stage's band.
func logChart(l sensorlog.Log, sys units.System, sp species.Species, st species.Stage) svg.Chart {
	conv := func(series string, scale float64) []float64 {
		out := make([]float64, len(l.Series[series]))
		for i, v := range l.Series[series] {
			out[i] = jsonReading(sys, series, v) * scale
		}
		return out
	}
	c := svg.Chart{Title: fmt.Sprintf("%s %s", sp.Name, st.Name)}
	temps := svg.Panel{Label: "temperature, " + sys.Temperature}
	temps.Low, temps.High = jsonReading(sys, sensorlog.Air, st.AirLow), jsonReading(sys, sensorlog.Air, st.AirHigh)
	for _, s := range []struct{ series, colour string }{{sensorlog.Air, "#1f5f8b"}, {sensorlog.Bed, "#b5651d"}} {
		if l.Has(s.series) {
			temps.Lines = append(temps.Lines, svg.Line{Name: seriesWord(s.series), Times: l.Times, Values: conv(s.series, 1), Colour: s.colour})
		}
	}
	if len(temps.Lines) > 0 {
		c.Panels = append(c.Panels, temps)
	}
	if l.Has(sensorlog.Humidity) {
		c.Panels = append(c.Panels, svg.Panel{Label: "humidity, %", Low: st.HumidityLow * 100, High: st.HumidityHigh * 100,
			Lines: []svg.Line{{Name: "humidity", Times: l.Times, Values: conv(sensorlog.Humidity, 100), Colour: "#2e8b57"}}})
	}
	if l.Has(sensorlog.CO2) {
		c.Panels = append(c.Panels, svg.Panel{Label: "carbon dioxide, ppm", Low: 0, High: st.CO2Max,
			Lines: []svg.Line{{Name: "carbon dioxide", Times: l.Times, Values: conv(sensorlog.CO2, 1), Colour: "#8b2e5f"}}})
	}
	return c
}
