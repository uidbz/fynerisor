package builtin

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

type spyCaller struct{ got []string }

func (s *spyCaller) Call(h string, _ map[string]any) bool { s.got = append(s.got, h); return true }

func TestFormSubmitTextAtBuild(t *testing.T) {
	test.NewApp()
	doc := &scene.Document{Format: "fynerisor.scene/1", Title: "t", Root: &scene.Node{
		ID: "root", Type: "form",
		Props: map[string]any{"submit-text": "Save settings"},
		Children: []*scene.Node{{ID: "f1", Type: "field", Props: map[string]any{"label": "L"},
			Children: []*scene.Node{{ID: "e1", Type: "entry"}}}}}}
	v := render.NewView(doc, render.Options{Registry: NewRegistry(), Context: context.Background()})
	lo, ok := v.Live("root")
	if !ok {
		t.Fatal("no live for root")
	}
	f, ok := render.UnwrapLive(lo).Object().(*widget.Form)
	if !ok {
		t.Fatalf("root not a Form: %T", render.UnwrapLive(lo).Object())
	}
	if f.SubmitText != "Save settings" {
		t.Fatalf("BUG: SubmitText=%q at initial build (props never applied)", f.SubmitText)
	}
	if f.OnSubmit == nil {
		t.Fatal("BUG: OnSubmit not wired at initial build")
	}
}

// TestValueWidgetsDoNotFireAtProgrammaticSet pins the changed-wiring
// contract: fyne's SetSelected/SetValue invoke OnChanged for HOST-driven
// sets (Select fires even when nothing changed), but the document's
// `changed` wiring is user input only. Before the fix, a select with an
// initial selected value fired its handler at build — lars-server3's
// historic filter fetched the fleet at boot on its own; and any handler
// writing its own select could loop.
func TestValueWidgetsDoNotFireAtProgrammaticSet(t *testing.T) {
	test.NewApp()
	doc := &scene.Document{Format: "fynerisor.scene/1", Title: "t", Root: &scene.Node{
		ID: "root", Type: "vbox",
		Children: []*scene.Node{
			{ID: "s1", Type: "select", Props: map[string]any{
				"options": []any{"all", "running", "stopped"}, "selected": "all"},
				On: map[string][]scene.Action{"changed": {{Do: "call", Handler: "onSel"}}}},
			{ID: "s2", Type: "slider", Props: map[string]any{"value": 25.0},
				On: map[string][]scene.Action{"changed": {{Do: "call", Handler: "onSl"}}}},
		}}}
	sc := &spyCaller{}
	v := render.NewView(doc, render.Options{Registry: NewRegistry(), Caller: sc, Context: context.Background()})

	if len(sc.got) != 0 {
		t.Fatalf("build fired %v, want no calls (initial values are not user input)", sc.got)
	}
	if !v.RuntimeSet("s1", "selected", "running") || !v.RuntimeSet("s2", "value", 60.0) {
		t.Fatal("RuntimeSet failed")
	}
	if len(sc.got) != 0 {
		t.Fatalf("setProps fired %v, want no calls (host writes are not user input)", sc.got)
	}

	// A user choice still routes: fyne's popup menu ends in the same
	// OnChanged callback, reached through the widget once the build has
	// settled.
	selObj, ok := v.Live("s1")
	if !ok {
		t.Fatal("no live for s1")
	}
	sel, ok := render.UnwrapLive(selObj).Object().(*widget.Select)
	if !ok {
		t.Fatalf("s1 is %T, want *widget.Select", render.UnwrapLive(selObj).Object())
	}
	if sel.Selected != "running" {
		t.Fatalf("RuntimeSet did not set the select: %q", sel.Selected)
	}
	sel.OnChanged("stopped") // what the menu does on a user pick
	if len(sc.got) != 1 || sc.got[0] != "onSel" {
		t.Fatalf("user selection did not route: %v", sc.got)
	}
}

func TestButtonTapRoutesToCaller(t *testing.T) {
	test.NewApp()
	doc := &scene.Document{Format: "fynerisor.scene/1", Title: "t", Root: &scene.Node{
		ID: "root", Type: "vbox",
		Children: []*scene.Node{{ID: "b1", Type: "button",
			Props: map[string]any{"text": "..."},
			On:    map[string][]scene.Action{"tapped": {{Do: "call", Handler: "doBrowseBase"}}}}}}}
	sc := &spyCaller{}
	v := render.NewView(doc, render.Options{Registry: NewRegistry(), Caller: sc, Context: context.Background()})
	lo, ok := v.Live("b1")
	if !ok {
		t.Fatal("no live for b1")
	}
	btn, ok := render.UnwrapLive(lo).Object().(*widget.Button)
	if !ok {
		t.Fatalf("b1 not a Button: %T", render.UnwrapLive(lo).Object())
	}
	if btn.OnTapped == nil {
		t.Fatal("BUG: OnTapped nil on scene button")
	}
	btn.OnTapped()
	if len(sc.got) != 1 || sc.got[0] != "doBrowseBase" {
		t.Fatalf("BUG: tap did not route to Caller, calls=%v", sc.got)
	}
}
