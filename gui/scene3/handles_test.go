package scene3_test

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// handleDoc has a label and a check used to prove the imperative handle path:
// a run reads and writes live widget state directly, and the underlying
// objects are host-owned and persist across runs (03-host 3.4.6 item 6,
// design 19-11).
const handleDoc = `{
  "format": "fynerisor.scene/1",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "title", "type": "label", "props": {"text": "before"}},
    {"id": "ok", "type": "check", "props": {"label": "OK?", "checked": false}}
  ]}
}`

// handleScript uses the Node/Page handles: init writes the label through a
// handle (not an action), and readBack reads the live text plus the form
// snapshot. This exercises receiver-as-args[0], cancellation-aware GUI-thread
// marshaling, and host-held opaque state.
const handleScript = `
export const init = (doc: Doc, state: State): Outcome =>
  {state: state, actions: []};

export const write = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: state,
   actions: [{do: "status",
     text: node("title").set("text", "after-handle").text()}]};

export const readBack = (doc: Doc, state: State, ev: Event): Outcome => {
  const values = page().values();
  const checked = bool(values.ok ?? false);
  ({state: state,
    actions: [{do: "set", node: "title", prop: "text",
      value: node("title").text() + (checked ? "/checked" : "/unchecked")}]})
};
`

func newHandlePage(t *testing.T) *scene3.Page {
	t.Helper()
	page, err := scene3.New([]byte(handleDoc), handleScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{}`,
		InitialState: map[string]any{},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(page.Close)
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	w := test.NewWindow(page.View())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(300, 240))
	return page
}

func titleText(t *testing.T, page *scene3.Page) string {
	t.Helper()
	obj, ok := page.View().LiveObject("title")
	if !ok {
		t.Fatal("no live title")
	}
	return obj.(*widget.Label).Text
}

// TestHandleWriteThenRead: a run writes the label via node.set and reads it
// back in the same run (the action carries the live text).
func TestHandleWriteThenRead(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	status := ""
	p, err := scene3.New([]byte(handleDoc), handleScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{}`,
		InitialState: map[string]any{},
		Status:       func(s string) { status = s },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()
	if err := p.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	w := test.NewWindow(p.View())
	defer w.Close()
	w.Resize(fyne.NewSize(300, 240))

	if err := p.Dispatch(context.Background(), "write", nil); err != nil {
		t.Fatalf("write: %v", err)
	}
	if status != "after-handle" {
		t.Errorf("handle write+read: status = %q, want %q", status, "after-handle")
	}
	if txt := titleText(t, p); txt != "after-handle" {
		t.Errorf("label after handle write = %q, want after-handle", txt)
	}
}

// TestHandleStatePersists: node state is host-owned and survives across
// runs — the run that reads (readBack) sees what an earlier run wrote, and
// reads the live checkbox through page().values().
func TestHandleStatePersists(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page := newHandlePage(t)

	// Run 1 writes through a handle.
	if err := page.Dispatch(context.Background(), "write", nil); err != nil {
		t.Fatalf("write: %v", err)
	}
	if txt := titleText(t, page); txt != "after-handle" {
		t.Fatalf("label after write = %q, want after-handle", txt)
	}

	// Check the live checkbox from the host side (a user would click it).
	guithread := test.NewWindow(page.View())
	defer guithread.Close()
	obj, _ := page.View().LiveObject("ok")
	obj.(*widget.Check).SetChecked(true)

	// Run 2 reads both the label (written in run 1) and the form snapshot.
	if err := page.Dispatch(context.Background(), "readBack", nil); err != nil {
		t.Fatalf("readBack: %v", err)
	}
	if txt := titleText(t, page); txt != "after-handle/checked" {
		t.Errorf("cross-run read = %q, want %q", txt, "after-handle/checked")
	}
}
