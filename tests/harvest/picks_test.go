package harvest_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/harvest"
)

func read(t *testing.T, text string) []harvest.Pick {
	t.Helper()
	p, err := harvest.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestReadAPickSheet(t *testing.T) {
	p := read(t, "Date,Room,Flush,Picker,Grade,Kg,Hours\n"+
		"2025-04-17,4,1,Ana,Closed cup,141.4,6.17\n"+
		"\n"+
		"2025-04-17,4,1,Ana,open cup,66.1,\n")
	if len(p) != 2 {
		t.Fatalf("%d picks", len(p))
	}
	if p[0].Grade != "closed cup" || p[0].Flush != 1 || p[0].Room != "4" || p[0].Kg != 141.4 || p[0].Hours != 6.17 {
		t.Errorf("first: %+v", p[0])
	}
	if !math.IsNaN(p[1].Hours) {
		t.Errorf("an empty hours cell is not kept: %v", p[1].Hours)
	}
}

func TestPoundsAndNoHoursColumn(t *testing.T) {
	p := read(t, "date,room,flush,picker,grade,lb\n2025-04-17,4,1,Ana,button,100\n")
	near(t, p[0].Kg, 45.359237, 1e-9, "pounds")
	if !math.IsNaN(p[0].Hours) {
		t.Error("no hours column")
	}
}

func TestByGradeAndPicker(t *testing.T) {
	p := read(t, "date,room,flush,picker,grade,kg,hours\n"+
		"2025-04-17,4,1,Ana,closed,100,4\n"+
		"2025-04-17,4,1,Ana,open,20,\n"+
		"2025-04-17,4,1,Ben,closed,60,3\n")
	grades := harvest.By(p, func(x harvest.Pick) string { return x.Grade })
	if len(grades) != 2 || grades[0].Name != "closed" || grades[0].Kg != 160 {
		t.Errorf("grades: %+v", grades)
	}
	pickers := harvest.By(p, func(x harvest.Pick) string { return x.Picker })
	ana := pickers[0]
	near(t, ana.Kg, 120, 0, "Ana's kilograms")
	near(t, ana.Rate(), 25, 1e-12, "Ana's rate counts only the timed pick")
	if !math.IsNaN(grades[1].Rate()) {
		t.Errorf("no hours, no rate: %v", grades[1].Rate())
	}
	tie := harvest.By(read(t, "date,room,flush,picker,grade,kg\n2025-04-17,4,1,B,x,5\n2025-04-17,4,1,A,x,5\n"),
		func(x harvest.Pick) string { return x.Picker })
	if tie[0].Name != "A" {
		t.Errorf("equal weights sort by name: %+v", tie)
	}
}

func TestTheExampleSheet(t *testing.T) {
	f, err := os.Open("../../examples/room4-picks.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := harvest.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 240 {
		t.Errorf("%d picks", len(p))
	}
	flushes := harvest.By(p, func(x harvest.Pick) string { return x.Room })
	if flushes[0].Kg < 8000 || flushes[0].Kg > 10500 {
		t.Errorf("Room 4 picked %v kg", flushes[0].Kg)
	}
}

func TestReadRefusesWithTheLine(t *testing.T) {
	head := "date,room,flush,picker,grade,kg,hours\n"
	cases := map[string]string{
		"":                                "empty",
		"date,room,flush,picker,grade\n":  "no kg column",
		"date,room,picker,grade,kg\n":     "no flush column",
		head:                              "no picks",
		head + "17/04/2025,4,1,A,x,1,1\n": "line 2",
		// The blank lines are lines of the file all the same.
		head + "2025-04-17,4,1,A,x,1,1\n\n\n17/04/2025,4,1,A,x,1,1\n": "line 5:",
		head + "2025-04-17,4,one,A,x,1,1\n":                           "not a flush",
		head + "2025-04-17,4,11,A,x,1,1\n":                            "not a flush",
		head + "2025-04-17,4,1,,x,1,1\n":                              "must be given",
		head + "2025-04-17,4,1,A,x,heavy,1\n":                         "not a weight",
		head + "2025-04-17,4,1,A,x,-3,1\n":                            "not a weight",
		head + "2025-04-17,4,1,A,x,3,30\n":                            "hours of a day",
		head + "2025-04-17,4,1,A,x,3,x\n":                             "hours of a day",
		head + "\"2025-04-17,4,1,A,x,3,1\n":                           "line",
		"\"date\n":                                                    "heading",
		"date,room,flush,picker,grade,kg\n2025-04-17\n":               "not a flush",
	}
	for text, want := range cases {
		_, err := harvest.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", text, err, want)
		}
	}
}
