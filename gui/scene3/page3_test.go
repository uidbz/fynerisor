package scene3_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// counterDoc is a scene page: a label and two buttons wired by the document's
// own declarative `call` actions — the same event vocabulary the v2 kernel
// and the designer use.
const counterDoc = `{
  "format": "fynerisor.scene/1",
  "title": "counter",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "title", "type": "label", "props": {"text": "(unset)"}},
    {"id": "inc", "type": "button", "props": {"text": "Inc"},
      "on": {"tapped": [{"do": "call", "handler": "onTap"}]}},
    {"id": "reset", "type": "button", "props": {"text": "Reset"},
      "on": {"tapped": [{"do": "call", "handler": "onReset"}]}}
  ]}
}`

// counterScript is the v3 page program: entry points, typed parameters,
// host-owned state, actions as data. It holds nothing between runs.
const counterScript = `
export const init = (doc: Doc, state: State): Outcome => {
  state: {count: 0, status: "ready"},
  actions: [{do: "set", node: "title", prop: "text",
             value: "Count: " + string(state.count)}],
};

/** Increment the host-owned counter and update the label. */
export const onTap = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {count: state.count + 1, status: state.status},
  actions: [{do: "set", node: "title", prop: "text",
             value: "Count: " + string(state.count + 1)}],
};

export const onReset = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {count: 0, status: "ready"},
  actions: [{do: "set", node: "title", prop: "text", value: "Count: 0"}],
};
`

type statusLog struct {
	mu    sync.Mutex
	lines []string
}

func (s *statusLog) add(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, line)
}

func (s *statusLog) all() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.lines...)
}

func newCounter(t *testing.T) (*scene3.Page, *statusLog) {
	t.Helper()
	st := &statusLog{}
	page, err := scene3.New([]byte(counterDoc), counterScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{count: int, status: string}`,
		InitialState: map[string]any{"count": int64(0), "status": "ready"},
		Status:       st.add,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(page.Close)
	return page, st
}

func labelOf(t *testing.T, page *scene3.Page, id string) *widget.Label {
	t.Helper()
	obj, ok := page.View().LiveObject(id)
	if !ok {
		t.Fatalf("no live object %q", id)
	}
	l, ok := obj.(*widget.Label)
	if !ok {
		t.Fatalf("%q is a %T, not a label", id, obj)
	}
	return l
}

// TestCounterPage is the M0 spike: env + compile + init run + direct dispatch
// + the document's own tap → call action, end to end through render.View.
func TestCounterPage(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, st := newCounter(t)
	ctx := context.Background()

	if err := page.Init(ctx); err != nil {
		t.Fatalf("Init: %v (status: %v)", err, st.all())
	}

	w := test.NewWindow(page.View())
	defer w.Close()
	w.Resize(fyne.NewSize(300, 240))

	if got := labelOf(t, page, "title").Text; got != "Count: 0" {
		t.Errorf("after Init, label = %q, want %q", got, "Count: 0")
	}

	// Direct synchronous dispatch.
	if err := page.Dispatch(ctx, "onTap", map[string]any{
		"kind": "tapped", "node": "inc",
	}); err != nil {
		t.Fatalf("Dispatch onTap: %v", err)
	}
	if got := labelOf(t, page, "title").Text; got != "Count: 1" {
		t.Errorf("after onTap, label = %q, want %q", got, "Count: 1")
	}

	// End to end through Fyne: tapping the live button fires the document
	// action {do: call, handler: onTap}, which queues a run.
	btn, ok := page.View().LiveObject("inc")
	if !ok {
		t.Fatal("no live button inc")
	}
	test.Tap(btn.(*widget.Button))
	page.Flush()
	if got := labelOf(t, page, "title").Text; got != "Count: 2" {
		t.Errorf("after tap, label = %q, want %q", got, "Count: 2")
	}

	// Entry metadata reaches the host (and later, hover and schemas).
	names := map[string]string{}
	for _, e := range page.Entries() {
		names[e.Name] = e.Doc
	}
	for _, want := range []string{"init", "onTap", "onReset"} {
		if _, ok := names[want]; !ok {
			t.Errorf("entry %q missing; got %v", want, names)
		}
	}
	if !strings.Contains(names["onTap"], "Increment") {
		t.Errorf("onTap doc comment did not travel: %q", names["onTap"])
	}
}

// TestStaticCheckCatchesFieldMistake proves the headline reliability win:
// a wrong field name in the page script is a compile error, not a runtime
// surprise.
func TestStaticCheckCatchesFieldMistake(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	bad := strings.Replace(counterScript, "state.count + 1", "state.totl + 1", 1)
	_, err := scene3.New([]byte(counterDoc), bad, scene3.Config{
		Version:      "3.0",
		StateText:    `{count: int, status: string}`,
		InitialState: map[string]any{"count": int64(0), "status": "ready"},
	})
	if err == nil {
		t.Fatal("expected a compile error for state.totl, got none")
	}
	if !strings.Contains(err.Error(), "totl") {
		t.Errorf("error does not name the bad field: %v", err)
	}
}

// TestUnknownHandler: dispatch to a non-exported name fails cleanly.
func TestUnknownHandler(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, _ := newCounter(t)
	err := page.Dispatch(context.Background(), "nope", nil)
	if !errors.Is(err, scene3.ErrNoSuchHandler) {
		t.Errorf("Dispatch unknown: got %v, want ErrNoSuchHandler", err)
	}
}

// TestPoisonedRun: once the page is closed its context is cancelled, so a
// run's outcome is discarded whatever the program computed (03-host 3.2.5
// item 7). The state must not advance past the point of closing.
func TestPoisonedRun(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, _ := newCounter(t)
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	before, _ := page.State().(map[string]any)
	beforeCount := before["count"]

	page.Close()

	err := page.Dispatch(context.Background(), "onTap", map[string]any{"kind": "tapped", "node": "inc"})
	if !errors.Is(err, scene3.ErrPoisoned) {
		t.Fatalf("Dispatch after Close: got %v, want ErrPoisoned", err)
	}
	after, _ := page.State().(map[string]any)
	if after["count"] != beforeCount {
		t.Errorf("poisoned run advanced state: count %v -> %v", beforeCount, after["count"])
	}
}
