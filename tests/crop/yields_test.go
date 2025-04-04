package crop_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/crop"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestAssessAFinishedCrop(t *testing.T) {
	white := find(t, "white")
	y, err := crop.Assess(white, 32000, 0.32, []float64{4600, 3100, 1500})
	if err != nil {
		t.Fatal(err)
	}
	near(t, y.Picked, 9200, 1e-9, "picked")
	near(t, y.Efficiency, 9200/(32000*0.32), 1e-12, "efficiency")
	near(t, y.PerTonne, 287.5, 1e-9, "a tonne")
	near(t, y.Projected, 9200, 1e-9, "a finished crop projects to itself")
	if !y.Done(white) {
		t.Error("three flushes of three is done")
	}
}

func TestAssessProjectsFromTheFirstFlushes(t *testing.T) {
	white := find(t, "white")
	y, err := crop.Assess(white, 32000, 0.32, []float64{4600})
	if err != nil {
		t.Fatal(err)
	}
	// the first flush is half the crop
	near(t, y.Projected, 9200, 1e-9, "projected")
	near(t, y.ProjectedEfficiency, 9200/10240.0, 1e-12, "projected efficiency")
	if y.Done(white) {
		t.Error("one flush of three is not done")
	}
	two, _ := crop.Assess(white, 32000, 0.32, []float64{4600, 3000})
	near(t, two.Projected, 7600/(5.0/6), 1e-9, "two flushes in")
}

func TestAssessRefusals(t *testing.T) {
	white := find(t, "white")
	cases := []struct {
		wet, dry float64
		picks    []float64
	}{
		{0, 0.32, []float64{1}}, {math.Inf(1), 0.32, []float64{1}}, {1000, 0, []float64{1}}, {1000, 1, []float64{1}},
		{1000, 0.32, nil}, {1000, 0.32, []float64{1, 1, 1, 1}}, {1000, 0.32, []float64{-1}}, {1000, 0.32, []float64{math.NaN()}},
	}
	for i, c := range cases {
		if _, err := crop.Assess(white, c.wet, c.dry, c.picks); err == nil {
			t.Errorf("case %d should be refused", i)
		}
	}
}
