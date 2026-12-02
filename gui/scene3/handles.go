package scene3

import (
	"context"
	"errors"

	"fyne.io/fyne/v2/widget"
	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	"github.com/uidbz/fynerisor/gui/guithread"
	scenedoc "github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// M2: opaque handles. Data actions (actions.go) cover the common case; the
// handles are the imperative escape hatch for reads and writes that must
// reflect live widget state inside a run. They are Risor v3 opaque values:
// their state lives in the host (the scene View), a method may change it, and
// the host keeps them across runs (03-host.md 3.4.6 item 6, design 19-11).
//
// Two rules the handles obey:
//   - OpaqueType() is a constant that must not read its receiver (TypeOf
//     calls it on a nil pointer). So the methods are on the pointer and name
//     the type literally.
//   - Reads and writes marshal to the GUI thread with the run's context, so a
//     cancelled event never deadlocks the UI thread (guithread.DoAndWait*).

type nodeHandle struct {
	page *Page
	id   string
}

func (*nodeHandle) OpaqueType() string { return "Node" }

type pageHandle struct{ page *Page }

func (*pageHandle) OpaqueType() string { return "Page" }

// nodeHandleMethods declares the Node surface. Signatures are Risor type text
// without the receiver; args[0] is the receiver.
func nodeHandleMethods() map[string]risor3.Function {
	return map[string]risor3.Function{
		"ID": {Type: "() => string", Impl: func(_ *risor3.Call, args []any) (any, error) {
			return args[0].(*nodeHandle).id, nil
		}},
		"set": {Type: "(prop: string, value: any) => Node !", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			prop, _ := args[1].(string)
			value := normalizeActionValue(args[2])
			var ok bool
			if err := guiWait(c.Context(), func() { ok = h.page.view.RuntimeSet(h.id, prop, value) }); err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New("no such node or property: " + h.id + "." + prop)
			}
			return h, nil // chain: n.set(...).text()
		}},
		"append": {Type: "(text: string) => Node !", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			text, _ := args[1].(string)
			var fail string
			if err := guiWait(c.Context(), func() {
				live, ok := h.page.view.Live(h.id)
				if !ok {
					fail = "no such node: " + h.id
					return
				}
				app, ok := render.AppenderOf(live)
				if !ok {
					fail = "not an appending component: " + h.id
					return
				}
				app.AppendText(text)
			}); err != nil {
				return nil, err
			}
			if fail != "" {
				return nil, errors.New(fail)
			}
			return h, nil // chain like set
		}},
		"show": {Type: "() => null", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			_ = guiWait(c.Context(), func() { h.page.view.SetVisible(h.id, true) })
			return nil, nil
		}},
		"hide": {Type: "() => null", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			_ = guiWait(c.Context(), func() { h.page.view.SetVisible(h.id, false) })
			return nil, nil
		}},
		"visible": {Type: "() => bool", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			var vis bool
			if err := guiWait(c.Context(), func() { vis = h.page.view.IsVisible(h.id) }); err != nil {
				return nil, err
			}
			return vis, nil
		}},
		"text": {Type: "() => string", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			var txt string
			if err := guiWait(c.Context(), func() {
				if l, ok := liveWidget[*widget.Label](h.page, h.id); ok {
					txt = l.Text
				}
			}); err != nil {
				return nil, err
			}
			return txt, nil
		}},
	}
}

// pageHandleMethods declares the Page surface: get a node handle, and the
// form snapshot (fynerisor's page.Values as an imperative read).
func pageHandleMethods() map[string]risor3.Function {
	return map[string]risor3.Function{
		"node": {Type: "(id: string) => Node !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			p := args[0].(*pageHandle).page
			id, _ := args[1].(string)
			if _, ok := p.doc.Find(id); !ok {
				return nil, errors.New("no such node: " + id)
			}
			return &nodeHandle{page: p, id: id}, nil
		}},
		"values": {Type: "() => map<any>", Impl: func(c *risor3.Call, args []any) (any, error) {
			p := args[0].(*pageHandle).page
			out := map[string]any{}
			err := guiWait(c.Context(), func() {
				p.doc.Root.Walk(func(n *scenedoc.Node) bool {
					obj, ok := p.view.LiveObject(n.ID)
					if !ok {
						return true
					}
					switch w := obj.(type) {
					case *widget.Entry:
						out[n.ID] = w.Text
					case *widget.Check:
						out[n.ID] = w.Checked
					case *widget.Select:
						out[n.ID] = w.Selected
					case *widget.RadioGroup:
						out[n.ID] = w.Selected
					case *widget.Slider:
						out[n.ID] = w.Value
					}
					return true
				})
			})
			if err != nil {
				return nil, err
			}
			return out, nil
		}},
	}
}

// hostFunctions give a run access to the handles. They are top-level (not
// methods), so any entry point can call node("id") or page().
func hostFunctions(p *Page) []risor3.Function {
	return []risor3.Function{
		{Name: "node", Type: "(id: string) => Node !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			id, _ := args[0].(string)
			if _, ok := p.doc.Find(id); !ok {
				return nil, errors.New("no such node: " + id)
			}
			return &nodeHandle{page: p, id: id}, nil
		}},
		{Name: "page", Type: "() => Page", Impl: func(_ *risor3.Call, _ []any) (any, error) {
			return &pageHandle{page: p}, nil
		}},
	}
}

// guiWait runs fn on the GUI thread, giving up when ctx is cancelled. It
// returns nil on success (including inline when already on the GUI thread).
func guiWait(ctx context.Context, fn func()) error {
	if guithread.IsMain() {
		fn()
		return nil
	}
	return guithread.DoAndWaitContext(ctx, fn)
}

// liveWidget returns the live Fyne widget for id, typed.
func liveWidget[T any](p *Page, id string) (T, bool) {
	var zero T
	obj, ok := p.view.LiveObject(id)
	if !ok {
		return zero, false
	}
	tw, ok := obj.(T)
	if !ok {
		return zero, false
	}
	return tw, true
}
