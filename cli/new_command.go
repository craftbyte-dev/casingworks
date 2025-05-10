package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/craftbyte-dev/casingworks/farm"
)

func init() {
	register("new", command{
		summary: "start a farm record with its rooms, all built alike",
		usage: "casingworks new --name N --rooms K --length L --width W --height H [--rows R] [--tiers T]\n" +
			"       [--bed-width W] [--bed-length L] [--floor F] [--gap G] [--first N] [--out FILE] [--force]",
		run: newCommand,
	})
	examples["new"] = `casingworks new --name "Kestrel Bank" --rooms 4 --length 22m --width 6.4m --height 4.6m`
	register("schema", command{
		summary: "write the JSON Schema of a farm record, for an editor to check one as it is typed",
		usage:   "casingworks schema [--out FILE]",
		run:     schemaCommand,
	})
	examples["schema"] = `casingworks schema --out farm.schema.json`
}

func newCommand(e env, args []string) error {
	fs := flags("new")
	name := fs.String("name", "", "the farm's name")
	count := fs.Int("rooms", 0, "the rooms")
	first := fs.Int("first", 1, "the number of the first room")
	rf := addRoomFlags(fs)
	outPath := fs.String("out", "", "write the record into this file instead of to the screen")
	force := fs.Bool("force", false, "write over a file that is already there")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if *name == "" {
		return usagef("give the farm's --name")
	}
	if *count < 1 || *count > 200 {
		return usagef("--rooms: a farm has 1 to 200 rooms")
	}
	if *first < 0 {
		return usagef("--first: rooms are numbered from 0 or more")
	}
	r, err := rf.read()
	if err != nil {
		return err
	}
	rec := farm.Farm{Name: *name, Fills: []farm.Fill{}}
	for i := 0; i < *count; i++ {
		// Millimetres are as fine as a room is built to, and keep feet from writing long tails.
		rec.Rooms = append(rec.Rooms, farm.Room{Name: strconv.Itoa(*first + i), Length: round(r.Length, 3),
			Width: round(r.Width, 3), Height: round(r.Height, 3), Rows: r.Rows, Tiers: r.Tiers,
			BedWidth: round(r.BedWidth, 3), BedLength: round(r.BedLength, 3), Floor: round(r.Floor, 3), Gap: round(r.Gap, 3)})
	}
	if p := rec.Check(); len(p) > 0 {
		return usagef("%v", p[0])
	}
	if *outPath == "" {
		data, err := rec.Marshal()
		if err != nil {
			return err
		}
		_, err = e.stdout.Write(data)
		return err
	}
	if _, err := os.Stat(*outPath); err == nil && !*force {
		return usagef("%s is already there; give --force to write over it", *outPath)
	}
	if err := rec.Save(*outPath); err != nil {
		return fmt.Errorf("could not write %s: %w", *outPath, err)
	}
	fmt.Fprintf(e.stdout, "Wrote %s with %s.\n", *outPath, plural(len(rec.Rooms), "room"))
	return nil
}

func schemaCommand(e env, args []string) error {
	fs := flags("schema")
	outPath := fs.String("out", "", "write the schema into this file instead of to the screen")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	data, err := json.MarshalIndent(farm.Schema(), "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if *outPath == "" {
		_, err := e.stdout.Write(data)
		return err
	}
	if err := writeFile(*outPath, string(data)); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "Wrote %s.\n", *outPath)
	return nil
}
