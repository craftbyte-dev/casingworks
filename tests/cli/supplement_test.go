package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestSupplementWorksOutAFill(t *testing.T) {
	r := run("supplement", "--compost", "32t", "--meal", "treated-soy", "--rate", "1%", "--price", "0.9", "--sell", "2.4")
	code(t, r, cli.OK)
	contains(t, r, "meal                    320 kg", "nitrogen added          20.7 kg", "2.10% to 2.24% of dry",
		"extra crop              374 kg", "26.5 C (up 1.5 C)", "meal costs              288.00", "898.56",
		"32.0 t of compost at spawning, treated soybean meal at 1.00%.", "brings back 3.12.")
	lacks(t, r, "Check:")
	// Without a rate it takes the most a careful grower adds.
	r = run("supplement", "--compost", "32t", "--meal", "soy", "--at", "casing")
	code(t, r, cli.OK)
	contains(t, r, "soybean meal at 0.40%.", "128 kg")
	lacks(t, r, "meal costs")
}

func TestSupplementFindings(t *testing.T) {
	r := run("supplement", "--compost", "32t", "--meal", "soy", "--rate", "1.2%")
	code(t, r, cli.Findings)
	contains(t, r, "Check: soybean meal at 1.20% is over the 0.60% a careful grower adds at spawning")
	r = run("supplement", "--compost", "32t", "--meal", "cottonseed", "--rate", "0.5%", "--bed", "28.6C")
	code(t, r, cli.Findings)
	contains(t, r, "Check: the compost should reach 30.1 C", "over the 30 C the mycelium stands")
	lacks(t, r, "careful grower")
	r = run("supplement", "--compost", "32t", "--meal", "cottonseed", "--rate", "0.5%", "--bed", "28.5C")
	// Exactly at the limit is not over it.
	code(t, r, cli.OK)
	r = run("supplement", "--compost", "35 short tons", "--meal", "soy", "--units", "us", "--bed", "86F")
	code(t, r, cli.Findings)
	contains(t, r, "F (up", "lb", "over the 86 F the mycelium stands")
}

func TestSupplementJSON(t *testing.T) {
	var doc map[string]any
	r := run("supplement", "--json", "--compost", "32t", "--rate", "1%", "--price", "0.9", "--sell", "2.4")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["meal"] != "treated-soy" || doc["meal_kg"] != 320.0 || doc["extra_crop_kg"] != 374.4 || doc["cost"] != 288.0 ||
		doc["warmest_c"] != 26.5 || len(doc["findings"].([]any)) != 0 {
		t.Errorf("doc %v", doc)
	}
	var list []map[string]any
	r = run("supplement", "--json")
	decode(t, r, &list)
	if len(list) != 5 || list[0]["key"] != "corn-gluten" {
		t.Errorf("list %v", list)
	}
}

func TestSupplementListsTheMeals(t *testing.T) {
	r := run("supplement")
	code(t, r, cli.OK)
	contains(t, r, "treated-soy  treated soybean meal  7.2%      1.2%              1.0%            1.3 kg",
		"The most is over the fresh compost")
}

func TestSupplementRefusals(t *testing.T) {
	refused(t, run("supplement", "--compost", "32t", "--meal", "sawdust"), `--meal: no supplement "sawdust"`)
	refused(t, run("supplement", "--compost", "32t", "--at", "filling"), "spawning or casing")
	refused(t, run("supplement", "--compost", "32t", "--rate", "9%"), "no more than 5%")
	refused(t, run("supplement", "--compost", "32"), "--compost")
	refused(t, run("supplement", "--compost", "32t", "--price", "1"), "give --price and --sell together")
	refused(t, run("supplement", "--compost", "32t", "--price", "x", "--sell", "1"), "--price")
	refused(t, run("supplement", "--compost", "32t", "--price", "1", "--sell", "-2"), "--sell")
	refused(t, run("supplement", "--compost", "32t", "--nitrogen", "x"), "--nitrogen")
	refused(t, run("supplement", "--compost", "32t", "--bed", "25"), "--bed")
	refused(t, run("supplement", "extra.csv"), "")
}
