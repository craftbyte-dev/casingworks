// Package sensorlog reads the logs a room controller or a tunnel exports: a time column
// and readings of the air, the compost, the humidity and the carbon dioxide.
//
// A heading may carry its unit in brackets, as "air (F)" or "co2 (%)"; without one the air
// and the compost are in C, the humidity a percentage and carbon dioxide in ppm. A blank
// cell is a reading the sensor missed, not a zero. Rows must run forward in time, since a
// controller that has its clock put back writes the same hour twice and every sum over
// time would count it double.
package sensorlog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/casingworks/units"
)

// The series a log may carry.
const (
	Air      = "air"
	Bed      = "bed"
	Humidity = "humidity"
	CO2      = "co2"
)

var aliases = map[string]string{
	"air": Air, "room": Air, "air temp": Air, "temperature": Air,
	"bed": Bed, "compost": Bed, "substrate": Bed, "probe": Bed, "compost temp": Bed,
	"humidity": Humidity, "rh": Humidity, "relative humidity": Humidity,
	"co2": CO2, "carbon dioxide": CO2,
}

var timeNames = map[string]bool{"time": true, "timestamp": true, "date": true, "when": true}

// layouts are the ways a controller writes a time, tried in order.
var layouts = []string{
	time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05",
	"2006-01-02 15:04", "02/01/2006 15:04", "2006-01-02",
}

// MaxRows is the most rows a log may hold: a reading a minute for a year.
const MaxRows = 600000

// Log is a run of readings in time order.
type Log struct {
	Times  []time.Time
	Series map[string][]float64 // base units: C, a fraction, ppm
	// Ignored are headings the reader did not know.
	Ignored []string
}

// ParseTime reads a time in any of the layouts a log may use.
func ParseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%q is not a time like 2025-03-01 14:00", s)
}

type column struct {
	series, unit string
	index        int
}

// Read reads a log from CSV.
func Read(r io.Reader) (Log, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return Log{}, errors.New("the log is empty")
	}
	if err != nil {
		return Log{}, fmt.Errorf("the heading: %w", err)
	}
	timeAt := -1
	var cols []column
	l := Log{Series: map[string][]float64{}}
	for i, h := range head {
		name, unit := heading(h)
		if timeNames[name] && timeAt < 0 {
			timeAt = i
			continue
		}
		s, ok := aliases[name]
		if !ok {
			l.Ignored = append(l.Ignored, strings.TrimSpace(h))
			continue
		}
		if _, dup := l.Series[s]; dup {
			return Log{}, fmt.Errorf("two columns are %s", s)
		}
		if err := checkUnit(s, unit); err != nil {
			return Log{}, err
		}
		l.Series[s] = nil
		cols = append(cols, column{s, unit, i})
	}
	if timeAt < 0 {
		return Log{}, errors.New("the log has no time column")
	}
	if len(cols) == 0 {
		return Log{}, errors.New("the log has no air, bed, humidity or co2 column")
	}
	line := 1
	for {
		rec, err := cr.Read()
		line++
		if err == io.EOF {
			break
		}
		if err != nil {
			return Log{}, fmt.Errorf("line %d: %w", line, err)
		}
		if blank(rec) {
			continue
		}
		if len(l.Times) >= MaxRows {
			return Log{}, fmt.Errorf("the log has more than %d rows", MaxRows)
		}
		if timeAt >= len(rec) {
			return Log{}, fmt.Errorf("line %d has no time", line)
		}
		t, err := ParseTime(rec[timeAt])
		if err != nil {
			return Log{}, fmt.Errorf("line %d: %w", line, err)
		}
		if n := len(l.Times); n > 0 && !t.After(l.Times[n-1]) {
			return Log{}, fmt.Errorf("line %d: %s does not come after %s", line, t.Format("2006-01-02 15:04"), l.Times[n-1].Format("2006-01-02 15:04"))
		}
		l.Times = append(l.Times, t)
		for _, c := range cols {
			v := math.NaN()
			if c.index < len(rec) && strings.TrimSpace(rec[c.index]) != "" {
				v, err = value(c, rec[c.index])
				if err != nil {
					return Log{}, fmt.Errorf("line %d: %w", line, err)
				}
			}
			l.Series[c.series] = append(l.Series[c.series], v)
		}
	}
	if len(l.Times) == 0 {
		return Log{}, errors.New("the log has a heading but no readings")
	}
	sort.Strings(l.Ignored)
	return l, nil
}

