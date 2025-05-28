package crop_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/casingworks/crop"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
)

func TestExpectedIsTheMiddleEfficiencyOverTheDryMatter(t *testing.T) {
	for _, k := range species.Keys() {
		sp, _ := species.Find(k)
		want := 1000 * substrate.DryShare(sp) * (sp.EfficiencyLow + sp.EfficiencyHigh) / 2
		if got := crop.Expected(sp, 1000); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %v, want %v", k, got, want)
		}
	}
	white, _ := species.Find("white")
	// 32 t at 32% dry and 87.5% efficiency.
	if got := crop.Expected(white, 32000); math.Abs(got-8960) > 1e-9 {
		t.Errorf("white button %v", got)
	}
	oyster, _ := species.Find("oyster")
	if math.Abs(substrate.DryShare(oyster)-0.375) > 1e-12 || substrate.DryShare(white) != substrate.CompostDry {
		t.Errorf("dry shares %v %v", substrate.DryShare(oyster), substrate.DryShare(white))
	}
}
