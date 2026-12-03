package builtin

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// The split offset prop applies at build: the build path does not run
// Update, so a doc-declared 0.7 must already be on the live at creation.
func TestSplitOffsetAtBuild(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	doc := &scene.Document{Title: "sp", Root: &scene.Node{
		ID: "root", Type: "free",
		Props: map[string]any{"designW": 800.0, "designH": 600.0, "scale": "none"},
		Children: []*scene.Node{{
			ID: "sp", Type: "hsplit", Place: scene.Place{X: 0, Y: 0, W: 800, H: 600},
			Props: map[string]any{"offset": 0.7},
			Children: []*scene.Node{
				{ID: "a", Type: "label", Props: map[string]any{"text": "A"},
					Place: scene.Place{Slot: "leading"}},
				{ID: "b", Type: "label", Props: map[string]any{"text": "B"},
					Place: scene.Place{Slot: "trailing"}},
			},
		}},
	}}
	v := render.NewView(doc, render.Options{Registry: NewRegistry()})
	l, ok := v.Live("sp")
	if !ok {
		t.Fatal("no live sp")
	}
	sp := render.UnwrapLive(l).(*splitLive)
	if off := sp.split.Offset; off < 0.69 || off > 0.71 {
		t.Errorf("build offset = %v, want 0.7", off)
	}
}
