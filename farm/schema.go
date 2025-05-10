package farm

import (
	"github.com/craftbyte-dev/casingworks/species"
)

// Schema is a JSON Schema for the record, for editors that check a file as it is typed.
func Schema() map[string]any {
	length := func(about string) map[string]any {
		return map[string]any{"type": "number", "exclusiveMinimum": 0, "maximum": 500, "description": about + ", m"}
	}
	date := map[string]any{"type": "string", "pattern": `^\d{4}-\d{2}-\d{2}$`}
	room := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"name", "length_m", "width_m", "height_m", "rows", "tiers", "bed_width_m", "bed_length_m", "gap_m"},
		"properties": map[string]any{
			"name":         map[string]any{"type": "string", "minLength": 1},
			"length_m":     length("the room's length inside the walls"),
			"width_m":      length("the room's width inside the walls"),
			"height_m":     length("the room's height to the ceiling"),
			"rows":         map[string]any{"type": "integer", "minimum": 1, "maximum": 20},
			"tiers":        map[string]any{"type": "integer", "minimum": 1, "maximum": 12},
			"bed_width_m":  length("the width of a bed"),
			"bed_length_m": length("the length of a bed"),
			"floor_m":      map[string]any{"type": "number", "minimum": 0, "description": "the clearance under the bottom tier, m"},
			"gap_m":        length("the spacing of the tiers"),
		},
	}
	fill := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"room", "species", "filled", "substrate_kg"},
		"properties": map[string]any{
			"room":         map[string]any{"type": "string"},
			"species":      map[string]any{"type": "string", "enum": species.Keys()},
			"filled":       date,
			"substrate_kg": map[string]any{"type": "number", "exclusiveMinimum": 0, "maximum": 1e6},
			"picks_kg":     map[string]any{"type": "array", "items": map[string]any{"type": "number", "minimum": 0, "maximum": 1e6}},
			"emptied":      date,
		},
	}
	return map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"title":                "casingworks farm record",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"farm", "rooms", "fills"},
		"properties": map[string]any{
			"farm":  map[string]any{"type": "string", "minLength": 1},
			"rooms": map[string]any{"type": "array", "minItems": 1, "items": room},
			"fills": map[string]any{"type": "array", "items": fill},
		},
	}
}
