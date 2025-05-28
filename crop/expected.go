package crop

import (
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
)

// Expected is the crop a fill of wet substrate usually gives, kg: the species' middle
// efficiency over the fill's dry matter.
func Expected(sp species.Species, wet float64) float64 {
	return wet * substrate.DryShare(sp) * (sp.EfficiencyLow + sp.EfficiencyHigh) / 2
}
