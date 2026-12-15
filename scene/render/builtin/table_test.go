package builtin

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/widget/tablewidget"
	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

type tableFixture struct {
	t    *testing.T
	v    *render.View
	w    fyne.Window
	tl   *tableLive
	taps []map[string]any
}

func newTableFixture(t *testing.T) *tableFixture {
	return newTableFixtureDoc(t, dataDoc())
}

func newTableFixtureDoc(t *testing.T, doc *scene.Document) *tableFixture {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	v := render.NewView(doc, render.Options{Registry: NewRegistry()})
	w := test.NewWindow(v)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1000, 700))
	l, _ := v.Live("tbl")
	f := &tableFixture{t: t, v: v, w: w, tl: render.UnwrapLive(l).(*tableLive)}
	v.On("tbl", "cellTapped", func(evt map[string]any) { f.taps = append(f.taps, evt) })
	return f
}

// rows returns n rows {"v<i>", "w<i>"}.
func rows(n int) [][]string {
	out := make([][]string, n)
	for i := range out {
		out[i] = []string{fmt.Sprintf("v%d", i), fmt.Sprintf("w%d", i)}
	}
	return out
}

func (f *tableFixture) objects() []fyne.CanvasObject { return treeObjects(f.tl.tw.Instance) }

// treeObjects walks an object tree through widget renderers
// (test.LaidOutObjects does not reach widget.Table's cells).
func treeObjects(root fyne.CanvasObject) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		out = append(out, o)
		switch x := o.(type) {
		case *fyne.Container:
			for _, c := range x.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(x).Objects() {
				walk(c)
			}
		}
	}
	walk(root)
	return out
}

func (f *tableFixture) button(icon fyne.Resource) *widget.Button {
	f.t.Helper()
	for _, o := range f.objects() {
		if b, ok := o.(*widget.Button); ok && b.Icon != nil && b.Icon.Name() == icon.Name() {
			return b
		}
	}
	f.t.Fatalf("no button with icon %s", icon.Name())
	return nil
}

// tapCell taps the visible cell at displayed (row, col).
func (f *tableFixture) tapCell(row, col int) map[string]any {
	f.t.Helper()
	for _, o := range f.objects() {
		if c, ok := o.(*tablewidget.TableCell); ok && c.Visible() && c.Id.Row == row && c.Id.Col == col {
			before := len(f.taps)
			test.Tap(c)
			if len(f.taps) != before+1 {
				f.t.Fatalf("tap emitted %d events", len(f.taps)-before)
			}
			return f.taps[len(f.taps)-1]
		}
	}
	f.t.Fatalf("no visible cell (%d,%d)", row, col)
	return nil
}

// tapButton taps the first visible button cell displaying text.
func (f *tableFixture) tapButton(text string) map[string]any {
	f.t.Helper()
	for _, o := range f.objects() {
		if b, ok := o.(*widget.Button); ok && b.Visible() && b.Text == text {
			before := len(f.taps)
			test.Tap(b)
			if len(f.taps) != before+1 {
				f.t.Fatalf("button %q tap emitted %d events", text, len(f.taps)-before)
			}
			return f.taps[len(f.taps)-1]
		}
	}
	f.t.Fatalf("no visible button %q", text)
	return nil
}

// Shrinking the rows while a later page is shown must not panic (#64.1:
// slice bounds out of range [10:3]) and lands on the last valid page.
func TestTableRowsShrinkOnLaterPage(t *testing.T) {
	f := newTableFixture(t)
	f.tl.SetRows(rows(25))
	test.Tap(f.button(theme.NavigateNextIcon()))
	test.Tap(f.button(theme.NavigateNextIcon()))
	if f.tl.tw.Offset != 20 {
		t.Fatalf("offset after two next = %d, want 20", f.tl.tw.Offset)
	}
	f.tl.SetRows(rows(3)) // panicked
	if f.tl.tw.Offset != 0 {
		t.Fatalf("offset after shrink = %d, want 0", f.tl.tw.Offset)
	}
	if got := f.tapCell(2, 0); got["text"] != "v2" {
		t.Fatalf("tap after shrink = %v", got)
	}
	// An out-of-range offset is clamped by page() itself as well.
	if td := f.tl.page(10, 10); td.RowCount() != 0 {
		t.Fatalf("page(10,10) over 3 rows = %d rows", td.RowCount())
	}
}

