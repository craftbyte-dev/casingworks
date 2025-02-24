package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("air", command{
		summary: "read a room's air from a psychrometer or a humidity sensor",
		usage: "casingworks air --dry T (--wet T [--still] | --humidity RH | --dew T) [--altitude H | --pressure P]\n" +
			"       [--surface T] [--species S --stage STAGE] [--units us] [--json|--csv|--markdown]",
		run: airCommand,
	})
	examples["air"] = `casingworks air --dry 17C --wet 15.7C --species white --stage cropping --surface 14.5C`
}

func airCommand(e env, args []string) error {
	fs := flags("air")
	dry := fs.String("dry", "", "the dry bulb temperature")
	wet := fs.String("wet", "", "the wet bulb temperature of a psychrometer")
	still := fs.Bool("still", false, "the wet bulb hangs in still air rather than in a fan's draught")
	humidity := fs.String("humidity", "", "the relative humidity a sensor reads")
	dew := fs.String("dew", "", "the dew point a sensor reads")
	altitude := fs.String("altitude", "", "the farm's height above the sea")
	given := fs.String("pressure", "", "the air pressure, over the altitude")
	surface := fs.String("surface", "", "a surface to check for condensation: a cap, a wall or a pipe")
	name := fs.String("species", "", "the species growing in the room")
	stage := fs.String("stage", "", "the crop's stage, to hold the air to its band")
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
	if *dry == "" {
		return usagef("give the --dry bulb temperature")
	}
	t, err := quantity("dry", *dry, units.Temperature)
	if err != nil {
		return err
	}
	p, err := pressure(*altitude, *given)
	if err != nil {
		return err
	}
	sp, st, banded, err := stageOf(*name, *stage)
	if err != nil {
		return err
	}
	given2 := 0
	for _, s := range []string{*wet, *humidity, *dew} {
		if s != "" {
			given2++
		}
	}
	if given2 != 1 {
		return usagef("give one of --wet, --humidity and --dew")
	}
	if *still && *wet == "" {
		return usagef("--still describes a wet bulb; give --wet")
	}
	var s air.State
	switch {
	case *wet != "":
		w, err := quantity("wet", *wet, units.Temperature)
		if err != nil {
			return err
		}
		constant := air.Ventilated
		if *still {
			constant = air.Still
		}
		s, err = air.FromWetBulb(t, w, p, constant)
		if err != nil {
			return usagef("%v", err)
		}
	case *humidity != "":
		rh, err := share("humidity", *humidity)
		if err != nil {
			return err
		}
		s, err = air.FromHumidity(t, rh, p)
		if err != nil {
			return usagef("%v", err)
		}
	default:
		d, err := quantity("dew", *dew, units.Temperature)
		if err != nil {
			return err
		}
		s, err = air.FromDewPoint(t, d, p)
		if err != nil {
			return usagef("%v", err)
		}
	}
	findings := []string{}
	if banded {
		if s.Dry < st.AirLow || s.Dry > st.AirHigh {
			findings = append(findings, fmt.Sprintf("the air at %s is outside %s for %s %s",
				sys.Write(s.Dry, units.Temperature, 1), band(sys, st.AirLow, st.AirHigh), sp.Name, st.Name))
		}
		if s.Humidity < st.HumidityLow || s.Humidity > st.HumidityHigh {
			findings = append(findings, fmt.Sprintf("the humidity of %s is outside %s to %s for %s %s",
				percent(s.Humidity, 1), percent(st.HumidityLow, 0), percent(st.HumidityHigh, 0), sp.Name, st.Name))
		}
	}
	var surf float64
	wetSurface := false
	if *surface != "" {
		surf, err = quantity("surface", *surface, units.Temperature)
		if err != nil {
			return err
		}
		if s.Condenses(surf) {
			wetSurface = true
			findings = append(findings, fmt.Sprintf("a surface at %s is below the dew point of %s and will run wet",
				sys.Write(surf, units.Temperature, 1), sys.Write(s.Dew, units.Temperature, 1)))
		}
	}
	if *out.json {
		doc := map[string]any{
			"dry": temp(sys, s.Dry), "wet": temp(sys, s.Wet), "dew": temp(sys, s.Dew),
			"humidity": round(s.Humidity, 4), "pressure_pa": round(s.Pressure, 0),
			"vapour_pa": round(s.Vapour, 1), "deficit_pa": round(s.Deficit, 1),
			"moisture_g_kg": round(s.Ratio*1000, 2), "absolute_g_m3": round(s.Absolute*1000, 2),
			"enthalpy_kj_kg": round(s.Enthalpy, 2), "density_kg_m3": round(s.Density, 4),
			"temperature_unit": sys.Temperature, "findings": findings,
		}
		if *surface != "" {
			doc["surface_wet"] = wetSurface
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"quantity", "value"}}
		sh.row("dry bulb", sys.Write(s.Dry, units.Temperature, 1))
		sh.row("wet bulb", sys.Write(s.Wet, units.Temperature, 1))
		sh.row("dew point", sys.Write(s.Dew, units.Temperature, 1))
		sh.row("relative humidity", percent(s.Humidity, 1))
		sh.row("vapour pressure deficit", number(s.Deficit, 0)+" Pa")
		sh.row("moisture", number(s.Ratio*1000, 2)+" g/kg dry air")
		sh.row("water in the air", number(s.Absolute*1000, 2)+" g/m3")
		sh.row("enthalpy", number(s.Enthalpy, 1)+" kJ/kg dry air")
		sh.row("density", number(s.Density, 3)+" kg/m3")
		sh.row("pressure", units.Grouped(s.Pressure)+" Pa")
		for _, f := range findings {
			sh.note("Check: %s.", f)
		}
		if banded && len(findings) == 0 {
			sh.note("In band for %s %s.", sp.Name, st.Name)
		}
		if *surface != "" && !wetSurface {
			sh.note("A surface at %s stays dry, %s above the dew point.", sys.Write(surf, units.Temperature, 1),
				sys.Degrees(surf-s.Dew, 1))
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
