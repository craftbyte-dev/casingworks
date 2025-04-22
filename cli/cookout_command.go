package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/heat"
	"github.com/craftbyte-dev/casingworks/sensorlog"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("cookout", command{
		summary: "check a spent room's cook-out log: how long the compost took to come up and what the hold was worth",
		usage: "casingworks cookout ROOM.csv [--target HOURS] [--ref T]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: cookoutCommand,
	})
	examples["cookout"] = `casingworks cookout examples/room4-cookout.csv`
}

func cookoutCommand(e env, args []string) error {
	fs := flags("cookout")
	target := fs.String("target", "12h", "the time at the reference the hold must be worth")
	refText := fs.String("ref", "70C", "the reference temperature")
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
		return usagef("give one cook-out log")
	}
	rule := heat.CookOut
	if rule.Target, err = positive("target", *target, units.Duration); err != nil {
		return err
	}
	if rule.Ref, err = quantity("ref", *refText, units.Temperature); err != nil {
		return err
	}
	if rule.Ref < 60 || rule.Ref > 100 {
		return usagef("--ref: a cook-out is judged from 60 to 100 C")
	}
	rule.Floor = rule.Ref - 10
	l, err := readLog(words[0])
	if err != nil {
		return err
	}
	type judged struct {
		series string
		res    heat.Result
		came   float64 // hours from the first reading to the reference, NaN if never
	}
	var all []judged
	for _, s := range []string{sensorlog.Bed, sensorlog.Air} {
		if !l.Has(s) {
			continue
		}
		res, err := heat.Sum(rule, l.Times, l.Series[s])
		if err != nil {
			return fmt.Errorf("%s: %w", words[0], err)
		}
		j := judged{series: s, res: res, came: -1}
		for i, v := range l.Series[s] {
			if v >= rule.Ref {
				j.came = l.Times[i].Sub(l.Times[0]).Hours()
				break
			}
		}
		all = append(all, j)
	}
	if len(all) == 0 {
		return fmt.Errorf("%s: the log has no compost or air temperature", words[0])
	}
	// The compost is what must be killed; the air only shows the steam is on.
	judge := all[0]
	findings := []string{}
	if !judge.res.Met() {
		findings = append(findings, fmt.Sprintf("the %s's hold is worth %s h at %s, short of %s h", seriesName(judge.series),
			number(judge.res.Equivalent, 1), sys.Write(rule.Ref, units.Temperature, 0), number(rule.Target, 1)))
	}
	if judge.series == sensorlog.Air {
		findings = append(findings, "the log has no compost temperature, and the air comes up long before the compost does")
	}
	if judge.res.Gaps > 1 {
		findings = append(findings, fmt.Sprintf("%s h of readings are missing and count for nothing", number(judge.res.Gaps, 1)))
	}
	came := func(j judged) string {
		if j.came < 0 {
			return "never"
		}
		return number(j.came, 1) + " h"
	}
	if *out.json {
		list := []map[string]any{}
		for _, j := range all {
			row := map[string]any{"series": seriesName(j.series), "peak": temp(sys, j.res.Peak),
				"equivalent_h": round(j.res.Equivalent, 2), "above_h": round(j.res.Above, 2),
				"longest_h": round(j.res.Longest, 2), "met": j.res.Met()}
			if j.came >= 0 {
				row["came_up_h"] = round(j.came, 2)
			}
			if j.res.Met() {
				row["reached_at"] = j.res.Reached.Format(timeLayout)
			}
			list = append(list, row)
		}
		if err := writeJSON(e, map[string]any{"ref": temp(sys, rule.Ref), "target_h": rule.Target, "series": list,
			"findings": findings, "temperature_unit": sys.Temperature}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"series", "peak", "came up in", "at or above", "longest", "worth", "met at"}}
		for _, j := range all {
			met := "not met"
			if j.res.Met() {
				met = j.res.Reached.Format(timeLayout)
			}
			sh.row(seriesName(j.series), sys.Write(j.res.Peak, units.Temperature, 1), came(j), number(j.res.Above, 1)+" h",
				number(j.res.Longest, 1)+" h", number(j.res.Equivalent, 1)+" h", met)
		}
		sh.note("Worth is hours at %s, counting z of %s and nothing under %s; the target is %s h.",
			sys.Write(rule.Ref, units.Temperature, 0), sys.Degrees(rule.Z, 1), sys.Write(rule.Floor, units.Temperature, 0),
			number(rule.Target, 1))
		if len(all) == 2 && all[0].came >= 0 && all[1].came >= 0 {
			sh.note("The compost came up %s h after the air.", number(all[0].came-all[1].came, 1))
		}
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
