// Package farm reads a farm's record: its rooms and every fill that has gone into them,
// with the crop each fill gave. It is a JSON file a farm keeps by hand or writes from its
// own sheets, in metric units throughout.
//
//	{
//	  "farm": "Hollow Lane",
//	  "rooms": [{"name": "1", "length_m": 22, "width_m": 6.4, "height_m": 4.6, "rows": 2,
//	             "tiers": 6, "bed_width_m": 1.4, "bed_length_m": 20, "floor_m": 0.3, "gap_m": 0.62}],
//	  "fills": [{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000,
//	             "picks_kg": [4564, 3044, 1509], "emptied": "2025-02-21"}]
//	}
//
// Read refuses a file that is not a record at all. Check then lists every problem in one
// that is, each with the place in the file it was found.
package farm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/craftbyte-dev/casingworks/room"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/substrate"
)

// Room is a room in the record.
type Room struct {
	Name      string  `json:"name"`
	Length    float64 `json:"length_m"`
	Width     float64 `json:"width_m"`
	Height    float64 `json:"height_m"`
	Rows      int     `json:"rows"`
	Tiers     int     `json:"tiers"`
	BedWidth  float64 `json:"bed_width_m"`
	BedLength float64 `json:"bed_length_m"`
	Floor     float64 `json:"floor_m"`
	Gap       float64 `json:"gap_m"`
}

// Shelves is the room as the room package knows it.
func (r Room) Shelves() room.Room {
	return room.Room{Name: r.Name, Length: r.Length, Width: r.Width, Height: r.Height, Rows: r.Rows, Tiers: r.Tiers,
		BedWidth: r.BedWidth, BedLength: r.BedLength, Floor: r.Floor, Gap: r.Gap}
}

// Fill is one fill of a room and the crop it gave.
type Fill struct {
	Room      string    `json:"room"`
	Species   string    `json:"species"`
	Filled    string    `json:"filled"`
	Substrate float64   `json:"substrate_kg"`
	Picks     []float64 `json:"picks_kg,omitempty"`
	Emptied   string    `json:"emptied,omitempty"`
}

// DateLayout is how the record writes its dates.
const DateLayout = "2006-01-02"

// FilledOn is the day the fill went in; the zero time if it cannot be read.
func (f Fill) FilledOn() time.Time {
	t, _ := time.Parse(DateLayout, f.Filled)
	return t
}

// EmptiedOn is the day the room was emptied; the zero time while the crop is in.
func (f Fill) EmptiedOn() time.Time {
	t, _ := time.Parse(DateLayout, f.Emptied)
	return t
}

// Picked is the crop the fill has given so far, kg.
func (f Fill) Picked() float64 {
	sum := 0.0
	for _, p := range f.Picks {
		sum += p
	}
	return sum
}

// Efficiency is a fill's crop so far over its dry substrate, and false for a fill whose
// species is not known or that holds nothing.
func (f Fill) Efficiency() (float64, bool) {
	sp, err := species.Find(f.Species)
	if err != nil || !(f.Substrate > 0) {
		return 0, false
	}
	return f.Picked() / (f.Substrate * substrate.DryShare(sp)), true
}

// Farm is a farm's record.
type Farm struct {
	Name  string `json:"farm"`
	Rooms []Room `json:"rooms"`
	Fills []Fill `json:"fills"`
}

// MaxBytes is the largest record read.
const MaxBytes = 8 << 20

// Read reads a farm record. A field the record does not know is refused, as it is most
// likely a misspelling of one it does.
func Read(r io.Reader) (Farm, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Farm{}, err
	}
	if len(data) > MaxBytes {
		return Farm{}, fmt.Errorf("the record is larger than %d MB", MaxBytes>>20)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return Farm{}, errors.New("the record is empty")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var f Farm
	if err := dec.Decode(&f); err != nil {
		return Farm{}, placed(data, err)
	}
	if dec.More() {
		return Farm{}, errors.New("the record holds more than one JSON value")
	}
	return f, nil
}

// placed puts a line number on a decoding error where JSON gives an offset.
func placed(data []byte, err error) error {
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		return fmt.Errorf("line %d: %v", lineAt(data, syntax.Offset), syntax)
	case errors.As(err, &typ):
		return fmt.Errorf("line %d: %s must be a %s, not a JSON %s", lineAt(data, typ.Offset), typ.Field, typ.Type, typ.Value)
	case errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("the record ends part way through")
	}
	return err
}

func lineAt(data []byte, offset int64) int {
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	return bytes.Count(data[:offset], []byte("\n")) + 1
}

// Room finds a room by name.
func (f Farm) Room(name string) (Room, bool) {
	for _, r := range f.Rooms {
		if r.Name == name {
			return r, true
		}
	}
	return Room{}, false
}

// FillsOf returns a room's fills in the order they went in.
func (f Farm) FillsOf(name string) []Fill {
	var out []Fill
	for _, x := range f.Fills {
		if x.Room == name {
			out = append(out, x)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Filled < out[j].Filled })
	return out
}
