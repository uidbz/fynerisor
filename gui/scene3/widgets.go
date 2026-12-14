package scene3

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	fynewidget "fyne.io/fyne/v2/widget"
	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	risorchart "github.com/uidbz/fynerisor/gui/chart"
	"github.com/uidbz/fynerisor/scene/render"
)

// The v3 widget bridge is the imperative escape hatch for content the document
// cannot express. It is deliberately small: constructors create live widgets,
// events are named entry points (never closures), and a slot mounts the
// result. The bridge is host-gated by Config.Widgets because the widget graph
// is runtime-only and cannot be edited or serialised by the designer.
//
// This first slice covers Button, Entry, Label and List. The full bridge
// expands the same shape from the widget coverage manifest.

type widgetHandle struct {
	page *Page
	id   string
	kind string
	obj  fyne.CanvasObject

	mu       sync.Mutex
	handlers map[string]string
	items    []string
	list     *fynewidget.List
	grid     *fynewidget.GridWrap
	tree     *fynewidget.Tree
	treeRows []treeRow
}

func (*widgetHandle) OpaqueType() string { return "Widget" }

func widgetHandleMethods() map[string]risor3.Function {
	m := map[string]risor3.Function{
		"set": {Type: "(prop: string, value: any) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			prop, _ := args[1].(string)
			if err := w.set(c, prop, args[2]); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"get": {Type: "(prop: string) => any", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			prop, _ := args[1].(string)
			return w.get(c, prop)
		}},
		"on": {Type: "(event: string, handler: string) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			event, _ := args[1].(string)
			handler, _ := args[2].(string)
			if err := w.on(c, event, handler); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"addAction": {Type: "(icon: string, handler: string) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			return w.addAction(c, strArg(args, 1), strArg(args, 2))
		}},
		"addSeparator": {Type: "() => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			return w.addToolbarItem(c, fynewidget.NewToolbarSeparator())
		}},
		"addSpacer": {Type: "() => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			return w.addToolbarItem(c, fynewidget.NewToolbarSpacer())
		}},
	}
	// Chart series and geometry: the operations that turn a constructed chart
	// into the picture a run computed. They are kept in their own file because
	// they are a surface of their own (see widgetcharts.go).
	for name, fn := range chartHandleMethods() {
		m[name] = fn
	}
	return m
}

