package hostkit_test

import (
	"reflect"
	"testing"

	"github.com/uidbz/fynerisor/gui/scene3/hostkit"
)

func TestJSONValueCanonicalShapes(t *testing.T) {
	got, err := hostkit.JSONValue(`{"n": 3, "f": 42.5, "s": "x", "b": true,
		"list": [1, 2.5, "y"], "obj": {"deep": 7}, "nil": null}`)
	if err != nil {
		t.Fatalf("JSONValue: %v", err)
	}
	want := map[string]any{
		"n":    int64(3),
		"f":    42.5,
		"s":    "x",
		"b":    true,
		"list": []any{int64(1), 2.5, "y"},
		"obj":  map[string]any{"deep": int64(7)},
		"nil":  nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSONValue = %#v, want %#v", got, want)
	}
}

// A Go float64 (a host struct's own field) is not a JSON whole number: it stays
// float, so a state field declared float keeps working.
func TestHostValueKeepsGoFloats(t *testing.T) {
	got := hostkit.HostValue(map[string]any{"pct": 42.0})
	if v, ok := got.(map[string]any)["pct"].(float64); !ok || v != 42.0 {
		t.Errorf("HostValue = %#v, want pct float64(42)", got)
	}
}

func TestJSONValueRejectsMalformed(t *testing.T) {
	if _, err := hostkit.JSONValue(`{oops}`); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}

func TestValueReaders(t *testing.T) {
	m := map[string]any{
		"seq":     int64(7),
		"percent": 61.5,
		"text":    "hello",
		"nested":  map[string]any{"a": int64(1)},
		"list":    []any{"a", int64(2)},
	}
	if got := hostkit.FieldText(m, "missing", "text"); got != "hello" {
		t.Errorf("FieldText = %q", got)
	}
	if got := hostkit.FieldInt(m, "missing", "percent"); got != 61 {
		t.Errorf("FieldInt(percent) = %d, want 61", got)
	}
	if got := hostkit.FieldInt(m, "seq"); got != 7 {
		t.Errorf("FieldInt(seq) = %d, want 7", got)
	}
	if got := hostkit.Strings(m["list"]); !reflect.DeepEqual(got, []string{"a", "2"}) {
		t.Errorf("Strings = %#v", got)
	}
	if !hostkit.Bool("true") || hostkit.Bool("no") {
		t.Error("Bool(string) wrong")
	}
	if hostkit.Text(nil) != "" || hostkit.Text(int64(12)) != "12" {
		t.Error("Text(nil/int) wrong")
	}
	if hostkit.Int("44") != 44 || hostkit.Int("junk") != 0 {
		t.Error("Int(string) wrong")
	}
}
