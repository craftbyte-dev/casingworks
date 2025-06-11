// Package properties_test holds rules that must hold over many made-up inputs, not one
// worked example: a balance that adds up, a figure that only moves one way.
package properties_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/harvest"
	"github.com/craftbyte-dev/casingworks/store"
	"github.com/craftbyte-dev/casingworks/substrate"
)

const trials = 2000

func between(r *rand.Rand, lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }

func TestDryingKeepsTheSolids(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < trials; i++ {
		s := store.DryingSpec{Fresh: between(r, 1, 5000), Moisture: between(r, 0.8, 0.95), Air: between(r, 30, 90),
			Slice: between(r, 0.002, 0.05), Efficiency: between(r, 0.1, 1), TrayArea: between(r, 1, 100), Load: between(r, 1, 20)}
		s.Target = between(r, 0.06, 0.3)
		d, err := store.Dry(s)
		if err != nil {
			t.Fatalf("%+v: %v", s, err)
		}
		if math.Abs(d.Dried*(1-s.Target)-s.Fresh*(1-s.Moisture)) > 1e-9*s.Fresh || math.Abs(d.Dried+d.Water-s.Fresh) > 1e-9*s.Fresh {
			t.Fatalf("the solids are not kept: %+v %+v", s, d)
		}
		if !(d.Hours > 0) || float64(d.Loads)*d.PerLoad < s.Fresh-1e-9 || float64(d.Loads-1)*d.PerLoad >= s.Fresh {
			t.Fatalf("hours or loads wrong: %+v %+v", s, d)
		}
		// A crop of exactly k loads takes k, not k and one more.
		full := s
		k := 1 + r.Intn(5)
		full.Fresh = d.PerLoad * float64(k)
		if f, _ := store.Dry(full); f.Loads != k {
			t.Fatalf("%v kg in loads of %v took %d loads", full.Fresh, d.PerLoad, f.Loads)
		}
		// Drying further takes longer and burns more.
		s.Target *= 0.9
		if s.Target/(1-s.Target) <= store.Equilibrium {
			continue
		}
		drier, err := store.Dry(s)
		if err != nil || !(drier.Hours > d.Hours) || !(drier.Energy > d.Energy) {
			t.Fatalf("drier is not dearer: %+v then %+v (%v)", d, drier, err)
		}
	}
}

func TestSupplementNitrogenOnlyRises(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	ms := substrate.Supplements()
	for i := 0; i < trials; i++ {
		m := ms[r.Intn(len(ms))]
		at := []string{substrate.AtSpawning, substrate.AtCasing}[r.Intn(2)]
		compost, rate, n := between(r, 1000, 60000), between(r, 0.0005, 0.05), between(r, 0.01, 0.03)
		d, err := m.Dose(at, compost, rate, n)
		if err != nil {
			t.Fatal(err)
		}
		// A meal richer in nitrogen than the compost raises it, never past the meal's own.
		if !(d.After > d.Before) || !(d.After < m.Nitrogen) {
			t.Fatalf("%s at %v: %v to %v", m.Key, rate, d.Before, d.After)
		}
		more, _ := m.Dose(at, compost, math.Min(rate*1.5, 0.05), n)
		if more.Extra < d.Extra-1e-9 || more.Rise < d.Rise || more.Over() < d.Over() {
			t.Fatalf("more meal gave less: %+v then %+v", d, more)
		}
	}
}

func TestUsageAddsUpTheDays(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < trials/4; i++ {
		rec := farm.Farm{Rooms: []farm.Room{{Name: "1"}, {Name: "2"}}}
		for j := r.Intn(8); j > 0; j-- {
			in := start.AddDate(0, 0, r.Intn(300))
			x := farm.Fill{Room: fmt.Sprint(1 + r.Intn(2)), Species: "white", Filled: in.Format(farm.DateLayout)}
			if r.Intn(4) > 0 {
				x.Emptied = in.AddDate(0, 0, 1+r.Intn(60)).Format(farm.DateLayout)
			}
			rec.Fills = append(rec.Fills, x)
		}
		from, to := start.AddDate(0, 0, r.Intn(100)), start.AddDate(0, 0, 150+r.Intn(250))
		days := int(to.Sub(from).Hours()/24 + 0.5)
		for _, u := range rec.Usage(from, to) {
			if u.Full+u.Empty != days || u.Full < 0 || u.Empty < 0 || len(u.Gaps) != max(len(u.Spans)-1, 0) {
				t.Fatalf("room %s: %+v over %d days", u.Room, u, days)
			}
			sum := 0
			for k, s := range u.Spans {
				sum += s.Days()
				if s.From.Before(from) || s.To.After(to) || (k > 0 && !s.From.After(u.Spans[k-1].To)) {
					t.Fatalf("spans out of order or bounds: %+v", u.Spans)
				}
			}
			if sum != u.Full {
				t.Fatalf("spans sum to %d of %d", sum, u.Full)
			}
		}
	}
}

func TestAnOrderNeverGetsMoreThanItAsked(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	grades := []string{"closed cup", "button", "open cup", "flat"}
	day := time.Date(2025, 4, 17, 0, 0, 0, 0, time.UTC)
	for i := 0; i < trials/4; i++ {
		var picks []harvest.Pick
		var orders []harvest.Order
		for j := 0; j < 20; j++ {
			picks = append(picks, harvest.Pick{Day: day.AddDate(0, 0, r.Intn(10)), Room: fmt.Sprint(r.Intn(3)),
				Flush: 1, Picker: "A", Grade: grades[r.Intn(4)], Kg: between(r, 0, 200), Hours: math.NaN()})
			orders = append(orders, harvest.Order{Day: day.AddDate(0, 0, r.Intn(12)), Customer: fmt.Sprint(r.Intn(4)),
				Grade: grades[r.Intn(4)], Kg: between(r, 1, 150), Line: j + 2})
		}
		keep, up := r.Intn(4), r.Intn(2) == 1
		book, err := harvest.Fill(picks, orders, append([]string(nil), grades...), keep, up)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range book.Orders {
			if o.Kg > o.Order.Kg+1e-9 {
				t.Fatalf("an order got %v of %v", o.Kg, o.Order.Kg)
			}
			for _, s := range o.From {
				// Nothing is sent before it is picked or after it has gone past keeping.
				age := int(o.Day.Sub(s.Day).Hours()/24 + 0.5)
				if age < 0 || age > keep {
					t.Fatalf("a pick of %v sent on %v, keeping %d days", s.Day, o.Day, keep)
				}
			}
		}
		// Upgrading only ever sends more.
		if up {
			plain, _ := harvest.Fill(picks, orders, append([]string(nil), grades...), keep, false)
			sent := func(b harvest.Book) (s float64) {
				for _, o := range b.Orders {
					s += o.Kg
				}
				return s
			}
			if sent(book) < sent(plain)-1e-6 {
				t.Fatalf("upgrading sent %v, not upgrading %v", sent(book), sent(plain))
			}
		}
	}
}
