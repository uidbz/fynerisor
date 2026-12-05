package scene3_test

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
)

const bindingDoc = `{
  "format": "fynerisor.scene/1",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "count", "type": "label", "props": {"text": "count: ${count}"}},
    {"id": "exact", "type": "label", "props": {"text": "${count}"}},
    {"id": "next", "type": "label", "props": {"text": "next: ${count + 1}"}},
    {"id": "dash", "type": "label", "props": {"text": "${state[\"foo-bar\"]}"}},
    {"id": "slider", "type": "slider", "props": {"value": "${count}"}}
  ]}
}`

const bindingScript = `
export const init = (doc: Doc, state: State): Outcome => ({
  state: {count: 1, "foo-bar": "dashed"},
  actions: []
});

export const inc = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {count: state.count + 1, "foo-bar": "dashed"},
  actions: []
});
`

func newBindingPage(t *testing.T) *scene3.Page {
	t.Helper()
	page, err := scene3.New([]byte(bindingDoc), bindingScript, scene3.Config{
		Version:      "3.0",
		StateText:    `map<any>`,
		InitialState: map[string]any{},
		Status:       func(s string) { t.Logf("status: %s", s) },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(page.Close)
	return page
}

func labelText(t *testing.T, page *scene3.Page, id string) string {
	t.Helper()
	obj, ok := page.View().LiveObject(id)
	if !ok {
		t.Fatalf("no live object %q", id)
	}
	l, ok := obj.(*widget.Label)
	if !ok {
		t.Fatalf("%q is a %T", id, obj)
	}
	return l.Text
}

// TestBindingsFollowState: ${...} props resolve against the host state after
// init and after every handler; exact expressions keep the raw numeric value
// for number props.
func TestBindingsFollowState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page := newBindingPage(t)
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if got := labelText(t, page, "count"); got != "count: 1" {
		t.Errorf("count label = %q", got)
	}
	if got := labelText(t, page, "exact"); got != "1" {
		t.Errorf("exact label = %q", got)
	}
	if got := labelText(t, page, "next"); got != "next: 2" {
		t.Errorf("next label = %q", got)
	}
	if got := labelText(t, page, "dash"); got != "dashed" {
		t.Errorf("dash-key label = %q", got)
	}
	obj, ok := page.View().LiveObject("slider")
	if !ok {
		t.Fatal("no live slider")
	}
	if got := obj.(*widget.Slider).Value; got != 1 {
		t.Errorf("slider value = %v, want the raw bound number", got)
	}

	page.Call("inc", map[string]any{"id": "root", "event": "tapped"})
	page.Flush()
	if got := labelText(t, page, "count"); got != "count: 2" {
		t.Errorf("count label after inc = %q", got)
	}
	if got := labelText(t, page, "next"); got != "next: 3" {
		t.Errorf("next label after inc = %q", got)
	}
	if got := obj.(*widget.Slider).Value; got != 2 {
		t.Errorf("slider after inc = %v", got)
	}
}

// TestBindingsWithoutInit: a page that only exports handlers still resolves
// its bindings against the configured initial state.
func TestBindingsWithoutInit(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, err := scene3.New([]byte(`{"format":"fynerisor.scene/1","root":
		{"id":"root","type":"label","props":{"text":"n=${n}"}}}`),
		"export const noop = (): int => 1;",
		scene3.Config{
			Version:      "3.0",
			StateText:    `map<any>`,
			InitialState: map[string]any{"n": int64(7)},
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
	w.Resize(fyne.NewSize(300, 120))
	if got := labelText(t, page, "root"); got != "n=7" {
		t.Fatalf("root label = %q, want the initial-state binding", got)
	}
}
