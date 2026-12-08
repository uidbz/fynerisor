package scene3

import (
	"context"
	"errors"
)

// Open boots a page, encoding the startup ordering embedding hosts
// must get right (every step is load-bearing; hosts that re-order
// them rediscover the failure by hand):
//
//  1. New assembles and compiles the page. A compile error returns
//     here, before anything is wired — the caller decides the
//     fallback (e.g. reopen with a data-only program).
//  2. attach(page) wires the host's event emitters before any run
//     starts, so even the init entry can launch host work whose
//     answers arrive as synthetic events.
//  3. mount(page) swaps page.View() into the host's UI. The mount's
//     render walk must finish before an init answer starts touching
//     widgets — answering between attach and mount races the walk.
//  4. Init runs on its own goroutine. Open is called from the host's
//     UI context (that is where views get mounted), and that thread
//     must return to drain the GUI queue that dispatches hand off to;
//     running Init inline there deadlocks the app (see the Page.Init
//     contract). The honest model also matches real pages: init often
//     only starts work, and the answers land later as events.
//
// An init failure is reported through cfg.Status; ErrPoisoned (the
// page was navigated away first) stays silent. initDone closes when
// the init event finishes — hosts keep it as the happens-before edge
// tests need. Cleanup stays the host's: page.Close plus whatever the
// attached emitter needs (closing it kills its running jobs).
//
// (Open here is the host-side page open. The script-side opener —
// Config.Opener, the {do:"open"} action — is the page-open a running
// script asks the host for; different direction, same verb.)
func Open(doc []byte, script string, cfg Config, attach, mount func(*Page)) (page *Page, initDone <-chan struct{}, err error) {
	page, err = New(doc, script, cfg)
	if err != nil {
		return nil, nil, err
	}
	if attach != nil {
		attach(page)
	}
	if mount != nil {
		mount(page)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := page.Init(context.Background()); err != nil && !errors.Is(err, ErrPoisoned) {
			if cfg.Status != nil {
				cfg.Status("init: " + err.Error())
			}
		}
	}()
	return page, done, nil
}
