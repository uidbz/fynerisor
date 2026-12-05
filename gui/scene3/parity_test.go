package scene3_test

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// parityDoc exercises the v2-parity surface: a label with a name/prop, a
// table for row writes, and enough children for handle traversal.
const parityDoc = `{
  "format": "fynerisor.scene/1",
  "title": "Parity",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "title", "type": "label", "name": "Title", "props": {"text": "hello"}},
    {"id": "hint", "type": "label", "props": {"text": "hint"}},
    {"id": "tbl", "type": "table", "props": {"title": "Rows", "columns": ["A", "B"]}},
    {"id": "go", "type": "button", "props": {"text": "Go"}}
  ]}
}`

// parityScript covers the event kinds and handle methods added for v2
// feature parity. Strings are emitted through the status action so the test
// observes the values the script actually saw.
const parityScript = `
export const openItem = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [
    {do: "status", text: "item:" + string(ev.item ?? "")},
    {do: "open"}
  ]
});

export const playItem = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [{do: "play"}]
});

export const goNext = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [{do: "navigate", to: "next"}]
});

export const hover = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [{do: "status", text: "hover:" + string(ev.x ?? 0) + "," + string(ev.y ?? 0)}]
});

export const cancel = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [{do: "status", text: ev.kind == "cancelled" ? "cancelled" : "other"}]
});

export const probe = (doc: Doc, state: State): Outcome => ({
  state: state,
  actions: [{do: "status", text:
    node("title").type() + "|" +
    node("title").name() + "|" +
    string(node("title").prop("text")) + "|" +
    string(len(node("title").children())) + "|" +
    string(len(node("root").children())) + "|" +
    string(len(page().find({type: "label"}))) + "|" +
    string(len(node("title").props())) + "|" +
    string(node("title").place()["x"]) + "|" +
    string(node("title").place()["w"])}]
});

export const mutate = (doc: Doc, state: State): Outcome => {
  const tbl = node("tbl");
  const rows = tbl.setRows([["a", "b"]]);
  const cell = tbl.setCell(0, 1, "c");
  const placed = node("title").setPlace({x: 12.0, y: 7.0});
  ({state: state, actions: [{do: "status", text: "mutated"}]})
};

export const tree = (doc: Doc, state: State): Outcome => {
  const p = node("title").parent();
  const root = page().root();
  ({state: state, actions: [{do: "status", text:
    string(p == null ? "none" : p.ID()) + "|" + root.ID() + "|" + page().title()}]})
};

export const rename = (doc: Doc, state: State): Outcome => {
  const n = node("hint");
  const renamed = n.setName("Renamed");
  ({state: state, actions: [{do: "status", text:
    n.name() + "|" + string(len(page().find({name: "Renamed"})))}]})
};

export const onDyn = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [{do: "status", text: "dynamic:" + string(ev.kind)}]
});

export const arm = (doc: Doc, state: State): Outcome => {
  const go = node("go");
  const reg = go.on("tapped", "onDyn");
  ({state: state, actions: []})
};

export const disarm = (doc: Doc, state: State): Outcome => {
  const go = node("go");
  const un = go.off("tapped");
  ({state: state, actions: []})
};
`

type recordOpener struct {
	opened []string
	played []string
	paused int
}

func (o *recordOpener) Open(ref string) { o.opened = append(o.opened, ref) }
func (o *recordOpener) Play(ref string) { o.played = append(o.played, ref) }
func (o *recordOpener) Pause()          { o.paused++ }

type recordNav struct {
	visited []string
	backs   int
}

func (n *recordNav) Navigate(ref string) { n.visited = append(n.visited, ref) }
func (n *recordNav) Back()               { n.backs++ }

