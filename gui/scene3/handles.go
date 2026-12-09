package scene3

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
				obj, ok := h.page.view.LiveObject(h.id)
				if !ok {
					return
				}
				switch w := obj.(type) {
				case *widget.Label:
					txt = w.Text
				case *widget.Entry:
					txt = w.Text
				case *widget.Button:
					txt = w.Text
				}
			}); err != nil {
				return nil, err
			}
			return txt, nil
		}},
		// v2 parity: the node handle exposed the document fields as
		// read-only attributes, a table's row model, and runtime placement.
		"type": {Type: "() => string", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			if n, ok := h.page.doc.Find(h.id); ok {
				return n.Type, nil
			}
			return "", nil
		}},
		"name": {Type: "() => string", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			if n, ok := h.page.doc.Find(h.id); ok {
				return n.Name, nil
			}
			return "", nil
		}},
		"prop": {Type: "(name: string) => any", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			key, _ := args[1].(string)
			n, ok := h.page.doc.Find(h.id)
			if !ok {
				return nil, nil
			}
			if v, ok := n.Prop(key); ok {
				return propValueData(v), nil
			}
			if spec, ok := h.page.cfg.registry().Spec(n.Type); ok {
				if p, ok := spec.Prop(key); ok {
					return propValueData(p.Default), nil
				}
			}
			return nil, nil
		}},
		"props": {Type: "() => map<any>", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			out := map[string]any{}
			if n, ok := h.page.doc.Find(h.id); ok {
				for k, v := range n.Props {
					out[k] = propValueData(v)
				}
			}
			return out, nil
		}},
		"place": {Type: "() => map<any>", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			if n, ok := h.page.doc.Find(h.id); ok {
				return placeHandleData(n.Place), nil
			}
			return map[string]any{}, nil
		}},
		"children": {Type: "() => Node[]", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			out := []any{}
			if n, ok := h.page.doc.Find(h.id); ok {
				for _, c := range n.Children {
					out = append(out, &nodeHandle{page: h.page, id: c.ID})
				}
			}
			return out, nil
		}},
		"parent": {Type: "() => Node | null", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			if pid := h.page.view.ParentID(h.id); pid != "" {
				return &nodeHandle{page: h.page, id: pid}, nil
			}
			return nil, nil
		}},
		"on": {Type: "(event: string, handler: string) => Node !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			event, _ := args[1].(string)
			handler, _ := args[2].(string)
			if _, ok := h.page.entryParams[handler]; !ok {
				return nil, fmt.Errorf("on: no such entry point %q", handler)
			}
			if _, ok := h.page.doc.Find(h.id); !ok {
				return nil, errors.New("no such node: " + h.id)
			}
			off := h.page.view.On(h.id, event, func(evt map[string]any) {
				// Queue the named entry point through the page's normal
				// dispatch path; no script closure outlives the run.
				h.page.Call(handler, evt)
			})
			h.page.listenMu.Lock()
			if h.page.listeners == nil {
				h.page.listeners = map[string]map[string][]func(){}
			}
			if h.page.listeners[h.id] == nil {
				h.page.listeners[h.id] = map[string][]func(){}
			}
			h.page.listeners[h.id][event] = append(h.page.listeners[h.id][event], off)
			h.page.listenMu.Unlock()
			return h, nil
		}},
		"off": {Type: "(event: string) => Node !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			event, _ := args[1].(string)
			h.page.listenMu.Lock()
			offs := h.page.listeners[h.id][event]
			if h.page.listeners[h.id] != nil {
				delete(h.page.listeners[h.id], event)
			}
			h.page.listenMu.Unlock()
			for _, off := range offs {
				off()
			}
			return h, nil
		}},
		"setName": {Type: "(name: string) => Node !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			n, ok := h.page.doc.Find(h.id)
			if !ok {
				return nil, errors.New("no such node: " + h.id)
			}
			n.Name, _ = args[1].(string)
			// Rebuild the Doc snapshot so the next run sees the new name.
			// Runs execute with the page lock held, and docValue is only
			// read by Dispatch under that lock.
			h.page.docValue = docData(h.page.doc)
			return h, nil
		}},
		"setPlace": {Type: "(place: map<any>) => Node !", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			n, ok := h.page.doc.Find(h.id)
			if !ok {
				return nil, errors.New("no such node: " + h.id)
			}
			p, err := placeFromData(n.Place, args[1])
			if err != nil {
				return nil, err
			}
			var applied bool
			if err := guiWait(c.Context(), func() { applied = h.page.view.RuntimePlace(h.id, p) }); err != nil {
				return nil, err
			}
			if !applied {
				return nil, errors.New("cannot place node: " + h.id)
			}
			return h, nil
		}},
		"setRows": {Type: "(rows: string[][]) => Node !", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			rows := actionRows(args[1])
			var fail string
			if err := guiWait(c.Context(), func() {
				live, ok := h.page.view.Live(h.id)
				if !ok {
					fail = "no such node: " + h.id
					return
				}
				rm, ok := render.RowModelOf(live)
				if !ok {
					fail = "not a table: " + h.id
					return
				}
				rm.SetRows(rows)
			}); err != nil {
				return nil, err
			}
			if fail != "" {
				return nil, errors.New(fail)
			}
			return h, nil
		}},
		"setWidget": {Type: "(widget: any) => Node !", Impl: func(c *risor3.Call, args []any) (any, error) {
			return args[0].(*nodeHandle).setNodeWidget(c, args[1])
		}},
		"setCell": {Type: "(row: int, col: int, value: string) => Node !", Impl: func(c *risor3.Call, args []any) (any, error) {
			h := args[0].(*nodeHandle)
			row := int(numArg(args, 1))
			col := int(numArg(args, 2))
			value := toText(args[3])
			var ok bool
			if err := guiWait(c.Context(), func() {
				live, found := h.page.view.Live(h.id)
				if !found {
					return
				}
				if rm, is := render.RowModelOf(live); is {
					ok = rm.SetCell(row, col, value)
				}
			}); err != nil {
				return nil, err
			}
			if !ok {
				return nil, fmt.Errorf("setCell: (%d,%d) out of range on %q or not a table", row, col, h.id)
			}
			return h, nil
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
		"find": {Type: "(filter: map<any>) => Node[] !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			p := args[0].(*pageHandle).page
			m, ok := args[1].(map[string]any)
			if !ok {
				return nil, errors.New("find: expected a record filter")
			}
			filter := make(map[string]string, len(m))
			for k, v := range m {
				s, ok := v.(string)
				if !ok {
					return nil, fmt.Errorf("find: filter %q must be a string", k)
				}
				filter[k] = s
			}
			out := []any{}
			p.doc.Walk(func(n *scenedoc.Node) bool {
				if matchV3Filter(n, filter) {
					out = append(out, &nodeHandle{page: p, id: n.ID})
				}
				return true
			})
			return out, nil
		}},
		"title": {Type: "() => string", Impl: func(_ *risor3.Call, args []any) (any, error) {
			return args[0].(*pageHandle).page.doc.Title, nil
		}},
		"root": {Type: "() => Node !", Impl: func(_ *risor3.Call, args []any) (any, error) {
			p := args[0].(*pageHandle).page
			if p.doc.Root == nil {
				return nil, errors.New("page has no root node")
			}
			return &nodeHandle{page: p, id: p.doc.Root.ID}, nil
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

// placeHandleData is the v2 scene.Node.Place shape: every key is present
// (zeros included), unlike the sparse document snapshot.
func placeHandleData(p scenedoc.Place) map[string]any {
	m := map[string]any{
		"x": p.X, "y": p.Y, "w": p.W, "h": p.H,
		"minW": p.MinW, "minH": p.MinH,
		"slot": p.Slot, "title": p.Title, "icon": p.Icon,
	}
	if p.Anchor != nil {
		m["anchor"] = map[string]any{"h": p.Anchor.H, "v": p.Anchor.V}
	}
	return m
}

// placeFromData merges a v3 record into a node's current placement, the same
// semantics as the v2 scene.Node.SetPlace. Unknown keys are ignored.
func placeFromData(base scenedoc.Place, v any) (scenedoc.Place, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return base, errors.New("place: expected a record")
	}
	p := base
	for k, val := range m {
		switch strings.ToLower(k) {
		case "x":
			p.X = eventFloat(val)
		case "y":
			p.Y = eventFloat(val)
		case "w":
			p.W = eventFloat(val)
		case "h":
			p.H = eventFloat(val)
		case "minw":
			p.MinW = eventFloat(val)
		case "minh":
			p.MinH = eventFloat(val)
		case "slot":
			p.Slot, _ = val.(string)
		case "title":
			p.Title, _ = val.(string)
		case "icon":
			p.Icon, _ = val.(string)
		case "anchor":
			a, ok := val.(map[string]any)
			if !ok {
				continue
			}
			anchor := &scenedoc.Anchor{}
			anchor.H, _ = a["h"].(string)
			anchor.V, _ = a["v"].(string)
			if anchor.H == "" && anchor.V == "" {
				p.Anchor = nil
			} else {
				p.Anchor = anchor
			}
		}
	}
	return p, nil
}

// matchV3Filter mirrors the v2 page.Find filter: type and id match exactly,
// name and tag/tags are substring matches, and any unknown key fails.
func matchV3Filter(n *scenedoc.Node, filter map[string]string) bool {
	for k, want := range filter {
		switch strings.ToLower(k) {
		case "type":
			if n.Type != want {
				return false
			}
		case "name":
			if !strings.Contains(strings.ToLower(n.Name), strings.ToLower(want)) {
				return false
			}
		case "id":
			if n.ID != want {
				return false
			}
		case "tag", "tags":
			found := false
			for _, v := range n.Props {
				if s, ok := v.(string); ok && strings.Contains(s, want) {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		default:
			return false
		}
	}
	return true
}
