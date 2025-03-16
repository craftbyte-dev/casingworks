package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/plant"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("ventilate", command{
		summary: "work out the fresh air that holds a room's carbon dioxide at its setpoint",
		usage: "casingworks ventilate --species S --stage STAGE --substrate W [--setpoint PPM] [--outside PPM]\n" +
			"       [--air T] [--volume V] [--fan F] [--altitude H | --pressure P] [--units us] [--json|--csv|--markdown]",
		run: ventilateCommand,
	})
	examples["ventilate"] = `casingworks ventilate --species white --stage cropping --substrate 32t --volume 546m3 --fan 1500m3/h`
}

func ventilateCommand(e env, args []string) error {
	fs := flags("ventilate")
	name := fs.String("species", "", "the species growing in the room")
	stage := fs.String("stage", "", "the crop's stage")
	substrate := fs.String("substrate", "", "the wet compost or substrate in the room")
	setpoint := fs.String("setpoint", "", "the carbon dioxide to hold; the stage's most if not given")
	outside := fs.String("outside", "420ppm", "the carbon dioxide of the outdoor air")
	airT := fs.String("air", "", "the room air; the middle of the stage's band if not given")
	volume := fs.String("volume", "", "the room's air, for the changes an hour")
	fan := fs.String("fan", "", "the fresh air the fan delivers, to check against the need")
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
	rate, err := plant.RespirationOf(st.Name)
	if err != nil {
		return err
	}
	kg, err := positive("substrate", *substrate, units.Mass)
	if err != nil {
		return err
	}
	set := st.CO2Max
	if *setpoint != "" {
		if set, err = positive("setpoint", *setpoint, units.Concentration); err != nil {
			return err
		}
	}
	in, err := quantity("outside", *outside, units.Concentration)
	if err != nil {
		return err
	}
	t := (st.AirLow + st.AirHigh) / 2
	if *airT != "" {
		if t, err = quantity("air", *airT, units.Temperature); err != nil {
			return err
		}
	}
	p, err := pressure(*altitude, *given)
	if err != nil {
		return err
	}
	vol := 1.0
	if *volume != "" {
		if vol, err = positive("volume", *volume, units.Volume); err != nil {
			return err
		}
	}
	v, err := plant.FreshAir(kg/1000, rate, set, in, t, p, vol)
	if err != nil {
		return usagef("%v", err)
	}
	var findings []string
	var delivered float64
	if *fan != "" {
		if delivered, err = positive("fan", *fan, units.Airflow); err != nil {
			return err
		}
		if delivered < v.Fresh {
			findings = append(findings, fmt.Sprintf("the fan's %s is short of the %s needed; the room will sit at %s ppm",
				sys.Write(delivered, units.Airflow, 0), sys.Write(v.Fresh, units.Airflow, 0),
				units.Grouped(in+(set-in)*v.Fresh/delivered)))
		}
	}
	if *out.json {
		doc := map[string]any{
			"species": sp.Key, "stage": st.Name, "respiration_g_t_h": rate, "produced_kg_h": round(v.Produced, 3),
			"setpoint_ppm": set, "outside_ppm": in, "fresh_m3_h": round(v.Fresh, 1),
			"fresh_m3_h_per_tonne": round(v.Fresh/(kg/1000), 2), "findings": append([]string{}, findings...),
		}
		if *volume != "" {
			doc["changes_per_h"] = round(v.Changes, 2)
		}
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"quantity", "value"}}
		sh.row("substrate", sys.Tonnage(kg, 1))
		sh.row("respiration", number(rate, 0)+" g CO2 a tonne an hour")
		sh.row("carbon dioxide given off", sys.Write(v.Produced, units.Mass, 2)+" an hour")
		sh.row("setpoint", units.Grouped(set)+" ppm against "+units.Grouped(in)+" ppm outside")
		sh.row("fresh air", sys.Write(v.Fresh, units.Airflow, 0))
		sh.row("fresh air a tonne", sys.Write(v.Fresh/(kg/1000), units.Airflow, 1))
		if *volume != "" {
			sh.row("air changes", number(v.Changes, 2)+" an hour")
		}
		sh.note("%s %s, the room at %s.", sp.Name, st.Name, sys.Write(t, units.Temperature, 1))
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
