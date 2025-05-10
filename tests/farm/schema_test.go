package farm_test

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/craftbyte-dev/casingworks/farm"
)

// jsonNames lists the JSON names of a struct's fields.
func jsonNames(v any) []string {
	var out []string
	t := reflect.TypeOf(v)
	for i := 0; i < t.NumField(); i++ {
		out = append(out, strings.Split(t.Field(i).Tag.Get("json"), ",")[0])
	}
	sort.Strings(out)
	return out
}

func keys(m any) []string {
	var out []string
	for k := range m.(map[string]any) {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestTheSchemaNamesEveryField(t *testing.T) {
	s := farm.Schema()
	props := s["properties"].(map[string]any)
	if got, want := keys(props), jsonNames(farm.Farm{}); !reflect.DeepEqual(got, want) {
		t.Errorf("farm: %v, want %v", got, want)
	}
	room := props["rooms"].(map[string]any)["items"].(map[string]any)
	if got, want := keys(room["properties"]), jsonNames(farm.Room{}); !reflect.DeepEqual(got, want) {
		t.Errorf("room: %v, want %v", got, want)
	}
	fill := props["fills"].(map[string]any)["items"].(map[string]any)
	if got, want := keys(fill["properties"]), jsonNames(farm.Fill{}); !reflect.DeepEqual(got, want) {
		t.Errorf("fill: %v, want %v", got, want)
	}
	if _, err := json.Marshal(s); err != nil {
		t.Fatal(err)
	}
	enum := fill["properties"].(map[string]any)["species"].(map[string]any)["enum"].([]string)
	if len(enum) != 10 || enum[0] != "brown" {
		t.Errorf("species %v", enum)
	}
}
