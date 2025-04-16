package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/disease"
	"github.com/craftbyte-dev/casingworks/sensorlog"
	"github.com/craftbyte-dev/casingworks/species"
)

func init() {
	register("risk", command{
		summary: "read a room log for the hours spent in each disease's favoured climate",
		usage:   "casingworks risk ROOM.csv --species S [--units us] [--json|--csv|--markdown]",
		run:     riskCommand,
	})
	examples["risk"] = `casingworks risk examples/room4-cropping.csv --species white`
}

func riskCommand(e env, args []string) error {
	fs := flags("risk")
	name := fs.String("species", "", "the species growing in the room")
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
		return usagef("give one room log")
	}
	if *name == "" {
		return usagef("give the --species growing in the room")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	l, err := readLog(words[0])
	if err != nil {
		return err
	}
	if !l.Has(sensorlog.Air) || !l.Has(sensorlog.Humidity) {
		return fmt.Errorf("%s: the log needs both the air temperature and the humidity", words[0])
	}
	exposures, read, err := disease.Assess(l.Times, l.Series[sensorlog.Air], l.Series[sensorlog.Humidity], disease.Of(sp))
	if err != nil {
		return fmt.Errorf("%s: %w", words[0], err)
	}
	findings := []string{}
	for _, x := range exposures {
		if x.Level == disease.High {
			findings = append(findings, fmt.Sprintf("the room spent %s hours in the climate %s likes, %s of them unbroken",
				number(x.Hours, 1), x.Disease.Name, number(x.Longest, 1)))
		}
	}
	if *out.json {
		list := []map[string]any{}
		for _, x := range exposures {
			list = append(list, map[string]any{"disease": x.Disease.Key, "hours": round(x.Hours, 2), "share": round(x.Share, 4),
				"longest_hours": round(x.Longest, 2), "level": x.Level})
		}
		if err := writeJSON(e, map[string]any{"species": sp.Key, "hours_read": round(read, 2), "diseases": list, "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"disease", "favoured by", "hours", "share", "longest", "risk"}}
		for _, x := range exposures {
			if x.Level == disease.Unknown {
				sh.row(x.Disease.Key, climateText(sys, x.Disease.Favours), "", "", "", x.Level)
				continue
			}
			sh.row(x.Disease.Key, climateText(sys, x.Disease.Favours), number(x.Hours, 1), percent(x.Share, 1),
				number(x.Longest, 1)+" h", x.Level)
		}
		sh.note("%s hours read for %s.", number(read, 1), sp.Name)
		sh.note("Caps count as wet at %s humidity and over, or when the air falls more than %s in a reading at %s and over.",
			percent(disease.WetHumidity, 0), sys.Degrees(disease.CoolingFog, 1), percent(disease.DampHumidity, 0))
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
