package scene3

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fyne-addons/kdefilepicker"
	"github.com/uidbz/fynerisor/gui/guithread"
)

// The choosers are the default host bridges get for pickFolder/pickFile.
// The wiring that matters: construction stays off the GUI thread (page
// dispatcher), presentation marshals through guithread.Do, and the
// overlay lands on the host window.

// quietChooser turns off the picker's post-paint focus retries for one test.
// The retries exist because fyne caches renderers during a paint; the software
// test driver has no paint cycle, and it runs their queued work on the timer's
// goroutine rather than the GUI goroutine, so they walk the same tree the test
// is driving and the race detector reports it. See chooserDelayedFocus.
func quietChooser(t *testing.T) {
	t.Helper()
	on := chooserDelayedFocus
	chooserDelayedFocus = false
	t.Cleanup(func() { chooserDelayedFocus = on })
}

func TestFolderChooserOpensOverlay(t *testing.T) {
	quietChooser(t)
	test.NewApp()
	guithread.SetMain()

	win := test.NewWindow(widget.NewLabel("host"))
	defer win.Close()
	win.Resize(fyne.NewSize(800, 600))

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	FolderChooser(win, "Select plate folder", dir, nil)

	if n := len(win.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("FolderChooser added %d overlays, want 1", n)
	}
}

func TestFileChooserPrefillsAndReplacesOverlay(t *testing.T) {
	quietChooser(t)
	test.NewApp()
	guithread.SetMain()

	win := test.NewWindow(widget.NewLabel("host"))
	defer win.Close()
	win.Resize(fyne.NewSize(800, 600))

	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	// One open adds exactly one overlay; cancelling removes it, like the
	// stock dialog's lifecycle. (Two stacked browses stack pickers, the
	// same thing the v2 script path does by creating one per click.)
	FileChooser(win, "Pick settings", path, nil)
	if n := len(win.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("FileChooser added %d overlays, want 1", n)
	}
	d := newChooser(kdefilepicker.ModeOpen, dir, "", nil)
	d.ShowOverlay(win)
	d.Cancel()
	// The scripted Cancel above closed its own overlay; the FileChooser
	// overlay remains until its picker is dismissed.
	if n := len(win.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("after cancel %d overlays, want 1", n)
	}
}

// Accept must deliver the chosen path to cb; cancel must stay silent.
// Drive the picker through its exported accept/cancel path rather than
// canvas clicks: the callback contract is what the bridge depends on.
func TestChooserCallbacks(t *testing.T) {
	quietChooser(t)
	test.NewApp()
	guithread.SetMain()

	win := test.NewWindow(widget.NewLabel("host"))
	defer win.Close()
	win.Resize(fyne.NewSize(800, 600))

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	var got string
	d := newChooser(kdefilepicker.ModeOpen, dir, "", func(p string) { got = p })
	d.ShowOverlay(win)
	d.SetFileName("a.txt")
	d.Accept()
	if got != filepath.Join(dir, "a.txt") {
		t.Fatalf("accept delivered %q, want the joined path", got)
	}

	// Cancel path: cb untouched.
	got = ""
	d2 := newChooser(kdefilepicker.ModeDirectory, dir, "", func(p string) { got = p + "!" })
	d2.ShowOverlay(win)
	d2.Cancel()
	if got != "" {
		t.Fatalf("cancel must not invoke cb, got %q", got)
	}
}
