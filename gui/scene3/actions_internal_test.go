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

// TestConvertEventItemTapped carries the tie component's item/value pair
// through the closed union (item=content hash, value=display name).
func TestConvertEventItemTapped(t *testing.T) {
	got := convertEvent(map[string]any{
		"id": "wall", "event": "itemTapped", "item": "abc123", "value": "Summer photo",
	})
	want := map[string]any{
		"kind": "itemTapped", "node": "wall", "item": "abc123", "value": "Summer photo",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent itemTapped = %#v, want %#v", got, want)
	}

	got = convertEvent(map[string]any{"id": "wall", "event": "itemSelected", "item": "abc123"})
	want = map[string]any{"kind": "itemSelected", "node": "wall", "item": "abc123", "value": ""}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent itemSelected = %#v, want %#v", got, want)
	}
}

// TestConvertEventHover keeps the pointer position (float32 from the Fyne
// callback) in the variant's float fields.
func TestConvertEventHover(t *testing.T) {
	got := convertEvent(map[string]any{
		"id": "door", "event": "hoverIn", "x": float32(12.5), "y": float32(9),
	})
	want := map[string]any{"kind": "hoverIn", "node": "door", "x": 12.5, "y": 9.0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent hoverIn = %#v, want %#v", got, want)
	}

	got = convertEvent(map[string]any{"id": "door", "event": "hoverOut"})
	want = map[string]any{"kind": "hoverOut", "node": "door", "x": 0.0, "y": 0.0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent hoverOut = %#v, want %#v", got, want)
	}
}

func TestConvertEventTappedPayload(t *testing.T) {
	got := convertEvent(map[string]any{
		"id": "play", "event": "tapped",
		"x": float32(3), "y": float32(4), "item": "hash", "value": "Track",
	})
	want := map[string]any{
		"kind": "tapped", "node": "play",
		"x": 3.0, "y": 4.0, "item": "hash", "value": "Track",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent tapped = %#v, want %#v", got, want)
	}
}

func TestConvertEventCancelled(t *testing.T) {
	got := convertEvent(map[string]any{"id": "form", "event": "cancelled"})
	want := map[string]any{"kind": "cancelled", "node": "form"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("convertEvent cancelled = %#v, want %#v", got, want)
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
