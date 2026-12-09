// Package hosttest is the conformance suite for scene3 hosts.
//
// A host wraps its own open path in an OpenFunc and calls Run from a test. The
// suite checks the contract every host must preserve: a valid page runs, a
// broken sidecar falls back to data-only, a missing sidecar still renders, and
// an explicit legacy kernel is not executed by the v3 kernel.
package hosttest

import (
	"errors"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
	"github.com/uidbz/fynerisor/gui/scene3/hostkit"
)

// OpenFunc opens a page the way the host does. It should return the live page
// and any error; the suite owns waiting for InitDone and reading the view.
type OpenFunc func(req hostkit.Request) (*hostkit.LivePage, error)

const pageDoc = `{
  "format": "fynerisor.scene/1",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "title", "type": "label", "props": {"text": "initial"}},
    {"id": "go", "type": "button", "props": {"text": "Go"},
      "on": {"tapped": [{"do": "call", "handler": "on_go_tapped"}]}}
  ]}
}`

const pageScript = `
export const init = (doc: Doc, state: State): Outcome => ({
  state: state,
  actions: [{do: "set", node: "title", prop: "text", value: "ready"}],
});

export const on_go_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: state,
  actions: [{do: "set", node: "title", prop: "text", value: "clicked"}],
});
`

// Run executes the contracted cases against open.
func Run(t *testing.T, open OpenFunc) {
	t.Helper()
	if open == nil {
		t.Fatal("hosttest: nil OpenFunc")
	}

	t.Run("valid page", func(t *testing.T) {
		lp, err := open(hostkit.Request{
			URL:      "file:///hosttest.scene.json",
			Document: []byte(pageDoc),
			Script:   []byte(pageScript),
			Meta: hostkit.Meta{
				StateText: "{count: int}",
				Initial:   map[string]any{"count": int64(0)},
			},
		})
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer lp.Close()
		if lp.DataOnly {
			t.Fatalf("valid page opened data-only: %v", lp.Diagnostic)
		}
		waitInit(t, lp)
		if got := label(t, lp, "title"); got != "ready" {
			t.Errorf("after init = %q, want ready", got)
		}
		if err := lp.Page.Dispatch(t.Context(), "on_go_tapped", map[string]any{
			"kind": "tapped", "node": "go",
		}); err != nil {
			t.Fatalf("dispatch: %v", err)
		}
		if got := label(t, lp, "title"); got != "clicked" {
			t.Errorf("after event = %q, want clicked", got)
		}
	})

	t.Run("broken sidecar falls back", func(t *testing.T) {
		lp, err := open(hostkit.Request{
			Document: []byte(pageDoc),
			Script:   []byte(`export const init = (doc: Doc, state: State): Outcome => ({state: state, actions: [nosuch()]});`),
		})
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer lp.Close()
		if !lp.DataOnly || lp.Diagnostic == nil {
			t.Fatalf("fallback = %v/%v, want data-only + diagnostic", lp.DataOnly, lp.Diagnostic)
		}
		waitInit(t, lp)
		if got := label(t, lp, "title"); got != "initial" {
			t.Errorf("data-only page = %q, want initial", got)
		}
	})

	t.Run("missing sidecar still renders", func(t *testing.T) {
		lp, err := open(hostkit.Request{Document: []byte(pageDoc)})
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer lp.Close()
		if !lp.DataOnly {
			t.Error("missing sidecar did not open data-only")
		}
		waitInit(t, lp)
		if got := label(t, lp, "title"); got != "initial" {
			t.Errorf("data-only page = %q, want initial", got)
		}
	})

	t.Run("legacy kernel is not executed", func(t *testing.T) {
		doc := strings.Replace(pageDoc, `"root"`, `"meta": {"kernel": "v2"}, "root"`, 1)
		lp, err := open(hostkit.Request{Document: []byte(doc), Script: []byte(pageScript)})
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer lp.Close()
		if !lp.DataOnly || !errors.Is(lp.Diagnostic, hostkit.ErrUnsupportedKernel) {
			t.Fatalf("legacy = %v/%v, want data-only + ErrUnsupportedKernel", lp.DataOnly, lp.Diagnostic)
		}
		waitInit(t, lp)
	})
}

func waitInit(t *testing.T, lp *hostkit.LivePage) {
	t.Helper()
	select {
	case <-lp.InitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("init did not finish")
	}
}

func label(t *testing.T, lp *hostkit.LivePage, id string) string {
	t.Helper()
	obj, ok := lp.View.LiveObject(id)
	if !ok {
		t.Fatalf("no live object %q", id)
	}
	return obj.(*widget.Label).Text
}

// Compile-time guard: the suite must stay usable with the standard kernel.
var _ = scene3.Page{}
