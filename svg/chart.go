// Package svg draws the farm's charts as SVG: plain text that opens in any browser and
// prints cleanly, with no fonts or scripts to fetch.
package svg

import (
	"fmt"
	"html"
	"math"
	"strings"
	"time"
)

// Line is one series drawn through time. A NaN value breaks the line.
type Line struct {
	Name   string
	Times  []time.Time
	Values []float64
	Colour string
}

// Panel is one strip of the chart with its own scale.
type Panel struct {
	Label string
	Lines []Line
	// Low and High shade the band the series should keep to; equal means no band.
	Low, High float64
}

// Chart is panels stacked over one time axis.
type Chart struct {
	Title  string
	Panels []Panel
}

// Sizes of the drawing, in pixels.
const (
	Width       = 900
	panelHeight = 160
	left        = 70
	right       = 20
	top         = 40
	gap         = 30
	bottom      = 40
)

// Render draws a chart, or says why it cannot.
func (c Chart) Render() (string, error) {
	if len(c.Panels) == 0 {
		return "", fmt.Errorf("a chart needs a panel")
	}
	start, end, ok := span(c.Panels)
	if !ok {
		return "", fmt.Errorf("the chart has no readings to draw")
	}
	if !end.After(start) {
		end = start.Add(time.Hour)
	}
	height := top + len(c.Panels)*(panelHeight+gap) + bottom - gap
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="sans-serif" font-size="12">`+"\n",
		Width, height, Width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="white"/>`+"\n", Width, height)
	fmt.Fprintf(&b, `<text x="%d" y="24" font-size="16">%s</text>`+"\n", left, html.EscapeString(c.Title))
	x := func(t time.Time) float64 {
		return left + float64(t.Sub(start))/float64(end.Sub(start))*float64(Width-left-right)
	}
	for i, p := range c.Panels {
		y0 := float64(top + i*(panelHeight+gap))
		lo, hi := scale(p)
		y := func(v float64) float64 { return y0 + panelHeight - (v-lo)/(hi-lo)*panelHeight }
		fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="%d" height="%d" fill="none" stroke="#999"/>`+"\n", left, y0, Width-left-right, panelHeight)
		if p.High > p.Low {
			top, bot := y(math.Min(p.High, hi)), y(math.Max(p.Low, lo))
			if bot > top {
				fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="%d" height="%.1f" fill="#dff0d8"/>`+"\n", left, top, Width-left-right, bot-top)
			}
		}
		for _, v := range []float64{lo, (lo + hi) / 2, hi} {
			fmt.Fprintf(&b, `<text x="%d" y="%.1f" text-anchor="end">%s</text>`+"\n", left-6, y(v)+4, tick(v, hi-lo))
		}
		fmt.Fprintf(&b, `<text x="%d" y="%.1f">%s</text>`+"\n", left+6, y0+14, html.EscapeString(p.Label))
		for _, l := range p.Lines {
			for _, run := range runs(l) {
				pts := make([]string, len(run))
				for k, j := range run {
					pts[k] = fmt.Sprintf("%.1f,%.1f", x(l.Times[j]), y(l.Values[j]))
				}
				fmt.Fprintf(&b, `<polyline fill="none" stroke="%s" stroke-width="1.5" points="%s"><title>%s</title></polyline>`+"\n",
					colour(l.Colour), strings.Join(pts, " "), html.EscapeString(l.Name))
			}
		}
	}
	axisY := float64(height - bottom + 18)
	for _, t := range ticks(start, end) {
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle">%s</text>`+"\n", x(t), axisY, t.Format("Jan 2 15:04"))
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}

func colour(c string) string {
	if c == "" {
		return "#1f5f8b"
	}
	return html.EscapeString(c)
}

// span is the first and last time any line was read.
func span(panels []Panel) (start, end time.Time, ok bool) {
	for _, p := range panels {
		for _, l := range p.Lines {
			for i, v := range l.Values {
				if math.IsNaN(v) || i >= len(l.Times) {
					continue
				}
				t := l.Times[i]
				if !ok || t.Before(start) {
					start = t
				}
				if !ok || t.After(end) {
					end = t
				}
				ok = true
			}
		}
	}
	return start, end, ok
}

// scale is a panel's range: its readings and its band with a little room above and below.
func scale(p Panel) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, l := range p.Lines {
		for _, v := range l.Values {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	if p.High > p.Low {
		lo, hi = math.Min(lo, p.Low), math.Max(hi, p.High)
	}
	if math.IsInf(lo, 1) {
		return 0, 1
	}
	pad := (hi - lo) * 0.08
	if pad == 0 {
		pad = math.Max(math.Abs(hi)*0.05, 1)
	}
	return lo - pad, hi + pad
}

// runs splits a line's points at its missing readings.
func runs(l Line) [][]int {
	var out [][]int
	var cur []int
	for i, v := range l.Values {
		if i >= len(l.Times) || math.IsNaN(v) || math.IsInf(v, 0) {
			if len(cur) > 0 {
				out = append(out, cur)
			}
			cur = nil
			continue
		}
		cur = append(cur, i)
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

func tick(v, rng float64) string {
	switch {
	case rng >= 100:
		return fmt.Sprintf("%.0f", v)
	case rng >= 5:
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

// ticks are up to seven evenly spaced times along the axis, at whole hours or days.
func ticks(start, end time.Time) []time.Time {
	steps := []time.Duration{time.Hour, 2 * time.Hour, 3 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour,
		48 * time.Hour, 7 * 24 * time.Hour, 14 * 24 * time.Hour, 28 * 24 * time.Hour}
	step := steps[len(steps)-1]
	for _, s := range steps {
		if end.Sub(start)/s <= 6 {
			step = s
			break
		}
	}
	var out []time.Time
	for t := start.Truncate(step); !t.After(end); t = t.Add(step) {
		if !t.Before(start) {
			out = append(out, t)
		}
	}
	return out
}
