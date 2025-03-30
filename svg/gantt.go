package svg

import (
	"fmt"
	"html"
	"strings"
	"time"
)

// Bar is a stretch of time on a row.
type Bar struct {
	Label      string
	Start, End time.Time
	Colour     string
}

// Row is a labelled line of bars, a room's crops.
type Row struct {
	Label string
	Bars  []Bar
}

// Gantt is rows of bars over one time axis.
type Gantt struct {
	Title string
	Rows  []Row
}

const rowHeight = 26

// Render draws the chart, or says why it cannot.
func (g Gantt) Render() (string, error) {
	var start, end time.Time
	seen := false
	for _, r := range g.Rows {
		for _, b := range r.Bars {
			if b.End.Before(b.Start) {
				return "", fmt.Errorf("the bar %q ends before it starts", b.Label)
			}
			if !seen || b.Start.Before(start) {
				start = b.Start
			}
			if !seen || b.End.After(end) {
				end = b.End
			}
			seen = true
		}
	}
	if !seen {
		return "", fmt.Errorf("the chart has no bars to draw")
	}
	if !end.After(start) {
		end = start.Add(time.Hour)
	}
	height := top + len(g.Rows)*rowHeight + bottom
	x := func(t time.Time) float64 {
		return left + float64(t.Sub(start))/float64(end.Sub(start))*float64(Width-left-right)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="sans-serif" font-size="12">`+"\n",
		Width, height, Width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="white"/>`+"\n", Width, height)
	fmt.Fprintf(&b, `<text x="%d" y="24" font-size="16">%s</text>`+"\n", left, html.EscapeString(g.Title))
	for i, r := range g.Rows {
		y := float64(top + i*rowHeight)
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" text-anchor="end">%s</text>`+"\n", left-6, y+rowHeight/2+4, html.EscapeString(r.Label))
		for _, bar := range r.Bars {
			w := x(bar.End) - x(bar.Start)
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%d" fill="%s" stroke="white"><title>%s</title></rect>`+"\n",
				x(bar.Start), y+3, w, rowHeight-6, colour(bar.Colour), html.EscapeString(bar.Label+" "+bar.Start.Format("Jan 2")+" to "+bar.End.Format("Jan 2")))
		}
	}
	axisY := float64(height - bottom + 18)
	for _, t := range ticks(start, end) {
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%.1f" stroke="#ddd"/>`+"\n", x(t), top, x(t), axisY-14)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle">%s</text>`+"\n", x(t), axisY, t.Format("Jan 2"))
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}