// cellTapped reports the displayed text and the absolute dataRow on later
// pages, after filtering and after sorting (#64.2).
func TestTableCellTappedTextAndDataRow(t *testing.T) {
	f := newTableFixture(t)
	f.tl.SetRows(rows(25))

	got := f.tapCell(0, 1)
	if got["text"] != "w0" || got["dataRow"] != 0 || got["row"] != 0 || got["column"] != "B" {
		t.Fatalf("page 1 tap = %v", got)
	}

	test.Tap(f.button(theme.NavigateNextIcon()))
	got = f.tapCell(0, 0)
	if got["text"] != "v10" || got["dataRow"] != 10 {
		t.Fatalf("page 2 tap = %v, want text v10 dataRow 10", got)
	}

	// Filter page 2 down to v15 only: displayed row 0 is source row 15.
	var filter *widget.Entry
	for _, o := range f.objects() {
		if e, ok := o.(*widget.Entry); ok && e.PlaceHolder == "Filter in page" {
			filter = e
		}
	}
	if filter == nil {
		t.Fatal("no filter entry")
	}
	test.Type(filter, "v15")
	got = f.tapCell(0, 1)
	if got["text"] != "w15" || got["dataRow"] != 15 {
		t.Fatalf("filtered tap = %v, want text w15 dataRow 15", got)
	}
	filter.SetText("")

	// Sort page 2 descending by A (tap the header twice: asc, then desc):
	// displayed row 0 is v19.
	var header *tablewidget.Header
	for _, o := range f.objects() {
		if h, ok := o.(*tablewidget.Header); ok && h.Visible() {
			header = h
			break
		}
	}
	if header == nil {
		t.Fatal("no header")
	}
	test.Tap(header)
	test.Tap(header)
	got = f.tapCell(0, 0)
	want := f.tl.rows[got["dataRow"].(int)][0]
	if got["text"] != want {
		t.Fatalf("sorted tap = %v, but rows[dataRow][0] = %q", got, want)
	}
	if got["text"] != "v19" || got["dataRow"] != 19 {
		t.Fatalf("sorted tap = %v, want text v19 dataRow 19", got)
	}
	// dataRow addresses SetCell correctly.
	if !f.tl.SetCell(got["dataRow"].(int), 1, "edited") || f.tl.rows[got["dataRow"].(int)][1] != "edited" {
		t.Fatal("SetCell(dataRow) did not edit the tapped row")
	}
}

// Changing title or pageSize at runtime updates in place: the rows fed with
// SetRows survive and the new values apply (#63.2).
func TestTableTitlePageSizeKeepRows(t *testing.T) {
	f := newTableFixture(t)
	f.tl.SetRows(rows(5))
	if !f.v.RuntimeSet("tbl", "title", "New") {
		t.Fatal("RuntimeSet(title) failed")
	}
	if !f.v.RuntimeSet("tbl", "pageSize", 2.0) {
		t.Fatal("RuntimeSet(pageSize) failed")
	}
	l, _ := f.v.Live("tbl")
	tl := render.UnwrapLive(l).(*tableLive)
	if len(tl.rows) != 5 {
		t.Fatalf("rows after title/pageSize change = %d, want 5", len(tl.rows))
	}
	if tl.tw.Title != "New" {
		t.Fatalf("title = %q", tl.tw.Title)
	}
	if tl.tw.Limit != 2 {
		t.Fatalf("page size = %d, want 2", tl.tw.Limit)
	}
}

// Rows shorter than the column set keep later cells in their own row.
func TestTableShortRowsStayAligned(t *testing.T) {
	f := newTableFixture(t)
	f.tl.SetRows([][]string{{"a", "b"}, {"c"}, {"d", "e"}})
	td := f.tl.page(0, 10)
	if td.RowCount() != 3 || td.Get(1, 1) != "" || td.Get(1, 2) != "e" {
		t.Fatalf("column B = %q %q %q", td.Get(1, 0), td.Get(1, 1), td.Get(1, 2))
	}
}

