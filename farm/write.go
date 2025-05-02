package farm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Marshal writes a record as the file keeps it: indented by two spaces, with a newline at
// the end.
func (f Farm) Marshal() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Save writes a record over a file by way of a new file beside it, so a record is never
// left half written.
func (f Farm) Save(path string) error {
	data, err := f.Marshal()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".record-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Current is the index of the fill in a room that has not been emptied, or -1.
func (f Farm) Current(room string) int {
	found := -1
	for i, x := range f.Fills {
		if x.Room == room && x.Emptied == "" && (found < 0 || x.Filled > f.Fills[found].Filled) {
			found = i
		}
	}
	return found
}

// AddFill fills a room. The room must be empty.
func (f *Farm) AddFill(x Fill) error {
	if _, ok := f.Room(x.Room); !ok {
		return fmt.Errorf("there is no room %q", x.Room)
	}
	if i := f.Current(x.Room); i >= 0 {
		return fmt.Errorf("room %s still holds the crop filled on %s; empty it first", x.Room, f.Fills[i].Filled)
	}
	f.Fills = append(f.Fills, x)
	return nil
}

// AddPick adds a flush picked to the crop in a room.
func (f *Farm) AddPick(room string, kg float64) error {
	i := f.Current(room)
	if i < 0 {
		return fmt.Errorf("room %s has no crop in it", room)
	}
	if !(kg >= 0) || kg > 1e6 {
		return fmt.Errorf("%v kg is not a flush picked", kg)
	}
	f.Fills[i].Picks = append(f.Fills[i].Picks, kg)
	return nil
}

// Empty empties a room on a day.
func (f *Farm) Empty(room string, on time.Time) error {
	i := f.Current(room)
	if i < 0 {
		return fmt.Errorf("room %s has no crop in it", room)
	}
	if on.IsZero() {
		return errors.New("give the day the room was emptied")
	}
	f.Fills[i].Emptied = on.Format(DateLayout)
	return nil
}
