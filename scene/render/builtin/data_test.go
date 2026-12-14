package builtin

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

func dataDoc() *scene.Document {
	return &scene.Document{
		Title: "data",
		Root: &scene.Node{
			ID: "root", Type: "free",
			Props: map[string]any{"designW": 1200.0, "designH": 800.0, "scale": "none"},
			Children: []*scene.Node{
				{ID: "tbl", Type: "table", Place: scene.Place{X: 10, Y: 10, W: 560, H: 320},
					Props: map[string]any{"columns": []any{"A", "B"}}},
				{ID: "lg", Type: "log", Place: scene.Place{X: 10, Y: 340, W: 560, H: 240},
					Props: map[string]any{"text": "line1\nline2", "maxLines": 10.0}},
				{ID: "fm", Type: "form", Place: scene.Place{X: 600, Y: 10, W: 340, H: 240},
					Children: []*scene.Node{
						{ID: "f1", Type: "field", Props: map[string]any{"label": "Name", "help": "your name"},
							Children: []*scene.Node{{ID: "e1", Type: "entry"}}},
						{ID: "bare", Type: "button", Props: map[string]any{"text": "Bare"}},
					}},
				{ID: "lst", Type: "list", Place: scene.Place{X: 600, Y: 340, W: 260, H: 240},
					Props: map[string]any{"items": []any{"alpha", "beta"}}},
			},
		},
	}
}

func TestTableRowModel(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	v := render.NewView(dataDoc(), render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 700))

	l, ok := v.Live("tbl")
	if !ok {
		t.Fatal("no live for tbl")
	}
	rm, ok := render.RowModelOf(l)
	if !ok {
		t.Fatal("table live does not expose RowModel through the hint wrapper")
	}
	rm.SetRows([][]string{{"1", "one"}, {"2", "two"}, {"3", "three"}})
	if !rm.SetCell(0, 1, "uno") {
		t.Fatal("SetCell(0,1) out of range")
	}
	if rm.SetCell(9, 0, "x") {
		t.Fatal("SetCell(9,0) should be out of range")
	}
	tl := render.UnwrapLive(l).(*tableLive)
	if len(tl.rows) != 3 || tl.rows[0][1] != "uno" {
		t.Fatalf("rows = %v", tl.rows)
	}
	if td := tl.page(0, 2); td.RowCount() != 2 || td.Get(0, 0) != "1" {
		t.Fatalf("page(0,2) = %d rows, first cell %q", td.RowCount(), td.Get(0, 0))
	}
	if td := tl.page(2, 2); td.RowCount() != 1 || td.Get(1, 0) != "three" {
		t.Fatalf("page(2,2) = %d rows", td.RowCount())
	}
}

