package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/farm"
)

func init() {
	register("lint", command{
		summary: "check a farm record for errors, and for rooms and crops that look wrong",
		usage:   "casingworks lint FARM.json [--strict] [--on DATE] [--json|--csv|--markdown]",
		run:     lintCommand,
	})
	examples["lint"] = `casingworks lint --strict examples/hollow-lane.json`
}

func lintCommand(e env, args []string) error {
	fs := flags("lint")
	strict := fs.Bool("strict", false, "count the warnings as findings too")
	onText := fs.String("on", "", "the day the record was kept to; the last day it mentions if not given")
	out := outputFlags(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	on := lastDay(rec)
	if *onText != "" {
		if on, err = dateOption("on", *onText); err != nil {
			return err
		}
	}
	problems := rec.Check()
	var warnings []farm.Problem
	if len(problems) == 0 {
		// Advice on a record with errors would only repeat them.
		warnings = rec.Advise(on)
	}
	if *out.json {
		list := func(ps []farm.Problem) []map[string]string {
			docs := []map[string]string{}
			for _, p := range ps {
				docs = append(docs, map[string]string{"at": p.At, "message": p.Message})
			}
			return docs
		}
		if err := writeJSON(e, map[string]any{"record": words[0], "problems": list(problems), "warnings": list(warnings)}); err != nil {
			return err
		}
	} else {
		if len(problems)+len(warnings) == 0 && !*out.csv && !*out.markdown {
			// A clean record has no table to print.
			_, err := fmt.Fprintf(e.stdout, "%s: no problems and no warnings.\n", words[0])
			return err
		}
		if err := out.write(e, lintSheet(words[0], problems, warnings)); err != nil {
			return err
		}
	}
	if len(problems) > 0 || *strict && len(warnings) > 0 {
		return errFindings
	}
	return nil
}

// lintSheet is the table lint writes.
func lintSheet(path string, problems, warnings []farm.Problem) sheet {
	sh := sheet{head: []string{"at", "kind", "message"}}
	for _, p := range problems {
		sh.row(p.At, "problem", p.Message)
	}
	for _, w := range warnings {
		sh.row(w.At, "warning", w.Message)
	}
	switch {
	case len(problems) > 0:
		sh.note("%s: %s; the warnings wait until they are put right.", path, plural(len(problems), "problem"))
	case len(warnings) > 0:
		sh.note("%s: no problems, %s.", path, plural(len(warnings), "warning"))
	}
	return sh
}
