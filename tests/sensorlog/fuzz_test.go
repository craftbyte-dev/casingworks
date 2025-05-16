package sensorlog_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/sensorlog"
)

// FuzzRead holds the log reader to its rules on any text: a log it reads runs forward in
// time, every series has a reading or a gap for every time, and the summaries hold.
func FuzzRead(f *testing.F) {
	f.Add("time,air (C),compost (C),rh (%),co2 (ppm)\n2025-03-21 00:00,16.9,19.06,87.1,1026\n2025-03-21 00:10,17.01,,87.5,1050\n")
	f.Add("time,air (F)\n2025-03-21 00:00,62\n2025-03-21 01:00,63\n")
	f.Add("time,air (C),rh (%)\n2025-05-12 00:00,17,\n2025-05-12 01:00,17,90\n")
	f.Fuzz(func(t *testing.T, text string) {
		l, err := sensorlog.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for i := 1; i < len(l.Times); i++ {
			if !l.Times[i].After(l.Times[i-1]) {
				t.Fatalf("readings out of order at %d", i)
			}
		}
		for name, s := range l.Series {
			if len(s) != len(l.Times) {
				t.Fatalf("%s has %d readings for %d times", name, len(s), len(l.Times))
			}
			sum, err := l.Summarise(name)
			if err != nil {
				continue
			}
			if !(sum.Min <= sum.Mean+1e-9 && sum.Mean <= sum.Max+1e-9) || math.IsNaN(sum.Mean) {
				t.Fatalf("%s summary %+v", name, sum)
			}
		}
	})
}
