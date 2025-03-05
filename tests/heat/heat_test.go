package heat_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/heat"
)

var start = time.Date(2025, 3, 4, 0, 0, 0, 0, time.UTC)

// hourly makes readings an hour apart.
func hourly(temps ...float64) []time.Time {
	out := make([]time.Time, len(temps))
	for i := range temps {
		out[i] = start.Add(time.Duration(i) * time.Hour)
	}
	return out
}

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestTheTwoPasteurisingRulesAgree(t *testing.T) {
	p := heat.Pasteurise
	near(t, p.Rate(57), 1, 1e-12, "an hour at 57")
	near(t, p.Rate(60), 3, 1e-12, "an hour at 60 is worth three")
	near(t, p.Rate(51.9), 0, 0, "below the floor")
	near(t, p.Rate(math.NaN()), 0, 0, "a missing reading")
	two := []float64{60, 60, 60}
	res, err := heat.Sum(p, hourly(two...), two)
	if err != nil {
		t.Fatal(err)
	}
	near(t, res.Equivalent, 6, 1e-9, "two hours at 60")
	if !res.Met() || !res.Reached.Equal(start.Add(2*time.Hour)) {
		t.Errorf("reached at %v", res.Reached)
	}
	near(t, res.Above, 2, 1e-12, "above")
	near(t, res.Longest, 2, 1e-12, "longest")
}

func TestReachedIsPlacedWithinTheInterval(t *testing.T) {
	temps := []float64{57, 57, 57, 57, 57, 57, 57, 57, 57, 57}
	res, _ := heat.Sum(heat.Pasteurise, hourly(temps...), temps)
	if !res.Reached.Equal(start.Add(6 * time.Hour)) {
		t.Errorf("six hours at 57 reach the target at hour six: %v", res.Reached)
	}
	half := []time.Time{start, start.Add(12 * time.Hour)}
	res, _ = heat.Sum(heat.Pasteurise, half, []float64{57, 57})
	if !res.Reached.Equal(start.Add(6 * time.Hour)) {
		t.Errorf("one long interval: %v", res.Reached)
	}
}

func TestShortOfTheTargetIsNotMet(t *testing.T) {
	temps := []float64{50, 55, 57.5, 56, 50}
	res, err := heat.Sum(heat.Pasteurise, hourly(temps...), temps)
	if err != nil {
		t.Fatal(err)
	}
	if res.Met() || res.Equivalent > 3 {
		t.Errorf("a brief touch of 57.5 should not pasteurise: %+v", res)
	}
	near(t, res.Peak, 57.5, 0, "peak")
	if !res.PeakAt.Equal(start.Add(2 * time.Hour)) {
		t.Errorf("peak at %v", res.PeakAt)
	}
	// 55 to 57.5 crosses 57 four fifths of the way; 57.5 to 56 crosses a third of the way
	near(t, res.Above, 0.2+1.0/3, 1e-9, "hours above by interpolation")
	near(t, res.Longest, 0.2+1.0/3, 1e-9, "one stretch")
}

func TestLongestKeepsTheBestStretch(t *testing.T) {
	temps := []float64{58, 58, 58, 50, 58, 58, 50}
	res, _ := heat.Sum(heat.Pasteurise, hourly(temps...), temps)
	// 2 h plus the 1/8 h before the drop, then from 7/8 of the way back up
	near(t, res.Longest, 2+1.0/8, 1e-9, "longest")
	near(t, res.Above, 2+1.0/8+1.0/8+1+1.0/8, 1e-9, "all above")
}

func TestMissingReadingsBreakTheirIntervals(t *testing.T) {
	temps := []float64{60, 60, math.NaN(), 60, 60}
	res, err := heat.Sum(heat.Pasteurise, hourly(temps...), temps)
	if err != nil {
		t.Fatal(err)
	}
	near(t, res.Gaps, 2, 1e-12, "gaps")
	near(t, res.Equivalent, 6, 1e-9, "only the read hours count")
	near(t, res.Longest, 1, 1e-12, "the gap breaks the stretch")
	gone := []float64{math.NaN(), math.NaN()}
	if _, err := heat.Sum(heat.Pasteurise, hourly(gone...), gone); err == nil || !strings.Contains(err.Error(), "every reading") {
		t.Errorf("all missing: %v", err)
	}
}

func TestSterilisingF0(t *testing.T) {
	// thirty minutes at 121.1 C is an F0 of thirty minutes
	times := []time.Time{start, start.Add(30 * time.Minute)}
	res, err := heat.Sum(heat.Sterilise, times, []float64{121.1, 121.1})
	if err != nil {
		t.Fatal(err)
	}
	near(t, res.Equivalent*60, 30, 1e-9, "F0 in minutes")
	near(t, heat.Sterilise.Rate(111.1), 0.1, 1e-12, "ten degrees under is a tenth")
	near(t, heat.CookOut.Rate(70), 1, 1e-12, "cook-out reference")
}

func TestWithinCountsHeldHours(t *testing.T) {
	temps := []float64{44, 46, 48, 50, 51, 47}
	near(t, heat.Within(hourly(temps...), temps, 45, 50), 3, 1e-12, "hours within")
	withGap := []float64{46, 46, math.NaN(), 46}
	near(t, heat.Within(hourly(withGap...), withGap, 45, 50), 1, 1e-12, "a missing reading breaks the intervals either side")
}

func TestBadRulesAndInputsAreRefused(t *testing.T) {
	bad := []heat.Rule{
		{Ref: 57, Z: 0, Target: 6},
		{Ref: 57, Z: math.Inf(1), Target: 6},
		{Ref: 57, Z: 6, Target: 0},
		{Ref: 57, Z: 6, Target: 6, Floor: 60},
		{Ref: math.NaN(), Z: 6, Target: 6},
	}
	for _, r := range bad {
		if _, err := heat.Sum(r, hourly(1, 2), []float64{1, 2}); err == nil {
			t.Errorf("%+v should be refused", r)
		}
	}
	if _, err := heat.Sum(heat.Pasteurise, hourly(1, 2), []float64{1}); err == nil {
		t.Error("unpaired readings should be refused")
	}
	if _, err := heat.Sum(heat.Pasteurise, hourly(1), []float64{1}); err == nil {
		t.Error("one reading cannot be summed")
	}
	back := []time.Time{start, start}
	if _, err := heat.Sum(heat.Pasteurise, back, []float64{58, 58}); err == nil {
		t.Error("readings out of order should be refused")
	}
}
