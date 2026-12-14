package scene3

import (
	"path/filepath"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"

	"github.com/uidbz/fyne-addons/kdefilepicker"
	"github.com/uidbz/fynerisor/gui/guithread"
)

// FolderChooser and FileChooser are ready-made implementations of the
// chooser contract an embedding host's bridge uses for its pickFolder and
// pickFile host calls. They present the same KDE-style overlay picker that
// backs the classic-mode dialog objects, so v3 pages browse exactly like
// v2 pages. The stock Fyne file dialog is deliberately not used: it reads
// the app preferences store (which embedding hosts commonly leave
// unconfigured) and must be constructed on the GUI thread, while page
// host calls run on the page's dispatcher goroutine.
//
// Construction reads the filesystem (initial listing, user places) but
// never touches the canvas, so calling these from any goroutine is safe;
// every canvas operation is marshalled onto the GUI thread through
// guithread.Do. cb fires with the selected path; a cancel is silent, so
// the bridge can treat "no onPicked event" as the cancel answer.

// FolderChooser opens a directory picker overlay on win. start may be an
// existing directory or "" for the picker default.
func FolderChooser(win fyne.Window, title, start string, cb func(path string)) {
	d := newChooser(kdefilepicker.ModeDirectory, start, title, cb)
	guithread.Do(func() { d.ShowOverlay(win) })
}

// FileChooser opens an open-file picker overlay on win. start may be a
// full file path (its directory is opened and the name pre-filled) or "".
func FileChooser(win fyne.Window, title, start string, cb func(path string)) {
	dir, name := "", ""
	if start != "" {
		dir, name = filepath.Split(filepath.FromSlash(start))
		dir = strings.TrimRight(dir, `/\`)
	}
	d := newChooser(kdefilepicker.ModeOpen, dir, title, cb)
	guithread.Do(func() {
		if name != "" {
			d.SetFileName(name) // canvas work: keep it on the GUI thread
		}
		d.ShowOverlay(win)
	})
}

// SaveFileChooser opens a save-file picker overlay on win. A start path
// prefills the directory and file name.
func SaveFileChooser(win fyne.Window, title, start string, cb func(path string)) {
	dir, name := "", ""
	if start != "" {
		dir, name = filepath.Split(filepath.FromSlash(start))
		dir = strings.TrimRight(dir, `/\`)
	}
	d := kdefilepicker.NewSaveDialog(dir, name)
	d.SetDelayedFocus(chooserDelayedFocus.Load())
	if title != "" {
		d.SetTitle(title)
	}
	d.SetOnAccept(func(path string) {
		if cb != nil {
			cb(path)
		}
	})
	d.SetOnCancel(func() {})
	guithread.Do(func() { d.ShowOverlay(win) })
}

// chooserDelayedFocus keeps the file picker's post-paint focus retries on,
// which is what a real host wants: fyne caches renderers during a paint, so a
// widget shown a moment ago is missing from the cache the focus manager walks,
// and the retry focuses it once the content is on screen.
//
// fyne's software test driver has no paint cycle to wait for, and it runs
// queued GUI work on the calling goroutine instead of one GUI goroutine, so the
// retry's timer walks the same widget tree the test is driving — the race
// detector reports the chooser tests against it. They turn it off; nothing else
// does, and the picker behaves normally in every real page. Host suites that
// drive pages through these choosers use SetChooserDelayedFocus.
var chooserDelayedFocus atomic.Bool

func init() { chooserDelayedFocus.Store(true) }

// SetChooserDelayedFocus turns the picker's post-paint focus retries on or off
// for every chooser this package opens. They are on. An embedding host's test
// suite turns them off, for the reason above: its test window has no paint
// cycle, and the retries' timers would touch the widget tree the test is
// driving. Real hosts leave this alone.
func SetChooserDelayedFocus(enabled bool) { chooserDelayedFocus.Store(enabled) }

func newChooser(mode kdefilepicker.Mode, start, title string, cb func(path string)) *kdefilepicker.Dialog {
	var d *kdefilepicker.Dialog
	switch mode {
	case kdefilepicker.ModeDirectory:
		d = kdefilepicker.NewDirectoryDialog(start)
	default:
		d = kdefilepicker.NewOpenDialog(start)
	}
	d.SetDelayedFocus(chooserDelayedFocus.Load())
	if title != "" {
		// Only a field until the overlay exists; safe off-thread.
		d.SetTitle(title)
	}
	d.SetOnAccept(func(path string) {
		if cb != nil {
			cb(path)
		}
	})
	d.SetOnCancel(func() {}) // cancel stays silent; see the package doc
	return d
}
