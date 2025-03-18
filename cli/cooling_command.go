package cli

import (
	"math"

	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/plant"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("cooling", command{
		summary: "size the cooling a room needs for its compost, fresh air, walls and people",
		usage: "casingworks cooling --species S --stage STAGE --substrate W --length L --width W --height H\n" +
			"       [--outside T] [--outside-humidity RH] [--fresh F] [--u U] [--equipment P] [--pickers N]\n" +
			"       [--margin M] [--units us] [--json|--csv|--markdown]",
		run: coolingCommand,
	})
	examples["cooling"] = `casingworks cooling --species white --stage cropping --substrate 32t --length 22m --width 5.4m --height 4.6m --outside 28C --pickers 6 --equipment 2.2kW`
}

func coolingCommand(e env, args []string) error {
	fs := flags("cooling")
	name := fs.String("species", "", "the species growing in the room")
	stage := fs.String("stage", "", "the crop's stage")
	substrate := fs.String("substrate", "", "the wet compost or substrate in the room")
	rf := addRoomFlags(fs)
	outT := fs.String("outside", "28C", "the outdoor air on a hot afternoon")
	outRH := fs.String("outside-humidity", "60%", "the outdoor air's humidity")
	fresh := fs.String("fresh", "", "the fresh air drawn in; what holds the stage's carbon dioxide if not given")
	u := fs.Float64("u", 0.35, "the U value of the walls, ceiling and floor, W a square metre a degree")
	equipment := fs.String("equipment", "0W", "fans, lights and pumps working in the room")
	pickers := fs.Int("pickers", 0, "people picking in the room")
	margin := fs.String("margin", "15%", "spare capacity over the load")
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
	if *substrate == "" {
		return usagef("give the --substrate in the room")
	}
	sp, st, ok, err := stageOf(*name, *stage)
	if err != nil {
		return err
	}
	if !ok {
		return usagef("give both --species and --stage")
	}
	rm, err := rf.read()
	if err != nil {
		return err
	}
	kg, err := positive("substrate", *substrate, units.Mass)
	if err != nil {
		return err
	}
	rate, err := plant.RespirationOf(st.Name)
	if err != nil {
		return err
	}
	inside, err := air.FromHumidity((st.AirLow+st.AirHigh)/2, (st.HumidityLow+st.HumidityHigh)/2, air.SeaLevel)
	if err != nil {
		return err
	}
	t, err := quantity("outside", *outT, units.Temperature)
	if err != nil {
		return err
	}
	rh, err := share("outside-humidity", *outRH)
	if err != nil {
		return err
	}
	outside, err := air.FromHumidity(t, rh, air.SeaLevel)
	if err != nil {
		return usagef("--outside: %v", err)
	}
	flow := 0.0
	if *fresh != "" {
		if flow, err = quantity("fresh", *fresh, units.Airflow); err != nil {
			return err
		}
	} else {
		v, err := plant.FreshAir(kg/1000, rate, st.CO2Max, plant.Outside, inside.Dry, inside.Pressure, rm.Volume())
		if err != nil {
			return err
		}
		flow = v.Fresh
	}
	power, err := quantity("equipment", *equipment, units.Power)
	if err != nil {
		return err
	}
	spare, err := share("margin", *margin)
	if err != nil {
		return err
	}
	surface := 2 * (rm.Length*rm.Width + rm.Length*rm.Height + rm.Width*rm.Height)
	r := plant.Room{Tonnes: kg / 1000, Rate: rate, Inside: inside, Outside: outside, Fresh: flow,
		Surface: surface, U: *u, Equipment: power, Pickers: *pickers}
	l, err := plant.Cooling(r)
	if err != nil {
		return usagef("%v", err)
	}
	size := math.Max(l.Total(), 0) * (1 + spare)
	water := plant.Condensed(r)
	if *out.json {
		return writeJSON(e, map[string]any{
			"compost_w": round(l.Compost, 0), "fresh_air_w": round(l.FreshAir, 0), "walls_w": round(l.Walls, 0),
			"equipment_w": round(l.Equipment, 0), "people_w": round(l.People, 0), "total_w": round(l.Total(), 0),
			"size_w": round(size, 0), "fresh_m3_h": round(flow, 0), "condensed_kg_h": round(water, 2),
		})
	}
	sh := sheet{head: []string{"source", "load"}}
	sh.row("compost", watts(sys, l.Compost))
	sh.row("fresh air", watts(sys, l.FreshAir))
	sh.row("walls", watts(sys, l.Walls))
	sh.row("equipment", watts(sys, l.Equipment))
	sh.row("pickers", watts(sys, l.People))
	sh.row("total", watts(sys, l.Total()))
	sh.note("%s %s at %s and %s, %s of fresh air from %s at %s.", sp.Name, st.Name,
		sys.Write(inside.Dry, units.Temperature, 1), percent(inside.Humidity, 1), sys.Write(flow, units.Airflow, 0),
		sys.Write(outside.Dry, units.Temperature, 1), percent(outside.Humidity, 0))
	sh.note("Size the cooler at %s (%s tons of refrigeration), with %s spare.", watts(sys, size),
		number(size/units.TonRefrigeration, 1), percent(spare, 0))
	if water > 0 {
		sh.note("The cooler will take %s of water an hour out of the fresh air.", sys.Write(water, units.Mass, 1))
	}
	if l.Total() <= 0 {
		sh.note("The outdoor air carries off more than the room makes; it wants heating, not cooling.")
	}
	return out.write(e, sh)
}

// watts writes a heat load in kW to two decimals, or in whole btu an hour.
func watts(sys units.System, w float64) string {
	if sys.Name == "us" {
		return units.Grouped(w/units.BTUHour) + " btu/h"
	}
	return sys.Write(w, units.Power, 2)
}
