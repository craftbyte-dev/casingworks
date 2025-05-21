package cli

// Readers of the option values many commands share, so each reports a mistake the same way.

import (
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/casingworks/air"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/units"
)

// quantity reads an option holding a quantity of one kind.
func quantity(flag, text string, kind units.Kind) (float64, error) {
	v, err := units.Parse(text, kind)
	if err != nil {
		return 0, usagef("--%s: %v", flag, err)
	}
	return v, nil
}

// positive reads an option holding a quantity that must be above zero.
func positive(flag, text string, kind units.Kind) (float64, error) {
	v, err := units.Positive(text, kind)
	if err != nil {
		return 0, usagef("--%s: %v", flag, err)
	}
	return v, nil
}

// share reads an option holding a percentage or a fraction.
func share(flag, text string) (float64, error) {
	v, err := units.Fraction(text)
	if err != nil {
		return 0, usagef("--%s: %v", flag, err)
	}
	return v, nil
}

// pressure reads the --altitude and --pressure options into an air pressure; the pressure
// wins when both are given, as a barometer beats a map.
func pressure(altitude, given string) (float64, error) {
	if given != "" {
		p, err := positive("pressure", given, units.Pressure)
		if err != nil {
			return 0, err
		}
		return p, nil
	}
	if altitude == "" {
		return air.SeaLevel, nil
	}
	h, err := quantity("altitude", altitude, units.Length)
	if err != nil {
		return 0, err
	}
	if h < -500 || h > 5000 {
		return 0, usagef("--altitude: %s is not where a farm stands", altitude)
	}
	return air.PressureAt(h), nil
}

// stageOf reads a --species and --stage pair; both empty is no stage.
func stageOf(name, stage string) (species.Species, species.Stage, bool, error) {
	if name == "" && stage == "" {
		return species.Species{}, species.Stage{}, false, nil
	}
	if name == "" || stage == "" {
		return species.Species{}, species.Stage{}, false, usagef("give both --species and --stage")
	}
	s, err := species.Find(name)
	if err != nil {
		return species.Species{}, species.Stage{}, false, usagef("--species: %v", err)
	}
	st, err := s.Stage(stage)
	if err != nil {
		return species.Species{}, species.Stage{}, false, usagef("--stage: %v", err)
	}
	return s, st, true, nil
}

// numberOption reads an option holding a plain number of zero or more, with no unit.
func numberOption(flag, text string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !(v >= 0) || math.IsInf(v, 0) {
		return 0, usagef("--%s: %q is not a number of zero or more", flag, text)
	}
	return v, nil
}
