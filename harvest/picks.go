// Package harvest reads the pick sheets a farm keeps and sums them by grade, by flush and
// by picker, and plans the pickers a crop will need.
//
// A pick sheet is a CSV with a row for each picker's grade on a day: the date, the room,
// the flush, the picker, the grade, the kilograms and, where the farm keeps them, the
// hours. Weights are kilograms unless the heading says "kg (lb)" or "lb". The grade is
// the farm's own word for it; the sums keep each grade the farm uses.
package harvest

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

// Pick is one row of a pick sheet.
type Pick struct {
	Day    time.Time
	Room   string
	Flush  int
	Picker string
	Grade  string
	Kg     float64
	// Hours is NaN where the sheet does not keep them.
	Hours float64
}

// MaxRows is the most rows a sheet may hold.
const MaxRows = 500000

var needed = []string{"date", "room", "flush", "picker", "grade"}

// Read reads a pick sheet.
func Read(r io.Reader) ([]Pick, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the pick sheet is empty")
	}
	if err != nil {
		return nil, fmt.Errorf("the heading: %w", err)
	}
	at := map[string]int{}
	weight := 1.0
	for i, h := range head {
		name := strings.ToLower(strings.TrimSpace(h))
		switch name {
		case "kg", "weight", "weight (kg)":
			name = "kg"
		case "lb", "weight (lb)", "kg (lb)":
			name, weight = "kg", units.Pound
		}
		if _, dup := at[name]; !dup {
			at[name] = i
		}
	}
	for _, n := range append(needed, "kg") {
		if _, ok := at[n]; !ok {
			return nil, fmt.Errorf("the pick sheet has no %s column", n)
		}
	}
	hoursAt, haveHours := at["hours"]
	var out []Pick
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// A parse error carries its own line.
			return nil, err
		}
		// The reader skips blank lines, so the line is asked of it rather than counted.
		line, _ := cr.FieldPos(0)
		if blank(rec) {
			continue
		}
		if len(out) >= MaxRows {
			return nil, fmt.Errorf("the pick sheet has more than %d rows", MaxRows)
		}
		cell := func(name string) string {
			if i := at[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		p := Pick{Room: cell("room"), Picker: cell("picker"), Grade: strings.ToLower(cell("grade")), Hours: math.NaN()}
		if p.Day, err = time.Parse("2006-01-02", cell("date")); err != nil {
			return nil, fmt.Errorf("line %d: %q is not a date like 2025-04-17", line, cell("date"))
		}
		if p.Flush, err = strconv.Atoi(cell("flush")); err != nil || p.Flush < 1 || p.Flush > 10 {
			return nil, fmt.Errorf("line %d: %q is not a flush from 1 to 10", line, cell("flush"))
		}
		if p.Room == "" || p.Picker == "" || p.Grade == "" {
			return nil, fmt.Errorf("line %d: the room, the picker and the grade must be given", line)
		}
		kg, err := strconv.ParseFloat(cell("kg"), 64)
		if err != nil || !(kg >= 0) || kg > 1e6 {
			return nil, fmt.Errorf("line %d: %q is not a weight picked", line, cell("kg"))
		}
		p.Kg = kg * weight
		if haveHours && hoursAt < len(rec) && strings.TrimSpace(rec[hoursAt]) != "" {
			h, err := strconv.ParseFloat(strings.TrimSpace(rec[hoursAt]), 64)
			if err != nil || !(h >= 0) || h > 24 {
				return nil, fmt.Errorf("line %d: %q is not the hours of a day's picking", line, rec[hoursAt])
			}
			p.Hours = h
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, errors.New("the pick sheet has a heading but no picks")
	}
	return out, nil
}

func blank(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// Total is a sum of picks under one name.
type Total struct {
	Name  string
	Kg    float64
	Hours float64 // of the picks that kept them
	// Timed is the kilograms of the picks that kept their hours, for the rate.
	Timed float64
}

// Rate is kilograms an hour, NaN with no hours kept.
func (t Total) Rate() float64 {
	if t.Hours == 0 {
		return math.NaN()
	}
	return t.Timed / t.Hours
}

// By sums picks by a key, in order of the most kilograms first and then by name.
func By(picks []Pick, key func(Pick) string) []Total {
	m := map[string]*Total{}
	for _, p := range picks {
		k := key(p)
		t, ok := m[k]
		if !ok {
			t = &Total{Name: k}
			m[k] = t
		}
		t.Kg += p.Kg
		if !math.IsNaN(p.Hours) {
			t.Hours += p.Hours
			t.Timed += p.Kg
		}
	}
	out := make([]Total, 0, len(m))
	for _, t := range m {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kg != out[j].Kg {
			return out[i].Kg > out[j].Kg
		}
		return out[i].Name < out[j].Name
	})
	return out
}
