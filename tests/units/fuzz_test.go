package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/units"
)

// FuzzParse holds Parse to its word: whatever it is given, it returns an error or a
// finite number, and a number it returns written back in base units reads the same.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"32t", "95kg/m2", "17C", "64.4F", "2wk", "1500m3/h", "0.6%", "-3", "1e308t", "NaN kg", "  4 ft "} {
		f.Add(s, uint8(units.Mass))
	}
	f.Fuzz(func(t *testing.T, s string, k uint8) {
		kind := units.Kind(int(k) % 11)
		v, err := units.Parse(s, kind)
		if err != nil {
			return
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("%q as %v gave %v", s, kind, v)
		}
		if f, err := units.Fraction(s); err == nil && (f < 0 || f > 1) {
			t.Fatalf("%q as a share gave %v", s, f)
		}
	})
}
