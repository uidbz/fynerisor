package hostkit_test

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/scene3"
	"github.com/uidbz/fynerisor/gui/scene3/hostkit"
)

const answerDoc = `{
  "format": "fynerisor.scene/1",
  "title": "hostkit answers",
  "meta": {
    "kernel": "v3",
    "state": "{count: int, status: string}",
    "initial": "{\"count\": 4, \"status\": \"boot\"}"
  },
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "out", "type": "label", "props": {"text": "(unset)"}}
  ]}
}`

const answerScript = `
type JobEv = {kind: "job", id: string, ok: bool, code: int, out: string,
  result: string};

export const init = (doc: Doc, state: State): Outcome => ({
  state: state,
  actions: [{do: "set", node: "out", prop: "text",
             value: state.status + " " + string(state.count)}],
});

export const onJob = (doc: Doc, state: State, ev: JobEv): Outcome => ({
  state: {...state, count: state.count + 1, status: ev.id},
  actions: [{do: "set", node: "out", prop: "text",
             value: ev.id + " " + string(state.count + 1)}],
});
`

func openAnswerPage(t *testing.T) (*hostkit.LivePage, func(string) fyne.CanvasObject) {
	t.Helper()
	lp, err := hostkit.Open(hostkit.Request{
		URL:      "file:///answers.scene.json",
		Document: []byte(answerDoc),
		Script:   []byte(answerScript),
	}, func(p *scene3.Page) {
		w := test.NewWindow(p.View())
		w.Resize(fyne.NewSize(320, 160))
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	waitInit(t, lp)
	return lp, func(id string) fyne.CanvasObject {
		obj, ok := lp.View.LiveObject(id)
		if !ok {
			return nil
		}
		return obj
	}
}

// The dispatcher is the door host goroutines answer through: delivery counts,
// detached pages are not touched, and a live page receives the event.
func TestDispatcherDeliversAndStops(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	lp, node := openAnswerPage(t)
	defer lp.Close()

	// meta.initial carried an int state field: the page compiled and init ran,
	// so the whole-number shape matches the declared state type.
	if l, ok := node("out").(*widget.Label); !ok || l.Text != "boot 4" {
		t.Fatalf("after init: %v", node("out"))
	}

	d := hostkit.NewDispatcher(nil)
	d.Attach(lp.Page)

	d.Send("onJob", scene3.JobEvent("fetch", true, 0, "", ""))
	if got := d.Wait(1, 5*time.Second); got != 1 {
		t.Fatalf("delivered = %d, want 1", got)
	}
	if l, ok := node("out").(*widget.Label); !ok || l.Text != "fetch 5" {
		t.Fatalf("after onJob: %v", node("out"))
	}

	// After Detach the dispatcher no longer reaches the page (a host detaches
	// when the page is replaced while background work is still running).
	d.Detach()
	d.Send("onJob", scene3.JobEvent("late", true, 0, "", ""))
	if got := d.Wait(2, 200*time.Millisecond); got != 1 {
		t.Fatalf("delivered after Detach = %d, want 1", got)
	}
}

// A pump drains host-side sources into page events, and Unwatch stops one
// source without stopping the rest.
func TestPumpDrainsWatchedSources(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	lp, node := openAnswerPage(t)
	defer lp.Close()

	var statuses []string
	d := hostkit.NewDispatcher(func(s string) { statuses = append(statuses, s) })
	d.Attach(lp.Page)

	pump := hostkit.NewPump(d, 20*time.Millisecond)
	pump.Watch("first", func() []hostkit.Event {
		return []hostkit.Event{{Handler: "onJob",
			Payload: scene3.JobEvent("one", true, 0, "", "")}}
	})
	pump.Watch("second", func() []hostkit.Event { return nil })
	pump.Start()
	defer pump.Close()

	if got := d.Wait(3, 5*time.Second); got < 3 {
		t.Fatalf("delivered = %d after watching two sources, want >= 3", got)
	}
	if l, ok := node("out").(*widget.Label); !ok || l.Text == "" {
		t.Fatalf("after pump: %v", node("out"))
	}

	pump.Unwatch("first")
	before := d.Delivered()
	if got := d.Wait(before+3, 200*time.Millisecond); got != before {
		t.Fatalf("delivered after Unwatch = %d, want %d", got, before)
	}
}
