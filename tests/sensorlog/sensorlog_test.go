package sensorlog_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/sensorlog"
)

func read(t *testing.T, text string) sensorlog.Log {
	t.Helper()
	l, err := sensorlog.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

func TestReadsEachSeriesInItsUnits(t *testing.T) {
	l := read(t, "Time,Air (F),Compost,RH (%),CO2 (%),Fan speed\n"+
		"2025-03-01 10:00,62.6,19.5,88,0.11,40\n"+
		"2025-03-01 11:00,63.5,19.8,87.5%,0.12,45\n")
	if len(l.Times) != 2 || !l.Has(sensorlog.Air) || !l.Has(sensorlog.Bed) || l.Has("fan") {
		t.Fatalf("got %+v", l)
	}
	near(t, l.Series[sensorlog.Air][0], 17, 1e-9, "air in F")
	near(t, l.Series[sensorlog.Bed][1], 19.8, 1e-9, "compost")
	near(t, l.Series[sensorlog.Humidity][1], 0.875, 1e-9, "humidity with a percent sign")
	near(t, l.Series[sensorlog.CO2][0], 1100, 1e-9, "co2 in percent")
	if len(l.Ignored) != 1 || l.Ignored[0] != "Fan speed" {
		t.Errorf("ignored: %v", l.Ignored)
	}
	if l.Span() != time.Hour {
		t.Errorf("span: %v", l.Span())
	}
}

func TestBlankCellsAreMissingAndBlankRowsSkipped(t *testing.T) {
	l := read(t, "timestamp,air,humidity (fraction)\n2025-03-01T10:00:00Z,17,0.9\n,,\n2025-03-01T10:30:00Z,,0.88\n2025-03-01T11:00:00Z,18\n")
	if len(l.Times) != 3 {
		t.Fatalf("%d rows", len(l.Times))
	}
	if !math.IsNaN(l.Series[sensorlog.Air][1]) || !math.IsNaN(l.Series[sensorlog.Humidity][2]) {
		t.Errorf("missing readings should be NaN: %v %v", l.Series[sensorlog.Air], l.Series[sensorlog.Humidity])
	}
	near(t, l.Series[sensorlog.Humidity][1], 0.88, 1e-12, "a fraction")
}

func TestTimeLayouts(t *testing.T) {
	want := time.Date(2025, 3, 1, 14, 0, 0, 0, time.UTC)
	for _, s := range []string{"2025-03-01T14:00:00Z", "2025-03-01T14:00:00", "2025-03-01T14:00", "2025-03-01 14:00:00", "2025-03-01 14:00", "01/03/2025 14:00"} {
		got, err := sensorlog.ParseTime(s)
		if err != nil || !got.Equal(want) {
			t.Errorf("%q: %v %v", s, got, err)
		}
	}
	if _, err := sensorlog.ParseTime("teatime"); err == nil {
		t.Error("a word is no time")
	}
}

func TestSummariseWeighsReadingsByTheirHours(t *testing.T) {
	// 16 C for three hours then 20 C for one: a time-weighted mean of 17, not 18
	l := read(t, "time,air,co2\n2025-03-01 00:00,16,900\n2025-03-01 03:00,20,\n2025-03-01 04:00,18,1100\n")
	s, err := l.Summarise(sensorlog.Air)
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Mean, 17, 1e-9, "mean")
	near(t, s.Min, 16, 0, "min")
	near(t, s.Max, 20, 0, "max")
	c, _ := l.Summarise(sensorlog.CO2)
	near(t, c.Missing, 1.0/3, 1e-12, "missing share")
	near(t, c.Mean, 900, 1e-9, "co2 mean over the hours it was read")
	if _, err := l.Summarise(sensorlog.Humidity); err == nil {
		t.Error("a series the log lacks should be refused")
	}
	one := read(t, "time,air\n2025-03-01 00:00,16\n")
	s, _ = one.Summarise(sensorlog.Air)
	near(t, s.Mean, 16, 0, "a single reading")
	gone := read(t, "time,air,bed\n2025-03-01 00:00,16,\n2025-03-01 01:00,16,\n")
	if _, err := gone.Summarise(sensorlog.Bed); err == nil || !strings.Contains(err.Error(), "every bed reading is missing") {
		t.Errorf("all missing: %v", err)
	}
}

func TestReadRefusesWithTheLine(t *testing.T) {
	cases := map[string]string{
		"":                                      "empty",
		"air,co2\n17,900\n":                     "no time column",
		"time,fan\n2025-03-01 00:00,3\n":        "no air, bed, humidity or co2",
		"time,air\n":                            "no readings",
		"time,air,room\n2025-03-01 00:00,1,2\n": "two columns are air",
		"time,air (K)\n2025-03-01 00:00,1\n":    `air cannot be read in "k"`,
		"time,co2 (mg)\n2025-03-01 00:00,1\n":   `co2 cannot be read in "mg"`,
		"time,rh (pct)\n2025-03-01 00:00,1\n":   `humidity cannot be read in "pct"`,
		"time,air\nnoon,17\n":                   "line 2",
		"time,air\n2025-03-01 01:00,17\n2025-03-01 01:00,17\n": "does not come after",
		"time,air\n2025-03-01 01:00,warm\n":                    "not a temperature a probe reads",
		"time,air\n2025-03-01 01:00,150\n":                     "not a temperature a probe reads",
		"time,rh\n2025-03-01 01:00,104\n":                      "not between 0 and 100",
		"time,rh (fraction)\n2025-03-01 01:00,88\n":            "not between 0 and 1",
		"time,co2\n2025-03-01 01:00,-4\n":                      "not a concentration",
		"air,time\n17\n":                                       "has no time",
		"time,air\n\"2025-03-01 01:00,17\n":                    "line",
	}
	for text, want := range cases {
		_, err := sensorlog.Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", text, err, want)
		}
	}
	if _, err := sensorlog.Read(strings.NewReader("\"time\n")); err == nil {
		t.Error("a broken heading should be refused")
	}
}