// widgetFunctions declares the constructors. Names are namespaced under
// "widget."; the host enables the whole namespace with Config.Widgets.
func widgetFunctions(p *Page) []risor3.Function {
	makeFn := func(name, typ string, fn func(*risor3.Call, []any) (any, error)) risor3.Function {
		return risor3.Function{Name: "widget." + name, Type: typ, Impl: fn}
	}
	return []risor3.Function{
		makeFn("button", "(text: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			text, _ := args[0].(string)
			var obj *fynewidget.Button
			if err := guiWait(c.Context(), func() { obj = fynewidget.NewButton(text, nil) }); err != nil {
				return nil, err
			}
			return p.newWidget("button", obj), nil
		}),
		makeFn("label", "(text: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			text, _ := args[0].(string)
			var obj *fynewidget.Label
			if err := guiWait(c.Context(), func() { obj = fynewidget.NewLabel(text) }); err != nil {
				return nil, err
			}
			return p.newWidget("label", obj), nil
		}),
		makeFn("entry", "(text: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			text, _ := args[0].(string)
			var obj *fynewidget.Entry
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewEntry()
				obj.SetText(text)
			}); err != nil {
				return nil, err
			}
			return p.newWidget("entry", obj), nil
		}),
		makeFn("list", "(items: string[]) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			items := toStringSlice(args[0])
			w := p.newWidget("list", nil)
			w.items = append([]string(nil), items...)
			if err := guiWait(c.Context(), func() {
				w.list = fynewidget.NewList(
					func() int { return len(w.items) },
					func() fyne.CanvasObject { return fynewidget.NewLabel("") },
					func(i fynewidget.ListItemID, obj fyne.CanvasObject) {
						if i >= 0 && i < len(w.items) {
							obj.(*fynewidget.Label).SetText(w.items[i])
						}
					},
				)
				w.obj = w.list
			}); err != nil {
				return nil, err
			}
			return w, nil
		}),
		makeFn("gridWrap", "(items: string[]) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			items := toStringSlice(args[0])
			w := p.newWidget("gridWrap", nil)
			w.items = append([]string(nil), items...)
			if err := guiWait(c.Context(), func() {
				w.grid = fynewidget.NewGridWrap(
					func() int { return len(w.items) },
					func() fyne.CanvasObject { return fynewidget.NewLabel("") },
					func(i fynewidget.GridWrapItemID, obj fyne.CanvasObject) {
						if i >= 0 && int(i) < len(w.items) {
							obj.(*fynewidget.Label).SetText(w.items[i])
						}
					},
				)
				w.obj = w.grid
			}); err != nil {
				return nil, err
			}
			return w, nil
		}),
		makeFn("checkGroup", "(options: string[]) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			options := toStringSlice(args[0])
			var obj *fynewidget.CheckGroup
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewCheckGroup(options, func([]string) {})
			}); err != nil {
				return nil, err
			}
			return p.newWidget("checkGroup", obj), nil
		}),
		makeFn("selectEntry", "(options: string[]) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			options := toStringSlice(args[0])
			var obj *fynewidget.SelectEntry
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewSelectEntry(options)
			}); err != nil {
				return nil, err
			}
			return p.newWidget("selectEntry", obj), nil
		}),
		makeFn("dateEntry", "(text: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			text, _ := args[0].(string)
			var obj *fynewidget.DateEntry
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewDateEntry()
				obj.SetText(text)
			}); err != nil {
				return nil, err
			}
			return p.newWidget("dateEntry", obj), nil
		}),
		makeFn("calendar", "() => Widget !", func(c *risor3.Call, _ []any) (any, error) {
			var obj *fynewidget.Calendar
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewCalendar(time.Now(), func(time.Time) {})
			}); err != nil {
				return nil, err
			}
			return p.newWidget("calendar", obj), nil
		}),
		makeFn("progressInfinite", "() => Widget !", func(c *risor3.Call, _ []any) (any, error) {
			var obj *fynewidget.ProgressBarInfinite
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewProgressBarInfinite()
				obj.Hide()
			}); err != nil {
				return nil, err
			}
			return p.newWidget("progressInfinite", obj), nil
		}),
		makeFn("textGrid", "(text: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			text, _ := args[0].(string)
			var obj *fynewidget.TextGrid
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewTextGridFromString(text)
			}); err != nil {
				return nil, err
			}
			return p.newWidget("textGrid", obj), nil
		}),
		makeFn("richText", "(markdown: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			text, _ := args[0].(string)
			var obj *fynewidget.RichText
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewRichTextFromMarkdown(text)
			}); err != nil {
				return nil, err
			}
			return p.newWidget("richText", obj), nil
		}),
		makeFn("fileIcon", "(uri: string) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			uri, err := storage.ParseURI(strArg(args, 0))
			if err != nil {
				return nil, err
			}
			var obj *fynewidget.FileIcon
			if err := guiWait(c.Context(), func() {
				obj = fynewidget.NewFileIcon(uri)
			}); err != nil {
				return nil, err
			}
			return p.newWidget("fileIcon", obj), nil
		}),
		makeFn("toolbar", "() => Widget !", func(c *risor3.Call, _ []any) (any, error) {
			var obj *fynewidget.Toolbar
			if err := guiWait(c.Context(), func() { obj = fynewidget.NewToolbar() }); err != nil {
				return nil, err
			}
			return p.newWidget("toolbar", obj), nil
		}),
		makeFn("tree", "(rows: any[]) => Widget !", func(c *risor3.Call, args []any) (any, error) {
			rows := parseTreeRows(args[0])
			w := p.newWidget("tree", nil)
			w.treeRows = rows
			if err := guiWait(c.Context(), func() {
				w.tree = newBridgeTree(&w.treeRows)
				w.obj = w.tree
			}); err != nil {
				return nil, err
			}
			return w, nil
		}),
		makeFn("barChart", "(title: string, ylabel: string, labels: string[], values: float[]) => Widget !",
			func(c *risor3.Call, args []any) (any, error) {
				var obj *risorchart.BarChart
				var err error
				if waitErr := guiWait(c.Context(), func() {
					obj, err = risorchart.NewBarChart(strArg(args, 0), strArg(args, 1),
						toStringSlice(args[2]), toFloatSlice(args[3]))
				}); waitErr != nil {
					return nil, waitErr
				}
				if err != nil {
					return nil, err
				}
				return p.newWidget("barChart", obj), nil
			}),
		makeFn("lineChart", "(title: string, xlabel: string, ylabel: string, x: float[], y: float[]) => Widget !",
			func(c *risor3.Call, args []any) (any, error) {
				var obj *risorchart.LineChart
				var err error
				if waitErr := guiWait(c.Context(), func() {
					obj, err = risorchart.NewLineChart(strArg(args, 0), strArg(args, 1), strArg(args, 2),
						toFloatSlice(args[3]), toFloatSlice(args[4]))
				}); waitErr != nil {
					return nil, waitErr
				}
				if err != nil {
					return nil, err
				}
				return p.newWidget("lineChart", obj), nil
			}),
		makeFn("scatterChart", "(title: string, xlabel: string, ylabel: string, x: float[], y: float[]) => Widget !",
			func(c *risor3.Call, args []any) (any, error) {
				var obj *risorchart.ScatterChart
				var err error
				if waitErr := guiWait(c.Context(), func() {
					obj, err = risorchart.NewScatterChart(strArg(args, 0), strArg(args, 1), strArg(args, 2),
						toFloatSlice(args[3]), toFloatSlice(args[4]))
				}); waitErr != nil {
					return nil, waitErr
				}
				if err != nil {
					return nil, err
				}
				return p.newWidget("scatterChart", obj), nil
			}),
		makeFn("histogram", "(title: string, xlabel: string, ylabel: string, values: float[], bins: int) => Widget !",
			func(c *risor3.Call, args []any) (any, error) {
				var obj *risorchart.Histogram
				var err error
				if waitErr := guiWait(c.Context(), func() {
					obj, err = risorchart.NewHistogram(strArg(args, 0), strArg(args, 1), strArg(args, 2),
						toFloatSlice(args[3]), int(numArg(args, 4)))
				}); waitErr != nil {
					return nil, waitErr
				}
				if err != nil {
					return nil, err
				}
				return p.newWidget("histogram", obj), nil
			}),
		makeFn("boxPlot", "(title: string, ylabel: string, labels: string[], datasets: float[][]) => Widget !",
			func(c *risor3.Call, args []any) (any, error) {
				var obj *risorchart.BoxPlot
				var err error
				if waitErr := guiWait(c.Context(), func() {
					obj, err = risorchart.NewBoxPlot(strArg(args, 0), strArg(args, 1),
						toStringSlice(args[2]), toFloatMatrix(args[3]))
				}); waitErr != nil {
					return nil, waitErr
				}
				if err != nil {
					return nil, err
				}
				return p.newWidget("boxPlot", obj), nil
			}),
	}
}

