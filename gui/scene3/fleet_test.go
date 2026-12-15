package scene3_test

import (
	"context"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// fleetDoc exercises the lars-server-shaped surface: a table fed through the
// rows verb, and tabs whose switches must reach the script.
const fleetDoc = `{
  "format": "fynerisor.scene/1",
  "title": "fleet",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "mark", "type": "label", "props": {"text": "(unset)"}},
    {"id": "tbl", "type": "table", "props": {"title": "Jobs",
      "columns": ["Stop", "Server"]},
      "on": {"needRows": [{"do": "call", "handler": "onNeed"}]}},
    {"id": "tabs", "type": "tabs",
      "on": {"selected": [{"do": "call", "handler": "onTab"}]},
      "children": [
        {"id": "pa", "type": "label", "place": {"title": "A"}, "props": {"text": "pa"}},
        {"id": "pb", "type": "label", "place": {"title": "B"}, "props": {"text": "pb"}}
      ]}
  ]}
}`

const fleetScript = `
export const init = (doc: Doc, state: State): Outcome =>
  {state: {n: 0}, actions: []};

export const fill = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: {n: 1},
   actions: [{do: "rows", node: "tbl",
              rows: [["Stop", "srv-a"], ["Stop", "srv-b"]]}]};

export const badrows = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: {n: 2}, actions: [{do: "rows", node: "mark", rows: [["x"]]}]};

export const winrows = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: {n: 4},
   actions: [{do: "rows", node: "tbl", rows: [["-", "srv-k"]],
              offset: 10, total: 12}]};

export const onNeed = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: {n: 5},
   actions: [{do: "set", node: "mark", prop: "text",
              value: "need:" + string(ev.offset ?? -1)}]};

export const onTab = (doc: Doc, state: State, ev: Event): Outcome =>
  {state: {n: 3},
   actions: [{do: "set", node: "mark", prop: "text",
              value: "tab:" + string(ev.item ?? "")}]};
`

func newFleet(t *testing.T, st *statusLog) *scene3.Page {
	t.Helper()
	page, err := scene3.New([]byte(fleetDoc), fleetScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{n: int}`,
		InitialState: map[string]any{"n": int64(0)},
		Status:       st.add,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(page.Close)
	return page
}

// TestRowsActionFeedsTable: the v3-only rows verb must reach the real table
// component without status complaints.
func TestRowsActionFeedsTable(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	st := &statusLog{}
	page := newFleet(t, st)
	ctx := context.Background()
	if err := page.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	w := test.NewWindow(page.View())
	defer w.Close()
	w.Resize(fyne.NewSize(700, 500))

	if err := page.Dispatch(ctx, "fill", map[string]any{"kind": "tapped", "node": "tbl"}); err != nil {
		t.Fatalf("Dispatch fill: %v", err)
	}
	for _, line := range st.all() {
		if strings.Contains(line, "rows") {
			t.Errorf("rows action reported a problem: %q", line)
		}
	}

	// Negative: the verb must be refused for a node without a row model,
	// through the status line (not silently).
	if err := page.Dispatch(ctx, "badrows", map[string]any{"kind": "tapped", "node": "mark"}); err != nil {
		t.Fatalf("Dispatch badrows: %v", err)
	}
	found := false
	for _, line := range st.all() {
		if strings.Contains(line, "rows mark") && strings.Contains(line, "row model") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a status refusal for rows on a label; got %v", st.all())
	}
}

// TestTabSelectionReachesScript: the tabs component must emit "selected" so
// pages can refresh only the visible tab.
func TestTabSelectionReachesScript(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	st := &statusLog{}
	page := newFleet(t, st)
	ctx := context.Background()
	if err := page.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	w := test.NewWindow(page.View())
	defer w.Close()
	w.Resize(fyne.NewSize(700, 500))

	obj, ok := page.View().LiveObject("tabs")
	if !ok {
		t.Fatal("no live tabs")
	}
	tabs, ok := obj.(*container.AppTabs)
	if !ok {
		t.Fatalf("tabs is a %T", obj)
	}
	// A rendered page opens on the first tab; a genuine switch must reach
	// the script.
	if got := tabs.SelectedIndex(); got != 0 {
		t.Fatalf("rendered tabs current = %d, want 0", got)
	}
	tabs.SelectIndex(1)
	page.Flush()

	if got := labelOf(t, page, "mark").Text; got != "tab:B" {
		t.Errorf("mark = %q, want %q (status: %v)", got, "tab:B", st.all())
	}
}

// TestRowsActionWindowed: the rows verb with offset/total feeds a window of
// a larger result. The fed window [10,11) does not cover the table's page
// 1, so the table stays empty and its needRows ask reaches the script
// through the document wiring — the loop a server-paged table runs on.
func TestRowsActionWindowed(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	st := &statusLog{}
	page := newFleet(t, st)
	ctx := context.Background()
	if err := page.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	w := test.NewWindow(page.View())
	defer w.Close()
	w.Resize(fyne.NewSize(700, 500))

	if err := page.Dispatch(ctx, "winrows", map[string]any{"kind": "tapped", "node": "tbl"}); err != nil {
		t.Fatalf("Dispatch winrows: %v", err)
	}
	for _, line := range st.all() {
		if strings.Contains(line, "rows") {
			t.Errorf("windowed rows action reported a problem: %q", line)
		}
	}

	// The ask is a queued event: flush it, and the script's onNeed names
	// the offset the table wants.
	page.Flush()
	obj, ok := page.View().LiveObject("mark")
	if !ok {
		t.Fatal("no live mark")
	}
	lbl, okl := obj.(*widget.Label)
	if !okl {
		t.Fatalf("mark is a %T", obj)
	}
	if lbl.Text != "need:0" {
		t.Errorf("mark = %q, want need:0 (the table asked for its first window; statuses %v)", lbl.Text, st.all())
	}
}
