package main

import (
	"context"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestDemoPageSmoke is the headless twin of the demo window: it builds the
// exact doc and sidecar the window shows and walks every section — counter,
// select-as-data, and the two handle paths — so the demo cannot drift into
// a state where it only breaks when a human runs it.
func TestDemoPageSmoke(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var statusLines []string
	var mu sync.Mutex
	statusLine := func() string {
		mu.Lock()
		defer mu.Unlock()
		if len(statusLines) == 0 {
			return ""
		}
		return statusLines[len(statusLines)-1]
	}
	page, err := newDemoPage(func(l string) {
		mu.Lock()
		defer mu.Unlock()
		statusLines = append(statusLines, l)
	})
	if err != nil {
		t.Fatalf("newDemoPage: %v", err)
	}
	defer page.Close()

	w := test.NewWindow(page.View())
	defer w.Close()
	w.Resize(fyne.NewSize(480, 640))

	ctx := context.Background()
	if err := page.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}

	textOf := func(id string) string {
		obj, ok := page.View().LiveObject(id)
		if !ok {
			t.Fatalf("no live object %q", id)
		}
		return obj.(*widget.Label).Text
	}

	// init pushed the state rows onto the select as data.
	sel, ok := page.View().LiveObject("pick")
	if !ok {
		t.Fatal("no live select")
	}
	if got := sel.(*widget.Select).Options; len(got) != 4 || got[3] != "Durian" {
		t.Errorf("select options = %v, want the four state rows", got)
	}

	// Counter through the document's own tap → call wiring.
	inc, _ := page.View().LiveObject("inc")
	test.Tap(inc.(*widget.Button))
	page.Flush()
	if got := textOf("count"); got != "count: 1" {
		t.Errorf("after tap inc: %q, want count: 1", got)
	}

	// changed event through the queued face → echo label.
	page.Call("onPick", map[string]any{"id": "pick", "event": "changed", "value": "Cherry"})
	page.Flush()
	if got := textOf("echo"); got != "picked: Cherry" {
		t.Errorf("echo after pick: %q, want picked: Cherry", got)
	}

	// Handle write: imperative node() path + status line read-back.
	if err := page.Dispatch(ctx, "poke", nil); err != nil {
		t.Fatalf("poke: %v", err)
	}
	if got := textOf("title"); got != "written by node() handle" {
		t.Errorf("title after poke: %q", got)
	}
	if got := statusLine(); got != "written by node() handle" {
		t.Errorf("status after poke: %q", got)
	}

	// User checks the live box; the cross-run read sees both the earlier
	// handle write and the checkbox.
	chk, _ := page.View().LiveObject("ok")
	chk.(*widget.Check).SetChecked(true)
	if err := page.Dispatch(ctx, "read", nil); err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := textOf("echo"); !strings.Contains(got, `title is "written by node() handle"`) || !strings.HasSuffix(got, "ok=true") {
		t.Errorf("echo after read: %q, want the cross-run handle read", got)
	}
}
