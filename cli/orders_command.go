package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/craftbyte-dev/casingworks/harvest"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("orders", command{
		summary: "fill an order book from a pick sheet day by day: what each customer got, went short of and what was thrown out",
		usage: "casingworks orders PICKS.csv ORDERS.csv [--keep DAYS] [--grades BEST,...] [--upgrade] [--by day|customer]\n" +
			"       [--short SHARE] [--units us] [--json|--csv|--markdown]",
		run: ordersCommand,
	})
	examples["orders"] = `casingworks orders examples/room4-picks.csv examples/room4-orders.csv --upgrade --by customer`
}

// held is what is still kept over after the book's last day.
func held(b harvest.Book) float64 {
	if len(b.Days) == 0 {
		return 0
	}
	return b.Days[len(b.Days)-1].Held
}

func readOrders(path string) ([]harvest.Order, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	o, err := harvest.ReadOrders(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return o, nil
}

type customerTotal struct {
	name                           string
	ordered, sent, upgraded, short float64
}

func ordersCommand(e env, args []string) error {
	fs := flags("orders")
	keepText := fs.String("keep", "1d", "the days a pick keeps after the one it is picked on")
	gradesText := fs.String("grades", "closed cup,button,open cup,flat", "the grades, best first")
	upgrade := fs.Bool("upgrade", false, "fill an order short of its grade from the next better one")
	by := fs.String("by", "day", "sum by day or by customer")
	shortText := fs.String("short", "5%", "a customer short of more than this share of its orders is a finding")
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
	if *by != "day" && *by != "customer" {
		return usagef("--by: sum by day or customer, not %q", *by)
	}
	hours, err := quantity("keep", *keepText, units.Duration)
	if err != nil {
		return err
	}
	keep := int(hours/24 + 0.5)
	if hours < 0 || keep > 30 {
		return usagef("--keep: mushrooms keep from 0 to 30 days")
	}
	limit, err := share("short", *shortText)
	if err != nil {
		return err
	}
	grades := strings.Split(*gradesText, ",")
	picks, err := readPicks(words[0])
	if err != nil {
		return err
	}
	orders, err := readOrders(words[1])
	if err != nil {
		return err
	}
	book, err := harvest.Fill(picks, orders, grades, keep, *upgrade)
	if err != nil {
		return usagef("%v", err)
	}
	var all harvest.Ledger
	for _, d := range book.Days {
		all.Picked += d.Picked
		all.Ordered += d.Ordered
		all.Sent += d.Sent
		all.Upgraded += d.Upgraded
		all.Short += d.Short
		all.Wasted += d.Wasted
	}
	at := map[string]*customerTotal{}
	var customers []*customerTotal
	for _, f := range book.Orders {
		c, ok := at[f.Customer]
		if !ok {
			c = &customerTotal{name: f.Customer}
			at[f.Customer] = c
			customers = append(customers, c)
		}
		c.ordered += f.Order.Kg
		c.sent += f.Kg
		c.upgraded += f.Upgraded
		c.short += f.Short()
	}
	sort.SliceStable(customers, func(i, j int) bool { return customers[i].ordered > customers[j].ordered })
	findings := []string{}
	for _, c := range customers {
		if c.short > limit*c.ordered+1e-9 {
			findings = append(findings, fmt.Sprintf("%s went short of %s, %s of what it ordered", c.name,
				sys.Write(c.short, units.Mass, 0), percent(c.short/c.ordered, 1)))
		}
	}
	if *out.json {
		days := make([]map[string]any, len(book.Days))
		for i, d := range book.Days {
			days[i] = map[string]any{"day": d.Day.Format(dateLayout), "picked_kg": round(d.Picked, 1), "ordered_kg": round(d.Ordered, 1),
				"sent_kg": round(d.Sent, 1), "upgraded_kg": round(d.Upgraded, 1), "short_kg": round(d.Short, 1),
				"wasted_kg": round(d.Wasted, 1), "held_kg": round(d.Held, 1)}
		}
		cs := make([]map[string]any, len(customers))
		for i, c := range customers {
			cs[i] = map[string]any{"customer": c.name, "ordered_kg": round(c.ordered, 1), "sent_kg": round(c.sent, 1),
				"upgraded_kg": round(c.upgraded, 1), "short_kg": round(c.short, 1)}
		}
		if err := writeJSON(e, map[string]any{"days": days, "customers": cs, "picked_kg": round(all.Picked, 1),
			"sent_kg": round(all.Sent, 1), "short_kg": round(all.Short, 1), "wasted_kg": round(all.Wasted, 1),
			"held_kg":  round(held(book), 1),
			"findings": findings}); err != nil {
			return err
		}
	} else {
		var sh sheet
		kg := func(v float64) string { return sys.Write(v, units.Mass, 0) }
		if *by == "customer" {
			sh.head = []string{"customer", "ordered", "sent", "upgraded", "short", "filled"}
			for _, c := range customers {
				sh.row(c.name, kg(c.ordered), kg(c.sent), kg(c.upgraded), kg(c.short), percent(c.sent/c.ordered, 1))
			}
		} else {
			sh.head = []string{"day", "picked", "ordered", "sent", "upgraded", "short", "wasted"}
			for _, d := range book.Days {
				sh.row(d.Day.Format(dateLayout), kg(d.Picked), kg(d.Ordered), kg(d.Sent), kg(d.Upgraded), kg(d.Short), kg(d.Wasted))
			}
		}
		filled := 0.0
		if all.Ordered > 0 {
			filled = all.Sent / all.Ordered
		}
		sh.note("%s picked against %s ordered: %s sent, %s of the orders.", kg(all.Picked), kg(all.Ordered), kg(all.Sent),
			percent(filled, 1))
		if all.Upgraded > 0 {
			sh.note("%s went out as a lower grade than it was picked.", kg(all.Upgraded))
		}
		if all.Wasted > 0 {
			sh.note("%s was past keeping %s before it could be sent.", kg(all.Wasted), plural(keep, "day"))
		}
		if h := held(book); h > 0 {
			sh.note("%s is still kept over after the last day.", kg(h))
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
