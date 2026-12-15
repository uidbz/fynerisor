package scene3

import (
	"fmt"

	"github.com/uidbz/fynerisor/gui/guithread"
	scenedoc "github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// applyActions runs the action list a handler returned, on the GUI thread,
// in order, through the same View surface the declarative Engine uses
// (scene/render actions.go). Action kinds were checked against the closed
// union by the compiler; unknown kinds here mean an older host against a
// newer script, so they are reported, not fatal.

func (p *Page) applyActions(actions []any, ev map[string]any) {
	if len(actions) == 0 {
		return
	}
	guithread.DoAndWait(func() {
		for _, a := range actions {
			p.applyAction(a, ev)
		}
	})
}

func (p *Page) applyAction(a any, ev map[string]any) {
	m, ok := a.(map[string]any)
	if !ok {
		return
	}
	do, _ := m["do"].(string)
	node, _ := m["node"].(string)
	status := p.cfg.status()

	switch do {
	case "show":
		p.view.SetVisible(node, true)
	case "hide":
		p.view.SetVisible(node, false)
	case "toggle":
		p.view.SetVisible(node, !p.view.IsVisible(node))
	case "set":
		prop, _ := m["prop"].(string)
		if !p.view.RuntimeSet(node, prop, normalizeActionValue(m["value"])) {
			status(fmt.Sprintf("set %s.%s: no such node or property", node, prop))
		}
	case "append":
		// Streaming log lines: components whose live implements
		// render.Appender (the log component does) accept lines.
		text, _ := m["text"].(string)
		live, ok := p.view.Live(node)
		if !ok {
			status("append " + node + ": no such node")
			break
		}
		if app, ok := render.AppenderOf(live); ok {
			app.AppendText(text)
		} else {
			status("append " + node + ": not an appending component")
		}
	case "rows":
		// Feeding a table: components whose live implements render.RowModel
		// (the table component does) take the whole row set at once. With
		// offset/total the rows are a window of a larger result
		// (render.RowWindow): the built-in pager counts against total and
		// answers a window it does not have with a needRows event.
		live, ok := p.view.Live(node)
		if !ok {
			status("rows " + node + ": no such node")
			break
		}
		rows := actionRows(m["rows"])
		off, offOK := actionInt(m["offset"])
		tot, totOK := actionInt(m["total"])
		if rw, ok := render.RowWindowOf(live); ok && (offOK || totOK) {
			rw.SetRowsWindow(rows, off, tot)
			break
		}
		rm, ok := render.RowModelOf(live)
		if !ok {
			status("rows " + node + ": not a row model")
			break
		}
		rm.SetRows(rows)
	case "status":
		if text, ok := m["text"].(string); ok {
			status(text)
		}
	case "navigate":
		to, _ := m["to"].(string)
		// v2 Engine.runAction resolves relative targets against the page
		// base; handler-returned actions must behave the same.
		if to != "" && p.cfg.Base != "" {
			if resolved, err := scenedoc.ResolveRef(p.cfg.Base, to); err == nil {
				to = resolved
			}
		}
		if p.cfg.Navigator != nil {
			p.cfg.Navigator.Navigate(to)
		} else {
			status("navigate: no navigator")
		}
	case "back":
		if p.cfg.Navigator != nil {
			p.cfg.Navigator.Back()
		} else {
			status("back: no navigator")
		}
	case "open":
		ref := actionRef(m, ev)
		if ref == "" {
			status("open: nothing to open")
			return
		}
		if p.cfg.Opener != nil {
			p.cfg.Opener.Open(ref)
		} else {
			status("open: no opener")
		}
	case "play":
		ref := actionRef(m, ev)
		if p.cfg.Opener != nil {
			p.cfg.Opener.Play(ref)
		} else {
			status("play: no opener")
		}
	case "pause":
		if p.cfg.Opener != nil {
			p.cfg.Opener.Pause()
		} else {
			status("pause: no opener")
		}
	case "select":
		status("select: editor-only action")
	default:
		status(fmt.Sprintf("unknown action %q", do))
	}
}

// actionRef resolves an open/play target the way the v2 engine does: an
// explicit ref, else the event item, else the legacy "to" field.
func actionRef(m, ev map[string]any) string {
	if ref, _ := m["ref"].(string); ref != "" {
		return ref
	}
	if ev != nil {
		if ref, _ := ev["item"].(string); ref != "" {
			return ref
		}
	}
	ref, _ := m["to"].(string)
	return ref
}

// normalizeActionValue maps v3 data numbers to the shapes component setters
// expect (v3 hands whole numbers back as int64; scene props are float64
// after Decode).
func normalizeActionValue(v any) any {
	switch x := v.(type) {
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normalizeActionValue(e)
		}
		return out
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, e := range x {
			m[k] = normalizeActionValue(e)
		}
		return m
	default:
		return v
	}
}

// actionRows converts a rows action payload to the RowModel shape. The
// compiler checked string[][] before the value got here; the shape juggling
// only covers how the v3 runtime hands lists back (nested []any, sometimes
// typed slices).
// actionInt reads an optional integer action field; JSON numbers arrive as
// float64, Risor ints may arrive as int forms. ok=false when absent.
func actionInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	}
	return 0, false
}

func actionRows(v any) [][]string {
	var outer []any
	switch o := v.(type) {
	case []any:
		outer = o
	case nil:
		return nil
	default:
		return nil
	}
	rows := make([][]string, 0, len(outer))
	for _, r := range outer {
		switch e := r.(type) {
		case []string:
			rows = append(rows, e)
		case []any:
			row := make([]string, 0, len(e))
			for _, c := range e {
				if s, ok := c.(string); ok {
					row = append(row, s)
				}
			}
			rows = append(rows, row)
		}
	}
	return rows
}
