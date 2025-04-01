package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestForecastAWhiteButtonFill(t *testing.T) {
	r := run("forecast", "--species", "white", "--start", "2025-04-01", "--from", "case run", "--substrate", "32t", "--area", "336m2")
	code(t, r, cli.OK)
	contains(t, r, "flush", "a square metre", "4480 kg", "2987 kg", "1493 kg", "13.3 kg/m2",
		"White button from 32.0 t of substrate: 8960 kg, 280 kg/t.", "That is 26.7 kg/m2 over 336 m2 of bed.",
		"The busiest picking starts 2025-04-17")
}

func TestForecastAGivenYieldAndBlocks(t *testing.T) {
	r := run("forecast", "--species", "white", "--start", "2025-04-01", "--substrate", "32t", "--yield", "330kg/t", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "lb", "short tons")
	lacks(t, r, "square")
	var doc map[string]any
	r = run("forecast", "--json", "--species", "shiitake", "--start", "2025-04-01", "--substrate", "3t", "--area", "40m2")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	fl := doc["flushes"].([]any)
	if len(fl) != 4 || fl[0].(map[string]any)["kg_per_m2"] == nil {
		t.Fatalf("got %v", doc)
	}
	first, second := fl[0].(map[string]any)["kg"].(float64), fl[1].(map[string]any)["kg"].(float64)
	if second >= first {
		t.Errorf("the second flush gives less than the first: %v %v", first, second)
	}
	r = run("forecast", "--json", "--species", "white", "--start", "2025-04-01", "--substrate", "32t")
	decode(t, r, &doc)
	if _, ok := doc["flushes"].([]any)[0].(map[string]any)["kg_per_m2"]; ok {
		t.Error("no area, no crop a square metre")
	}
}

func TestForecastRefusals(t *testing.T) {
	base := []string{"forecast", "--species", "white", "--start", "2025-04-01", "--substrate", "32t"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	refused(t, run("forecast", "--species", "white"), "give the --species, the --start and the --substrate")
	refused(t, run("forecast", "--species", "x", "--start", "2025-04-01", "--substrate", "3t"), "--species")
	refused(t, run("forecast", "--species", "white", "--start", "x", "--substrate", "3t"), "not a date")
	refused(t, run("forecast", "--species", "white", "--start", "2025-04-01", "--substrate", "0t"), "more than zero")
	refused(t, run(with("--pace", "x")...), "--pace")
	refused(t, run(with("--yield", "x")...), "--yield")
	refused(t, run(with("--area", "0m2")...), "more than zero")
	refused(t, run(with("--from", "fruiting")...), "--from")
	refused(t, run(with("--json", "--csv")...), "only one of")
	refused(t, run(with("--units", "x")...), "no unit system")
	refused(t, run(with("room")...), "takes no file")
}
