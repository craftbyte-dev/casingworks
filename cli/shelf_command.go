package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/casingworks/sensorlog"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/store"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("shelf", command{
		summary: "the shelf life a crop has used along its cold chain, and the days it has left",
		usage: "casingworks shelf --species S [CHAIN.csv] [--held H@T,H@T...] [--display T] [--need D]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: shelfCommand,
	})
	examples["shelf"] = `casingworks shelf --species white examples/pallet-coldchain.csv --held 2d@5C --need 2d`
}

// spells reads spells held, such as 20h@2.5C,1h@10C.
func spells(text string) ([]store.Spell, error) {
	var out []store.Spell
	for i, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		howLong, temp, ok := strings.Cut(part, "@")
		if !ok {
			return nil, usagef("--held spell %d: %q is not a time at a temperature, such as 20h@2.5C", i+1, part)
		}
		h, err := units.Positive(howLong, units.Duration)
		if err != nil {
			return nil, usagef("--held spell %d: %v", i+1, err)
		}
		c, err := units.Parse(temp, units.Temperature)
		if err != nil {
			return nil, usagef("--held spell %d: %v", i+1, err)
		}
		out = append(out, store.Spell{Hours: h, C: c})
	}
	return out, nil
}

func shelfCommand(e env, args []string) error {
	fs := flags("shelf")
	name := fs.String("species", "", "the species")
	held := fs.String("held", "", "spells held after the log or without one, such as 20h@2.5C,1h@10C")
	displayText := fs.String("display", "6C", "the temperature of the shop's shelf")
	needText := fs.String("need", "", "fewer days than this left on the shop's shelf is a finding")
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
	if *name == "" {
		return usagef("give the --species")
	}
	if len(words) > 1 {
		return usagef("give at most one cold chain log")
	}
	if len(words) == 0 && *held == "" {
		return usagef("give a cold chain log, the spells --held, or both")
	}
	sp, err := species.Find(*name)
	if err != nil {
		return usagef("--species: %v", err)
	}
	p := store.Crops[sp.Key]
	display, err := quantity("display", *displayText, units.Temperature)
	if err != nil {
		return err
	}
	need := 0.0
	if *needText != "" {
		if need, err = positive("need", *needText, units.Duration); err != nil {
			return err
		}
	}
	var then []store.Spell
	if *held != "" {
		if then, err = spells(*held); err != nil {
			return err
		}
	}
	var times []time.Time
	var temps []float64
	if len(words) == 1 {
		l, err := readLog(words[0])
		if err != nil {
			return err
		}
		if !l.Has(sensorlog.Air) {
			return fmt.Errorf("%s: the log has no air temperature", words[0])
		}
		times, temps = l.Times, l.Series[sensorlog.Air]
	}
	chain, err := p.Follow(times, temps, then)
	if err != nil {
		return usagef("%v", err)
	}
	left, onShelf := p.Left(chain, 2), p.Left(chain, display)
	findings := []string{}
	if need > 0 && onShelf*24 < need {
		findings = append(findings, fmt.Sprintf("%s has %s days left on a shelf at %s, short of the %s needed",
			sp.Name, number(onShelf, 1), sys.Write(display, units.Temperature, 1), number(need/24, 1)))
	}
	if *out.json {
		bands := []map[string]any{}
		for _, b := range chain.Bands {
			if b.Hours > 0 {
				bands = append(bands, map[string]any{"band": b.Name, "hours": round(b.Hours, 2), "used_days": round(b.UsedDays, 3)})
			}
		}
		if err := writeJSON(e, map[string]any{"species": sp.Key, "life_days": p.Life, "used_days": round(chain.Used, 3),
			"hours": round(chain.Hours, 2), "gap_hours": round(chain.Gaps, 2), "left_days": round(left, 2),
			"shelf_days": round(onShelf, 2), "bands": bands, "findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"held", "hours", "life used"}}
		for _, b := range chain.Bands {
			if b.Hours > 0 {
				label := b.Name
				if sys.Name == "us" {
					label = usBand(sys, b.Low)
				}
				sh.row(label, number(b.Hours, 1), number(b.UsedDays, 2)+" d")
			}
		}
		sh.row("all", number(chain.Hours, 1), number(chain.Used, 2)+" d")
		sh.note("%s keeps %s days at %s. The chain used %s of them.", sp.Name, number(p.Life, 0),
			sys.Write(2, units.Temperature, 0), number(chain.Used, 1))
		sh.note("Left: %s days held at %s, or %s days on a shelf at %s.", number(left, 1),
			sys.Write(2, units.Temperature, 0), number(onShelf, 1), sys.Write(display, units.Temperature, 1))
		if chain.Gaps > 0 {
			sh.note("The log had no reading across %s hours; they are not counted.", number(chain.Gaps, 1))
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

// usBand names a band in Fahrenheit by its lowest temperature.
func usBand(sys units.System, lo float64) string {
	f := func(c float64) string { return sys.Write(c, units.Temperature, 0) }
	for i, low := range store.Bands {
		if low != lo {
			continue
		}
		switch {
		case i == 0:
			return "below " + f(store.Bands[1])
		case i == len(store.Bands)-1:
			return f(low) + " and over"
		default:
			return f(low) + " to " + f(store.Bands[i+1])
		}
	}
	return f(lo)
}
