package harvest_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/harvest"
)

// FuzzRead holds the pick sheet reader to its rules on any text: a sheet it reads has
// picks, each with a day, a flush from 1 to 10, a name, a grade and a weight it can sum.
func FuzzRead(f *testing.F) {
	f.Add("date,room,flush,picker,grade,kg,hours\n2025-04-17,4,1,Ana,closed cup,141.4,6.17\n")
	f.Add("Date,Room,Flush,Picker,Grade,lb\n2025-04-17,4,2,B,open,10\n\n")
	f.Add("date,room,flush,picker,grade,kg\n\"2025-04-17\",4,1,A,x,1e6\n")
	f.Fuzz(func(t *testing.T, text string) {
		picks, err := harvest.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		if len(picks) == 0 {
			t.Fatal("a sheet read with no picks")
		}
		for _, p := range picks {
			if p.Day.IsZero() || p.Flush < 1 || p.Flush > 10 || p.Room == "" || p.Picker == "" || p.Grade == "" ||
				!(p.Kg >= 0) || math.IsInf(p.Kg, 0) || !math.IsNaN(p.Hours) && !(p.Hours >= 0 && p.Hours <= 24) {
				t.Fatalf("a pick out of its rules: %+v", p)
			}
		}
		total := 0.0
		for _, g := range harvest.By(picks, func(p harvest.Pick) string { return p.Grade }) {
			total += g.Kg
		}
		if math.IsNaN(total) || math.IsInf(total, 0) {
			t.Fatalf("the grades sum to %v", total)
		}
	})
}
