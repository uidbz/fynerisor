// Example 46: the smallest scene3 host.
//
// The document (page.scene.json) is layout and wiring. The program
// (page3.risor) is behaviour: one checked function per event returning
// {state, actions}. This Go file owns the app, the window, and the state
// type. Nothing in the script runs between events.
package main

import (
	_ "embed"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/uidbz/fynerisor/gui/guithread"
	"github.com/uidbz/fynerisor/gui/scene3"
)

//go:embed page.scene.json
var pageDoc []byte

//go:embed page3.risor
var pageScript string

func main() {
	guithread.Init(false) // record main as the GUI goroutine

	a := app.New()
	w := a.NewWindow("scene3 counter")

	page, _, err := scene3.Open(pageDoc, pageScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{count: int}`,
		InitialState: map[string]any{"count": int64(0)},
	}, nil, func(p *scene3.Page) {
		w.SetContent(p.View())
	})
	if err != nil {
		log.Fatal(err)
	}
	defer page.Close()

	w.Resize(fyne.NewSize(520, 300))
	w.ShowAndRun()
}
