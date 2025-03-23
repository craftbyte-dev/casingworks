package svg_test

import (
	"encoding/xml"
	"io"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/svg"
)

var start = time.Date(2025, 3, 21, 0, 0, 0, 0, time.UTC)

func hours(n int) []time.Time {
	out := make([]time.Time, n)
	for i := range out {
		out[i] = start.Add(time.Duration(i) * time.Hour)
	}
	return out
}

// wellFormed parses a drawing as XML and counts its elements by name.
func wellFormed(t *testing.T, doc string) map[string]int {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(doc))
	count := map[string]int{}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return count
		}
		if err != nil {
			t.Fatalf("not well formed: %v\n%s", err, doc)
		}
		if s, ok := tok.(xml.StartElement); ok {
			count[s.Name.Local]++
		}
	}
}

func TestAChartDrawsEachPanelAndLine(t *testing.T) {
	c := svg.Chart{Title: "Room 4 <cropping> & air", Panels: []svg.Panel{
		{Label: "air C", Low: 16, High: 18, Lines: []svg.Line{
			{Name: "air", Times: hours(4), Values: []float64{17, 17.2, math.NaN(), 16.8}},
			{Name: "compost", Times: hours(4), Values: []float64{19, 19.1, 19.2, 19}, Colour: "#b5651d"},
		}},
		{Label: "co2 ppm", High: 1500, Lines: []svg.Line{{Name: "co2", Times: hours(4), Values: []float64{900, 1100, 1300, 1000}}}},
	}}
	doc, err := c.Render()
	if err != nil {
		t.Fatal(err)
	}
	n := wellFormed(t, doc)
	// the missing air reading breaks its line in two
	if n["polyline"] != 4 {
		t.Errorf("%d polylines", n["polyline"])
	}
	if n["rect"] != 1+2+2 {
		t.Errorf("a background, two frames and two bands: %d rects", n["rect"])
	}
	for _, want := range []string{"Room 4 &lt;cropping&gt; &amp; air", "#b5651d", "Mar 21 00:00", "<title>compost</title>"} {
		if !strings.Contains(doc, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if strings.Contains(doc, "NaN") {
		t.Error("a NaN reached the drawing")
	}
}

func TestAFlatLineAndASingleReadingStillDraw(t *testing.T) {
	flat := svg.Chart{Panels: []svg.Panel{{Lines: []svg.Line{{Times: hours(3), Values: []float64{5, 5, 5}}}}}}
	doc, err := flat.Render()
	if err != nil {
		t.Fatal(err)
	}
	wellFormed(t, doc)
	one := svg.Chart{Panels: []svg.Panel{{Lines: []svg.Line{{Times: hours(1), Values: []float64{0}}}}}}
	if doc, err = one.Render(); err != nil || strings.Contains(doc, "NaN") {
		t.Errorf("one reading: %v", err)
	}
}

func TestTicksSuitTheSpan(t *testing.T) {
	week := svg.Chart{Panels: []svg.Panel{{Lines: []svg.Line{{Times: []time.Time{start, start.Add(7 * 24 * time.Hour)}, Values: []float64{1, 2}}}}}}
	doc, _ := week.Render()
	if strings.Count(doc, "text-anchor=\"middle\"") > 7 || !strings.Contains(doc, "Mar 23 00:00") {
		t.Errorf("a week is ticked every two days:\n%s", doc)
	}
	year := svg.Chart{Panels: []svg.Panel{{Lines: []svg.Line{{Times: []time.Time{start, start.Add(400 * 24 * time.Hour)}, Values: []float64{1, 2}}}}}}
	doc, _ = year.Render()
	wellFormed(t, doc)
}

func TestAChartWithNothingToDrawIsRefused(t *testing.T) {
	if _, err := (svg.Chart{}).Render(); err == nil {
		t.Error("no panels")
	}
	empty := svg.Chart{Panels: []svg.Panel{{Lines: []svg.Line{{Times: hours(2), Values: []float64{math.NaN(), math.NaN()}}}}}}
	if _, err := empty.Render(); err == nil {
		t.Error("no readings")
	}
	short := svg.Chart{Panels: []svg.Panel{{Lines: []svg.Line{{Times: hours(1), Values: []float64{1, 2, 3}}}}}}
	doc, err := short.Render()
	if err != nil {
		t.Fatal(err)
	}
	wellFormed(t, doc)
}
