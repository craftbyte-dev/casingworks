package cli

import (
	"github.com/craftbyte-dev/casingworks/units"
	"github.com/craftbyte-dev/casingworks/water"
)

func init() {
	register("water", command{
		summary: "the water each flush needs: what the mushrooms carry out and what the beds lose to the air",
		usage: "casingworks water --area A (--crop KG,KG... | --species S --substrate W) [--days D] [--air T]\n" +
			"       [--humidity H] [--speed V] [--units us] [--json|--csv|--markdown]",
		run: waterCommand,
	})
	examples["water"] = `casingworks water --area 336m2 --species white --substrate 32t --air 17C --humidity 88%`
}

// litres writes a volume of water in litres, or US gallons.
func litres(sys units.System, l float64) string {
	if sys.Name == "us" {
		return number(l/1000/units.USGallon, 0) + " gal"
	}
	return number(l, 0) + " L"
}

// perM2Litres writes litres a square metre, or US gallons a hundred square feet.
func perM2Litres(sys units.System, l float64) string {
	if sys.Name == "us" {
		return number(l/1000/units.USGallon*100*units.Foot*units.Foot, 2) + " gal/100 sq ft"
	}
	return number(l, 2) + " L/m2"
}

func waterCommand(e env, args []string) error {
	fs := flags("water")
	areaText := fs.String("area", "", "the bed area")
	given := fs.String("crop", "", "each flush's crop, such as 4600kg,3100kg,1500kg")
	name := fs.String("species", "", "the species, to forecast the crop")
	sub := fs.String("substrate", "", "the wet compost filled, to forecast the crop")
	daysText := fs.String("days", "7d", "the time from one flush to the next")
	airText := fs.String("air", "17C", "the room's air")
	humText := fs.String("humidity", "88%", "the room's humidity")
	speedText := fs.String("speed", "0.2m/s", "the air moving over the beds")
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
	if *areaText == "" {
		return usagef("give the bed --area")
	}
	area, err := positive("area", *areaText, units.Area)
	if err != nil {
		return err
	}
	flushes, source, err := cropOf(*given, *name, *sub)
	if err != nil {
		return err
	}
	hours, err := positive("days", *daysText, units.Duration)
	if err != nil {
		return err
	}
	temp, err := quantity("air", *airText, units.Temperature)
	if err != nil {
		return err
	}
	hum, err := share("humidity", *humText)
	if err != nil {
		return err
	}
	speed, err := quantity("speed", *speedText, units.Speed)
	if err != nil {
		return err
	}
	need, err := water.Need(flushes, area, hours/24, temp, hum, speed)
	if err != nil {
		return usagef("%v", err)
	}
	daily := water.Evaporation(temp, hum, speed)
	total := 0.0
	for _, f := range need {
		total += f.InCrop + f.Evaporated
	}
	if *out.json {
		list := []map[string]any{}
		for i, f := range need {
			list = append(list, map[string]any{"flush": i + 1, "crop_kg": round(f.Crop, 1), "in_crop_l": round(f.InCrop, 0),
				"evaporated_l": round(f.Evaporated, 0), "per_m2_l": round(f.PerM2, 2), "waterings": f.Waterings})
		}
		return writeJSON(e, map[string]any{"flushes": list, "total_l": round(total, 0), "evaporation_l_per_m2_day": round(daily, 3)})
	}
	sh := sheet{head: []string{"flush", "crop", "in the mushrooms", "to the air", "a square metre", "waterings"}}
	for i, f := range need {
		sh.row(number(float64(i+1), 0), sys.Write(f.Crop, units.Mass, 0), litres(sys, f.InCrop), litres(sys, f.Evaporated),
			perM2Litres(sys, f.PerM2), number(float64(f.Waterings), 0))
	}
	sh.note("From %s; %s of water in all.", source, litres(sys, total))
	sh.note("The beds lose %s a day to air at %s and %s moving at %s.", perM2Litres(sys, daily),
		sys.Write(temp, units.Temperature, 1), percent(hum, 0), sys.Write(speed, units.Speed, 2))
	sh.note("A casing takes %s at a watering before it runs through; split the water over the days before each flush.",
		perM2Litres(sys, water.MostAtOnce))
	return out.write(e, sh)
}