func (p *Page) newWidget(kind string, obj fyne.CanvasObject) *widgetHandle {
	return &widgetHandle{
		page: p, id: fmt.Sprintf("widget-%d", p.widgetSeq.Add(1)),
		kind: kind, obj: obj, handlers: map[string]string{},
	}
}

func (w *widgetHandle) set(c *risor3.Call, prop string, value any) error {
	var fail error
	err := guiWait(c.Context(), func() {
		switch w.kind {
		case "button":
			b := w.obj.(*fynewidget.Button)
			if prop == "text" {
				b.SetText(toText(value))
				return
			}
			if prop == "disabled" {
				if disabled, _ := value.(bool); disabled {
					b.Disable()
				} else {
					b.Enable()
				}
				return
			}
		case "label":
			if prop == "text" {
				w.obj.(*fynewidget.Label).SetText(toText(value))
				return
			}
		case "entry":
			if prop == "text" {
				w.obj.(*fynewidget.Entry).SetText(toText(value))
				return
			}
		case "list":
			if prop == "items" {
				w.items = append([]string(nil), toStringSlice(value)...)
				w.list.Refresh()
				return
			}
		case "gridWrap":
			if prop == "items" {
				w.items = append([]string(nil), toStringSlice(value)...)
				w.grid.Refresh()
				return
			}
		case "checkGroup":
			c := w.obj.(*fynewidget.CheckGroup)
			switch prop {
			case "selected":
				c.SetSelected(toStringSlice(value))
				return
			case "options":
				c.Options = toStringSlice(value)
				c.Refresh()
				return
			}
		case "selectEntry":
			e := w.obj.(*fynewidget.SelectEntry)
			switch prop {
			case "text":
				e.SetText(toText(value))
				return
			case "options":
				e.SetOptions(toStringSlice(value))
				return
			case "placeholder":
				e.PlaceHolder = toText(value)
				return
			}
		case "dateEntry":
			e := w.obj.(*fynewidget.DateEntry)
			if prop == "text" {
				e.SetText(toText(value))
				return
			}
			if prop == "date" {
				t, err := time.Parse("2006-01-02", toText(value))
				if err != nil {
					fail = err
					return
				}
				e.SetDate(&t)
				return
			}
		case "progressInfinite":
			p := w.obj.(*fynewidget.ProgressBarInfinite)
			if prop == "running" {
				if running, _ := value.(bool); running {
					p.Show()
					p.Start()
				} else {
					p.Stop()
					p.Hide()
				}
				return
			}
		case "textGrid":
			t := w.obj.(*fynewidget.TextGrid)
			switch prop {
			case "text":
				t.SetText(toText(value))
				return
			case "tabWidth":
				t.TabWidth = int(numArg([]any{value}, 0))
				t.Refresh()
				return
			case "showLineNumbers":
				t.ShowLineNumbers, _ = value.(bool)
				t.Refresh()
				return
			case "showWhitespace":
				t.ShowWhitespace, _ = value.(bool)
				t.Refresh()
				return
			}
		case "richText":
			if prop == "text" {
				w.obj.(*fynewidget.RichText).ParseMarkdown(toText(value))
				return
			}
		case "fileIcon":
			f := w.obj.(*fynewidget.FileIcon)
			switch prop {
			case "uri":
				uri, err := storage.ParseURI(toText(value))
				if err != nil {
					fail = err
					return
				}
				f.SetURI(uri)
				return
			case "selected":
				f.SetSelected(boolValue(value))
				return
			}
		case "tree":
			if prop == "rows" {
				w.treeRows = parseTreeRows(value)
				w.tree.Refresh()
				w.tree.OpenAllBranches()
				return
			}
		}
		fail = fmt.Errorf("widget.%s has no settable property %q", w.kind, prop)
	})
	if err != nil {
		return err
	}
	return fail
}

