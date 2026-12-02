// Command scene3-demo runs a live window on the experimental Risor v3 scene
// kernel (gui/scene3) for manual feel-checking of the prototype: a counter
// (host-owned state + data actions), a select whose options are host state
// (the getters-become-data migration), and the imperative Node/Page handles
// (host-held opaque state across runs). Every event is one bounded
// CallRecord; the page never holds a script closure.
//
// The v2 kernel and classic mode are not involved — this window exercises
// gui/scene3 only. Run it from anywhere:
//
//	go run ./cmd/scene3-demo
package main

import (
	"context"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/guithread"
	"github.com/uidbz/fynerisor/gui/scene3"
)

// demoDoc is a plain fynerisor.scene/1 document: no scene3-specific format,
// the same document language the v2 renderer and the designer use. Event
// wiring is the document's own declarative call actions.
const demoDoc = `{
  "format": "fynerisor.scene/1",
  "title": "scene3 demo",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "title", "type": "label", "props": {"text": "fynerisor scene3 — Risor v3 page", "bold": true}},
    {"id": "count", "type": "label", "props": {"text": "count: 0"}},
    {"id": "row1", "type": "hbox", "children": [
      {"id": "dec", "type": "button", "props": {"text": "Dec"},
        "on": {"tapped": [{"do": "call", "handler": "onDec"}]}},
      {"id": "inc", "type": "button", "props": {"text": "Inc", "importance": "high"},
        "on": {"tapped": [{"do": "call", "handler": "onTap"}]}},
      {"id": "reset", "type": "button", "props": {"text": "Reset"},
        "on": {"tapped": [{"do": "call", "handler": "onReset"}]}}
    ]},
    {"id": "pick", "type": "select", "props": {"options": ["(loading)"]},
      "on": {"changed": [{"do": "call", "handler": "onPick"}]}},
    {"id": "echo", "type": "label", "props": {"text": "nothing picked yet"}},
    {"id": "ok", "type": "check", "props": {"label": "Live checkbox (read via page().values())", "checked": false}},
    {"id": "row2", "type": "hbox", "children": [
      {"id": "poke", "type": "button", "props": {"text": "Handle write"},
        "on": {"tapped": [{"do": "call", "handler": "poke"}]}},
      {"id": "read", "type": "button", "props": {"text": "Handle read-back"},
        "on": {"tapped": [{"do": "call", "handler": "read"}]}}
    ]},
    {"id": "hint", "type": "label", "props": {"wrap": "word", "text":
      "Inc/Dec/Reset: typed host state + set actions. The select's options are state data, not a getter. Handle write/read-back use the imperative Node/Page escape hatch: the run writes through node(), and a later run reads what the earlier run wrote plus the live checkbox through page().values()."}}
  ]}
}`

// demoScript is the v3 sidecar. Bodies follow the rc.1 entry grammar: a
// record literal as a body needs no parens on its own, but after const
// statements it must be parenthesized and carries no trailing semicolon.
const demoScript = `
export const init = (doc: Doc, state: State): Outcome => {
  state: {count: state.count, rows: state.rows, picked: state.picked},
  actions: [
    {do: "set", node: "pick", prop: "options", value: state.rows},
    {do: "set", node: "count", prop: "text", value: "count: " + string(state.count)}
  ]
};

/** Inc: the count lives in host state; the label is a data action. */
export const onTap = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {count: state.count + 1, rows: state.rows, picked: state.picked},
  actions: [{do: "set", node: "count", prop: "text", value: "count: " + string(state.count + 1)}]
};

export const onDec = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {count: state.count - 1, rows: state.rows, picked: state.picked},
  actions: [{do: "set", node: "count", prop: "text", value: "count: " + string(state.count - 1)}]
};

export const onReset = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {count: 0, rows: state.rows, picked: ""},
  actions: [
    {do: "set", node: "count", prop: "text", value: "count: 0"},
    {do: "set", node: "echo", prop: "text", value: "nothing picked yet"}
  ]
};

/** The select changed: options arrived as data, the value leaves as data. */
export const onPick = (doc: Doc, state: State, ev: Event): Outcome =>
  ev.kind == "changed"
    ? {state: {count: state.count, rows: state.rows, picked: string(ev.value)},
       actions: [{do: "set", node: "echo", prop: "text", value: "picked: " + string(ev.value)}]}
    : {state: state, actions: []};

/** Handle write: node() changes the title and reads the live text back
    in the same run; the status line shows it. */
export const poke = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: state,
   actions: [{do: "status",
     text: node("title").set("text", "written by node() handle").text()}]};

/** Handle read-back across runs: node().text() sees what the earlier run
    wrote (host-held opaque state), and page().values() reads the live
    checkbox the user clicked. */
export const read = (doc: Doc, state: State, ev: Event): Outcome => {
  const values = page().values();
  const checked = bool(values.ok ?? false);
  ({state: state,
    actions: [{do: "set", node: "echo", prop: "text",
      value: "handle read: title is \"" + node("title").text() + "\", ok=" + string(checked)}]})
};
`

func main() {
	// Record main as the GUI goroutine so scene3's handle marshaling
	// (guithread.DoAndWaitContext) knows where to deliver work.
	guithread.Init(false)

	a := app.New()
	w := a.NewWindow("fynerisor scene3 — Risor v3 kernel demo")

	status := widget.NewLabel("ready")
	status.Truncation = fyne.TextTruncateEllipsis
	page, err := newDemoPage(func(line string) {
		guithread.Do(func() { status.SetText(line) })
	})
	if err != nil {
		log.Fatalf("scene3: %v", err)
	}
	defer page.Close()

	if err := page.Init(context.Background()); err != nil {
		log.Fatalf("scene3 init: %v", err)
	}
	guithread.Do(func() { status.SetText("page open — every tap is one bounded v3 run") })

	w.SetContent(container.NewBorder(nil, status, nil, nil, page.View()))
	w.Resize(fyne.NewSize(480, 640))
	w.ShowAndRun()
}

func newDemoPage(status func(string)) (*scene3.Page, error) {
	return scene3.New([]byte(demoDoc), demoScript, scene3.Config{
		Version:   "3.0",
		StateText: `{count: int, rows: string[], picked: string}`,
		InitialState: map[string]any{
			"count":  int64(0),
			"rows":   []any{"Apple", "Banana", "Cherry", "Durian"},
			"picked": "",
		},
		Status: status,
	})
}
