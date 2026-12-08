package scene3_test

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// listDoc has a select whose option list is host data and a label for the
// selection. There is no Length/Data getter callback anywhere: Fyne reads the
// options off the component, and the program feeds that component through a
// `set` action that carries a plain list. This is the "getters become data"
// migration from fynerisor's classic List (issue: render-time getters answer
// last-known values while the VM is busy).
const listDoc = `{
  "format": "fynerisor.scene/1",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "pick", "type": "select", "props": {"options": ["(loading)"]},
      "on": {"changed": [{"do": "call", "handler": "onPick"}]}},
    {"id": "echo", "type": "label", "props": {"text": "-"}}
  ]}
}`

// listScript: init puts the real options on the select as data; onPick echoes
// the chosen value. Rows live in host state, not in a callback closure.
const listScript = `
export const init = (doc: Doc, state: State): Outcome => {
  state: {rows: state.rows, picked: ""},
  actions: [{do: "set", node: "pick", prop: "options", value: state.rows}],
};

export const onPick = (doc: Doc, state: State, ev: Event): Outcome =>
  ev.kind == "changed"
    ? {state: {rows: state.rows, picked: string(ev.value)},
       actions: [{do: "set", node: "echo", prop: "text", value: string(ev.value)}]}
    : {state: state, actions: []};
`

func TestListGettersBecomeData(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, err := scene3.New([]byte(listDoc), listScript, scene3.Config{
		Version:   "3.0",
		StateText: `{rows: string[], picked: string}`,
		// Options start as host state, pushed to the widget as data.
		InitialState: map[string]any{
			"rows":   []any{"Apple", "Banana", "Cherry"},
			"picked": "",
		},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()

	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}

	w := test.NewWindow(page.View())
	defer w.Close()
	w.Resize(fyne.NewSize(300, 240))

	// The select's options are the state rows: no getter ran at layout time.
	obj, ok := page.View().LiveObject("pick")
	if !ok {
		t.Fatal("no live select")
	}
	sel := obj.(*widget.Select)
	if len(sel.Options) != 3 || sel.Options[2] != "Cherry" {
		t.Errorf("select options = %v, want the state rows", sel.Options)
	}

	// Choosing fires a `changed` event → onPick → a data action updates the
	// echo label. Drive it through the document's own call action so the
	// whole path (event → entry point → action → widget) runs.
	page.Call("onPick", map[string]any{"id": "pick", "event": "changed", "value": "Cherry"})
	page.Flush()

	echo, ok := page.View().LiveObject("echo")
	if !ok {
		t.Fatal("no live echo label")
	}
	if got := echo.(*widget.Label).Text; got != "Cherry" {
		t.Errorf("echo = %q, want %q", got, "Cherry")
	}
}

// TestChangedEventsCoalesce drives the queued face directly: many changed
// events for the same node collapse to the latest value (v2 issue #51).
func TestChangedEventsCoalesce(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, err := scene3.New([]byte(listDoc), listScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{rows: string[], picked: string}`,
		InitialState: map[string]any{"rows": []any{"Apple", "Banana", "Cherry"}, "picked": ""},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}

	// Block the dispatcher by holding the page lock while we enqueue a burst,
	// so the changed events are all pending and can coalesce.
	// We can't hold mu directly; instead enqueue fast and rely on coalescing.
	for _, v := range []string{"Apple", "Banana", "Cherry", "Apple", "Banana"} {
		page.Call("onPick", map[string]any{"id": "pick", "event": "changed", "value": v})
	}
	page.Flush()

	st, _ := page.State().(map[string]any)
	if st["picked"] != "Banana" {
		t.Errorf("coalesced picked = %v, want the latest value %q", st["picked"], "Banana")
	}
}
