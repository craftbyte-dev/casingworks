package cli

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/casingworks/harvest"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("grade", command{
		summary: "sum a pick sheet by grade and flush, and the share of the lower grades",
		usage: "casingworks grade SHEET.csv [--room R] [--flush N] [--seconds G,G...] [--share SHARE]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: gradeCommand,
	})
	examples["grade"] = `casingworks grade examples/room4-picks.csv --seconds "open cup,flat" --share 25%`
}

// readPicks reads a pick sheet from a file.
func readPicks(path string) ([]harvest.Pick, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := harvest.Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

// choosePicks keeps the picks of one room and one flush, where they are asked for.
func choosePicks(picks []harvest.Pick, room string, flush int) ([]harvest.Pick, error) {
	var out []harvest.Pick
	for _, p := range picks {
		if (room == "" || p.Room == room) && (flush == 0 || p.Flush == flush) {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		what := []string{}
		if room != "" {
			what = append(what, "room "+room)
		}
		if flush > 0 {
			what = append(what, "flush "+strconv.Itoa(flush))
		}
		return nil, usagef("the sheet has no picks for %s", strings.Join(what, " and "))
	}
	return out, nil
}

func flushOption(text string) (int, error) {
	if text == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 || n > 10 {
		return 0, usagef("--flush: %q is not a flush from 1 to 10", text)
	}
	return n, nil
}

func gradeCommand(e env, args []string) error {
	fs := flags("grade")
	room := fs.String("room", "", "only this room's picks")
	flushText := fs.String("flush", "", "only this flush's picks")
	seconds := fs.String("seconds", "", "the lower grades, comma separated, such as \"open cup,flat\"")
	limitText := fs.String("share", "20%", "the lower grades taking more of the crop than this is a finding")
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
	limit, err := share("share", *limitText)
	if err != nil {
		return err
	}
	all, err := readPicks(words[0])
	if err != nil {
		return err
	}
	picks, err := choosePicks(all, *room, flush)
	if err != nil {
		return err
	}
	grades := harvest.By(picks, func(p harvest.Pick) string { return p.Grade })
	known := map[string]bool{}
	for _, g := range grades {
		known[g.Name] = true
	}
	lower := map[string]bool{}
	if *seconds != "" {
		for _, s := range strings.Split(*seconds, ",") {
			s = strings.ToLower(strings.TrimSpace(s))
			if !known[s] {
				return usagef("--seconds: the sheet has no grade %q", s)
			}
			lower[s] = true
		}
	}
	flushes := map[int]bool{}
	for _, p := range picks {
		flushes[p.Flush] = true
	}
	order := make([]int, 0, len(flushes))
	for f := range flushes {
		order = append(order, f)
	}
	sort.Ints(order)
	byFlush := map[string]float64{}
	total, lowerKg := 0.0, 0.0
	for _, p := range picks {
		byFlush[p.Grade+"\x00"+strconv.Itoa(p.Flush)] += p.Kg
		total += p.Kg
		if lower[p.Grade] {
			lowerKg += p.Kg
		}
	}
	findings := []string{}
	if len(lower) > 0 && total > 0 && lowerKg/total > limit {
		findings = append(findings, fmt.Sprintf("the lower grades took %s of the crop, over the %s allowed",
			percent(lowerKg/total, 1), percent(limit, 0)))
	}
	if *out.json {
		rows := []map[string]any{}
		for _, g := range grades {
			per := map[string]any{}
			for _, f := range order {
				per[strconv.Itoa(f)] = round(byFlush[g.Name+"\x00"+strconv.Itoa(f)], 1)
			}
			rows = append(rows, map[string]any{"grade": g.Name, "kg": round(g.Kg, 1),
				"share": round(g.Kg/total, 4), "lower": lower[g.Name], "flushes": per})
		}
		doc := map[string]any{"picks": len(picks), "kg": round(total, 1), "grades": rows, "findings": findings}
		if len(lower) > 0 {
			doc["lower_share"] = round(lowerKg/total, 4)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		head := []string{"grade"}
		for _, f := range order {
			head = append(head, "flush "+strconv.Itoa(f))
		}
		sh := sheet{head: append(head, "all", "share")}
		for _, g := range grades {
			name := g.Name
			if lower[name] {
				name += " (lower)"
			}
			row := []string{name}
			for _, f := range order {
				row = append(row, sys.Write(byFlush[g.Name+"\x00"+strconv.Itoa(f)], units.Mass, 0))
			}
			sh.row(append(row, sys.Write(g.Kg, units.Mass, 0), percent(g.Kg/total, 1))...)
		}
		row := []string{"all"}
		for _, f := range order {
			sum := 0.0
			for _, g := range grades {
				sum += byFlush[g.Name+"\x00"+strconv.Itoa(f)]
			}
			row = append(row, sys.Write(sum, units.Mass, 0))
		}
		sh.row(append(row, sys.Write(total, units.Mass, 0), "100%")...)
		sh.note("%s picks on %s.", number(float64(len(picks)), 0), plural(len(grades), "grade"))
		if len(lower) > 0 {
			sh.note("The lower grades took %s of the crop.", percent(lowerKg/total, 1))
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