func blank(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// heading splits "Air (F)" into "air" and "f".
func heading(h string) (name, unit string) {
	h = strings.ToLower(strings.TrimSpace(h))
	if i := strings.Index(h, "("); i >= 0 && strings.HasSuffix(h, ")") {
		unit = strings.TrimSpace(h[i+1 : len(h)-1])
		h = h[:i]
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(h, "_", " ")), " "), unit
}

func checkUnit(series, unit string) error {
	ok := unit == ""
	switch series {
	case Air, Bed:
		ok = ok || unit == "c" || unit == "f"
	case Humidity:
		ok = ok || unit == "%" || unit == "fraction"
	case CO2:
		ok = ok || unit == "ppm" || unit == "%"
	}
	if !ok {
		return fmt.Errorf("%s cannot be read in %q", series, unit)
	}
	return nil
}

func value(c column, cell string) (float64, error) {
	cell = strings.TrimSpace(cell)
	switch c.series {
	case Air, Bed:
		u := "C"
		if c.unit == "f" {
			u = "F"
		}
		v, err := units.Parse(cell+" "+u, units.Temperature)
		if err != nil || v < -40 || v > 140 {
			// an autoclave's chamber runs to 121 C and more; past 140 is a broken probe
			return 0, fmt.Errorf("%s %q is not a temperature a probe reads", c.series, cell)
		}
		return v, nil
	case Humidity:
		v, err := strconv.ParseFloat(strings.TrimSuffix(cell, "%"), 64)
		top := 100.0
		if c.unit == "fraction" {
			top = 1
		}
		if err != nil || !(v >= 0 && v <= top) {
			return 0, fmt.Errorf("humidity %q is not between 0 and %v", cell, top)
		}
		return v / top, nil
	}
	unit := "ppm"
	if c.unit == "%" {
		unit = "%"
	}
	v, err := units.Parse(cell+" "+unit, units.Concentration)
	if err != nil || v < 0 || v > 200000 {
		return 0, fmt.Errorf("co2 %q is not a concentration a room reads", cell)
	}
	return v, nil
}

// Has reports whether a log carries a series.
func (l Log) Has(series string) bool {
	_, ok := l.Series[series]
	return ok
}

// Span is the time from the first reading to the last.
func (l Log) Span() time.Duration { return l.Times[len(l.Times)-1].Sub(l.Times[0]) }

// Summary is the least, most and time-weighted mean of a series, with the share of rows
// the sensor missed.
type Summary struct {
	Min, Max, Mean float64
	Missing        float64
}

// Summarise sums one series over its readings, each held until the next.
func (l Log) Summarise(series string) (Summary, error) {
	vs, ok := l.Series[series]
	if !ok {
		return Summary{}, fmt.Errorf("the log has no %s column", series)
	}
	s := Summary{Min: math.Inf(1), Max: math.Inf(-1)}
	var weighted, total float64
	missing := 0
	for i, v := range vs {
		if math.IsNaN(v) {
			missing++
			continue
		}
		s.Min = math.Min(s.Min, v)
		s.Max = math.Max(s.Max, v)
		if i+1 < len(vs) {
			h := l.Times[i+1].Sub(l.Times[i]).Hours()
			weighted += v * h
			total += h
		}
	}
	if missing == len(vs) {
		return Summary{}, fmt.Errorf("every %s reading is missing", series)
	}
	s.Missing = float64(missing) / float64(len(vs))
	if total > 0 {
		s.Mean = weighted / total
	} else {
		s.Mean = (s.Min + s.Max) / 2
	}
	return s, nil
}
