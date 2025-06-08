package cli

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/harvest"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("trace", command{
		summary: "trace a room's pick to the customers it went to, or a customer's order back to the rooms it came from",
		usage: "casingworks trace PICKS.csv ORDERS.csv --day DATE (--room R | --customer C) [--record FARM.json]\n" +
			"       [--keep DAYS] [--grades BEST,...] [--upgrade] [--units us] [--json|--csv|--markdown]",
		run: traceCommand,
	})
	examples["trace"] = `casingworks trace examples/room4-picks.csv examples/room4-orders.csv --room 4 --day 2025-04-18 --record examples/hollow-lane.json`
}

func traceCommand(e env, args []string) error {
	fs := flags("trace")
	dayText := fs.String("day", "", "the day picked, with --room, or the day ordered for, with --customer")
	room := fs.String("room", "", "trace this room's pick forward to the customers")
	customer := fs.String("customer", "", "trace this customer's orders back to the rooms")
	recordText := fs.String("record", "", "the farm record, to name the fill each pick grew on")
	keepText := fs.String("keep", "1d", "the days a pick keeps after the one it is picked on")
	gradesText := fs.String("grades", "closed cup,button,open cup,flat", "the grades, best first")
	upgrade := fs.Bool("upgrade", false, "fill an order short of its grade from the next better one")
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
	if len(words) != 2 {
		return usagef("give a pick sheet and an order book")
	}
	if (*room == "") == (*customer == "") {
		return usagef("give --room or --customer, one of them")
	}
	if *dayText == "" {
		return usagef("give the --day")
	}
	day, err := dateOption("day", *dayText)
	if err != nil {
		return err
	}
	hours, err := quantity("keep", *keepText, units.Duration)
	if err != nil {
		return err
	}
	keep := int(hours/24 + 0.5)
	if hours < 0 || keep > 30 {
		return usagef("--keep: mushrooms keep from 0 to 30 days")
	}
	picks, err := readPicks(words[0])
	if err != nil {
		return err
	}
	orders, err := readOrders(words[1])
	if err != nil {
		return err
	}
	var rec *farm.Farm
	if *recordText != "" {
		r, err := readFarm(*recordText)
		if err != nil {
			return err
		}
		rec = &r
	}
	book, err := harvest.Fill(picks, orders, strings.Split(*gradesText, ","), keep, *upgrade)
	if err != nil {
		return usagef("%v", err)
	}
	if *room != "" {
		return traceForward(e, out, sys, book, picks, rec, *room, day, words[0])
	}
	return traceBack(e, out, sys, book, rec, *customer, day, words[1])
}

// grewOn names the fill a room's pick on a day grew on, or a finding where the record has
// none.
func grewOn(rec *farm.Farm, sys units.System, room string, day time.Time) (note, finding string) {
	if rec == nil {
		return "", ""
	}
	x, ok := rec.Holding(room, day)
	if !ok {
		return "", fmt.Sprintf("the record has no crop in room %s on %s", room, day.Format(dateLayout))
	}
	name := x.Species
	if sp, err := species.Find(x.Species); err == nil {
		name = sp.Name
	}
	age := int(day.Sub(x.FilledOn()).Hours()/24) + 1
	if first, ok := x.FirstPick(); ok && day.Before(first) {
		return "", fmt.Sprintf("room %s's pick of %s is on day %d of the fill of %s, before %s can crop at day %d",
			room, day.Format(dateLayout), age, x.Filled, name, int(first.Sub(x.FilledOn()).Hours()/24)+1)
	}
	return fmt.Sprintf("Room %s's pick of %s grew on the fill of %s: %s on %s of substrate, day %d.", room, day.Format(dateLayout),
		x.Filled, name, sys.Tonnage(x.Substrate, 1), age), ""
}

