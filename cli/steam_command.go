package cli

import (
	"github.com/craftbyte-dev/casingworks/plant"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("steam", command{
		summary: "the steam and the boiler a cook-out takes to bring a spent room up and hold it",
		usage: "casingworks steam --substrate W --length L --width W --height H [--racks KG] [--u U] [--from T]\n" +
			"       [--hold T] [--outside T] [--rise H] [--for H] [--units us] [--json|--csv|--markdown]",
		run: steamCommand,
	})
	examples["steam"] = `casingworks steam --substrate 32t --length 22m --width 6.4m --height 4.6m --outside 5C`
}

func steamCommand(e env, args []string) error {
	fs := flags("steam")
	sub := fs.String("substrate", "", "the compost filled; the spent compost is taken as nine tenths of it")
	lengthText := fs.String("length", "", "the room's length")
	widthText := fs.String("width", "", "the room's width")
	heightText := fs.String("height", "", "the room's height")
	racksText := fs.String("racks", "", "the shelving's weight; 12 kg a square metre of floor if not given")
	uText := fs.String("u", "0.35", "the walls' U value, W a square metre a degree")
	fromText := fs.String("from", "18C", "the room's temperature at the start")
	holdText := fs.String("hold", "70C", "the temperature held")
	outText := fs.String("outside", "10C", "the temperature beyond the walls")
	riseText := fs.String("rise", "8h", "the time to come up")
	forText := fs.String("for", "12h", "the time held")
	out := outputFlags(fs)
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if err := out.check(); err != nil {
		return err
	}
	sys, err := out.system()
	if err != nil {
		return err
	}
	if *sub == "" || *lengthText == "" || *widthText == "" || *heightText == "" {
		return usagef("give the --substrate and the room's --length, --width and --height")
	}
	var r plant.CookOutRoom
	wet, err := positive("substrate", *sub, units.Mass)
	if err != nil {
		return err
	}
	// A crop breathes away a part of its compost and leaves the rest wetter: a tenth less
	// is the usual reckoning.
	r.Compost = wet * 0.9
	var l, w, h float64
	for _, d := range []struct {
		flag, text string
		to         *float64
	}{{"length", *lengthText, &l}, {"width", *widthText, &w}, {"height", *heightText, &h}} {
		if *d.to, err = positive(d.flag, d.text, units.Length); err != nil {
			return err
		}
	}
	r.Volume, r.Surface = l*w*h, 2*(l*w+l*h+w*h)
	r.Racks = 12 * l * w
	if *racksText != "" {
		if r.Racks, err = quantity("racks", *racksText, units.Mass); err != nil {
			return err
		}
	}
	if r.U, err = numberOption("u", *uText); err != nil {
		return err
	}
	for _, t := range []struct {
		flag, text string
		to         *float64
	}{{"from", *fromText, &r.From}, {"hold", *holdText, &r.Hold}, {"outside", *outText, &r.Outside}} {
		if *t.to, err = quantity(t.flag, t.text, units.Temperature); err != nil {
			return err
		}
	}
	if r.Rise, err = positive("rise", *riseText, units.Duration); err != nil {
		return err
	}
	if r.Hours, err = quantity("for", *forText, units.Duration); err != nil {
		return err
	}
	s, err := plant.CookOutSteam(r)
	if err != nil {
		return usagef("%v", err)
	}
	if *out.json {
		return writeJSON(e, map[string]any{"steam_kg": round(s.Kg, 0), "boiler_w": round(s.Boiler, 0),
			"hold_kg_per_h": round(s.HoldRate, 1), "warming_kwh": round(s.Warming/3.6e6, 1), "lost_kwh": round(s.Lost/3.6e6, 1)})
	}
	sh := sheet{head: []string{"measure", "value"}}
	sh.row("warming the room", kwh(s.Warming))
	sh.row("through the walls", kwh(s.Lost))
	sh.row("steam", sys.Write(s.Kg, units.Mass, 0))
	sh.row("boiler", watts(sys, s.Boiler))
	sh.row("to hold", sys.Write(s.HoldRate, units.Mass, 1)+"/h")
	sh.note("%s of spent compost and %s of racks brought from %s to %s in %s hours and held %s hours.",
		sys.Write(r.Compost, units.Mass, 0), sys.Write(r.Racks, units.Mass, 0), sys.Write(r.From, units.Temperature, 0),
		sys.Write(r.Hold, units.Temperature, 0), number(r.Rise, 1), number(r.Hours, 1))
	sh.note("Each kilogram of steam gives %s as it condenses and cools to the hold.", kwh(plant.SteamDelivered(r.Hold)))
	return out.write(e, sh)
}