// columnWidths sets real column widths on the underlying table.
func TestTableColumnWidthsProp(t *testing.T) {
	doc := dataDoc()
	doc.Root.Children[0].Props["columnWidths"] = []any{"70", "200"}
	f := newTableFixtureDoc(t, doc)
	f.tl.SetRows(rows(3))
	ft := f.tl.tw.GetFlexTable()
	if w := ft.ColumnWidth(0); w != 70 {
		t.Errorf("column 0 width = %v, want 70", w)
	}
	if w := ft.ColumnWidth(1); w != 200 {
		t.Errorf("column 1 width = %v, want 200", w)
	}
}

// buttonColumns renders those columns as real buttons whose taps emit the
// same cellTapped event (column/text/dataRow) a text-cell tap would —
// across paging and filtering — while "-" cells are disabled.
func TestTableButtonColumns(t *testing.T) {
	doc := dataDoc()
	doc.Root.Children[0].Props["buttonColumns"] = []any{"B"}
	f := newTableFixtureDoc(t, doc)
	f.tl.SetRows(rows(25))

	got := f.tapButton("w0")
	if got["column"] != "B" || got["text"] != "w0" || got["dataRow"] != 0 {
		t.Fatalf("button tap = %v", got)
	}

	// Column A stays text: its cells are labels, not buttons.
	for _, o := range f.objects() {
		if b, ok := o.(*widget.Button); ok && b.Visible() && b.Text == "v0" {
			t.Fatal("column A rendered as a button")
		}
	}

	test.Tap(f.button(theme.NavigateNextIcon()))
	if got = f.tapButton("w10"); got["dataRow"] != 10 {
		t.Fatalf("page 2 button tap = %v, want dataRow 10", got)
	}

	// Filtering re-binds the buttons: displayed row 0 is source row 15.
	var filter *widget.Entry
	for _, o := range f.objects() {
		if e, ok := o.(*widget.Entry); ok && e.PlaceHolder == "Filter in page" {
			filter = e
		}
	}
	if filter == nil {
		t.Fatal("no filter entry")
	}
	test.Type(filter, "v15")
	if got = f.tapButton("w15"); got["dataRow"] != 15 || got["text"] != "w15" {
		t.Fatalf("filtered button tap = %v, want dataRow 15 text w15", got)
	}

	// "-" means the action does not apply: the button shows it disabled.
	filter.SetText("")
	f.tl.SetRows([][]string{{"a", "-"}})
	for _, o := range f.objects() {
		if b, ok := o.(*widget.Button); ok && b.Visible() && b.Text == "-" {
			if !b.Disabled() {
				t.Error(`"-" button is enabled, want disabled`)
			}
			return
		}
	}
	t.Fatal(`no visible "-" button`)
}

