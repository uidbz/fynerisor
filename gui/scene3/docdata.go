package scene3

import (
	scenedoc "github.com/uidbz/fynerisor/scene"
)

// docData converts a scene document to Risor v3 host data conforming to the
// Doc/DocNode type text. The result is built fresh per page creation and is
// then treated as immutable: the aliasing duty (design 19-11) forbids
// mutating memory a run has already read in place. When host-side document
// edits happen (designer, actions), call SetDocument to rebuild the snapshot
// so the next run sees the new tree.

func docData(d *scenedoc.Document) map[string]any {
	m := map[string]any{"format": d.Format, "root": nodeData(d.Root)}
	if d.ID != "" {
		m["id"] = d.ID
	}
	if d.Title != "" {
		m["title"] = d.Title
	}
	if d.Script != "" {
		m["script"] = d.Script
	}
	if len(d.Meta) > 0 {
		meta := make(map[string]any, len(d.Meta))
		for k, v := range d.Meta {
			meta[k] = v
		}
		m["meta"] = meta
	}
	return m
}

// DocData converts a scene document to the v3 Doc value. Hosts exposing
// scene.parse/scene.new use it to return a value conforming to the Doc type.
// The result is a fresh snapshot; callers treat it as immutable.
func DocData(d *scenedoc.Document) map[string]any {
	return docData(d)
}

func nodeData(n *scenedoc.Node) map[string]any {
	m := map[string]any{"id": n.ID, "type": n.Type}
	if n.Name != "" {
		m["name"] = n.Name
	}
	if p := placeData(n.Place); len(p) > 0 {
		m["place"] = p
	}
	if len(n.Props) > 0 {
		props := make(map[string]any, len(n.Props))
		for k, v := range n.Props {
			props[k] = propValueData(v)
		}
		m["props"] = props
	}
	if s := styleData(n.Style); len(s) > 0 {
		m["style"] = s
	}
	if n.Hidden {
		m["hidden"] = true
	}
	if len(n.Children) > 0 {
		kids := make([]any, 0, len(n.Children))
		for _, c := range n.Children {
			kids = append(kids, nodeData(c))
		}
		m["children"] = kids
	}
	return m
}

func placeData(p scenedoc.Place) map[string]any {
	m := map[string]any{}
	put := func(k string, v float64) {
		if v != 0 {
			m[k] = v
		}
	}
	put("x", p.X)
	put("y", p.Y)
	put("w", p.W)
	put("h", p.H)
	put("minW", p.MinW)
	put("minH", p.MinH)
	if p.Anchor != nil {
		a := map[string]any{}
		if p.Anchor.H != "" {
			a["h"] = p.Anchor.H
		}
		if p.Anchor.V != "" {
			a["v"] = p.Anchor.V
		}
		if len(a) > 0 {
			m["anchor"] = a
		}
	}
	if p.Slot != "" {
		m["slot"] = p.Slot
	}
	if p.Title != "" {
		m["title"] = p.Title
	}
	if p.Icon != "" {
		m["icon"] = p.Icon
	}
	return m
}

func styleData(s *scenedoc.Style) map[string]any {
	if s == nil {
		return nil
	}
	m := map[string]any{}
	if s.Fg != "" {
		m["fg"] = s.Fg
	}
	if s.Bg != "" {
		m["bg"] = s.Bg
	}
	if s.TextSize != 0 {
		m["textSize"] = s.TextSize
	}
	if s.Bold {
		m["bold"] = true
	}
	if s.Italic {
		m["italic"] = true
	}
	return m
}

// propValueData normalizes property values to the v3 data model: numbers are
// float64, maps are map[string]any, lists are []any. JSON-decoded docs are
// close already; tie and Go-side authors can carry other shapes.
func propValueData(v any) any {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float32:
		return float64(x)
	case map[string]string:
		m := make(map[string]any, len(x))
		for k, s := range x {
			m[k] = s
		}
		return m
	case []string:
		out := make([]any, len(x))
		for i, s := range x {
			out[i] = s
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = propValueData(e)
		}
		return out
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, e := range x {
			m[k] = propValueData(e)
		}
		return m
	default:
		return v
	}
}