func (w *widgetHandle) get(c *risor3.Call, prop string) (any, error) {
	var out any
	var fail error
	err := guiWait(c.Context(), func() {
		switch w.kind {
		case "button":
			if prop == "text" {
				out = w.obj.(*fynewidget.Button).Text
				return
			}
		case "label":
			if prop == "text" {
				out = w.obj.(*fynewidget.Label).Text
				return
			}
		case "entry":
			if prop == "text" {
				out = w.obj.(*fynewidget.Entry).Text
				return
			}
		case "list":
			if prop == "items" {
				out = stringAny(w.items)
				return
			}
		case "gridWrap":
			if prop == "items" {
				out = stringAny(w.items)
				return
			}
		case "checkGroup":
			c := w.obj.(*fynewidget.CheckGroup)
			switch prop {
			case "selected":
				out = stringAny(c.Selected)
				return
			case "options":
				out = stringAny(c.Options)
				return
			}
		case "selectEntry":
			e := w.obj.(*fynewidget.SelectEntry)
			if prop == "text" {
				out = e.Text
				return
			}
			if prop == "placeholder" {
				out = e.PlaceHolder
				return
			}
		case "dateEntry":
			e := w.obj.(*fynewidget.DateEntry)
			if prop == "text" {
				out = e.Text
				return
			}
			if prop == "date" {
				if e.Date != nil {
					out = e.Date.Format("2006-01-02")
				} else {
					out = ""
				}
				return
			}
		case "progressInfinite":
			if prop == "running" {
				out = w.obj.(*fynewidget.ProgressBarInfinite).Running()
				return
			}
		case "textGrid":
			t := w.obj.(*fynewidget.TextGrid)
			switch prop {
			case "text":
				out = t.Text()
				return
			case "showLineNumbers":
				out = t.ShowLineNumbers
				return
			case "showWhitespace":
				out = t.ShowWhitespace
				return
			}
		case "richText":
			if prop == "text" {
				out = w.obj.(*fynewidget.RichText).String()
				return
			}
		case "fileIcon":
			if prop == "selected" {
				out = w.obj.(*fynewidget.FileIcon).Selected
				return
			}
		case "tree":
			if prop == "rows" {
				out = treeRowData(w.treeRows)
				return
			}
		}
		fail = fmt.Errorf("widget.%s has no readable property %q", w.kind, prop)
	})
	if err != nil {
		return nil, err
	}
	return out, fail
}