// A windowed table (render.RowWindow): Count names the total, the built-in
// pager counts pages against it, and a page whose rows were not fed stays
// empty and asks for its window (needRows) until it arrives.
func TestTableWindowedRows(t *testing.T) {
	f := newTableFixture(t) // pageSize 10, the spec default
	var asks []map[string]any
	f.v.On("tbl", "needRows", func(evt map[string]any) { asks = append(asks, evt) })
	// Search answered "5322 results" but page 1 has not been fed: the
	// count already reads 5322 (not 0, not 150) and the table asks.
	f.tl.SetRowsWindow(nil, 0, 5322)
	if got := f.tl.rowCount(); got != 5322 {
		t.Fatalf("rowCount = %d, want 5322", got)
	}
	var countLabel *widget.Label
	for _, o := range f.objects() {
		if l, ok := o.(*widget.Label); ok && l.Text == "5322" {
			countLabel = l
		}
	}
	if countLabel == nil {
		t.Fatal("no Count label showing the total 5322")
	}
	if len(asks) != 1 || asks[0]["offset"] != 0 {
		t.Fatalf("asks = %v, want one needRows for offset 0", asks)
	}

	// Feed page 1: rows 0..9 at offset 0. No further asks.
	f.tl.SetRowsWindow(rows(10), 0, 5322)
	if len(asks) != 1 {
		t.Fatalf("asks = %v, want still one", asks)
	}
	if got := f.tapCell(0, 0); got["text"] != "v0" || got["dataRow"] != 0 {
		t.Fatalf("first cell on page 1 = %v", got)
	}

	// The built-in Next moves to offset 10, which was not fed: the page
	// shows empty and asks for exactly that window, naming its page.
	test.Tap(f.button(theme.NavigateNextIcon()))
	if len(asks) != 2 {
		t.Fatalf("asks = %v, want a second needRows for offset 10", asks)
	}
	want := map[string]any{"offset": 10, "limit": 10, "page": 2}
	for k, v := range want {
		if asks[1][k] != v {
			t.Errorf("needRows[%s] = %v, want %v (all: %v)", k, asks[1][k], v, asks[1])
		}
	}

	// The script answers with the window; taps keep reporting absolute
	// row indices, so the script maps dataRow-window offset itself.
	p2 := make([][]string, 10)
	for i := range p2 {
		p2[i] = []string{fmt.Sprintf("v%d", 10+i), fmt.Sprintf("w%d", 10+i)}
	}
	f.tl.SetRowsWindow(p2, 10, 5322)
	if got := f.tapCell(0, 0); got["text"] != "v10" || got["dataRow"] != 10 {
		t.Fatalf("first cell on page 2 = %v, want v10 / absolute dataRow 10", got)
	}

	// Back to page 1 is a gap again (the window moved): ask, then answer.
	test.Tap(f.button(theme.NavigateBackIcon()))
	if len(asks) != 3 || asks[2]["offset"] != 0 || asks[2]["page"] != 1 {
		t.Fatalf("asks = %v, want a third needRows for offset 0 page 1", asks)
	}

	// The plain whole-set form still works after a windowed life.
	f.tl.SetRows(rows(3))
	if got := f.tl.rowCount(); got != 3 {
		t.Fatalf("rowCount after SetRows = %d, want 3", got)
	}
	if got := f.tapCell(0, 0); got["text"] != "v0" || got["dataRow"] != 0 {
		t.Fatalf("whole-set cell after windowed life = %v", got)
	}
}

