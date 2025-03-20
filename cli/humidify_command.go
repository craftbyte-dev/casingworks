package cli

import (
	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/plant"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("humidify", command{
		summary: "work out the water and steam that bring fresh air up to a room's humidity",
		usage: "casingworks humidify --outside T --outside-humidity RH --room T --humidity RH --fresh F\n" +
			"       [--recirculate F] [--altitude H | --pressure P] [--units us] [--json|--csv|--markdown]",
		run: humidifyCommand,
	})
	examples["humidify"] = `casingworks humidify --outside 2C --outside-humidity 80% --room 17C --humidity 88% --fresh 1300m3/h --recirculate 6000m3/h`
}

func humidifyCommand(e env, args []string) error {
	fs := flags("humidify")
	outT := fs.String("outside", "", "the outdoor air")
	outRH := fs.String("outside-humidity", "", "the outdoor air's humidity")
	roomT := fs.String("room", "", "the room's air")
	roomRH := fs.String("humidity", "", "the room's humidity")
	fresh := fs.String("fresh", "", "the fresh air drawn in")
	recirc := fs.String("recirculate", "0m3/h", "the room air mixed back in before the humidifier")
	altitude := fs.String("altitude", "", "the farm's height above the sea")
	given := fs.String("pressure", "", "the air pressure, over the altitude")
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
	if *outT == "" || *outRH == "" || *roomT == "" || *roomRH == "" || *fresh == "" {
		return usagef("give --outside, --outside-humidity, --room, --humidity and --fresh")
	}
	p, err := pressure(*altitude, *given)
	if err != nil {
		return err
	}
	outside, err := airState("outside", *outT, *outRH, p)
	if err != nil {
		return err
	}
	room, err := airState("room", *roomT, *roomRH, p)
	if err != nil {
		return err
	}
	f, err := positive("fresh", *fresh, units.Airflow)
	if err != nil {
		return err
	}
	rc, err := quantity("recirculate", *recirc, units.Airflow)
	if err != nil {
		return err
	}
	h, err := plant.Humidity(outside, room, f, rc)
	if err != nil {
		return usagef("%v", err)
	}
	if *out.json {
		return writeJSON(e, map[string]any{
			"water_kg_h": round(h.Water, 2), "water_kg_day": round(h.Water*24, 1), "steam_w": round(h.Steam, 0),
			"supply": temp(sys, h.Supply.Dry), "supply_humidity": round(h.Supply.Humidity, 4),
			"temperature_unit": sys.Temperature,
		})
	}
	sh := sheet{head: []string{"quantity", "value"}}
	sh.row("water", sys.Write(h.Water, units.Mass, 2)+" an hour, "+sys.Write(h.Water*24, units.Mass, 0)+" a day")
	sh.row("steam humidifier", watts(sys, h.Steam))
	sh.row("supply before the humidifier", sys.Write(h.Supply.Dry, units.Temperature, 1)+" at "+percent(h.Supply.Humidity, 0))
	if h.Water == 0 {
		sh.note("The fresh air holds more water than the room; it needs drying, not wetting.")
	} else {
		sh.note("Fresh air at %s and %s holds %s g a kg; the room at %s and %s holds %s.",
			sys.Write(outside.Dry, units.Temperature, 1), percent(outside.Humidity, 0), number(outside.Ratio*1000, 2),
			sys.Write(room.Dry, units.Temperature, 1), percent(room.Humidity, 0), number(room.Ratio*1000, 2))
	}
	return out.write(e, sh)
}

// airState reads a temperature and humidity option pair into a state of the air.
func airState(flag, t, rh string, p float64) (air.State, error) {
	temp, err := quantity(flag, t, units.Temperature)
	if err != nil {
		return air.State{}, err
	}
	h, err := share(flag+" humidity", rh)
	if err != nil {
		return air.State{}, err
	}
	s, err := air.FromHumidity(temp, h, p)
	if err != nil {
		return air.State{}, usagef("--%s: %v", flag, err)
	}
	return s, nil
}