func (w *widgetHandle) on(c *risor3.Call, event, handler string) error {
	if _, ok := w.page.entryParams[handler]; !ok {
		return fmt.Errorf("widget.on: no such entry point %q", handler)
	}
	var fail error
	err := guiWait(c.Context(), func() {
		w.mu.Lock()
		w.handlers[event] = handler
		w.mu.Unlock()
		switch w.kind {
		case "button":
			b := w.obj.(*fynewidget.Button)
			if event != "tapped" {
				fail = fmt.Errorf("widget.button has no event %q", event)
				return
			}
			b.OnTapped = func() { w.emit("tapped", "", "") }
		case "entry":
			e := w.obj.(*fynewidget.Entry)
			switch event {
			case "changed":
				e.OnChanged = func(s string) { w.emit("changed", s, "") }
			case "submitted":
				e.OnSubmitted = func(s string) { w.emit("submitted", s, "") }
			default:
				fail = fmt.Errorf("widget.entry has no event %q", event)
			}
		case "list":
			l := w.obj.(*fynewidget.List)
			if event != "selected" {
				fail = fmt.Errorf("widget.list has no event %q", event)
				return
			}
			l.OnSelected = func(i fynewidget.ListItemID) {
				item := ""
				if i >= 0 && int(i) < len(w.items) {
					item = w.items[i]
				}
				w.emitSelected(int(i), item)
			}
		case "gridWrap":
			g := w.obj.(*fynewidget.GridWrap)
			if event != "selected" {
				fail = fmt.Errorf("widget.gridWrap has no event %q", event)
				return
			}
			g.OnSelected = func(i fynewidget.GridWrapItemID) {
				item := ""
				if i >= 0 && int(i) < len(w.items) {
					item = w.items[i]
				}
				w.emitSelected(int(i), item)
			}
		case "checkGroup":
			if event != "changed" {
				fail = fmt.Errorf("widget.checkGroup has no event %q", event)
				return
			}
			w.obj.(*fynewidget.CheckGroup).OnChanged = func(selected []string) {
				w.emit("changed", stringAny(selected), "")
			}
		case "selectEntry":
			e := w.obj.(*fynewidget.SelectEntry)
			switch event {
			case "changed":
				e.OnChanged = func(s string) { w.emit("changed", s, "") }
			case "submitted":
				e.OnSubmitted = func(s string) { w.emit("submitted", s, "") }
			default:
				fail = fmt.Errorf("widget.selectEntry has no event %q", event)
			}
		case "dateEntry":
			if event != "changed" {
				fail = fmt.Errorf("widget.dateEntry has no event %q", event)
				return
			}
			w.obj.(*fynewidget.DateEntry).OnChanged = func(d *time.Time) {
				v := ""
				if d != nil {
					v = d.Format("2006-01-02")
				}
				w.emit("changed", v, "")
			}
		case "calendar":
			if event != "selected" {
				fail = fmt.Errorf("widget.calendar has no event %q", event)
				return
			}
			w.obj.(*fynewidget.Calendar).OnChanged = func(d time.Time) {
				w.emit("selected", d.Format("2006-01-02"), "")
			}
		case "tree":
			t := w.obj.(*fynewidget.Tree)
			if event != "selected" {
				fail = fmt.Errorf("widget.tree has no event %q", event)
				return
			}
			t.OnSelected = func(uid fynewidget.TreeNodeID) {
				w.emitSelected(0, string(uid))
			}
		default:
			fail = fmt.Errorf("widget.%s has no events", w.kind)
		}
	})
	if err != nil {
		return err
	}
	return fail
}

func (w *widgetHandle) emit(event string, value any, item string) {
	w.mu.Lock()
	handler := w.handlers[event]
	w.mu.Unlock()
	if handler == "" {
		return
	}
	w.page.Call(handler, map[string]any{"id": w.id, "event": event, "value": value, "item": item})
}

func (w *widgetHandle) emitSelected(index int, item string) {
	w.mu.Lock()
	handler := w.handlers["selected"]
	w.mu.Unlock()
	if handler == "" {
		return
	}
	w.page.Call(handler, map[string]any{"id": w.id, "event": "selected", "index": index, "item": item})
}

