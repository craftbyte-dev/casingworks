package cli

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("compare", command{
		summary: "rank a farm's rooms by the efficiency of their emptied crops and find the ones lagging",
		usage:   "casingworks compare FARM.json [--behind POINTS] [--units us] [--json|--csv|--markdown]",
		run:     compareCommand,
	})
	examples["compare"] = `casingworks compare --behind 3% examples/hollow-lane.json`
}

func compareCommand(e env, args []string) error {
	fs := flags("compare")
	behindText := fs.String("behind", "5%", "a room this many points behind the farm is a finding")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	behind, err := share("behind", *behindText)
	if err != nil {
		return err
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	c, ok := compareRooms(rec, behind)
	if !ok {
		return usagef("the record has no crop emptied to compare")
	}
	if *out.json {
		rooms := []map[string]any{}
		for _, r := range c.rooms {
			rooms = append(rooms, map[string]any{"room": r.room.Name, "crops": r.effN, "efficiency": round(r.eff, 4),
				"against_farm": round(r.eff-c.farm, 4)})
		}
		if err := writeJSON(e, map[string]any{"farm_efficiency": round(c.farm, 4), "rooms": rooms, "findings": c.findings}); err != nil {
			return err
		}
	} else if err := out.write(e, compareSheet(c, sys)); err != nil {
		return err
	}
	findings := c.findings
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}

// comparison is a farm's rooms ranked by the efficiency of their emptied crops.
type comparison struct {
	rooms    []rankedRoom
	farm     float64
	crops    int
	findings []string
}

type rankedRoom struct {
	roomSummary
	eff float64
}

// compareRooms ranks the rooms, best first, and finds those more than behind points under
// the farm. False for a record with no crop emptied.
func compareRooms(rec farm.Farm, behind float64) (comparison, bool) {
	rows, _ := roomSummaries(rec, lastDay(rec))
	var c comparison
	sum := 0.0
	for _, r := range rows {
		if r.effN == 0 {
			continue
		}
		c.rooms = append(c.rooms, rankedRoom{r, r.effSum / float64(r.effN)})
		sum += r.effSum
		c.crops += r.effN
	}
	if c.crops == 0 {
		return c, false
	}
	c.farm = sum / float64(c.crops)
	sort.SliceStable(c.rooms, func(i, j int) bool { return c.rooms[i].eff > c.rooms[j].eff })
	c.findings = []string{}
	for _, r := range c.rooms {
		if gap := c.farm - r.eff; gap > behind+1e-12 {
			c.findings = append(c.findings, fmt.Sprintf("room %s runs %s points behind the farm over %s",
				r.room.Name, number(gap*100, 1), plural(r.effN, "crop")))
		}
	}
	return c, true
}

// compareSheet is the table compare writes.
func compareSheet(c comparison, sys units.System) sheet {
	sh := sheet{head: []string{"room", "crops", "efficiency", "against the farm", "picked in all"}}
	for _, r := range c.rooms {
		diff := (r.eff - c.farm) * 100
		sign := "+"
		if diff < 0 {
			sign = "-"
		}
		sh.row(r.room.Name, number(float64(r.effN), 0), percent(r.eff, 1), sign+number(math.Abs(diff), 1),
			sys.Write(r.picked, units.Mass, 0))
	}
	sh.note("The farm averages %s over %s emptied.", percent(c.farm, 1), plural(c.crops, "crop"))
	for _, f := range c.findings {
		sh.note("Check: %s.", f)
	}
	return sh
}