func TestLogAppender(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	v := render.NewView(dataDoc(), render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()

	l, ok := v.Live("lg")
	if !ok {
		t.Fatal("no live for lg")
	}
	al, ok := render.AppenderOf(l)
	if !ok {
		t.Fatal("log live does not expose Appender")
	}
	if ll := render.UnwrapLive(l).(*logLive); len(ll.lines) != 2 {
		t.Fatalf("initial lines = %v", ll.lines)
	}
	al.AppendText("line3")
	al.AppendText("line4\nline5")
	ll := render.UnwrapLive(l).(*logLive)
	if len(ll.lines) != 5 || ll.lines[4] != "line5" {
		t.Fatalf("lines = %v", ll.lines)
	}
	// maxLines cap from props (10): append 10 more, keep the newest 10.
	for i := 0; i < 10; i++ {
		al.AppendText("x")
	}
	if len(ll.lines) != 10 || ll.lines[0] != "x" || ll.lines[9] != "x" {
		t.Fatalf("cap: lines = %v", ll.lines)
	}
}

// A log line has to be selectable, or the text can only be read off the screen.
// The report of a failed container run is the case that matters: the reader
// needs the error line, not a transcription.
//
// What is tested here is the path a real mouse takes, not the widget's methods.
// The driver hit-tests the canvas and gives the press, the drag, the right
// click and the shortcut to the deepest object at that point, so a row inside a
// virtual list only copies if that object is reachable with the pointer.
// Calling the handlers directly - which is what a first version of this test
// did - proved the affordance existed and nothing more, and the component still
// did not work where it mattered.
func TestLogLinesAreCopyable(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	doc := &scene.Document{
		Title: "log copy",
		Root: &scene.Node{
			ID: "root", Type: "free",
			Props: map[string]any{"designW": 800.0, "designH": 400.0, "scale": "none"},
			Children: []*scene.Node{{
				ID: "lg", Type: "log",
				Place: scene.Place{X: 10, Y: 10, W: 600, H: 200},
				Props: map[string]any{"text": "the quick brown fox\nFit failed: singular matrix"},
			}},
		},
	}
	v := render.NewView(doc, render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()
	w.Resize(fyne.NewSize(700, 300))

	obj, ok := v.LiveObject("lg")
	if !ok {
		t.Fatal("no live object lg")
	}
	list := logList(t, obj)
	const line = "the quick brown fox"

	rows := logRows(list)
	if len(rows) < 2 {
		t.Fatalf("the log built %d rows, want at least 2", len(rows))
	}
	for i, r := range rows {
		if !r.Selectable {
			t.Errorf("log row %d is not selectable: its text cannot be selected or copied", i)
		}
	}

	// Click and drag across the start of a line.
	first := rows[0]
	point := logPoint(first, 3)
	target := logDeepest(w, point, func(o fyne.CanvasObject) bool {
		_, isMouseable := o.(desktop.Mouseable)
		return isMouseable
	})
	if target == nil {
		t.Fatalf("nothing under the mouse at %v answers a press, so a log line cannot be selected", point)
	}
	logPressDragRelease(target, point, 90)
	if got := first.SelectedText(); got == "" || !strings.HasPrefix(line, got) {
		t.Errorf("dragging over a line selected %q, want the start of %q", got, line)
	}

	// Double tap picks out the word under the pointer.
	word := logPoint(first, 40)
	target = logDeepest(w, word, func(o fyne.CanvasObject) bool {
		_, isDouble := o.(fyne.DoubleTappable)
		return isDouble
	})
	if target == nil {
		t.Fatalf("nothing under the mouse at %v answers a double tap", word)
	}
	logDoubleTap(target, word)
	if got := first.SelectedText(); got == "" || strings.Contains(got, " ") || !strings.Contains(line, got) {
		t.Errorf("double tap selected %q, want one word out of %q", got, line)
	}

	// One more click on that line takes the whole line.
	logPress(target, word)
	if got := first.SelectedText(); got != line {
		t.Errorf("triple tap selected %q, want the whole line", got)
	}

	// Ctrl+C, the way the driver sends it: to whatever the canvas has focused.
	focused, okc := w.Canvas().Focused().(fyne.Shortcutable)
	if !okc {
		t.Fatalf("after selecting, the focused object is %v: Ctrl+C reaches nothing", w.Canvas().Focused())
	}
	focused.TypedShortcut(&fyne.ShortcutCopy{})
	if got := a.Clipboard().Content(); got != line {
		t.Errorf("Ctrl+C put %q on the clipboard, want %q", got, line)
	}

	// Right-click offers the same thing as a menu, on any line.
	second := logPoint(rows[1], 5)
	target = logDeepest(w, second, func(o fyne.CanvasObject) bool {
		_, isSecondary := o.(fyne.SecondaryTappable)
		return isSecondary
	})
	if target == nil {
		t.Fatalf("nothing under the mouse at %v opens a menu", second)
	}
	before := len(w.Canvas().Overlays().List())
	logSecondary(target, second)
	menus := 0
	for _, o := range w.Canvas().Overlays().List()[before:] {
		if containsMenu(o) {
			menus++
		}
	}
	if menus == 0 {
		t.Error("right-click on a log line opens no menu")
	}
}

// logRows returns the labels a virtual list has built for its rows.
func logRows(list *widget.List) []*widget.Label {
	var out []*widget.Label
	logWalk(list, func(o fyne.CanvasObject) {
		if l, isLabel := o.(*widget.Label); isLabel {
			out = append(out, l)
		}
	})
	return out
}

// logWalk visits every object the painter would draw, in tree order.
func logWalk(obj fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	visit(obj)
	if c, isCont := obj.(*fyne.Container); isCont {
		for _, ch := range c.Objects {
			logWalk(ch, visit)
		}
		return
	}
	if wid, isWidget := obj.(fyne.Widget); isWidget {
		if r := test.WidgetRenderer(wid); r != nil {
			for _, ch := range r.Objects() {
				logWalk(ch, visit)
			}
		}
	}
}

// logPoint is where the mouse sits x pixels into a row of text.
func logPoint(row *widget.Label, x float32) fyne.Position {
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(row)
	return abs.Add(fyne.NewPos(x, row.Size().Height/2))
}

// logDeepest returns the innermost object covering the point that matches, which
// is the object a driver would hand the event: the deepest hit wins.
func logDeepest(w fyne.Window, abs fyne.Position, match func(fyne.CanvasObject) bool) fyne.CanvasObject {
	var chain []fyne.CanvasObject
	drv := fyne.CurrentApp().Driver()
	var rec func(fyne.CanvasObject)
	rec = func(o fyne.CanvasObject) {
		pos := drv.AbsolutePositionForObject(o)
		size := o.Size()
		if abs.X < pos.X || abs.X > pos.X+size.Width || abs.Y < pos.Y || abs.Y > pos.Y+size.Height {
			return
		}
		chain = append(chain, o)
		if c, isCont := o.(*fyne.Container); isCont {
			for _, ch := range c.Objects {
				rec(ch)
			}
			return
		}
		if wid, isWidget := o.(fyne.Widget); isWidget {
			if r := test.WidgetRenderer(wid); r != nil {
				for _, ch := range r.Objects() {
					rec(ch)
				}
			}
		}
	}
	rec(w.Content())
	for i := len(chain) - 1; i >= 0; i-- {
		if match(chain[i]) {
			return chain[i]
		}
	}
	return nil
}

// logPressDragRelease presses at abs, drags dx to the right, and releases. The
// driver gives an object the pointer in its own coordinates. It returns the text
// the object has selected afterwards.
func logPressDragRelease(obj fyne.CanvasObject, abs fyne.Position, dx float32) string {
	rel := abs.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(obj))
	down := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	down.Position, down.AbsolutePosition = rel, abs
	obj.(desktop.Mouseable).MouseDown(down)

	if drag, isDrag := obj.(fyne.Draggable); isDrag {
		ev := &fyne.DragEvent{Dragged: fyne.NewDelta(dx, 0)}
		ev.Position = rel.Add(fyne.NewPos(dx, 0))
		ev.AbsolutePosition = abs.Add(fyne.NewPos(dx, 0))
		drag.Dragged(ev)
		drag.DragEnd()
	}

	up := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	up.Position, up.AbsolutePosition = rel.Add(fyne.NewPos(dx, 0)), abs.Add(fyne.NewPos(dx, 0))
	obj.(desktop.Mouseable).MouseUp(up)

	if sel, isSel := obj.(interface{ SelectedText() string }); isSel {
		return sel.SelectedText()
	}
	return ""
}

// logDoubleTap is two clicks fast enough to be one gesture: the driver sends a
// DoubleTapped and then the Tapped that follows it.
func logDoubleTap(obj fyne.CanvasObject, abs fyne.Position) {
	rel := abs.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(obj))
	ev := &fyne.PointEvent{Position: rel, AbsolutePosition: abs}
	obj.(fyne.DoubleTappable).DoubleTapped(ev)
	obj.(fyne.Tappable).Tapped(ev)
}

