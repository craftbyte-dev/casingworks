package disease_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/disease"
)

func find(t *testing.T, key string) disease.Disease {
	t.Helper()
	d, err := disease.Find(key)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestWithin(t *testing.T) {
	bubble := find(t, "dry-bubble").Favours
	if !bubble.Within(20, 0.86, 0) || bubble.Within(17, 0.9, 0) || bubble.Within(20, 0.8, 0) || bubble.Within(25, 0.9, 0) {
		t.Error("dry bubble's band")
	}
	blotch := find(t, "blotch").Favours
	if !blotch.Within(17, 0.95, 0) || blotch.Within(17, 0.94, 0) {
		t.Error("caps wet at 95%")
	}
	if !blotch.Within(17, 0.91, 0.6) || blotch.Within(17, 0.91, 0.5) || blotch.Within(17, 0.89, 2) {
		t.Error("caps wet as damp air cools by more than half a degree")
	}
	if find(t, "virus").Favours.Within(20, 0.99, 3) {
		t.Error("a virus has no climate")
	}
}

func hours(n int, temp, rh float64) ([]time.Time, []float64, []float64) {
	t0 := time.Date(2025, 5, 12, 0, 0, 0, 0, time.UTC)
	var ts []time.Time
	var tt, hh []float64
	for i := 0; i <= n; i++ {
		ts = append(ts, t0.Add(time.Duration(i)*time.Hour))
		tt = append(tt, temp)
		hh = append(hh, rh)
	}
	return ts, tt, hh
}

func TestAssessLevels(t *testing.T) {
	ds := []disease.Disease{find(t, "dry-bubble"), find(t, "blotch"), find(t, "virus"), find(t, "green-mould")}
	ts, tt, hh := hours(20, 17, 0.88)
	for i := 0; i < 4; i++ { // four hours warm
		tt[i] = 19
	}
	for i := 10; i < 14; i++ { // and four wet ones
		hh[i] = 0.96
	}
	x, read, err := disease.Assess(ts, tt, hh, ds)
	if err != nil {
		t.Fatal(err)
	}
	if read != 20 {
		t.Errorf("read %v", read)
	}
	// Warm from reading 0 to 3: three whole hours, and the half hour either side at a mean of 18.
	if x[0].Hours != 4 || x[0].Level != disease.Moderate || x[0].Longest != 4 {
		t.Errorf("dry bubble %+v", x[0])
	}
	// Wet readings 10 to 13 average 95% or more over the three hours between them, and the
	// hours either side average only 92%.
	if x[1].Hours != 3 || x[1].Level != disease.High || math.Abs(x[1].Share-0.15) > 1e-12 {
		t.Errorf("blotch %+v", x[1])
	}
	if x[2].Level != disease.Unknown || x[3].Level != disease.Low || x[3].Hours != 0 {
		t.Errorf("virus %+v, green mould %+v", x[2], x[3])
	}
}

func TestAssessBreaksSpellsAtGaps(t *testing.T) {
	ts, tt, hh := hours(10, 20, 0.9)
	tt[5] = math.NaN()
	x, read, err := disease.Assess(ts, tt, hh, []disease.Disease{find(t, "dry-bubble")})
	if err != nil {
		t.Fatal(err)
	}
	if read != 8 || x[0].Hours != 8 || x[0].Longest != 4 || x[0].Level != disease.High {
		t.Errorf("read %v, %+v", read, x[0])
	}
}

func TestAssessRefusals(t *testing.T) {
	ts, tt, hh := hours(2, 17, 0.9)
	if _, _, err := disease.Assess(ts, tt[:2], hh, nil); err == nil {
		t.Error("unmatched")
	}
	hh[1] = math.NaN()
	if _, _, err := disease.Assess(ts, tt, hh, nil); err == nil {
		t.Error("nothing read")
	}
}