// iconColumns: the named columns paint their cell value as an icon.
// "folder"/"document" come from the theme; anything else is an image
// reference resolved against the document base and loaded asynchronously.
// A tap on an icon cell is still a cellTapped for that row.
func TestTableIconColumns(t *testing.T) {
	doc := &scene.Document{Title: "icons", Root: &scene.Node{
		ID: "root", Type: "free",
		Props: map[string]any{"designW": 1000.0, "designH": 700.0, "scale": "none"},
		Children: []*scene.Node{{ID: "tbl", Type: "table",
			Place: scene.Place{X: 10, Y: 10, W: 560, H: 320},
			Props: map[string]any{
				"columns":      []any{"icon", "Name"},
				"iconColumns":  []any{"icon"},
				"columnWidths": []any{"50", "300"},
			},
		}},
	}}
	assets := render.NewMemoryAssets()
	assets.Put("/app/icons/x-office-spreadsheet.svg",
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><rect width="24" height="24"/></svg>`))

	a := test.NewApp()
	t.Cleanup(a.Quit)
	var sMu sync.Mutex
	var stats []string
	addStat := func(x string) { sMu.Lock(); stats = append(stats, x); sMu.Unlock() }
	statusSnapshot := func() []string { sMu.Lock(); defer sMu.Unlock(); return append([]string(nil), stats...) }
	v := render.NewView(doc, render.Options{Registry: NewRegistry(),
		Assets: assets, Base: "/app/scene.json", Status: addStat})
	w := test.NewWindow(v)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1000, 700))
	l, _ := v.Live("tbl")
	tl := render.UnwrapLive(l).(*tableLive)

	tl.SetRows([][]string{
		{"folder", "a"},
		{"document", "b"},
		{"icons/x-office-spreadsheet.svg", "c"},
		{"icons/missing.svg", "d"},
	})

	// Collect the icon cells the table rendered for the fed rows.
	var cells []*iconCell
	for _, o := range treeObjects(tl.tw.Instance) {
		if ic, ok := o.(*iconCell); ok && ic.Visible() {
			cells = append(cells, ic)
		}
	}
	if len(cells) != 4 {
		t.Fatalf("icon cells = %d, want one per row", len(cells))
	}
	byWant := map[string]*iconCell{}
	for _, c := range cells {
		byWant[c.want] = c
	}
	if len(byWant) != 4 {
		t.Fatalf("wants = %v, want the four fed references", byWant)
	}

	// Theme names paint instantly.
	if byWant["folder"].icon.Resource == nil || byWant["document"].icon.Resource == nil {
		t.Error("theme icon names did not paint")
	}
	// The asset loads run off-thread; wait for both to land through the
	// table's own lock (which also orders the cell writes we read below).
	deadline := time.Now().Add(5 * time.Second)
	for {
		tl.iconMu.Lock()
		quiet := len(tl.iconWait) == 0
		tl.iconMu.Unlock()
		if quiet {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("asset icons never landed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := byWant["icons/x-office-spreadsheet.svg"].icon.Resource.Name(); got != "x-office-spreadsheet.svg" {
		t.Errorf("asset icon = %s, want the resolved svg", got)
	}
	// A missing asset says so once on the status line and stays blank.
	if byWant["icons/missing.svg"].icon.Resource != nil {
		t.Error("missing asset painted something")
	}
	says := false
	for _, line := range statusSnapshot() {
		if strings.Contains(line, "table tbl icon") && strings.Contains(line, "missing.svg") {
			says = true
		}
	}
	if !says {
		t.Error("missing icon asset was not reported on the status line")
	}

	// Taps go the way the driver sends them: the canvas hit test hands the
	// press to the deepest tappable object under the pointer, so this also
	// proves the custom cells are widgets the driver can reach (a plain
	// wrapper struct around a label or icon would be invisible here).
	var taps []map[string]any
	v.On("tbl", "cellTapped", func(e map[string]any) { taps = append(taps, e) })
	drv := fyne.CurrentApp().Driver()

	var iconHit *iconCell
	for _, o := range treeObjects(tl.tw.Instance) {
		if ic, ok := o.(*iconCell); ok && ic.Visible() && ic.want == "folder" {
			at := drv.AbsolutePositionForObject(ic).Add(
				fyne.NewPos(ic.Size().Width/2, ic.Size().Height/2))
			target := tableDeepest(w, at, func(o fyne.CanvasObject) bool {
				_, isTap := o.(fyne.Tappable)
				return isTap
			})
			hc, ok := target.(*iconCell)
			if !ok {
				t.Fatalf("the driver gives the press at %v to %T, want the icon cell", at, target)
			}
			iconHit = hc
			hc.Tapped(&fyne.PointEvent{Position: fyne.NewPos(1, 1), AbsolutePosition: at})
			break
		}
	}
	if iconHit == nil {
		t.Fatal("no tappable folder icon cell found")
	}
	if len(taps) != 1 || taps[0]["dataRow"] != 0 || taps[0]["text"] != "folder" {
		t.Errorf("icon cell tap = %v, want one cellTapped for row 0", taps)
	}

	// And a plain text column keeps its tap path in widget mode too.
	for _, o := range treeObjects(tl.tw.Instance) {
		if lc, ok := o.(*labelCell); ok && lc.Visible() && lc.label.Text == "a" {
			at := drv.AbsolutePositionForObject(lc).Add(
				fyne.NewPos(lc.Size().Width/2, lc.Size().Height/2))
			target := tableDeepest(w, at, func(o fyne.CanvasObject) bool {
				_, isTap := o.(fyne.Tappable)
				return isTap
			})
			lcHit, ok := target.(*labelCell)
			if !ok {
				t.Fatalf("the driver gives the press at %v to %T, want the label cell", at, target)
			}
			lcHit.Tapped(&fyne.PointEvent{Position: fyne.NewPos(1, 1), AbsolutePosition: at})
			break
		}
	}
	if len(taps) != 2 || taps[1]["dataRow"] != 0 || taps[1]["text"] != "a" {
		t.Errorf("label cell tap = %v, want a second cellTapped for row 0", taps)
	}
}

// tableDeepest is the driver's question at a point: walk the window's
// object tree to that position and return the deepest object that match()
// accepts (the fyne log fixtures use the same shape, see data_test.go).
func tableDeepest(w fyne.Window, abs fyne.Position, match func(fyne.CanvasObject) bool) fyne.CanvasObject {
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
