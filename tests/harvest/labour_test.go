package harvest_test

import (
	"math"
	"os"
	"testing"

	"github.com/craftbyte-dev/casingworks/harvest"
)

func TestDayShares(t *testing.T) {
	s := harvest.DayShares(4)
	want := []float64{0.2, 0.4, 0.8 / 3, 0.4 / 3}
	for i := range want {
		near(t, s[i], want[i], 1e-12, "four days")
	}
	for _, n := range []int{1, 2, 3, 5, 6, 9} {
		s := harvest.DayShares(n)
		sum := 0.0
		peak := 0
		for i, v := range s {
			sum += v
			if v > s[peak] {
				peak = i
			}
		}
		near(t, sum, 1, 1e-12, "shares add up")
		if n >= 3 && (peak == 0 || peak == n-1) {
			t.Errorf("%d days peak on day %d", n, peak+1)
		}
	}
	if harvest.DayShares(0) != nil {
		t.Error("no days")
	}
}

func TestShapeOfTheExample(t *testing.T) {
	f, err := os.Open("../../examples/room4-picks.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := harvest.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	s := harvest.Shape(p)
	if len(s) != 4 {
		t.Fatalf("shape %v", s)
	}
	// The sheet was picked as 32, 36, 22 and 10 in a hundred, give or take the pickers.
	for i, want := range []float64{0.32, 0.36, 0.22, 0.10} {
		near(t, s[i], want, 0.03, "learned day share")
	}
	crews := harvest.Crews(p)
	if len(crews) != 12 || crews[0].Pickers != 5 || math.Abs(crews[0].Kg-1471.3) > 0.05 {
		t.Errorf("crews: %d, first %+v", len(crews), crews[0])
	}
}

func TestPlanAndPeak(t *testing.T) {
	days, err := harvest.Plan([]float64{4600, 3000}, []float64{1, 2, 1}, 25, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 6 {
		t.Fatalf("%d days", len(days))
	}
	d := days[1]
	near(t, d.Kg, 2300, 1e-9, "the peak day's crop")
	near(t, d.Hours, 92, 1e-9, "its hours")
	if d.Pickers != 12 || d.Flush != 1 || d.Day != 2 {
		t.Errorf("peak day %+v", d)
	}
	if days[0].Pickers != 6 { // 46 hours is 5.75 shifts
		t.Errorf("first day %+v", days[0])
	}
	// 40.4 hours is 5.05 shifts: the rest work on rather than call in a sixth.
	few, _ := harvest.Plan([]float64{1010}, []float64{1}, 25, 8)
	if few[0].Pickers != 5 {
		t.Errorf("a sliver over: %+v", few[0])
	}
	if p := harvest.Peak(days); p.Flush != 1 || p.Day != 2 {
		t.Errorf("peak %+v", p)
	}
	for _, bad := range []func() error{
		func() error { _, err := harvest.Plan(nil, []float64{1}, 25, 8); return err },
		func() error { _, err := harvest.Plan([]float64{1}, nil, 25, 8); return err },
		func() error { _, err := harvest.Plan([]float64{1}, []float64{1}, 0, 8); return err },
		func() error { _, err := harvest.Plan([]float64{1}, []float64{1}, 25, 20); return err },
		func() error { _, err := harvest.Plan([]float64{1}, []float64{-1}, 25, 8); return err },
		func() error { _, err := harvest.Plan([]float64{1}, []float64{0, 0}, 25, 8); return err },
		func() error { _, err := harvest.Plan([]float64{math.NaN()}, []float64{1}, 25, 8); return err },
	} {
		if bad() == nil {
			t.Error("a bad plan was made")
		}
	}
}
