package crop_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
)

var spawned = time.Date(2025, 4, 1, 8, 0, 0, 0, time.UTC)

func find(t *testing.T, name string) species.Species {
	t.Helper()
	s, err := species.Find(name)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAWhiteButtonCrop(t *testing.T) {
	c, err := crop.Plan(find(t, "white"), "", spawned, crop.Usual)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(c.Steps))
	for i, s := range c.Steps {
		names[i] = s.Name
	}
	want := "spawn run, case run, pinning, flush 1, flush 2, flush 3, cook-out, empty and wash"
	if got := strings.Join(names, ", "); got != want {
		t.Fatalf("steps: %s", got)
	}
	// 15.5 + 8 + 8.5 + 24.5 days of crop, then two of turnaround
	if c.Days() != 58.5 {
		t.Errorf("days: %v", c.Days())
	}
	f := c.Flushes()
	if len(f) != 3 || f[0].Flush != 1 || math.Abs(f[0].Days()-24.5/3) > 1e-6 {
		t.Errorf("flushes: %+v", f)
	}
	if !c.Steps[1].Start.Equal(spawned.Add(372 * time.Hour)) {
		t.Errorf("the case run starts 15.5 days in: %v", c.Steps[1].Start)
	}
	for i := 1; i < len(c.Steps); i++ {
		if !c.Steps[i].Start.Equal(c.Steps[i-1].End) {
			t.Errorf("a gap before %s", c.Steps[i].Name)
		}
	}
}

func TestPhaseThreeCompostStartsAtTheCaseRun(t *testing.T) {
	full, _ := crop.Plan(find(t, "white"), "", spawned, crop.Quick)
	cased, err := crop.Plan(find(t, "white"), "case run", spawned, crop.Quick)
	if err != nil {
		t.Fatal(err)
	}
	if cased.Steps[0].Name != "case run" || full.Days()-cased.Days() != 14 {
		t.Errorf("filled spawn-run compost saves the 14 day run: %v against %v", cased.Days(), full.Days())
	}
	if _, err := crop.Plan(find(t, "white"), "fruiting", spawned, crop.Usual); err == nil {
		t.Error("a stage the species lacks is refused")
	}
}

func TestBlocksRestBetweenFlushes(t *testing.T) {
	c, err := crop.Plan(find(t, "shiitake"), "", spawned, crop.Steady)
	if err != nil {
		t.Fatal(err)
	}
	f := c.Flushes()
	if len(f) != 4 {
		t.Fatalf("shiitake flushes four times: %d", len(f))
	}
	gap := f[1].Start.Sub(f[0].Start).Hours() / 24
	if gap != 18 {
		t.Errorf("flushes 18 days apart: %v", gap)
	}
	if last := c.Steps[len(c.Steps)-1]; last.Name != "clear and clean" || last.Days() != 2 {
		t.Errorf("the last step: %+v", last)
	}
	low, high := find(t, "shiitake").CycleDays()
	if c.Days() != high+2 || low >= high {
		t.Errorf("a steady crop runs the long span plus the cleaning: %v", c.Days())
	}
	one, _ := crop.Plan(find(t, "king"), "", spawned, crop.Quick)
	if len(one.Flushes()) != 1 {
		t.Errorf("king oyster flushes once: %+v", one.Flushes())
	}
}

func TestPaces(t *testing.T) {
	for name, want := range map[string]crop.Pace{"quick": crop.Quick, "SHORT": crop.Quick, "": crop.Usual, "long": crop.Steady} {
		got, err := crop.PaceNamed(name)
		if err != nil || got != want {
			t.Errorf("%q: %v %v", name, got, err)
		}
	}
	if _, err := crop.PaceNamed("frantic"); err == nil {
		t.Error("an unknown pace is refused")
	}
	for _, p := range []crop.Pace{-0.1, 1.5, crop.Pace(math.NaN())} {
		if _, err := crop.Plan(find(t, "white"), "", spawned, p); err == nil {
			t.Errorf("a pace of %v is refused", p)
		}
	}
}
