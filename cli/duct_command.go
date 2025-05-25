package cli

import (
	"fmt"

	"github.com/craftbyte-dev/casingworks/plant"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("duct", command{
		summary: "size a room's perforated air duct: its diameter, its holes and the pressure it needs",
		usage: "casingworks duct --flow F --length L [--velocity V] [--hole D] [--jet V]\n" +
			"       [--units us] [--json|--csv|--markdown]",
		run: ductCommand,
	})
	examples["duct"] = `casingworks duct --flow 6000m3/h --length 20m`
}

func ductCommand(e env, args []string) error {
	fs := flags("duct")
	flowText := fs.String("flow", "", "the air the duct carries")
	lengthText := fs.String("length", "", "the duct's length")
	velText := fs.String("velocity", "8m/s", "the most the air may move in the duct")
	holeText := fs.String("hole", "25mm", "the holes' diameter")
	jetText := fs.String("jet", "12m/s", "the speed the air leaves the holes at")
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
	if *flowText == "" || *lengthText == "" {
		return usagef("give the --flow and the duct's --length")
	}
	flow, err := positive("flow", *flowText, units.Airflow)
	if err != nil {
		return err
	}
	length, err := positive("length", *lengthText, units.Length)
	if err != nil {
		return err
	}
	vel, err := positive("velocity", *velText, units.Speed)
	if err != nil {
		return err
	}
	hole, err := positive("hole", *holeText, units.Length)
	if err != nil {
		return err
	}
	jet, err := positive("jet", *jetText, units.Speed)
	if err != nil {
		return err
	}
	d, err := plant.SizeDuct(flow/3600, length, vel, hole, jet)
	if err != nil {
		return usagef("%v", err)
	}
	findings := []string{}
	if d.OverSized {
		findings = append(findings, fmt.Sprintf("no duct made carries %s at %s; split the air between two ducts",
			sys.Write(flow, units.Airflow, 0), sys.Write(vel, units.Speed, 1)))
	}
	if !d.Even {
		findings = append(findings, fmt.Sprintf("the holes have %s of the duct's cross section, so the far end blows harder; blow them faster or use a wider duct",
			percent(d.Ratio, 0)))
	}
	if d.Spacing < 2*hole {
		findings = append(findings, fmt.Sprintf("holes every %s leave too little duct between them; use larger holes or a longer duct",
			sys.ShortLength(d.Spacing, 0)))
	}
	if *out.json {
		if err := writeJSON(e, map[string]any{"diameter_m": d.Diameter, "velocity_m_s": round(d.Velocity, 2), "holes": d.Holes,
			"spacing_m": round(d.Spacing, 3), "ratio": round(d.Ratio, 3), "pressure_pa": round(d.Pressure, 0), "even": d.Even,
			"findings": findings}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"measure", "value"}}
		sh.row("diameter", sys.ShortLength(d.Diameter, 0))
		sh.row("air in the duct", sys.Write(d.Velocity, units.Speed, 1))
		sh.row("holes", fmt.Sprintf("%d of %s, in two rows", d.Holes, sys.ShortLength(hole, 0)))
		sh.row("along each row", "every "+sys.ShortLength(d.Spacing, 0))
		sh.row("holes to duct", percent(d.Ratio, 0))
		sh.row("pressure", number(d.Pressure, 0)+" Pa")
		sh.note("%s along %s, leaving the holes at %s.", sys.Write(flow, units.Airflow, 0), sys.Write(length, units.Length, 1),
			sys.Write(jet, units.Speed, 1))
		if d.Even {
			sh.note("The holes have no more area than the duct, so it blows evenly from end to end.")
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