// setNodeWidget mounts a bridge widget in a slot. It is the v3 counterpart of
// the classic node.SetContent; the slot's live component owns the child.
func (h *nodeHandle) setNodeWidget(c *risor3.Call, value any) (any, error) {
	w, ok := value.(*widgetHandle)
	if !ok {
		return nil, errors.New("setWidget: expected a Widget")
	}
	if w.page != h.page {
		return nil, errors.New("setWidget: widget belongs to another page")
	}
	var fail string
	if err := guiWait(c.Context(), func() {
		live, ok := h.page.view.Live(h.id)
		if !ok {
			fail = "no such node: " + h.id
			return
		}
		setter, ok := render.UnwrapLive(live).(interface{ SetContent(fyne.CanvasObject) })
		if !ok {
			fail = "not a content slot: " + h.id
			return
		}
		setter.SetContent(w.obj)
	}); err != nil {
		return nil, err
	}
	if fail != "" {
		return nil, errors.New(fail)
	}
	return h, nil
}

func boolValue(v any) bool {
	b, _ := v.(bool)
	return b
}

func stringAny(items []string) []any {
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return out
}

// treeRow is one node in the bridge tree. The parent is "" for a root row;
// ids are strings and sibling order follows the input rows.
type treeRow struct {
	ID     string
	Parent string
	Text   string
}

func parseTreeRows(value any) []treeRow {
	list, _ := value.([]any)
	out := make([]treeRow, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, treeRow{
			ID:     toText(m["id"]),
			Parent: toText(m["parent"]),
			Text:   toText(m["text"]),
		})
	}
	return out
}

func treeRowData(rows []treeRow) []any {
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{"id": r.ID, "parent": r.Parent, "text": r.Text})
	}
	return out
}

func treeIndex(rows []treeRow) (children map[string][]string, text map[string]string, branches map[string]bool) {
	children = map[string][]string{}
	text = map[string]string{}
	branches = map[string]bool{}
	for _, r := range rows {
		text[r.ID] = r.Text
		children[r.Parent] = append(children[r.Parent], r.ID)
	}
	for _, kids := range children {
		for _, id := range kids {
			branches[id] = len(children[id]) > 0
		}
	}
	branches[""] = len(children[""]) > 0
	if len(text) == 0 {
		branches[""] = false
	}
	return children, text, branches
}

func newBridgeTree(rows *[]treeRow) *fynewidget.Tree {
	return fynewidget.NewTree(
		func(uid fynewidget.TreeNodeID) []fynewidget.TreeNodeID {
			children, _, _ := treeIndex(*rows)
			kids := children[string(uid)]
			out := make([]fynewidget.TreeNodeID, len(kids))
			for i, k := range kids {
				out[i] = fynewidget.TreeNodeID(k)
			}
			return out
		},
		func(uid fynewidget.TreeNodeID) bool {
			_, _, branches := treeIndex(*rows)
			return branches[string(uid)]
		},
		func(bool) fyne.CanvasObject { return fynewidget.NewLabel("") },
		func(uid fynewidget.TreeNodeID, _ bool, obj fyne.CanvasObject) {
			_, text, _ := treeIndex(*rows)
			if s, ok := text[string(uid)]; ok {
				obj.(*fynewidget.Label).SetText(s)
			}
		},
	)
}

func (w *widgetHandle) addToolbarItem(c *risor3.Call, item fynewidget.ToolbarItem) (any, error) {
	if w.kind != "toolbar" {
		return nil, fmt.Errorf("widget.%s is not a toolbar", w.kind)
	}
	var fail error
	if err := guiWait(c.Context(), func() {
		tb := w.obj.(*fynewidget.Toolbar)
		tb.Items = append(tb.Items, item)
		tb.Refresh()
	}); err != nil {
		return nil, err
	}
	return w, fail
}

func (w *widgetHandle) addAction(c *risor3.Call, icon, handler string) (any, error) {
	if _, ok := w.page.entryParams[handler]; !ok {
		return nil, fmt.Errorf("widget.toolbar.addAction: no such entry point %q", handler)
	}
	return w.addToolbarItem(c, fynewidget.NewToolbarAction(render.IconResource(icon), func() {
		w.page.Call(handler, map[string]any{"id": w.id, "event": "clicked", "value": icon})
	}))
}

func toFloatSlice(v any) []float64 {
	list, _ := v.([]any)
	out := make([]float64, 0, len(list))
	for _, item := range list {
		switch n := item.(type) {
		case float64:
			out = append(out, n)
		case float32:
			out = append(out, float64(n))
		case int:
			out = append(out, float64(n))
		case int64:
			out = append(out, float64(n))
		}
	}
	return out
}

func toFloatMatrix(v any) [][]float64 {
	list, _ := v.([]any)
	out := make([][]float64, 0, len(list))
	for _, item := range list {
		out = append(out, toFloatSlice(item))
	}
	return out
}
