package svg_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/svg"
)

func TestAGanttDrawsEveryBar(t *testing.T) {
	day := 24 * time.Hour
	g := svg.Gantt{Title: "Rooms & crops", Rows: []svg.Row{
		{Label: "room 1", Bars: []svg.Bar{
			{Label: "case run", Start: start, End: start.Add(8 * day)},
			{Label: "flush 1", Start: start.Add(16 * day), End: start.Add(24 * day), Colour: "#2e8b57"},
		}},
		{Label: "room <2>", Bars: []svg.Bar{{Label: "case run", Start: start.Add(8 * day), End: start.Add(16 * day)}}},
	}}
	doc, err := g.Render()
	if err != nil {
		t.Fatal(err)
	}
	n := wellFormed(t, doc)
	if n["rect"] != 1+3 {
		t.Errorf("a background and three bars: %d", n["rect"])
	}
	for _, want := range []string{"Rooms &amp; crops", "room &lt;2&gt;", "flush 1 Apr 6 to Apr 14", "#2e8b57", "Mar 21"} {
		if !strings.Contains(doc, want) {
			t.Errorf("lacks %q", want)
		}
	}
}

func TestAGanttRefusesNothingAndBackwardBars(t *testing.T) {
	if _, err := (svg.Gantt{Rows: []svg.Row{{Label: "empty"}}}).Render(); err == nil {
		t.Error("no bars")
	}
	back := svg.Gantt{Rows: []svg.Row{{Bars: []svg.Bar{{Label: "x", Start: start.Add(time.Hour), End: start}}}}}
	if _, err := back.Render(); err == nil {
		t.Error("a bar that ends before it starts")
	}
	instant := svg.Gantt{Rows: []svg.Row{{Bars: []svg.Bar{{Label: "x", Start: start, End: start}}}}}
	doc, err := instant.Render()
	if err != nil {
		t.Fatal(err)
	}
	wellFormed(t, doc)
}
