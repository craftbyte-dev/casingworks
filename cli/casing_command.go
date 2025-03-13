package cli

import (
	"github.com/craftbyte-dev/casingworks/casing"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("casing", command{
		summary: "mix the casing for a room: peat, lime and the water that wets it",
		usage: "casingworks casing --area A [--depth D] [--lime L] [--delivered M] [--target M] [--settle F]\n" +
			"       [--peat D] [--bale V] [--units us] [--json|--csv|--markdown]",
		run: casingCommand,
	})
	examples["casing"] = `casingworks casing --area 336m2 --depth 50mm --lime 20% --delivered 55% --target 80% --bale 6m3`
}

func casingCommand(e env, args []string) error {
	fs := flags("casing")
	area := fs.String("area", "", "the bed area to case")
	depth := fs.String("depth", "50mm", "the casing's depth once settled")
	lime := fs.String("lime", "20%", "the lime's share of the volume")
	delivered := fs.String("delivered", "55%", "the peat's water share as delivered")
	target := fs.String("target", "80%", "the peat's water share once wetted")
	settle := fs.Float64("settle", casing.Usual.Settle, "how much larger the loose casing is than the settled layer")
	peat := fs.String("peat", "420kg/m3", "the delivered peat's bulk density")
	bale := fs.String("bale", "", "the volume of a bale of peat, to count bales")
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
	if *area == "" {
		return usagef("give the --area to case")
	}
	m := casing.Usual
	m.Settle = *settle
	if m.Area, err = positive("area", *area, units.Area); err != nil {
		return err
	}
	if m.Depth, err = positive("depth", *depth, units.Length); err != nil {
		return err
	}
	for _, s := range []struct {
		flag, text string
		to         *float64
	}{{"lime", *lime, &m.Lime}, {"delivered", *delivered, &m.Delivered}, {"target", *target, &m.Target}} {
		if *s.to, err = share(s.flag, s.text); err != nil {
			return err
		}
	}
	if m.Peat, err = units.Per(*peat, units.Mass, units.Volume); err != nil {
		return usagef("--peat: %v", err)
	}
	c, err := casing.Make(m)
	if err != nil {
		return usagef("%v", err)
	}
	bales := 0.0
	if *bale != "" {
		size, err := positive("bale", *bale, units.Volume)
		if err != nil {
			return err
		}
		bales = c.PeatVolume / size
	}
	if *out.json {
		doc := map[string]any{
			"loose_m3": round(c.Loose, 2), "peat_m3": round(c.PeatVolume, 2), "lime_m3": round(c.LimeVolume, 2),
			"peat_kg": round(c.PeatWeight, 0), "lime_kg": round(c.LimeWeight, 0), "water_kg": round(c.Water, 0),
			"wet_kg": round(c.Wet, 0), "kg_per_m2": round(c.PerSquareMetre, 1),
		}
		if *bale != "" {
			doc["bales"] = round(bales, 2)
		}
		return writeJSON(e, doc)
	}
	sh := sheet{head: []string{"part", "volume", "weight"}}
	sh.row("peat", sys.Write(c.PeatVolume, units.Volume, 1), sys.Tonnage(c.PeatWeight, 2))
	sh.row("lime", sys.Write(c.LimeVolume, units.Volume, 1), sys.Tonnage(c.LimeWeight, 2))
	sh.row("water", sys.Write(c.Water/1000, units.Volume, 1), sys.Tonnage(c.Water, 2))
	sh.row("casing", sys.Write(c.Loose, units.Volume, 1), sys.Tonnage(c.Wet, 2))
	sh.note("A %s layer over %s, mixed %s loose, the peat at %s water.", sys.ShortLength(m.Depth, 0),
		sys.Write(m.Area, units.Area, 0), number((m.Settle-1)*100, 0)+"%", percent(m.Target, 0))
	sh.note("Each square metre of bed carries %s of wet casing.", sys.Write(c.PerSquareMetre, units.Mass, 1))
	if *bale != "" {
		sh.note("The peat is %s bales of %s.", number(bales, 1), *bale)
	}
	return out.write(e, sh)
}