func traceForward(e env, out output, sys units.System, book harvest.Book, picks []harvest.Pick, rec *farm.Farm,
	room string, day time.Time, sheetPath string) error {
	picked, flushes, pickers := 0.0, map[int]bool{}, map[string]bool{}
	for _, p := range picks {
		if p.Room == room && p.Day.Equal(day) {
			picked += p.Kg
			flushes[p.Flush] = true
			pickers[p.Picker] = true
		}
	}
	if len(pickers) == 0 {
		return fmt.Errorf("%s has no pick from room %s on %s", sheetPath, room, day.Format(dateLayout))
	}
	sent := book.Sent(room, day)
	note, finding := grewOn(rec, sys, room, day)
	total := 0.0
	for _, s := range sent {
		total += s.Kg
	}
	customers := map[string]bool{}
	for _, s := range sent {
		customers[s.Customer] = true
	}
	if *out.json {
		list := make([]map[string]any, len(sent))
		for i, s := range sent {
			list[i] = map[string]any{"customer": s.Customer, "day": s.Day.Format(dateLayout), "grade": s.Grade,
				"kg": round(s.Kg, 1), "upgraded_kg": round(s.Upgraded, 1)}
		}
		doc := map[string]any{"room": room, "day": day.Format(dateLayout), "picked_kg": round(picked, 1),
			"sent_kg": round(total, 1), "sent": list, "findings": listOf(finding)}
		if rec != nil {
			if x, ok := rec.Holding(room, day); ok {
				doc["fill"] = map[string]any{"filled": x.Filled, "species": x.Species, "substrate_kg": x.Substrate}
			}
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"customer", "ordered for", "grade", "from this pick"}}
		for _, s := range sent {
			kg := sys.Write(s.Kg, units.Mass, 1)
			if s.Upgraded > 0 {
				kg += " (better grade)"
			}
			sh.row(s.Customer, s.Day.Format(dateLayout), s.Grade, kg)
		}
		sh.note("Room %s picked %s on %s, %s, by %s.", room, sys.Write(picked, units.Mass, 0), day.Format(dateLayout),
			flushWords(flushes), plural(len(pickers), "picker"))
		sh.note("%s went to %s; %s was thrown out or is still kept.", sys.Write(total, units.Mass, 0),
			plural(len(customers), "customer"), sys.Write(picked-total, units.Mass, 0))
		if note != "" {
			sh.note("%s", note)
		}
		if finding != "" {
			sh.note("Check: %s.", finding)
		}
		if err := out.write(e, sh); err != nil {
			return err
		}
	}
	if finding != "" {
		return errFindings
	}
	return nil
}

func traceBack(e env, out output, sys units.System, book harvest.Book, rec *farm.Farm, customer string, day time.Time,
	bookPath string) error {
	type part struct {
		harvest.Source
		ordered string
	}
	var parts []part
	ordered, got, found := 0.0, 0.0, false
	for _, f := range book.Orders {
		if !strings.EqualFold(f.Customer, customer) || !f.Day.Equal(day) {
			continue
		}
		found = true
		customer = f.Customer
		ordered += f.Order.Kg
		got += f.Kg
		for _, s := range f.From {
			parts = append(parts, part{s, f.Grade})
		}
	}
	// A pick sheet has a row for each picker; the trace wants one for each room's grade.
	merged := parts[:0]
	for _, p := range parts {
		joined := false
		for i := range merged {
			m := &merged[i]
			if m.Day.Equal(p.Day) && m.Room == p.Room && m.Grade == p.Grade && m.ordered == p.ordered {
				m.Kg += p.Kg
				joined = true
				break
			}
		}
		if !joined {
			merged = append(merged, p)
		}
	}
	parts = merged
	if !found {
		return fmt.Errorf("%s has no order from %s for %s", bookPath, customer, day.Format(dateLayout))
	}
	sort.SliceStable(parts, func(i, j int) bool {
		if !parts[i].Day.Equal(parts[j].Day) {
			return parts[i].Day.Before(parts[j].Day)
		}
		return parts[i].Room < parts[j].Room
	})
	var notes, findings []string
	seen := map[string]bool{}
	for _, p := range parts {
		key := p.Room + " " + p.Day.Format(dateLayout)
		if seen[key] {
			continue
		}
		seen[key] = true
		note, finding := grewOn(rec, sys, p.Room, p.Day)
		if note != "" {
			notes = append(notes, note)
		}
		if finding != "" {
			findings = append(findings, finding)
		}
	}
	if *out.json {
		list := make([]map[string]any, len(parts))
		for i, p := range parts {
			list[i] = map[string]any{"picked": p.Day.Format(dateLayout), "room": p.Room, "grade": p.Grade,
				"ordered_grade": p.ordered, "kg": round(p.Kg, 1)}
		}
		if err := writeJSON(e, map[string]any{"customer": customer, "day": day.Format(dateLayout),
			"ordered_kg": round(ordered, 1), "sent_kg": round(got, 1), "from": list, "findings": listOf(findings...)}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"picked", "room", "grade", "kg"}}
		for _, p := range parts {
			grade := p.Grade
			if p.Grade != p.ordered {
				grade += " for " + p.ordered
			}
			sh.row(p.Day.Format(dateLayout), p.Room, grade, sys.Write(p.Kg, units.Mass, 1))
		}
		sh.note("%s ordered %s for %s and was sent %s, from %s.", customer, sys.Write(ordered, units.Mass, 0),
			day.Format(dateLayout), sys.Write(got, units.Mass, 0), plural(len(seen), "pick"))
		for _, n := range notes {
			sh.note("%s", n)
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

// listOf is the non-empty strings given, never nil, so JSON writes an empty list.
func listOf(s ...string) []string {
	out := []string{}
	for _, x := range s {
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}

func flushWords(flushes map[int]bool) string {
	var ns []int
	for n := range flushes {
		ns = append(ns, n)
	}
	sort.Ints(ns)
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = fmt.Sprint(n)
	}
	if len(ns) == 1 {
		return "flush " + words[0]
	}
	return "flushes " + strings.Join(words, ", ")
}
