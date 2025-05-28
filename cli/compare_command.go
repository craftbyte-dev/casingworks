package cli

import (
	"fmt"
	"math"
	"sort"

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
	rows, _ := roomSummaries(rec, lastDay(rec))
	type ranked struct {
		roomSummary
		eff float64
	}
	var list []ranked
	sum, n := 0.0, 0
	for _, r := range rows {
		if r.effN == 0 {
			continue
		}
		list = append(list, ranked{r, r.effSum / float64(r.effN)})
		sum += r.effSum
		n += r.effN
	}
	if n == 0 {
		return usagef("the record has no crop emptied to compare")
	}
	farmEff := sum / float64(n)
	sort.SliceStable(list, func(i, j int) bool { return list[i].eff > list[j].eff })
	findings := []string{}
	for _, r := range list {
		if gap := farmEff - r.eff; gap > behind+1e-12 {
			findings = append(findings, fmt.Sprintf("room %s runs %s points behind the farm over %s",
				r.room.Name, number(gap*100, 1), plural(r.effN, "crop")))
		}
	}
	if *out.json {
		rooms := []map[string]any{}
		for _, r := range list {
			rooms = append(rooms, map[string]any{"room": r.room.Name, "crops": r.effN, "efficiency": round(r.eff, 4),
				"against_farm": round(r.eff-farmEff, 4)})
		}
		if err := writeJSON(e, map[string]any{"farm_efficiency": round(farmEff, 4), "rooms": rooms, "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"room", "crops", "efficiency", "against the farm", "picked in all"}}
		for _, r := range list {
			diff := (r.eff - farmEff) * 100
			sign := "+"
			if diff < 0 {
				sign = "-"
			}
			sh.row(r.room.Name, number(float64(r.effN), 0), percent(r.eff, 1), sign+number(math.Abs(diff), 1),
				sys.Write(r.picked, units.Mass, 0))
		}
		sh.note("The farm averages %s over %s emptied.", percent(farmEff, 1), plural(n, "crop"))
		for _, f := range findings {
			sh.note("Check: %s.", f)
		}
		if err := out.write(e, sh); err != nil {
			return err
		}
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}
