package cli

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/craftbyte-dev/casingworks/farm"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

func init() {
	register("record", command{
		summary: "add a fill, a flush picked or an emptying to a farm record",
		usage: "casingworks record fill --room R --species S --filled DATE --substrate W FARM.json\n" +
			"       casingworks record pick --room R --picked KG FARM.json\n" +
			"       casingworks record empty --room R --on DATE FARM.json",
		run: recordCommand,
	})
	examples["record"] = `casingworks record pick --room 3 --picked 4520kg --dry-run examples/hollow-lane.json`
}

func recordCommand(e env, args []string) error {
	fs := flags("record")
	roomName := fs.String("room", "", "the room")
	name := fs.String("species", "", "the species filled")
	filledText := fs.String("filled", "", "the day the room was filled")
	sub := fs.String("substrate", "", "the wet compost or substrate filled")
	picked := fs.String("picked", "", "the flush picked")
	onText := fs.String("on", "", "the day the room was emptied")
	dry := fs.Bool("dry-run", false, "write the record to the screen instead of the file")
	what := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		what, args = args[0], args[1:]
	}
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if what == "" {
		return usagef("give what to record: fill, pick or empty")
	}
	if len(words) != 1 {
		return usagef("give one farm record")
	}
	if *roomName == "" {
		return usagef("give the --room")
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	allowed := map[string][]string{
		"fill":  {"room", "species", "filled", "substrate", "dry-run"},
		"pick":  {"room", "picked", "dry-run"},
		"empty": {"room", "on", "dry-run"},
	}
	keep, ok := allowed[what]
	if !ok {
		return usagef("%q is not a thing to record: give fill, pick or empty", what)
	}
	for g := range given {
		if !slices.Contains(keep, g) {
			return usagef("record %s takes no --%s", what, g)
		}
	}
	rec, err := readFarm(words[0])
	if err != nil {
		return err
	}
	if problems := rec.Check(); len(problems) > 0 {
		return fmt.Errorf("%s has %s to put right first; casingworks lint lists them", words[0], plural(len(problems), "problem"))
	}
	var done string
	switch what {
	case "fill":
		if *name == "" || *filledText == "" || *sub == "" {
			return usagef("give the --species, the day --filled and the --substrate")
		}
		sp, err := species.Find(*name)
		if err != nil {
			return usagef("--species: %v", err)
		}
		on, err := dateOption("filled", *filledText)
		if err != nil {
			return err
		}
		kg, err := positive("substrate", *sub, units.Mass)
		if err != nil {
			return err
		}
		if err := rec.AddFill(farm.Fill{Room: *roomName, Species: sp.Key, Filled: on.Format(farm.DateLayout), Substrate: round(kg, 1)}); err != nil {
			return usagef("%v", err)
		}
		done = fmt.Sprintf("room %s filled with %s of %s on %s", *roomName, units.Format(kg, units.Mass, "kg", 0), sp.Name, on.Format(dateLayout))
	case "pick":
		if *picked == "" {
			return usagef("give the flush --picked")
		}
		kg, err := units.Parse(*picked, units.Mass)
		if err != nil {
			return usagef("--picked: %v", err)
		}
		if err := rec.AddPick(*roomName, round(kg, 1)); err != nil {
			return usagef("%v", err)
		}
		x := rec.Fills[rec.Current(*roomName)]
		done = fmt.Sprintf("flush %d of room %s, %s picked", len(x.Picks), *roomName, units.Format(kg, units.Mass, "kg", 0))
	case "empty":
		if *onText == "" {
			return usagef("give the day the room was emptied --on")
		}
		on, err := dateOption("on", *onText)
		if err != nil {
			return err
		}
		if err := rec.Empty(*roomName, on); err != nil {
			return usagef("%v", err)
		}
		done = fmt.Sprintf("room %s emptied on %s", *roomName, on.Format(dateLayout))
	}
	if problems := rec.Check(); len(problems) > 0 {
		return usagef("that would leave the record wrong: %s", problems[0])
	}
	if *dry {
		data, err := rec.Marshal()
		if err != nil {
			return err
		}
		_, err = e.stdout.Write(data)
		return err
	}
	if err := rec.Save(words[0]); err != nil {
		return fmt.Errorf("could not write %s: %w", words[0], err)
	}
	fmt.Fprintf(e.stdout, "Recorded %s.\n", done)
	return nil
}
