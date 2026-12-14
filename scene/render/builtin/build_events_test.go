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
// contract: fyne's SetSelected/SetValue/SetChecked invoke OnChanged for
// HOST-driven sets (Select and Check fire even when nothing changed), but the
// document's `changed` wiring is user input only. Before the fix, a select
// with an initial selected value fired its handler at build — lars-server3's
// historic filter fetched the fleet at boot on its own; and any handler
// writing its own select could loop. Checkboxes had the same gap on both the
// build path and the setProps path: a document that ships `checked: true`
// replayed its own handler at open, which for a scene3 page means a run
// concurrent with the page being mounted.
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
			{ID: "s3", Type: "check", Props: map[string]any{"checked": true},
				On: map[string][]scene.Action{"changed": {{Do: "call", Handler: "onChk"}}}},
			{ID: "s4", Type: "radio", Props: map[string]any{
				"options": []any{"a", "b"}, "selected": "a"},
				On: map[string][]scene.Action{"changed": {{Do: "call", Handler: "onRadio"}}}},
		}}}
	sc := &spyCaller{}
	v := render.NewView(doc, render.Options{Registry: NewRegistry(), Caller: sc, Context: context.Background()})

	if len(sc.got) != 0 {
		t.Fatalf("build fired %v, want no calls (initial values are not user input)", sc.got)
	}

	// Silencing the event must not lose the value: the initial props still
	// reached every widget.
	live := func(id string) any {
		t.Helper()
		lo, ok := v.Live(id)
		if !ok {
			t.Fatalf("no live for %s", id)
		}
		return render.UnwrapLive(lo).Object()
	}
	sel, ok := live("s1").(*widget.Select)
	if !ok {
		t.Fatalf("s1 is %T, want *widget.Select", live("s1"))
	}
	if sel.Selected != "all" {
		t.Errorf("select initial value = %q, want the document's all", sel.Selected)
	}
	sld, ok := live("s2").(*widget.Slider)
	if !ok {
		t.Fatalf("s2 is %T, want *widget.Slider", live("s2"))
	}
	if sld.Value != 25 {
		t.Errorf("slider initial value = %v, want the document's 25", sld.Value)
	}
	chk, ok := live("s3").(*widget.Check)
	if !ok {
		t.Fatalf("s3 is %T, want *widget.Check", live("s3"))
	}
	if !chk.Checked {
		t.Error("check initial value = false, want the document's checked: true")
	}

	if !v.RuntimeSet("s1", "selected", "running") || !v.RuntimeSet("s2", "value", 60.0) ||
		!v.RuntimeSet("s3", "checked", false) || !v.RuntimeSet("s4", "selected", "b") {
		t.Fatal("RuntimeSet failed")
	}
	if len(sc.got) != 0 {
		t.Fatalf("setProps fired %v, want no calls (host writes are not user input)", sc.got)
	}
	if sel.Selected != "running" {
		t.Errorf("select after setProps = %q, want running", sel.Selected)
	}
	if chk.Checked {
		t.Error("check after setProps = true, want false")
	}

	// User input still routes: fyne's popup menu ends in the same OnChanged
	// callback, reached through the widget once the build has settled.
	sel.OnChanged("stopped") // what the menu does on a user pick
	if len(sc.got) != 1 || sc.got[0] != "onSel" {
		t.Fatalf("user selection did not route: %v", sc.got)
	}
	chk.OnChanged(true) // what a tap on the box does
	if len(sc.got) != 2 || sc.got[1] != "onChk" {
		t.Fatalf("user toggle did not route: %v", sc.got)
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
