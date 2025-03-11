package cli

import (
	"flag"

	"github.com/craftbyte-dev/casingworks/room"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("room", command{
		summary: "lay out a shelf room's beds and the compost they hold, and check the room around them",
		usage: "casingworks room --length L --width W --height H --rows N --tiers N [--bed-width W] [--bed-length L]\n" +
			"       [--floor F] [--gap G] [--fill R] [--density D] [--units us] [--json|--csv|--markdown]",
		run: roomCommand,
	})
	examples["room"] = `casingworks room --length 22m --width 5.4m --height 4.6m --rows 2 --tiers 6 --fill 95kg/m2`
}

// roomFlags are the options that describe a room, shared by every command that needs one.
type roomFlags struct {
	length, width, height, bedWidth, bedLength, floor, gap *string
	rows, tiers                                            *int
}

func addRoomFlags(fs *flag.FlagSet) roomFlags {
	return roomFlags{
		length:    fs.String("length", "", "the room's length inside the walls"),
		width:     fs.String("width", "", "the room's width inside the walls"),
		height:    fs.String("height", "", "the room's height to the ceiling"),
		rows:      fs.Int("rows", 2, "rows of racks along the room"),
		tiers:     fs.Int("tiers", 6, "tiers on each rack"),
		bedWidth:  fs.String("bed-width", "1.4m", "the width of a bed"),
		bedLength: fs.String("bed-length", "", "the length of a bed; two metres short of the room if not given"),
		floor:     fs.String("floor", "0.3m", "the clearance under the bottom tier"),
		gap:       fs.String("gap", "0.62m", "the spacing of the tiers"),
	}
}

// read reads a room from its options.
func (f roomFlags) read() (room.Room, error) {
	r := room.Room{Rows: *f.rows, Tiers: *f.tiers}
	if *f.length == "" || *f.width == "" || *f.height == "" {
		return room.Room{}, usagef("give the room's --length, --width and --height")
	}
	for _, q := range []struct {
		flag, text string
		to         *float64
	}{
		{"length", *f.length, &r.Length}, {"width", *f.width, &r.Width}, {"height", *f.height, &r.Height},
		{"bed-width", *f.bedWidth, &r.BedWidth}, {"gap", *f.gap, &r.Gap},
	} {
		v, err := positive(q.flag, q.text, units.Length)
		if err != nil {
			return room.Room{}, err
		}
		*q.to = v
	}
	v, err := quantity("floor", *f.floor, units.Length)
	if err != nil {
		return room.Room{}, err
	}
	r.Floor = v
	r.BedLength = r.Length - 2
	if *f.bedLength != "" {
		if r.BedLength, err = positive("bed-length", *f.bedLength, units.Length); err != nil {
			return room.Room{}, err
		}
	}
	if err := r.Check(); err != nil {
		return room.Room{}, usagef("%v", err)
	}
	return r, nil
}

func roomCommand(e env, args []string) error {
	fs := flags("room")
	rf := addRoomFlags(fs)
	fill := fs.String("fill", "95kg/m2", "the compost filled on a square metre of bed")
	density := fs.String("density", "450kg/m3", "the compost's density as filled")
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
	r, err := rf.read()
	if err != nil {
		return err
	}
	rate, err := units.Per(*fill, units.Mass, units.Area)
	if err != nil {
		return usagef("--fill: %v", err)
	}
	dens, err := units.Per(*density, units.Mass, units.Volume)
	if err != nil {
		return usagef("--density: %v", err)
	}
	f, err := r.Filled(rate, dens)
	if err != nil {
		return usagef("%v", err)
	}
	findings := append([]string{}, r.Findings(f)...)
	if *out.json {
		if err := writeJSON(e, map[string]any{
			"bed_area_m2": round(r.BedArea(), 2), "volume_m3": round(r.Volume(), 1), "compost_kg": round(f.Compost, 0),
			"depth_m": round(f.Depth, 3), "volume_per_tonne_m3": round(f.VolumePerTonne, 2), "aisle_m": round(r.Aisle(), 3),
			"headroom_m": round(r.Height-r.RackHeight(), 3), "findings": findings,
		}); err != nil {
			return err
		}
	} else {
		sh := sheet{head: []string{"quantity", "value"}}
		sh.row("beds", plural(r.Rows*r.Tiers, "bed")+" of "+sys.Write(r.BedWidth, units.Length, 2)+" by "+sys.Write(r.BedLength, units.Length, 1))
		sh.row("bed area", sys.Write(r.BedArea(), units.Area, 0))
		sh.row("compost", sys.Tonnage(f.Compost, 1)+" at "+sys.PerArea(rate, 1))
		sh.row("compost depth", sys.ShortLength(f.Depth, 0))
		sh.row("room air", sys.Write(r.Volume(), units.Volume, 0))
		sh.row("air for the compost", airPerTonne(sys, f.VolumePerTonne))
		sh.row("aisles", sys.Write(r.Aisle(), units.Length, 2))
		sh.row("top bed", sys.Write(r.RackHeight(), units.Length, 2)+", "+sys.Write(r.Height-r.RackHeight(), units.Length, 2)+" under the ceiling")
		for _, fnd := range findings {
			sh.note("Check: %s.", fnd)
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

// plural writes a count with its noun, adding an s for any count but one.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return number(float64(n), 0) + " " + noun + "s"
}

// airPerTonne writes a room's air for each tonne of compost, or for each short ton.
func airPerTonne(sys units.System, m3PerTonne float64) string {
	if sys.Name == "us" {
		return sys.Write(m3PerTonne*units.ShortTon/1000, units.Volume, 0) + " a short ton"
	}
	return sys.Write(m3PerTonne, units.Volume, 1) + " a tonne"
}
