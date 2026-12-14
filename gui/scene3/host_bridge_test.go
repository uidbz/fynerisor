package scene3_test

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// dropWindow records the drop listener a HostBase installs so a test can fire
// it. Every other fyne.Window method is unreachable in these tests.
type dropWindow struct {
	fyne.Window
	dropped func(fyne.Position, []fyne.URI)
}

func (w *dropWindow) SetOnDropped(fn func(fyne.Position, []fyne.URI)) { w.dropped = fn }

// A page turns a desktop drop into a page event: enableDrops installs the
// window listener, the answer carries the local paths, disableDrops clears it.
func TestHostDropsBecomePageEvents(t *testing.T) {
	h := newSinkHost()
	win := &dropWindow{}
	h.base.Window = win

	if win.dropped != nil {
		t.Fatal("a drop listener exists before enableDrops")
	}
	call(t, "enableDrops", h.base, "onDrop")
	if win.dropped == nil {
		t.Fatal("enableDrops installed no listener")
	}

	uris := []fyne.URI{
		storage.NewFileURI("/data/milko/a.csv"),
		storage.NewURI("untitled:folder-42"),
		nil,
	}
	win.dropped(fyne.NewPos(10, 10), uris)

	ev := h.waitEvent(t, "dropped")
	paths, ok := ev["paths"].([]any)
	if !ok || len(paths) != 2 {
		t.Fatalf("paths = %#v", ev["paths"])
	}
	if paths[0] != "/data/milko/a.csv" || paths[1] != "untitled:folder-42" {
		t.Errorf("paths = %v, want the file path then the opaque URI", paths)
	}

	call(t, "disableDrops", h.base)
	if win.dropped != nil {
		t.Fatal("disableDrops left the listener installed")
	}

	// A drop after disableDrops reaches nothing: the channel stays empty.
	if len(h.evs) != 0 {
		t.Errorf("events after disableDrops: %d", len(h.evs))
	}
}

// The default entry point is onDropped, and DroppedEvent always carries a list
// (an empty drop is an empty list, not a missing field).
func TestDroppedEventShape(t *testing.T) {
	ev := scene3.DroppedEvent(nil)
	paths, ok := ev["paths"].([]any)
	if !ok || len(paths) != 0 {
		t.Errorf("DroppedEvent(nil) = %#v", ev)
	}
	if ev["kind"] != "dropped" {
		t.Errorf("kind = %v", ev["kind"])
	}
}

// openPath answers as onJob: a host that cannot open paths reports that rather
// than doing nothing.
func TestHostOpenPathAnswersAsJob(t *testing.T) {
	h := newSinkHost()

	call(t, "openPath", h.base, "dir", "/data/out")
	ev := h.waitEvent(t, "job")
	if ev["ok"] != false || ev["id"] != "dir" {
		t.Fatalf("without OpenPath: %#v", ev)
	}

	h.base.OpenPath = func(path string) error {
		if path == "/broken" {
			return errors.New("no viewer for that type")
		}
		return nil
	}
	call(t, "openPath", h.base, "dir", "/data/out")
	ev = h.waitEvent(t, "job")
	if ev["ok"] != true || ev["result"] != "/data/out" {
		t.Fatalf("open answer = %#v", ev)
	}

	call(t, "openPath", h.base, "dir", "/broken")
	ev = h.waitEvent(t, "job")
	if ev["ok"] != false || ev["out"] != "no viewer for that type" {
		t.Fatalf("failed open = %#v", ev)
	}
}

// ProgressEvent is the shared vocabulary for host work with several steps; a
// page watching more than one source reads them with one shape.
func TestProgressEventShape(t *testing.T) {
	ev := scene3.ProgressEvent("reader", "progress", 3, "reading plate 7", 40, `{"plate":"A1"}`)
	for key, want := range map[string]any{
		"kind":  "progress",
		"name":  "reader",
		"event": "progress",
		"seq":   int64(3),
		"msg":   "reading plate 7",
		"pct":   int64(40),
		"data":  `{"plate":"A1"}`,
	} {
		if ev[key] != want {
			t.Errorf("%s = %#v, want %#v", key, ev[key], want)
		}
	}
}