// logPress is the third click of a triple tap.
func logPress(obj fyne.CanvasObject, abs fyne.Position) {
	rel := abs.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(obj))
	ev := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	ev.Position, ev.AbsolutePosition = rel, abs
	obj.(desktop.Mouseable).MouseDown(ev)
	obj.(desktop.Mouseable).MouseUp(ev)
}

// logSecondary is the right click.
func logSecondary(obj fyne.CanvasObject, abs fyne.Position) {
	rel := abs.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(obj))
	obj.(fyne.SecondaryTappable).TappedSecondary(&fyne.PointEvent{Position: rel, AbsolutePosition: abs})
}

// A log's lines are selectable one at a time, and the list answers the pointer
// only where a line is: below the last line, in the gaps between them and on the
// padding there is nothing to grab. A reader who wants the whole report - every
// line of a container's output - therefore has nothing to do at all. The box the
// log is mounted as takes those clicks and offers the buffer whole.
func TestLogCopyAllMenu(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	const all = "the quick brown fox\nFit failed: singular matrix\nobservations dropped 11"
	doc := &scene.Document{
		Title: "log copy all",
		Root: &scene.Node{
			ID: "root", Type: "free",
			Props: map[string]any{"designW": 800.0, "designH": 400.0, "scale": "none"},
			Children: []*scene.Node{{
				ID: "lg", Type: "log",
				Place: scene.Place{X: 10, Y: 10, W: 600, H: 300},
				Props: map[string]any{"text": all},
			}},
		},
	}
	v := render.NewView(doc, render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()
	w.Resize(fyne.NewSize(700, 400))

	obj, ok := v.LiveObject("lg")
	if !ok {
		t.Fatal("no live object lg")
	}
	box, okb := obj.(*logBox)
	if !okb {
		t.Fatalf("lg is mounted as %T, want the log's box", obj)
	}
	list := logList(t, obj) // the lines still live in the list inside the box

	// The list may claim only the lines it paints. fyne's list is a
	// fyne.Focusable and answers the driver's hit test everywhere it covers,
	// so a full-height list would eat every click in the empty part of the
	// log before the box ever saw one - which is what it did.
	if list.Size().Height >= box.Size().Height {
		t.Fatalf("the list spans the box (list %v in box %v): the box has no space of its own",
			list.Size(), box.Size())
	}
	pick := logDeepest(w, logAbs(box).Add(fyne.NewPos(40, box.Size().Height-20)),
		func(o fyne.CanvasObject) bool {
			// the exact set the glfw driver's hit test stops at, so this says
			// what a real click reaches, not what one of our methods could do
			switch o.(type) {
			case fyne.Tappable, fyne.SecondaryTappable, fyne.DoubleTappable, fyne.Focusable, desktop.Mouseable:
				return true
			}
			return false
		})
	if pick != fyne.CanvasObject(box) {
		t.Errorf("a press in the space below the lines reaches %T, want the box that offers the menu", pick)
	}

	// Right click in the empty part of the box: inside the widget, on no line.
	empty := logAbs(box).Add(fyne.NewPos(40, box.Size().Height-20))
	target := logDeepest(w, empty, func(o fyne.CanvasObject) bool {
		_, isSecondary := o.(fyne.SecondaryTappable)
		return isSecondary
	})
	if target != fyne.CanvasObject(box) {
		t.Fatalf("a right click below a log's lines reaches %T, want the box that covers them", target)
	}
	logSecondary(target, empty)
	if got := menuTexts(w); !slices.Equal(got, []string{"Copy all"}) {
		t.Errorf("the menu over empty space offers %v, want Copy all", got)
	}
	tapMenuText(t, w, "Copy all")
	if got := a.Clipboard().Content(); got != all {
		t.Errorf("Copy all put %q on the clipboard, want the whole report %q", got, all)
	}

	// And once a line is selected, the same menu carries that selection too, so
	// the click does not have to land in exactly the right place to be useful.
	first := logRows(list)[0]
	point := logPoint(first, 3)
	selTarget := logDeepest(w, point, func(o fyne.CanvasObject) bool {
		_, isMouseable := o.(desktop.Mouseable)
		return isMouseable
	})
	if selTarget == nil {
		t.Fatal("nothing under the mouse on the first line answers a press")
	}
	selText := logPressDragRelease(selTarget, point, 60)
	if selText == "" {
		t.Fatal("dragging over the first line selected nothing")
	}
	logSecondary(target, empty)
	want := []string{"Copy", "Copy all"}
	if got := menuTexts(w); !slices.Equal(got, want) {
		t.Errorf("the menu with a selection offers %v, want %v", got, want)
	}
	a.Clipboard().SetContent("")
	tapMenuText(t, w, "Copy")
	if got := a.Clipboard().Content(); got != selText {
		t.Errorf("Copy put %q on the clipboard, want the selection %q", got, selText)
	}
}

// logAbs asks the driver where an object really sits: the test hit-tests the way
// a driver does, by absolute position.
func logAbs(obj fyne.CanvasObject) fyne.Position {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(obj)
}

// The copy test needs the list, which sits inside the box the log is mounted as.
func logList(t *testing.T, obj fyne.CanvasObject) *widget.List {
	t.Helper()
	var list *widget.List
	logWalk(obj, func(o fyne.CanvasObject) {
		if l, isList := o.(*widget.List); isList && list == nil {
			list = l
		}
	})
	if list == nil {
		t.Fatalf("a log mounted as %T contains no list", obj)
	}
	return list
}

// menuTexts returns the labels of the popup menu the canvas is showing. A menu
// item draws its label as plain canvas text, which is what makes the wording
// checkable from outside fyne.
func menuTexts(w fyne.Window) []string {
	var out []string
	for _, overlay := range w.Canvas().Overlays().List() {
		logWalk(overlay, func(o fyne.CanvasObject) {
			if txt, isText := o.(*canvas.Text); isText {
				out = append(out, txt.Text)
			}
		})
	}
	return out
}

// tapMenuText clicks the menu item with that label, the way the pointer would.
func tapMenuText(t *testing.T, w fyne.Window, label string) {
	t.Helper()
	for _, overlay := range w.Canvas().Overlays().List() {
		var hit *canvas.Text
		logWalk(overlay, func(o fyne.CanvasObject) {
			if txt, isText := o.(*canvas.Text); isText && hit == nil && txt.Text == label {
				hit = txt
			}
		})
		if hit == nil {
			continue
		}
		at := logAbs(hit).Add(fyne.NewPos(4, hit.Size().Height/2))
		test.TapCanvas(w.Canvas(), at)
		return
	}
	t.Fatalf("no menu item labelled %q (menu shows %v)", label, menuTexts(w))
}

// containsMenu reports whether obj is a popup menu or holds one. The popup is a
// *widget.PopUpMenu (which embeds, rather than is, *widget.Menu) wrapped in an
// internal overlay container that cannot be named from outside fyne.
func containsMenu(obj fyne.CanvasObject) bool {
	if _, isMenu := obj.(*widget.Menu); isMenu {
		return true
	}
	if _, isMenu := obj.(*widget.PopUpMenu); isMenu {
		return true
	}
	if c, isCont := obj.(*fyne.Container); isCont {
		for _, ch := range c.Objects {
			if containsMenu(ch) {
				return true
			}
		}
		return false
	}
	if w, isWidget := obj.(fyne.Widget); isWidget {
		if r := test.WidgetRenderer(w); r != nil {
			for _, ch := range r.Objects() {
				if containsMenu(ch) {
					return true
				}
			}
		}
	}
	return false
}

func TestFormFieldItems(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	v := render.NewView(dataDoc(), render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()

	l, ok := v.Live("fm")
	if !ok {
		t.Fatal("no live for fm")
	}
	fl := render.UnwrapLive(l).(*formLive)
	if len(fl.form.Items) != 2 {
		t.Fatalf("form items = %d", len(fl.form.Items))
	}
	it := fl.form.Items[0]
	if it.Text != "Name" || it.HintText != "your name" || it.Widget == nil {
		t.Fatalf("field item = %+v", it)
	}
	fw, ok := it.Widget.(fyne.Widget)
	if !ok || fw == nil {
		t.Fatalf("field widget is %T, want a wrapped entry", it.Widget)
	}
	// The bare button becomes an unlabeled row, not a broken page.
	if fl.form.Items[1].Text != "" {
		t.Fatalf("bare child item = %+v", fl.form.Items[1])
	}

	// The field's input sits in the enclosing form only.
	fld := render.UnwrapLive(mustLive(t, v, "f1")).(*fieldLive)
	if len(fld.form.Items) != 0 {
		t.Fatalf("attached field's own form has %d items", len(fld.form.Items))
	}
}

func mustLive(t *testing.T, v *render.View, id string) render.Live {
	t.Helper()
	l, ok := v.Live(id)
	if !ok {
		t.Fatalf("no live %s", id)
	}
	return l
}

// formTexts returns every text shown in a form: labels (rich text) and
// hint lines (canvas text).
func formTexts(f *widget.Form) []string {
	var out []string
	for _, o := range treeObjects(f) {
		switch x := o.(type) {
		case *widget.RichText:
			out = append(out, x.String())
		case *canvas.Text:
			if x.Visible() {
				out = append(out, x.Text)
			}
		}
	}
	return out
}

// Runtime label/help changes of a field reach the enclosing form's rendered
// rows (#64.3: fieldLive.Update only re-synced its own, undisplayed form).
func TestFormFieldRuntimeLabelAndHelp(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	v := render.NewView(dataDoc(), render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 700))
	fl := render.UnwrapLive(mustLive(t, v, "fm")).(*formLive)

	if !v.RuntimeSet("f1", "label", "Full name") {
		t.Fatal("RuntimeSet(label) failed")
	}
	if fl.form.Items[0].Text != "Full name" {
		t.Fatalf("form item label = %q", fl.form.Items[0].Text)
	}
	if !slices.Contains(formTexts(fl.form), "Full name") {
		t.Fatalf("rendered form texts %q lack the new label", formTexts(fl.form))
	}

	v.RuntimeSet("f1", "help", "first and last")
	if got := formTexts(fl.form); !slices.Contains(got, "first and last") || slices.Contains(got, "your name") {
		t.Fatalf("rendered form texts %q, want the new help only", got)
	}

	// A hint added to a row that had none shows too.
	doc := dataDoc()
	doc.Root.Children[2].Children[0].Props["help"] = ""
	v2 := render.NewView(doc, render.Options{Registry: NewRegistry()})
	w2 := test.NewWindow(v2)
	defer w2.Close()
	v2.RuntimeSet("f1", "help", "now with help")
	fl2 := render.UnwrapLive(mustLive(t, v2, "fm")).(*formLive)
	if got := formTexts(fl2.form); !slices.Contains(got, "now with help") {
		t.Fatalf("rendered form texts %q lack the added help", got)
	}
}

// Log: maxLines changes apply at runtime, the spec minimum (10) holds, and a
// trailing newline does not add a blank line (#64.4).
func TestLogMaxLinesAndTrailingNewline(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	v := render.NewView(dataDoc(), render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()
	ll := render.UnwrapLive(mustLive(t, v, "lg")).(*logLive)

	ll.AppendText("x\n")
	if len(ll.lines) != 3 || ll.lines[2] != "x" {
		t.Fatalf("Append(\"x\\n\") lines = %q", ll.lines)
	}
	ll.AppendText("y\nz\n")
	if len(ll.lines) != 5 || ll.lines[4] != "z" {
		t.Fatalf("Append(\"y\\nz\\n\") lines = %q", ll.lines)
	}

	// Raise the cap to 20 at runtime: 15 more lines are all kept.
	v.RuntimeSet("lg", "maxLines", 20.0)
	for i := 0; i < 15; i++ {
		ll.AppendText("n")
	}
	if len(ll.lines) != 20 {
		t.Fatalf("after maxLines=20: %d lines, want 20", len(ll.lines))
	}
	// Lowering it below the spec minimum clamps to 10 and trims now.
	v.RuntimeSet("lg", "maxLines", 3.0)
	if len(ll.lines) != 10 {
		t.Fatalf("after maxLines=3: %d lines, want 10 (spec minimum)", len(ll.lines))
	}
	// Initial text: a trailing newline does not add a blank line either.
	v.RuntimeSet("lg", "text", "a\nb\n")
	if len(ll.lines) != 2 || ll.lines[1] != "b" {
		t.Fatalf("text lines = %q", ll.lines)
	}
}

func TestListSelects(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	v := render.NewView(dataDoc(), render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 700))

	var got map[string]any
	v.On("lst", "selected", func(ev map[string]any) { got = ev })
	obj, ok := v.LiveObject("lst")
	if !ok {
		t.Fatal("no live list")
	}
	obj.(*widget.List).Select(1)
	if got == nil || got["item"] != "beta" {
		t.Fatalf("selected event = %#v, want beta", got)
	}
}
