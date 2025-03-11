package room_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/room"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.6g, want %.6g", what, got, want)
	}
}

// a Dutch room: two rows of six tiers, beds 1.4 m wide and 20 m long
func dutch() room.Room {
	return room.Room{Name: "Room 4", Length: 22, Width: 5.4, Height: 4.6, Rows: 2, Tiers: 6,
		BedWidth: 1.4, BedLength: 20, Floor: 0.3, Gap: 0.62}
}

func TestADutchRoom(t *testing.T) {
	r := dutch()
	if err := r.Check(); err != nil {
		t.Fatal(err)
	}
	near(t, r.BedArea(), 336, 1e-9, "bed area")
	near(t, r.Volume(), 22*5.4*4.6, 1e-9, "volume")
	near(t, r.RackHeight(), 0.3+5*0.62, 1e-12, "rack height")
	near(t, r.Aisle(), (5.4-2.8)/3, 1e-12, "aisle")
	f, err := r.Filled(95, 450)
	if err != nil {
		t.Fatal(err)
	}
	near(t, f.Compost, 31920, 1e-9, "compost")
	near(t, f.Depth, 95.0/450, 1e-12, "depth")
	near(t, f.VolumePerTonne, 546.48/31.92, 1e-9, "air a tonne")
	near(t, f.Gap(r), 0.62-95.0/450, 1e-12, "space over the compost")
	if got := r.Findings(f); len(got) != 0 {
		t.Errorf("a sound room: %v", got)
	}
}

func TestFindingsNameEachShortfall(t *testing.T) {
	r := dutch()
	r.Width, r.Rows = 5.0, 3
	r.Height = 2.6
	r.Gap = 0.38
	f, err := r.Filled(120, 400)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(r.Findings(f), "; ")
	for _, want := range []string{
		"aisles of 0.20 m are narrower than the 0.70 m",
		"under the ceiling, short of the 0.60 m",
		"tiers 0.38 m apart leave no room to pick",
		"compost 300 mm deep leaves 80 mm over it",
		"cubic metres of air a tonne is under the 5",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q: %s", want, got)
		}
	}
}

func TestCheckRefusesARoomThatCannotBeBuilt(t *testing.T) {
	bad := []func(*room.Room){
		func(r *room.Room) { r.Length = 0 },
		func(r *room.Room) { r.Height = math.NaN() },
		func(r *room.Room) { r.BedWidth = math.Inf(1) },
		func(r *room.Room) { r.Floor = -0.1 },
		func(r *room.Room) { r.Rows = 0 },
		func(r *room.Room) { r.Tiers = 20 },
		func(r *room.Room) { r.BedLength = 30 },
		func(r *room.Room) { r.Rows = 4 },
		func(r *room.Room) { r.Gap = 1 },
	}
	for i, change := range bad {
		r := dutch()
		change(&r)
		if err := r.Check(); err == nil {
			t.Errorf("case %d should be refused: %+v", i, r)
		}
	}
}

func TestFilledRefusesImpossibleRates(t *testing.T) {
	r := dutch()
	for _, c := range [][2]float64{{0, 450}, {400, 450}, {95, 50}, {95, 2000}, {math.NaN(), 450}} {
		if _, err := r.Filled(c[0], c[1]); err == nil {
			t.Errorf("%v should be refused", c)
		}
	}
}
