package hosttest_test

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
	"github.com/uidbz/fynerisor/gui/scene3/hostkit"
	"github.com/uidbz/fynerisor/gui/scene3/hostkit/hosttest"
)

func TestStandardHost(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	hosttest.Run(t, func(req hostkit.Request) (*hostkit.LivePage, error) {
		return hostkit.Open(req, func(p *scene3.Page) {
			w := test.NewWindow(p.View())
			w.Resize(w.Canvas().Size())
		})
	})
}
