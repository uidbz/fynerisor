package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Window is the small host surface the browser shell needs. It is deliberately
// narrower than gui.Window: a host that only renders scene pages does not need
// the Risor v2 window wrapper (or the v2 runtime behind it).
type Window interface {
	NativeWindow() fyne.Window
	GetContentContainer() *fyne.Container
	ShowAndRun()
}

// ScriptWindow is the optional part of a host that can run classic Risor v2
// script pages. A scene-only host implements Window and leaves this out; the
// browser then reports a clear error for a script page instead of importing the
// v2 runtime itself.
type ScriptWindow interface {
	Window
	Clear()
	Release()
	LoadScriptFrom(script, source string)
	Execute()
}

// NativeWindow is the scene-only browser shell. It owns one content container
// and nothing else; status lives in the browser's own status bar.
type NativeWindow struct {
	win     fyne.Window
	content *fyne.Container
}

// NewNativeWindow wraps a Fyne window for scene-only browsing.
func NewNativeWindow(win fyne.Window) *NativeWindow {
	return &NativeWindow{win: win, content: container.NewStack()}
}

func (w *NativeWindow) NativeWindow() fyne.Window { return w.win }

func (w *NativeWindow) GetContentContainer() *fyne.Container { return w.content }

func (w *NativeWindow) ShowAndRun() {
	if w.win != nil {
		w.win.ShowAndRun()
	}
}
