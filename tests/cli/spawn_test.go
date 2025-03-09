package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestSpawnAFillOfCompost(t *testing.T) {
	r := run("spawn", "--species", "white", "--fill", "24t", "--rate", "0.6%", "--bed", "24C", "--price", "3.10")
	code(t, r, cli.OK)
	contains(t, r, "fill", "24.00 t", "spawn rate", "0.60%", "144.0 kg", "15 of 10.0 kg", "465.00",
		"24.0 C", "days", "White button runs fastest at 25 C; at 24.0 C it runs at 96% of that.")
}

func TestSpawnTakesTheUsualRateAndBest(t *testing.T) {
	var doc map[string]any
	r := run("spawn", "--json", "--species", "shiitake", "--fill", "3t")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["rate"].(float64) != 0.04 || doc["days"].(float64) != 60 || doc["speed"].(float64) != 1 || doc["bags"].(float64) != 12 {
		t.Errorf("got %v", doc)
	}
	r = run("spawn", "--species", "oyster", "--fill", "2000lb", "--units", "us", "--bag", "5lb")
	code(t, r, cli.OK)
	contains(t, r, "100.0 lb", "20 of 5.0 lb", "78.8 F")
	lacks(t, r, "cost")
}

func TestSpawnFindings(t *testing.T) {
	r := run("spawn", "--species", "white", "--fill", "24t", "--rate", "2%", "--bed", "19C")
	code(t, r, cli.Findings)
	contains(t, r, "Check: a rate of 2.00% is outside the 0.5% to 1.0% White button is spawned at",
		"Check: at 19.0 C the mycelium runs at 21% of its best")
}

func TestSpawnRefusals(t *testing.T) {
	refused(t, run("spawn", "--species", "white"), "give the --species and the --fill")
	refused(t, run("spawn", "--species", "truffle", "--fill", "1t"), "--species")
	refused(t, run("spawn", "--species", "white", "--fill", "0t"), "more than zero")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--rate", "x"), "--rate")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--rate", "0%"), "not a share")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--bed", "x"), "--bed")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--bed", "50C"), "does not run")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--bag", "0kg"), "more than zero")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--price", "cheap"), "not a number")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--price", "-2"), "less than nothing")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--csv", "--json"), "only one of")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "--units", "x"), "no unit system")
	refused(t, run("spawn", "--species", "white", "--fill", "1t", "room"), "takes no file")
}
