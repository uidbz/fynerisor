package scene3_test

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

const openDoc = `{"format":"fynerisor.scene/1","title":"t","root":
	{"id":"root","type":"label","props":{"text":"x"}}}`

// TestOpenOrder runs the documented chain: New succeeds, attach lands
// before mount, mount sees a real View, the init answer arrives only
// after Open returned (init runs on its own goroutine).
func TestOpenOrder(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var order []string
	var status []string
	cfg := scene3.Config{
		Version:      "3.0",
		StateText:    "{n: int}",
		InitialState: map[string]any{"n": int64(1)},
		Status:       func(s string) { status = append(status, s) },
	}
	script := `export const init = (doc: Doc, state: State): Outcome =>
	({state: state, actions: [{do: "status", text: "booted"}]});`

	page, initDone, err := scene3.Open([]byte(openDoc), script, cfg,
		func(p *scene3.Page) {
			order = append(order, "attach")
			if p == nil {
				t.Error("attach got nil page")
			}
		},
		func(p *scene3.Page) {
			order = append(order, "mount")
			if len(order) != 2 || order[0] != "attach" {
				t.Errorf("mount ran before attach: %v", order)
			}
			if p.View() == nil {
				t.Error("mount got a page without a view")
			}
		})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer page.Close()

	if order[1] != "mount" {
		t.Fatalf("order = %v", order)
	}
	select {
	case <-initDone:
	case <-time.After(5 * time.Second):
		t.Fatal("init never finished")
	}
	if len(status) != 1 || status[0] != "booted" {
		t.Fatalf("status = %v, want [booted]", status)
	}
}

// TestOpenCompileFailure: a rejected sidecar returns from New — attach
// and mount never run, so a host can reopen with a fallback program
// without unwiring anything.
func TestOpenCompileFailure(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	wired := false
	_, initDone, err := scene3.Open([]byte(openDoc),
		`export const init = (doc: Doc, state: State): Outcome => ({state: state, actions: [nosuch()]}});`,
		scene3.Config{Version: "3.0", StateText: "{n: int}"},
		func(*scene3.Page) { wired = true },
		func(*scene3.Page) { wired = true })
	if err == nil {
		t.Fatal("bad script: Open returned no error")
	}
	if initDone != nil {
		t.Error("failed Open started an init goroutine")
	}
	if wired {
		t.Error("attach/mount ran for a page that never assembled")
	}
}

// TestOpenInitFailureStatus: the page assembles but the init run fails
// (initial state does not conform); the failure reports through
// cfg.Status, like any other event failure.
func TestOpenInitFailureStatus(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	status := make(chan string, 8)
	cfg := scene3.Config{
		Version:      "3.0",
		StateText:    "{n: int}",
		InitialState: map[string]any{"n": "not-an-int"},
		Status:       func(s string) { status <- s },
	}
	script := `export const init = (doc: Doc, state: State): Outcome =>
	({state: state, actions: [{do: "status", text: "booted"}]});`

	page, initDone, err := scene3.Open([]byte(openDoc), script, cfg, nil, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer page.Close()

	select {
	case <-initDone:
	case <-time.After(5 * time.Second):
		t.Fatal("init never finished")
	}
	close(status)
	var got []string
	for s := range status {
		got = append(got, s)
	}
	for _, s := range got {
		if len(s) >= 5 && s[:5] == "init:" {
			return // the failure was reported
		}
	}
	t.Fatalf("no init failure reported, status = %v", got)
}
