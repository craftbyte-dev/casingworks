package harvest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Order is one line of an order book: a customer's grade wanted on a day.
type Order struct {
	Day      time.Time
	Customer string
	Grade    string
	Kg       float64
	// Line is the line of the book it came from, which sets the order it is filled in on
	// its day: a farm puts the customers it most wants to keep first.
	Line int
}

// ReadOrders reads an order book: a CSV of date, customer, grade and kilograms.
func ReadOrders(r io.Reader) ([]Order, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the order book is empty")
	}
	if err != nil {
		return nil, fmt.Errorf("the heading: %w", err)
	}
	at := map[string]int{}
	for i, h := range head {
		name := strings.ToLower(strings.TrimSpace(h))
		if _, dup := at[name]; !dup {
			at[name] = i
		}
	}
	for _, n := range []string{"date", "customer", "grade", "kg"} {
		if _, ok := at[n]; !ok {
			return nil, fmt.Errorf("the order book has no %s column", n)
		}
	}
	var out []Order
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
			return nil, fmt.Errorf("the order book has more than %d lines", MaxRows)
		}
		cell := func(name string) string {
			if i := at[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		o := Order{Customer: cell("customer"), Grade: strings.ToLower(cell("grade")), Line: line}
		if o.Day, err = time.Parse("2006-01-02", cell("date")); err != nil {
			return nil, fmt.Errorf("line %d: %q is not a date like 2025-04-17", line, cell("date"))
		}
		if o.Customer == "" || o.Grade == "" {
			return nil, fmt.Errorf("line %d: the customer and the grade must be given", line)
		}
		if o.Kg, err = strconv.ParseFloat(cell("kg"), 64); err != nil || !(o.Kg > 0) || o.Kg > 1e6 {
			return nil, fmt.Errorf("line %d: %q is not a weight ordered", line, cell("kg"))
		}
		out = append(out, o)
	}
	if len(out) == 0 {
		return nil, errors.New("the order book has a heading but no orders")
	}
	return out, nil
}

// Source is a part of an order that came from one room's pick of one grade on one day.
type Source struct {
	Day   time.Time
	Room  string
	Grade string
	Kg    float64
}

// Filled is what an order got.
type Filled struct {
	Order
	// Kg is what it got in all, and Upgraded the part of that from a better grade.
	Kg, Upgraded float64
	// From are the picks it came from, oldest first, for tracing a lot to its customers.
	From []Source
}

// Short is what the order went without.
func (f Filled) Short() float64 { return f.Order.Kg - f.Kg }

// Ledger is one day of the book: what was picked, ordered, sent and thrown out.
type Ledger struct {
	Day                     time.Time
	Picked, Ordered, Sent   float64
	Upgraded, Short, Wasted float64
	// Held is what is kept over to the next day.
	Held float64
}

// Book is an order book filled from the picks.
type Book struct {
	Orders []Filled
	// Days are the days anything was picked, ordered or wasted, in order.
	Days []Ledger
}

type lot struct {
	day         time.Time
	room, grade string
	kg          float64
}

// MaxDays is the longest stretch an order book and its picks may run over.
const MaxDays = 3660

// Fill fills an order book from the picks, day by day. Mushrooms keep for a number of
// days after the one they are picked on and the oldest go first. Grades runs best first;
// with upgrade, an order its own grade cannot fill takes the next better grade, then the
// one better again. Mushrooms past keeping are wasted. On each day the orders are filled
// in the order the book gives them.
func Fill(picks []Pick, orders []Order, grades []string, keep int, upgrade bool) (Book, error) {
	if keep < 0 || keep > 30 {
		return Book{}, errors.New("mushrooms keep from 0 to 30 days")
	}
	rank := map[string]int{}
	for i, g := range grades {
		g = strings.ToLower(strings.TrimSpace(g))
		if _, dup := rank[g]; dup || g == "" {
			return Book{}, fmt.Errorf("the grade %q is given twice or empty", g)
		}
		rank[g] = i
	}
	var first, last time.Time
	seen := func(t time.Time) {
		if first.IsZero() || t.Before(first) {
			first = t
		}
		if t.After(last) {
			last = t
		}
	}
	picked := map[time.Time][]lot{}
	for _, p := range picks {
		seen(p.Day)
		picked[p.Day] = append(picked[p.Day], lot{p.Day, p.Room, p.Grade, p.Kg})
	}
	book := Book{Orders: make([]Filled, len(orders))}
	due := map[time.Time][]int{}
	for i, o := range orders {
		seen(o.Day)
		book.Orders[i] = Filled{Order: o}
		due[o.Day] = append(due[o.Day], i)
	}
	if first.IsZero() {
		return book, nil
	}
	if last.Sub(first).Hours()/24 > MaxDays {
		return Book{}, fmt.Errorf("the picks and orders run over more than %d days", MaxDays)
	}
	byRank := make([]string, len(rank))
	for g, r := range rank {
		byRank[r] = g
	}
	var stock []lot
	for t := first; !t.After(last); t = t.AddDate(0, 0, 1) {
		d := Ledger{Day: t}
		for _, l := range picked[t] {
			d.Picked += l.kg
		}
		stock = append(stock, picked[t]...)
		today := due[t]
		sort.SliceStable(today, func(a, b int) bool { return orders[today[a]].Line < orders[today[b]].Line })
		for _, i := range today {
			f := &book.Orders[i]
			d.Ordered += f.Order.Kg
			f.Kg = f.take(stock, f.Grade, f.Order.Kg)
			if r, ok := rank[f.Grade]; upgrade && ok {
				for better := r - 1; better >= 0 && f.Short() > 1e-9; better-- {
					got := f.take(stock, byRank[better], f.Short())
					f.Kg += got
					f.Upgraded += got
				}
			}
			d.Sent += f.Kg
			d.Upgraded += f.Upgraded
			d.Short += f.Short()
		}
		kept := stock[:0]
		for _, l := range stock {
			switch {
			case l.kg <= 1e-9:
			case int(t.Sub(l.day).Hours()/24+0.5) >= keep:
				d.Wasted += l.kg
			default:
				kept = append(kept, l)
				d.Held += l.kg
			}
		}
		stock = kept
		if d.Picked > 0 || d.Ordered > 0 || d.Wasted > 0 {
			book.Days = append(book.Days, d)
		}
	}
	return book, nil
}

// take takes up to kg of a grade from the stock for the order, oldest first, and says how
// much it got.
func (f *Filled) take(stock []lot, grade string, kg float64) float64 {
	got := 0.0
	for i := range stock {
		if stock[i].grade != grade || stock[i].kg <= 1e-9 || kg-got <= 1e-9 {
			continue
		}
		n := stock[i].kg
		if n > kg-got {
			n = kg - got
		}
		stock[i].kg -= n
		got += n
		f.From = append(f.From, Source{Day: stock[i].day, Room: stock[i].room, Grade: grade, Kg: n})
	}
	return got
}

// Sent is where one room's pick of one day went: each order that took some of it and how
// much it took.
func (b Book) Sent(room string, day time.Time) []Filled {
	var out []Filled
	for _, f := range b.Orders {
		part := Filled{Order: f.Order}
		for _, s := range f.From {
			if s.Room == room && s.Day.Equal(day) {
				part.Kg += s.Kg
				part.From = append(part.From, s)
				if s.Grade != f.Grade {
					part.Upgraded += s.Kg
				}
			}
		}
		if len(part.From) > 0 {
			out = append(out, part)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Day.Equal(out[j].Day) {
			return out[i].Day.Before(out[j].Day)
		}
		return out[i].Line < out[j].Line
	})
	return out
}
