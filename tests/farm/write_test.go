package farm_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/farm"
)

func TestMarshalRoundTripsTheExample(t *testing.T) {
	want, err := os.ReadFile("../../examples/hollow-lane.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := example(t).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// The example is written the way the record writes itself, so a round trip is exact.
	if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n")), got) {
		t.Errorf("the round trip changed the file:\n%s", got)
	}
}

func TestAddFillPickAndEmpty(t *testing.T) {
	rec := record(t, `{"room": "1", "species": "white", "filled": "2025-01-06", "substrate_kg": 32000}`)
	if rec.Current("1") != 0 || rec.Current("2") != -1 {
		t.Fatalf("current %d %d", rec.Current("1"), rec.Current("2"))
	}
	if err := rec.AddFill(farm.Fill{Room: "1", Species: "white", Filled: "2025-03-01", Substrate: 1}); err == nil ||
		!strings.Contains(err.Error(), "still holds the crop filled on 2025-01-06") {
		t.Errorf("filled a full room: %v", err)
	}
	if err := rec.AddFill(farm.Fill{Room: "2"}); err == nil {
		t.Error("filled a room that is not there")
	}
	for _, kg := range []float64{4600, 3100} {
		if err := rec.AddPick("1", kg); err != nil {
			t.Fatal(err)
		}
	}
	if err := rec.AddPick("1", -1); err == nil {
		t.Error("a negative flush")
	}
	if err := rec.Empty("1", day("2025-02-20")); err != nil {
		t.Fatal(err)
	}
	if err := rec.Empty("1", day("2025-02-21")); err == nil {
		t.Error("emptied an empty room")
	}
	if err := rec.AddPick("1", 10); err == nil {
		t.Error("picked an empty room")
	}
	if err := rec.AddFill(farm.Fill{Room: "1", Species: "white", Filled: "2025-02-24", Substrate: 32000}); err != nil {
		t.Fatal(err)
	}
	if err := rec.Empty("1", day("")); err == nil {
		t.Error("emptied on no day")
	}
	x := rec.Fills[0]
	if len(x.Picks) != 2 || x.Picked() != 7700 || x.Emptied != "2025-02-20" || rec.Current("1") != 1 {
		t.Errorf("%+v, current %d", x, rec.Current("1"))
	}
	if p := rec.Check(); len(p) != 0 {
		t.Errorf("problems %v", p)
	}
}

func TestSaveReplacesTheFileWhole(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "farm.json")
	rec := example(t)
	if err := rec.Save(path); err != nil {
		t.Fatal(err)
	}
	rec.Name = "Renamed"
	if err := rec.Save(path); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	back, err := farm.Read(f)
	if err != nil || back.Name != "Renamed" {
		t.Errorf("%v %v", back.Name, err)
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 {
		t.Errorf("files left beside the record: %v", left)
	}
	if err := rec.Save(filepath.Join(dir, "no-such-dir", "farm.json")); err == nil {
		t.Error("saved into a folder that is not there")
	}
}
