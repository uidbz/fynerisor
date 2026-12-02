package scene3

import (
	"reflect"
	"testing"
)

// convertEvent must carry the table cell payload through the closed union:
// the lars-server class of pages dispatches on column + dataRow.
func TestConvertEventCellTapped(t *testing.T) {
	got := convertEvent(map[string]any{
		"id": "runTable", "event": "cellTapped",
		"row": 3, "col": 0, "column": "Stop", "text": "Stop", "dataRow": 7,
	})
	want := map[string]any{
		"kind": "cellTapped", "node": "runTable",
		"row": int64(3), "col": int64(0), "column": "Stop", "cell": "Stop", "dataRow": int64(7),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent cellTapped = %#v, want %#v", got, want)
	}
}

func TestConvertEventCellTappedMinimal(t *testing.T) {
	got := convertEvent(map[string]any{"id": "t", "event": "cellTapped"})
	want := map[string]any{"kind": "cellTapped", "node": "t"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent bare cellTapped = %#v, want %#v", got, want)
	}
}

// actionRows covers the shapes the v3 runtime may hand back for string[][].
func TestActionRowsShapes(t *testing.T) {
	got := actionRows([]any{
		[]any{"a", "b"},
		[]string{"c"},
		[]any{1, "d"}, // non-strings dropped, row survives
	})
	want := [][]string{{"a", "b"}, {"c"}, {"d"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("actionRows = %#v, want %#v", got, want)
	}
	if r := actionRows(nil); r != nil {
		t.Errorf("actionRows(nil) = %#v, want nil", r)
	}
	if r := actionRows("nope"); r != nil {
		t.Errorf("actionRows(string) = %#v, want nil", r)
	}
}
