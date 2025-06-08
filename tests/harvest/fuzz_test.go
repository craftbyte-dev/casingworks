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

// FuzzFill fills any order book that reads from a small pick sheet, and holds the book to
// its balance: every kilogram picked is sent, thrown out or still kept, and every one
// ordered is sent or short.
func FuzzFill(f *testing.F) {
	f.Add("date,customer,grade,kg\n2025-04-17,A,closed cup,100\n2025-04-18,B,flat,20\n", 1, true)
	f.Add("date,customer,grade,kg\n2025-04-21,A,button,5000\n\n2025-04-16,A,open cup,1\n", 0, false)
	sheet := "date,room,flush,picker,grade,kg\n2025-04-17,4,1,A,closed cup,300\n2025-04-17,4,1,A,flat,40\n" +
		"2025-04-18,4,1,A,button,80\n2025-04-19,4,1,A,open cup,120\n"
	picks, err := harvest.Read(strings.NewReader(sheet))
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, text string, keep int, upgrade bool) {
		orders, err := harvest.ReadOrders(strings.NewReader(text))
		if err != nil {
			return
		}
		book, err := harvest.Fill(picks, orders, []string{"closed cup", "button", "open cup", "flat"}, keep, upgrade)
		if err != nil {
			return
		}
		var picked, sent, wasted, ordered, short float64
		for _, d := range book.Days {
			picked, sent, wasted, ordered, short = picked+d.Picked, sent+d.Sent, wasted+d.Wasted, ordered+d.Ordered, short+d.Short
		}
		held := book.Days[len(book.Days)-1].Held
		if math.Abs(picked-sent-wasted-held) > 1e-6*(1+picked) || math.Abs(ordered-sent-short) > 1e-6*(1+ordered) {
			t.Fatalf("picked %v sent %v wasted %v held %v ordered %v short %v", picked, sent, wasted, held, ordered, short)
		}
		for _, o := range book.Orders {
			if o.Kg < -1e-9 || o.Short() < -1e-6 || o.Upgraded > o.Kg+1e-9 || (!upgrade && o.Upgraded != 0) {
				t.Fatalf("an order out of its rules: %+v", o)
			}
			from := 0.0
			for _, s := range o.From {
				if !(s.Kg > 1e-9) || s.Room != "4" || (!upgrade && s.Grade != o.Grade) {
					t.Fatalf("a source out of its rules: %+v of %+v", s, o)
				}
				from += s.Kg
			}
			if math.Abs(from-o.Kg) > 1e-6*(1+o.Kg) {
				t.Fatalf("the sources sum to %v of %v", from, o.Kg)
			}
		}
	})
}
