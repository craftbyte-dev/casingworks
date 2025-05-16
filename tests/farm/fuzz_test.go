package farm_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/farm"
)

// FuzzRead reads any text as a record. What it reads must check and advise without a
// panic, and a record written out must read back to the same file.
func FuzzRead(f *testing.F) {
	f.Add(`{"farm": "A", "rooms": [` + room1 + `], "fills": [{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000, "picks_kg": [1, 2], "emptied": "2025-02-20"}]}`)
	f.Add(`{"farm": "", "rooms": [], "fills": [{"room": "1", "filled": "2025-13-40", "substrate_kg": -1}]}`)
	f.Add(`{"farm": "A", "rooms": [{"name": "1"}, {"name": "1"}], "fills": [{"room": "1"}, {"room": "1", "filled": "2025-01-01"}]}`)
	f.Fuzz(func(t *testing.T, text string) {
		rec, err := farm.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		_ = rec.Check()
		_ = rec.Advise(time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC))
		data, err := rec.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		back, err := farm.Read(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("a record written out does not read back: %v\n%s", err, data)
		}
		again, _ := back.Marshal()
		if !bytes.Equal(data, again) {
			t.Fatalf("a round trip changed the record:\n%s\n%s", data, again)
		}
	})
}
