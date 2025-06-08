package harvest_test

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/harvest"
)

func date(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestReadOrders(t *testing.T) {
	os, err := harvest.ReadOrders(strings.NewReader("Date,Customer,Grade,KG\n2025-04-17, Market ,Open Cup,150\n\n2025-04-18,Shop,flat,20.5\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(os) != 2 || os[0].Customer != "Market" || os[0].Grade != "open cup" || os[0].Line != 2 || os[1].Line != 4 ||
		os[1].Kg != 20.5 || !os[1].Day.Equal(date("2025-04-18")) {
		t.Errorf("%+v", os)
	}
}

func TestReadOrdersRefusals(t *testing.T) {
	for text, want := range map[string]string{
		"":                                      "empty",
		"date,customer,grade\n":                 "no kg column",
		"date,customer,grade,kg\n":              "no orders",
		"date,customer,grade,kg\n17/04,a,b,1\n": "line 2: \"17/04\" is not a date",
		"date,customer,grade,kg\n2025-04-17,,b,1\n":                       "line 2: the customer and the grade",
		"date,customer,grade,kg\n2025-04-17,a,b,0\n":                      "not a weight ordered",
		"date,customer,grade,kg\n2025-04-17,a,b,x\n":                      "not a weight ordered",
		"date,customer,grade,kg\n\"2025\n":                                "line 2",
		"date,customer,grade,kg\n2025-04-17,a,b,1\n\n2025-04-17,a,b,-1\n": "line 4:",
	} {
		if _, err := harvest.ReadOrders(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func pick(day, grade string, kg float64) harvest.Pick {
	return harvest.Pick{Day: date(day), Room: "4", Flush: 1, Picker: "Ana", Grade: grade, Kg: kg, Hours: math.NaN()}
}

func order(day, customer, grade string, kg float64, line int) harvest.Order {
	return harvest.Order{Day: date(day), Customer: customer, Grade: grade, Kg: kg, Line: line}
}

var grades = []string{"closed cup", "button", "open cup", "flat"}

func TestFillKeepsThePicksADay(t *testing.T) {
	picks := []harvest.Pick{pick("2025-04-17", "closed cup", 100), pick("2025-04-18", "closed cup", 50)}
	orders := []harvest.Order{order("2025-04-17", "A", "closed cup", 60, 2), order("2025-04-18", "A", "closed cup", 70, 3),
		order("2025-04-20", "A", "closed cup", 10, 4)}
	book, err := harvest.Fill(picks, orders, grades, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	// 40 kg is held over to the 18th and goes first; 20 of the 18th's 50 are left and are
	// thrown out on the 19th, a day the book does not mention.
	got := []float64{book.Orders[0].Kg, book.Orders[1].Kg, book.Orders[2].Kg}
	if got[0] != 60 || got[1] != 70 || got[2] != 0 || book.Orders[2].Short() != 10 {
		t.Errorf("filled %v", got)
	}
	if len(book.Days) != 4 || book.Days[0].Held != 40 || book.Days[1].Held != 20 || book.Days[2].Wasted != 20 ||
		!book.Days[2].Day.Equal(date("2025-04-19")) || book.Days[3].Short != 10 {
		t.Errorf("days %+v", book.Days)
	}
	book, _ = harvest.Fill(picks, orders, grades, 0, false)
	if book.Orders[1].Kg != 50 || book.Days[0].Wasted != 40 {
		t.Errorf("kept a day too many: %+v", book.Days)
	}
}

func TestFillUpgradesFromTheNextBetterGrade(t *testing.T) {
	picks := []harvest.Pick{pick("2025-04-17", "closed cup", 100), pick("2025-04-17", "button", 10), pick("2025-04-17", "open cup", 5)}
	orders := []harvest.Order{order("2025-04-17", "B", "flat", 30, 3), order("2025-04-17", "A", "open cup", 20, 2)}
	book, err := harvest.Fill(picks, orders, grades, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	// A comes first in the book: its 5 kg of open cup, then all 10 of button, then 5 of
	// closed cup. B has no flat and takes the open cup gone, the button gone and 30 of
	// the closed cup.
	a, b := book.Orders[1], book.Orders[0]
	if a.Kg != 20 || a.Upgraded != 15 || b.Kg != 30 || b.Upgraded != 30 || book.Days[0].Held != 65 {
		t.Errorf("a %+v b %+v days %+v", a, b, book.Days)
	}
	book, _ = harvest.Fill(picks, orders, grades, 1, false)
	if book.Orders[1].Kg != 5 || book.Orders[0].Kg != 0 || book.Days[0].Short != 45 || book.Days[0].Upgraded != 0 {
		t.Errorf("without upgrading %+v", book)
	}
	// A grade the list does not hold is filled only from itself.
	book, _ = harvest.Fill(picks, []harvest.Order{order("2025-04-17", "C", "mini", 5, 2)}, grades, 1, true)
	if book.Orders[0].Kg != 0 {
		t.Errorf("%+v", book.Orders[0])
	}
}

func TestFillBalances(t *testing.T) {
	f, err := os.Open("../../examples/room4-picks.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	picks, err := harvest.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	g, err := os.Open("../../examples/room4-orders.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	orders, err := harvest.ReadOrders(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, keep := range []int{0, 1, 3} {
		for _, up := range []bool{false, true} {
			book, err := harvest.Fill(picks, orders, append([]string(nil), grades...), keep, up)
			if err != nil {
				t.Fatal(err)
			}
			var picked, sent, wasted, ordered, short float64
			for _, d := range book.Days {
				picked += d.Picked
				sent += d.Sent
				wasted += d.Wasted
				ordered += d.Ordered
				short += d.Short
			}
			held := book.Days[len(book.Days)-1].Held
			// Every kilogram picked is sent, wasted or still held at the end.
			if math.Abs(picked-sent-wasted-held) > 1e-6 || math.Abs(ordered-sent-short) > 1e-6 {
				t.Errorf("keep %d upgrade %v: picked %v sent %v wasted %v held %v", keep, up, picked, sent, wasted, held)
			}
		}
	}
}

func TestFillRefusals(t *testing.T) {
	if _, err := harvest.Fill(nil, nil, grades, 31, false); err == nil {
		t.Error("31 days")
	}
	if _, err := harvest.Fill(nil, nil, []string{"flat", " Flat"}, 1, false); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("%v", err)
	}
	long := []harvest.Pick{pick("2015-01-01", "flat", 1), pick("2025-12-01", "flat", 1)}
	if _, err := harvest.Fill(long, nil, grades, 1, false); err == nil || !strings.Contains(err.Error(), "3660 days") {
		t.Errorf("%v", err)
	}
	if book, err := harvest.Fill(nil, nil, grades, 1, false); err != nil || len(book.Days) != 0 {
		t.Errorf("%+v %v", book, err)
	}
}

func TestSentTracesAPickToItsOrders(t *testing.T) {
	other := pick("2025-04-17", "closed cup", 30)
	other.Room = "5"
	picks := []harvest.Pick{pick("2025-04-17", "closed cup", 50), other, pick("2025-04-18", "closed cup", 40),
		pick("2025-04-18", "button", 10)}
	orders := []harvest.Order{order("2025-04-17", "A", "closed cup", 60, 2), order("2025-04-18", "B", "button", 30, 4),
		order("2025-04-18", "A", "closed cup", 25, 3)}
	book, err := harvest.Fill(picks, orders, grades, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	// A takes room 4's 50 then 10 of room 5's 30 on the 17th; on the 18th A takes room 5's
	// last 20 and 5 of the 18th's, and B takes the 10 of button and 20 more closed cup.
	a := book.Orders[0]
	if len(a.From) != 2 || a.From[0].Room != "4" || a.From[0].Kg != 50 || a.From[1].Room != "5" || a.From[1].Kg != 10 {
		t.Errorf("A on the 17th %+v", a.From)
	}
	sent := book.Sent("4", date("2025-04-18"))
	if len(sent) != 2 || sent[0].Customer != "A" || sent[0].Kg != 5 || sent[1].Customer != "B" || sent[1].Kg != 30 ||
		sent[1].Upgraded != 20 || sent[0].Upgraded != 0 {
		t.Errorf("sent %+v", sent)
	}
	if s := book.Sent("5", date("2025-04-17")); len(s) != 2 || s[0].Kg != 10 || s[1].Kg != 20 || !s[1].Day.Equal(date("2025-04-18")) {
		t.Errorf("room 5 %+v", s)
	}
	if s := book.Sent("6", date("2025-04-17")); len(s) != 0 {
		t.Errorf("room 6 %+v", s)
	}
}
