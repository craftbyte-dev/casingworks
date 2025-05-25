package plant_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/plant"
)

func TestSizeDuctForARoom(t *testing.T) {
	d, err := plant.SizeDuct(6000.0/3600, 20, 8, 0.025, 12)
	if err != nil {
		t.Fatal(err)
	}
	// 1.667 m3/s at 8 m/s wants 515 mm; the next size made is 560.
	if d.Diameter != 0.56 || d.OverSized {
		t.Errorf("diameter %v", d.Diameter)
	}
	section := math.Pi * 0.56 * 0.56 / 4
	if math.Abs(d.Velocity-(6000.0/3600)/section) > 1e-12 {
		t.Errorf("velocity %v", d.Velocity)
	}
	hole := math.Pi * 0.025 * 0.025 / 4
	if d.Holes%2 != 0 || float64(d.Holes)*hole*12*plant.Discharge < 6000.0/3600 || float64(d.Holes-2)*hole*12*plant.Discharge >= 6000.0/3600 {
		t.Errorf("%d holes", d.Holes)
	}
	if math.Abs(d.Spacing-20/float64(d.Holes/2)) > 1e-12 || math.Abs(d.Ratio-float64(d.Holes)*hole/section) > 1e-12 || !d.Even {
		t.Errorf("%+v", d)
	}
	want := 1.2*12*12/2 + 0.02*20/0.56*(1.2*d.Velocity*d.Velocity/2)/3
	if math.Abs(d.Pressure-want) > 1e-9 {
		t.Errorf("pressure %v, want %v", d.Pressure, want)
	}
}

func TestBigHolesAtALowJetBlowUnevenly(t *testing.T) {
	d, _ := plant.SizeDuct(6000.0/3600, 20, 8, 0.05, 8)
	if d.Even || d.Ratio <= 1 {
		t.Errorf("%+v", d)
	}
	faster, _ := plant.SizeDuct(6000.0/3600, 20, 8, 0.05, 16)
	if !faster.Even {
		t.Error("a faster jet needs less hole and blows evenly")
	}
}

func TestTooMuchAirForAnyDuct(t *testing.T) {
	d, err := plant.SizeDuct(60000.0/3600, 20, 8, 0.025, 12)
	if err != nil || !d.OverSized || d.Diameter != 1.25 {
		t.Errorf("%+v %v", d, err)
	}
}

func TestSizeDuctRefusals(t *testing.T) {
	for _, c := range [][5]float64{{0, 20, 8, 0.025, 12}, {1, 0, 8, 0.025, 12}, {1, 300, 8, 0.025, 12}, {1, 20, 0, 0.025, 12},
		{1, 20, 50, 0.025, 12}, {1, 20, 8, 0, 12}, {1, 20, 8, 0.5, 12}, {1, 20, 8, 0.025, 0}, {1, 20, 8, 0.025, 60},
		{math.Inf(1), 20, 8, 0.025, 12}} {
		if _, err := plant.SizeDuct(c[0], c[1], c[2], c[3], c[4]); err == nil {
			t.Errorf("sized %v", c)
		}
	}
}
