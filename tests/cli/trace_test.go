package cli_test

import (
	"testing"

	"github.com/craftbyte-dev/casingworks/cli"
)

func TestTraceForward(t *testing.T) {
	r := run("trace", picks, orderBook, "--room", "4", "--day", "2025-04-18", "--record", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "customer     ordered for  grade       from this pick",
		"Wholesale    2025-04-18   closed cup  353.7 kg", "Wholesale    2025-04-19   closed cup  494.3 kg",
		"Room 4 picked 1616 kg on 2025-04-18, flush 1, by 5 pickers.",
		"1493 kg went to 3 customers; 123 kg was thrown out or is still kept.",
		"grew on the fill of 2025-03-17: White button on 32.0 t of substrate, day 33.")
	lacks(t, r, " 0.0 kg", "better grade")
	// Without the record the fill is not named.
	r = run("trace", picks, orderBook, "--room", "4", "--day", "2025-04-18", "--upgrade")
	code(t, r, cli.OK)
	lacks(t, r, "grew on")
}

func TestTraceFindsAPickTheRecordCannotPlace(t *testing.T) {
	r := run("trace", picks, orderBook, "--room", "4", "--day", "2025-05-04", "--record", hollowLane)
	code(t, r, cli.Findings)
	contains(t, r, "Check: the record has no crop in room 4 on 2025-05-04.")
	var doc map[string]any
	r = run("trace", "--json", picks, orderBook, "--room", "4", "--day", "2025-04-18", "--record", hollowLane)
	decode(t, r, &doc)
	fill := doc["fill"].(map[string]any)
	if doc["picked_kg"] != 1616.0 || len(doc["sent"].([]any)) != 9 || fill["filled"] != "2025-03-17" || len(doc["findings"].([]any)) != 0 {
		t.Errorf("doc %v", doc)
	}
}

func TestTraceBack(t *testing.T) {
	r := run("trace", picks, orderBook, "--customer", "market", "--day", "2025-04-21", "--upgrade", "--record", hollowLane)
	code(t, r, cli.OK)
	contains(t, r, "2025-04-20  4     open cup             103.8 kg", "2025-04-20  4     button for open cup  42.6 kg",
		"Market ordered 350 kg for 2025-04-21 and was sent 146 kg, from 1 pick.",
		"Room 4's pick of 2025-04-20 grew on the fill of 2025-03-17")
	r = run("trace", picks, orderBook, "--customer", "Wholesale", "--day", "2025-05-06", "--record", hollowLane)
	code(t, r, cli.Findings)
	// Room 4 was emptied on the 1st and filled again on the 5th, so the record cannot place
	// a pick on the 5th or the 6th.
	contains(t, r, "from 2 picks.",
		"Check: room 4's pick of 2025-05-05 is on day 1 of the fill of 2025-05-05, before White button can crop at day 29.",
		"Check: room 4's pick of 2025-05-06 is on day 2 of the fill of 2025-05-05")
	var doc map[string]any
	r = run("trace", "--json", picks, orderBook, "--customer", "Greengrocer", "--day", "2025-04-17")
	code(t, r, cli.OK)
	decode(t, r, &doc)
	if doc["ordered_kg"] != 150.0 || doc["sent_kg"] != 150.0 || len(doc["from"].([]any)) != 2 {
		t.Errorf("doc %v", doc)
	}
}

func TestTraceRefusals(t *testing.T) {
	refused(t, run("trace", picks), "give a pick sheet and an order book")
	refused(t, run("trace", picks, orderBook, "--day", "2025-04-18"), "give --room or --customer")
	refused(t, run("trace", picks, orderBook, "--day", "2025-04-18", "--room", "4", "--customer", "A"), "one of them")
	refused(t, run("trace", picks, orderBook, "--room", "4"), "give the --day")
	refused(t, run("trace", picks, orderBook, "--room", "4", "--day", "18/04"), "--day")
	refused(t, run("trace", picks, orderBook, "--room", "4", "--day", "2025-04-18", "--keep", "99d"), "--keep")
	refused(t, run("trace", picks, orderBook, "--room", "4", "--day", "2025-04-18", "--grades", "a,a"), "twice")
	for _, args := range [][]string{
		{"--room", "9", "--day", "2025-04-18"},
		{"--customer", "Nobody", "--day", "2025-04-18"},
		{"--room", "4", "--day", "2025-04-18", "--record", "missing.json"},
	} {
		code(t, run(append([]string{"trace", picks, orderBook}, args...)...), cli.Failed)
	}
	code(t, run("trace", "missing.csv", orderBook, "--room", "4", "--day", "2025-04-18"), cli.Failed)
	code(t, run("trace", picks, "missing.csv", "--room", "4", "--day", "2025-04-18"), cli.Failed)
}