func newParityPage(t *testing.T) (*scene3.Page, *recordOpener, *recordNav, *statusLog) {
	t.Helper()
	opener := &recordOpener{}
	nav := &recordNav{}
	st := &statusLog{}
	page, err := scene3.New([]byte(parityDoc), parityScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{}`,
		InitialState: map[string]any{},
		Base:         "tie:/scenes/house/room",
		Opener:       opener,
		Navigator:    nav,
		Status:       st.add,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(page.Close)
	return page, opener, nav, st
}

// TestItemTappedAndOpenFallback: itemTapped reaches the script with its
// item/value payload, and {do:"open"}/{do:"play"} default to the event item
// exactly like the v2 Engine's firstRef fallback.
func TestItemTappedAndOpenFallback(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, opener, _, st := newParityPage(t)
	page.Call("openItem", map[string]any{
		"id": "wall", "event": "itemTapped", "item": "hash123", "value": "Photo",
	})
	page.Flush()
	if len(opener.opened) != 1 || opener.opened[0] != "hash123" {
		t.Fatalf("opened = %v, want the event item", opener.opened)
	}
	if got := st.all(); len(got) == 0 || got[len(got)-1] != "item:hash123" {
		t.Fatalf("status = %v, want item payload", got)
	}

	page.Call("playItem", map[string]any{
		"id": "wall", "event": "itemSelected", "item": "hash123",
	})
	page.Flush()
	if len(opener.played) != 1 || opener.played[0] != "hash123" {
		t.Fatalf("played = %v, want the event item", opener.played)
	}
}

// TestHoverAndCancelledEvents: the new pointer and form variants conform to
// the Event union and carry their fields.
func TestHoverAndCancelledEvents(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, _, _, st := newParityPage(t)
	page.Call("hover", map[string]any{
		"id": "door", "event": "hoverIn", "x": float32(5.5), "y": float32(8),
	})
	page.Flush()
	if got := st.last(); got != "hover:5.5,8" {
		t.Fatalf("hover status = %q, want hover:5.5,8", got)
	}

	page.Call("cancel", map[string]any{"id": "form", "event": "cancelled"})
	page.Flush()
	if got := st.last(); got != "cancelled" {
		t.Fatalf("cancel status = %q", got)
	}
}

// TestNavigateResolvesBase: handler-returned navigate targets resolve against
// Config.Base like the v2 Engine.
func TestNavigateResolvesBase(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, _, nav, _ := newParityPage(t)
	page.Call("goNext", map[string]any{"id": "go", "event": "tapped"})
	page.Flush()
	if len(nav.visited) != 1 || nav.visited[0] != "tie:/scenes/house/next" {
		t.Fatalf("navigate = %v, want the base-resolved target", nav.visited)
	}
}

// TestNodeHandleParity covers the read/table/placement methods restored from
// the v2 node handle.
func TestNodeHandleParity(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, _, _, st := newParityPage(t)
	page.Call("probe", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()
	if got := st.last(); got != "label|Title|hello|0|4|2|1|0|0" {
		t.Fatalf("probe = %q", got)
	}

	page.Call("mutate", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()
	if got := st.last(); got != "mutated" {
		t.Fatalf("mutate status = %q (statuses %v)", got, st.all())
	}
	for _, line := range st.all() {
		if strings.Contains(line, "setRows") || strings.Contains(line, "setCell") || strings.Contains(line, "setPlace") {
			t.Fatalf("handle method reported a problem: %v", st.all())
		}
	}

	page.Call("tree", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()
	if got := st.last(); got != "root|root|Parity" {
		t.Fatalf("tree status = %q, want parent/root/title", got)
	}

	page.Call("rename", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()
	if got := st.last(); got != "Renamed|1" {
		t.Fatalf("rename status = %q, want the new name and a find hit", got)
	}
}

// TestNamedDynamicListeners: node.on registers a named entry point, the
// render view's listener queues it, and node.off removes it. No closure
// crosses a run boundary.
func TestNamedDynamicListeners(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, _, _, st := newParityPage(t)
	page.Call("arm", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()

	page.View().EmitEvent("go", "tapped", nil)
	page.Flush()
	if got := st.last(); got != "dynamic:tapped" {
		t.Fatalf("dynamic listener status = %q, want dynamic:tapped (statuses %v)", got, st.all())
	}

	page.Call("disarm", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()
	before := st.last()
	page.View().EmitEvent("go", "tapped", nil)
	page.Flush()
	if got := st.last(); got != before {
		t.Fatalf("listener still fired after off: %q -> %q", before, got)
	}
}
