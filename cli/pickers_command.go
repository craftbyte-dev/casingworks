package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/casingworks/harvest"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("pickers", command{
		summary: "each picker's crop, hours and rate from a pick sheet, and the crews by day",
		usage: "casingworks pickers SHEET.csv [--room R] [--flush N] [--rate KG] [--days]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: pickersCommand,
	})
	examples["pickers"] = `casingworks pickers examples/room4-picks.csv --rate 20kg`
}

// perHour writes a picking rate.
func perHour(sys units.System, kgPerHour float64) string {
	if math.IsNaN(kgPerHour) {
		return "no hours"
	}
	return sys.Write(kgPerHour, units.Mass, 1) + "/h"
}

func pickersCommand(e env, args []string) error {
	fs := flags("pickers")
	room := fs.String("room", "", "only this room's picks")
	flushText := fs.String("flush", "", "only this flush's picks")
	rateText := fs.String("rate", "", "a picker slower than this many kilograms an hour is a finding")
	byDay := fs.Bool("days", false, "list the crew day by day instead of the pickers")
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
		return usagef("give one pick sheet")
	}
	flush, err := flushOption(*flushText)
	if err != nil {
		return err
	}
	least := 0.0
	if *rateText != "" {
		if least, err = positive("rate", *rateText, units.Mass); err != nil {
			return err
		}
	}
	all, err := readPicks(words[0])
	if err != nil {
		return err
	}
	picks, err := choosePicks(all, *room, flush)
	if err != nil {
		return err
	}
	pickers := harvest.By(picks, func(p harvest.Pick) string { return p.Picker })
	crews := harvest.Crews(picks)
	total, hours, timed := 0.0, 0.0, 0.0
	for _, p := range pickers {
		total += p.Kg
		hours += p.Hours
		timed += p.Timed
	}
	findings := []string{}
	if least > 0 {
		for _, p := range pickers {
			if r := p.Rate(); r < least {
				findings = append(findings, fmt.Sprintf("%s picked %s, under the %s asked",
					p.Name, perHour(sys, r), perHour(sys, least)))
			}
		}
	}
	busiest := crews[0]
	for _, c := range crews {
		if c.Kg > busiest.Kg {
			busiest = c
		}
	}
	if *out.json {
		list := []map[string]any{}
		for _, p := range pickers {
			row := map[string]any{"picker": p.Name, "kg": round(p.Kg, 1), "hours": round(p.Hours, 2), "share": round(p.Kg/total, 4)}
			if r := p.Rate(); !math.IsNaN(r) {
				row["kg_per_hour"] = round(r, 2)
			}
			list = append(list, row)
		}
		days := []map[string]any{}
		for _, c := range crews {
			days = append(days, map[string]any{"date": c.Day.Format(dateLayout), "pickers": c.Pickers,
				"kg": round(c.Kg, 1), "hours": round(c.Hours, 2)})
		}
		doc := map[string]any{"kg": round(total, 1), "hours": round(hours, 2), "pickers": list, "days": days, "findings": findings}
		if hours > 0 {
			doc["kg_per_hour"] = round(timed/hours, 2)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		var sh sheet
		if *byDay {
			sh = sheet{head: []string{"date", "pickers", "crop", "hours", "rate"}}
			for _, c := range crews {
				rate := math.NaN()
				if c.Hours > 0 {
					rate = c.Kg / c.Hours
				}
				sh.row(c.Day.Format(dateLayout), number(float64(c.Pickers), 0), sys.Write(c.Kg, units.Mass, 0),
					number(c.Hours, 1), perHour(sys, rate))
			}
		} else {
			sh = sheet{head: []string{"picker", "crop", "hours", "rate", "share"}}
			for _, p := range pickers {
				sh.row(p.Name, sys.Write(p.Kg, units.Mass, 0), number(p.Hours, 1), perHour(sys, p.Rate()), percent(p.Kg/total, 1))
			}
		}
		rate := math.NaN()
		if hours > 0 {
			rate = timed / hours
		}
		sh.note("%s picked %s in %s hours, %s on the hours kept.", capital(plural(len(pickers), "picker")),
			sys.Write(total, units.Mass, 0), number(hours, 1), perHour(sys, rate))
		sh.note("The busiest day, %s, took %s %s hours for %s.", busiest.Day.Format(dateLayout),
			plural(busiest.Pickers, "picker"), number(busiest.Hours, 1), sys.Write(busiest.Kg, units.Mass, 0))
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
