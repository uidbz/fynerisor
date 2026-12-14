package hostkit_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
	"github.com/uidbz/fynerisor/gui/scene3/hostkit"
	"github.com/uidbz/fynerisor/scene"
)

const counterDoc = `{
  "format": "fynerisor.scene/1",
  "title": "hostkit counter",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "title", "type": "label", "props": {"text": "(unset)"}},
    {"id": "inc", "type": "button", "props": {"text": "Inc"},
      "on": {"tapped": [{"do": "call", "handler": "onTap"}]}}
  ]}
}`

const counterScript = `
export const init = (doc: Doc, state: State): Outcome => ({
  state: {count: 0},
  actions: [{do: "set", node: "title", prop: "text", value: "Count: 0"}],
});

export const onTap = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {count: state.count + 1},
  actions: [{do: "set", node: "title", prop: "text",
             value: "Count: " + string(state.count + 1)}],
});
`

func waitInit(t *testing.T, lp *hostkit.LivePage) {
	t.Helper()
	select {
	case <-lp.InitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("init did not finish")
	}
}

// TestOpenRunsV3Page is the standard lifecycle: compile, mount, init, event.
func TestOpenRunsV3Page(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var win fyne.Window
	lp, err := hostkit.Open(hostkit.Request{
		URL:      "file:///counter.scene.json",
		Document: []byte(counterDoc),
		Script:   []byte(counterScript),
		Meta: hostkit.Meta{
			StateText: "{count: int}",
			Initial:   map[string]any{"count": int64(0)},
		},
	}, func(p *scene3.Page) {
		win = test.NewWindow(p.View())
		win.Resize(fyne.NewSize(300, 240))
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer lp.Close()
	defer win.Close()

	waitInit(t, lp)
	label := lp.View.LiveObject
	obj, ok := label("title")
	if !ok || obj.(*widget.Label).Text != "Count: 0" {
		t.Fatalf("after init: %v %v", ok, obj)
	}

	if err := lp.Page.Dispatch(context.Background(), "onTap", map[string]any{
		"kind": "tapped", "node": "inc",
	}); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if got := obj.(*widget.Label).Text; got != "Count: 1" {
		t.Errorf("after dispatch = %q, want Count: 1", got)
	}
	if lp.DataOnly {
		t.Error("DataOnly = true for a valid page")
	}
}

// TestOpenFallsBackToDataOnly: a sidecar that does not compile must never
// blank the document. The host gets a live page, a diagnostic and a status.
func TestOpenFallsBackToDataOnly(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var status []string
	var win fyne.Window
	lp, err := hostkit.Open(hostkit.Request{
		Document: []byte(counterDoc),
		Script:   []byte(`export const init = (doc: Doc, state: State): Outcome => ({state: state, actions: [nosuch()]});`),
		Config: hostkit.Config{Status: func(s string) {
			status = append(status, s)
		}},
	}, func(p *scene3.Page) {
		win = test.NewWindow(p.View())
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer lp.Close()
	defer win.Close()

	if !lp.DataOnly || lp.Diagnostic == nil {
		t.Fatalf("fallback = %v/%v, want DataOnly with diagnostic", lp.DataOnly, lp.Diagnostic)
	}
	waitInit(t, lp)
	// One status line, not two: the fallback path must not report the same
	// failure once with its own prefix and once raw.
	if len(status) != 1 || !strings.Contains(status[0], "page script") {
		t.Fatalf("status = %v, want exactly one page-script diagnostic", status)
	}
	obj, ok := lp.View.LiveObject("title")
	if !ok || obj.(*widget.Label).Text != "(unset)" {
		t.Errorf("data-only document did not render: %v %v", ok, obj)
	}
}

// TestOpenRejectsLegacyKernelDataOnly: an explicit v2 page is not run by the
// v3 kernel. The host can still show the document and tell the user why.
func TestOpenRejectsLegacyKernelDataOnly(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	doc := strings.Replace(counterDoc, `"title": "hostkit counter",`,
		`"title": "legacy", "meta": {"kernel": "v2"},`, 1)
	lp, err := hostkit.Open(hostkit.Request{
		Document: []byte(doc),
		Script:   []byte(counterScript),
	}, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer lp.Close()
	if !lp.DataOnly || !errors.Is(lp.Diagnostic, hostkit.ErrUnsupportedKernel) {
		t.Fatalf("legacy kernel = %v / %v, want DataOnly + ErrUnsupportedKernel",
			lp.DataOnly, lp.Diagnostic)
	}
	waitInit(t, lp)
}

func TestMetaFromDocument(t *testing.T) {
	doc := []byte(`{
      "format": "fynerisor.scene/1",
      "meta": {
        "kernel": "v3",
        "kernelVersion": "3.0",
        "state": "{count: int}",
        "initial": "{\"count\": 3}",
        "windowSize": "800x600"
      },
      "root": {"id": "root", "type": "label"}
    }`)
	d, err := scene.Decode(doc)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := hostkit.MetaFromDocument(d)
	if err != nil {
		t.Fatalf("MetaFromDocument: %v", err)
	}
	if !meta.UsesV3() || !meta.KnownVersion() {
		t.Errorf("kernel = %q version = %q, want supported v3", meta.Kernel, meta.KernelVersion)
	}
	if meta.StateText != "{count: int}" || meta.WindowSize != "800x600" {
		t.Errorf("meta = %+v", meta)
	}
	initial, ok := meta.Initial.(map[string]any)
	if !ok || initial["count"] != int64(3) {
		t.Errorf("initial = %#v, want count int64(3)", meta.Initial)
	}
}
