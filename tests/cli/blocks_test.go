package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestBlocksMakesUpABatch(t *testing.T) {
	r := run("blocks", "--species", "shiitake", "--bags", "1200", "--wet", "2.5kg", "--supplement", "18%")
	code(t, r, cli.OK)
	contains(t, r, "kiln-dried hardwood sawdust", "0.956 kg", "1.15 t", "wheat bran", "0.217 kg", "water",
		"1200 Shiitake blocks of 2.50 kg at 57.5% moisture, 18.0% wheat bran in the dry matter.",
		"the batch should crop 0.96 t to 1.27 t over 4 flushes.")
}

func TestBlocksTakeTheBandsMiddleAndOtherMaterials(t *testing.T) {
	r := run("blocks", "--species", "king", "--base", "soyhulls", "--with", "millet", "--gypsum", "0%", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "soybean hulls", "millet", "lb", "62.5% moisture, 22.5% millet", "one flush")
	lacks(t, r, "gypsum")
}

func TestBlocksOutOfBandIsAFinding(t *testing.T) {
	r := run("blocks", "--species", "oyster", "--moisture", "70%", "--supplement", "25%")
	code(t, r, cli.Findings)
	contains(t, r, "Check: a supplement of 25% is outside the 5% to 20% Oyster takes",
		"Check: a moisture of 70% is outside the 60% to 65%")
}

func TestBlocksJSONAndCSV(t *testing.T) {
	var doc map[string]any
	r := run("blocks", "--json", "--species", "lionsmane", "--bags", "10")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	each := doc["each_kg"].(map[string]any)
	if doc["bags"].(float64) != 10 || each["hardwood"] == nil || each["water"] == nil || len(doc["crop_kg"].([]any)) != 2 {
		t.Errorf("got %v", doc)
	}
	r = run("blocks", "--csv", "--species", "lionsmane")
	code(t, r, cli.OK)
	contains(t, r, "material,a block,the batch\n")
}

func TestBlocksRefusals(t *testing.T) {
	refused(t, run("blocks"), "give the --species")
	refused(t, run("blocks", "--species", "truffle"), "--species")
	refused(t, run("blocks", "--species", "white"), "grows on compost")
	refused(t, run("blocks", "--species", "oyster", "--bags", "0"), "not a batch")
	refused(t, run("blocks", "--species", "oyster", "--wet", "0kg"), "more than zero")
	refused(t, run("blocks", "--species", "oyster", "--wet", "40kg"), "not one a bag holds")
	refused(t, run("blocks", "--species", "oyster", "--moisture", "x"), "--moisture")
	refused(t, run("blocks", "--species", "oyster", "--supplement", "x"), "--supplement")
	refused(t, run("blocks", "--species", "oyster", "--gypsum", "x"), "--gypsum")
	refused(t, run("blocks", "--species", "oyster", "--base", "peat"), "--base")
	refused(t, run("blocks", "--species", "oyster", "--with", "peat"), "--with")
	refused(t, run("blocks", "--species", "oyster", "--base", "oak", "--moisture", "30%"), "already wetter")
	refused(t, run("blocks", "--species", "oyster", "--json", "--csv"), "only one of")
	refused(t, run("blocks", "--species", "oyster", "--units", "x"), "no unit system")
	refused(t, run("blocks", "--species", "oyster", "extra"), "takes no file")
}

func TestSteriliseSumsTheCore(t *testing.T) {
	r := run("sterilise", examples+"autoclave-run.csv")
	code(t, r, cli.OK)
	contains(t, r, "6.0 h at the block core", "Peak 120.9 C; 0 min at or above 121.1 C.",
		"F0 80.5 min against a target of 60 min, reached at 2025-03-06 11:20.")
	r = run("sterilise", "--target", "2h", examples+"autoclave-run.csv")
	code(t, r, cli.Findings)
	contains(t, r, "not reached", "Check: an F0 of 80.5 min at the block core is short of 120 min")
}

func TestSteriliseByTheChamberAndJSON(t *testing.T) {
	r := run("sterilise", "--series", "air", "--units", "us", examples+"autoclave-run.csv")
	code(t, r, cli.OK)
	contains(t, r, "at the chamber", "251.2 F", "181 min at or above 250.0 F", "F0 205.5 min")
	var doc map[string]any
	r = run("sterilise", "--json", examples+"autoclave-run.csv")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["f0_min"].(float64) != 80.5 || doc["met"] != true || doc["reached_at"] != "2025-03-06 11:20" {
		t.Errorf("got %v", doc)
	}
	gap := writeTemp(t, "gap.csv", "time,bed\n2025-03-06 08:00,121.1\n2025-03-06 08:30,\n2025-03-06 09:00,121.1\n2025-03-06 10:00,121.1\n")
	r = run("sterilise", "--json", gap)
	code(t, r, cli.Findings)
	decode(t, r, &doc)
	if doc["met"] != true || len(doc["findings"].([]any)) != 1 {
		t.Errorf("a gap: %v", doc)
	}
	var short map[string]any
	r = run("sterilise", "--json", "--target", "2h", gap)
	decode(t, r, &short)
	if _, ok := short["reached_at"]; ok || short["met"] != false {
		t.Errorf("not met has no reached_at: %v", short)
	}
}

func TestSteriliseRefusals(t *testing.T) {
	log := examples + "autoclave-run.csv"
	refused(t, run("sterilise"), "give one autoclave log")
	refused(t, run("sterilise", "--markdown", log), "use --json")
	refused(t, run("sterilise", "--target", "0min", log), "more than zero")
	refused(t, run("sterilise", "--series", "co2", log), "neither bed nor air")
	refused(t, run("sterilise", "--json", "--csv", log), "only one of")
	refused(t, run("sterilise", "--units", "x", log), "no unit system")
	if r := run("sterilise", "nothing.csv"); r.code != cli.Failed {
		t.Errorf("a missing file: %d", r.code)
	}
	one := writeTemp(t, "one.csv", "time,bed\n2025-03-06 08:00,121\n")
	if r := run("sterilise", one); r.code != cli.Failed {
		t.Errorf("one reading: %d", r.code)
	}
}
