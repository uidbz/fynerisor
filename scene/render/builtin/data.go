package builtin

import (
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/gui/guithread"
	"github.com/uidbz/fynerisor/gui/widget/tablewidget"
	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// ------------------------------------------------------------------- form

// formLive renders its children as one Fyne form so field labels align
// across rows, matching the look of every script-built Form. A child that
// does not provide a formItem (a bare input dropped in directly) becomes an
// unlabeled row, so the page still renders.
type formLive struct {
	form     *widget.Form
	bc       *render.BuildContext
	children []render.Live
}

// formChild is the internal contract between form and field: field hands
// over its assembled FormItem, and the form attaches a callback the field
// calls when its label, help or input changes (nil detaches). It is looked
// up through render.UnwrapLive because children arrive wrapped in
// style/hint wrappers.
type formChild interface {
	formItem() (widget.FormItem, bool)
	attach(changed func())
}

func newForm(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	l := &formLive{form: widget.NewForm(), bc: bc}
	// Props must be applied at build too: the renderer only calls Update on
	// changes, so without this submit-text/cancel-text never take effect and
	// Fyne's default Submit/Cancel row leaks through on every scene form.
	l.applyButtons(n)
	return l, nil
}

func (l *formLive) Object() fyne.CanvasObject { return l.form }

func (l *formLive) Update(n *scene.Node, _ scene.Fields) error {
	l.applyButtons(n)
	l.sync()
	return nil
}

// applyButtons exposes Fyne Form's native submit/cancel row: setting a text
// installs the callback that emits the event, clearing it removes the button.
func (l *formLive) applyButtons(n *scene.Node) {
	st := l.bc.Str(n, "submit-text", "")
	ct := l.bc.Str(n, "cancel-text", "")
	id := n.ID
	l.form.SubmitText = st
	l.form.CancelText = ct
	if st != "" {
		l.form.OnSubmit = func() { l.bc.Emit(id, "submitted", nil) }
	} else {
		l.form.OnSubmit = nil
	}
	if ct != "" {
		l.form.OnCancel = func() { l.bc.Emit(id, "cancelled", nil) }
	} else {
		l.form.OnCancel = nil
	}
}

func (l *formLive) Destroy() {}

func (l *formLive) items() []*widget.FormItem {
	items := make([]*widget.FormItem, 0, len(l.children))
	for _, c := range l.children {
		if fc, ok := render.UnwrapLive(c).(formChild); ok {
			if it, ok2 := fc.formItem(); ok2 {
				items = append(items, &it)
				continue
			}
		}
		items = append(items, &widget.FormItem{Widget: c.Object()})
	}
	return items
}

func (l *formLive) sync() { setFormItems(l.form, l.items()) }

// setFormItems replaces a form's rows. Fyne's Form keeps a row's rendered
// input while its widget is unchanged, and the hint text lives in that
// rendered input, so a changed hint would never show: rows are recreated
// when any hint differs. Labels update in place on Refresh.
func setFormItems(f *widget.Form, items []*widget.FormItem) {
	for i, it := range items {
		if i < len(f.Items) && f.Items[i].HintText != it.HintText {
			f.Items = nil
			f.Refresh()
			break
		}
	}
	f.Items = items
	f.Refresh()
}

func (l *formLive) Insert(index int, child render.Live, p scene.Place) error {
	index = clamp(index, 0, len(l.children))
	l.children = append(l.children, nil)
	copy(l.children[index+1:], l.children[index:])
	l.children[index] = child
	render.SetSizeHint(child.Object(), p.MinW, p.MinH)
	if fc, ok := render.UnwrapLive(child).(formChild); ok {
		fc.attach(l.sync)
	}
	l.sync()
	return nil
}

func (l *formLive) Remove(child render.Live) error {
	for i, c := range l.children {
		if c == child {
			l.children = append(l.children[:i], l.children[i+1:]...)
			if fc, ok := render.UnwrapLive(child).(formChild); ok {
				fc.attach(nil)
			}
			l.sync()
			return nil
		}
	}
	return nil
}

func (l *formLive) Reorder(child render.Live, index int) error {
	from := -1
	for i, c := range l.children {
		if c == child {
			from = i
			break
		}
	}
	if from < 0 {
		return nil
	}
	index = clamp(index, 0, len(l.children)-1)
	if from == index {
		return nil
	}
	c := l.children[from]
	l.children = append(l.children[:from], l.children[from+1:]...)
	l.children = append(l.children, nil)
	copy(l.children[index+1:], l.children[index:])
	l.children[index] = c
	l.sync()
	return nil
}

func (l *formLive) SetPlace(child render.Live, p scene.Place) error {
	render.SetSizeHint(child.Object(), p.MinW, p.MinH)
	l.form.Refresh()
	return nil
}

func (l *formLive) Preview(render.Live, scene.Place) {}

func (l *formLive) Transform(fyne.Size) render.Transform { return render.Transform{SX: 1, SY: 1} }

func (l *formLive) DropSpot(local fyne.Position) (render.DropSpot, bool) {
	index := len(l.children)
	for i, c := range l.children {
		o := c.Object()
		if local.Y < o.Position().Y+o.Size().Height/2 {
			index = i
			break
		}
	}
	y := float32(0)
	if index > 0 && index <= len(l.children) {
		o := l.children[index-1].Object()
		y = o.Position().Y + o.Size().Height
	}
	return render.DropSpot{Index: index, Rect: render.NewRect(0, y, l.form.Size().Width, 2)}, true
}

// ------------------------------------------------------------------ field

// fieldLive is a labeled row. Inside a form it contributes its FormItem to
// the parent; standalone it renders as its own one-row form, so a stray
// field degrades to the same look instead of an unlabeled widget. Its own
// form stays empty while attached, so the input sits in one form only.
type fieldLive struct {
	bc          *render.BuildContext
	form        *widget.Form
	label, help string
	child       render.Live
	parent      func() // the enclosing form's sync, nil when standalone
}

func newField(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	return &fieldLive{
		bc:    bc,
		form:  widget.NewForm(),
		label: bc.Str(n, "label", ""),
		help:  bc.Str(n, "help", ""),
	}, nil
}

func (l *fieldLive) Object() fyne.CanvasObject { return l.form }

func (l *fieldLive) Update(n *scene.Node, _ scene.Fields) error {
	l.label = l.bc.Str(n, "label", "")
	l.help = l.bc.Str(n, "help", "")
	l.changed()
	return nil
}

func (l *fieldLive) attach(changed func()) {
	l.parent = changed
	l.sync()
}

// changed re-renders wherever the field's item is shown: the enclosing form
// when attached, its own form otherwise.
func (l *fieldLive) changed() {
	if l.parent != nil {
		l.parent()
		return
	}
	l.sync()
}

func (l *fieldLive) Destroy() {}

func (l *fieldLive) formItem() (widget.FormItem, bool) {
	if l.child == nil {
		return widget.FormItem{}, false
	}
	return widget.FormItem{Text: l.label, HintText: l.help, Widget: l.child.Object()}, true
}

func (l *fieldLive) sync() {
	items := []*widget.FormItem{}
	if it, ok := l.formItem(); ok && l.parent == nil {
		items = append(items, &it)
	}
	setFormItems(l.form, items)
}

func (l *fieldLive) Insert(_ int, child render.Live, p scene.Place) error {
	if l.child != nil && l.child != child {
		l.child.Destroy()
	}
	l.child = child
	render.SetSizeHint(child.Object(), p.MinW, p.MinH)
	l.changed()
	return nil
}

func (l *fieldLive) Remove(child render.Live) error {
	if l.child == child {
		l.child = nil
		l.changed()
	}
	return nil
}

func (l *fieldLive) Reorder(render.Live, int) error { return nil }

func (l *fieldLive) SetPlace(child render.Live, p scene.Place) error {
	if child == l.child {
		render.SetSizeHint(child.Object(), p.MinW, p.MinH)
	}
	l.changed()
	return nil
}

func (l *fieldLive) Preview(render.Live, scene.Place) {}

func (l *fieldLive) Transform(fyne.Size) render.Transform { return render.Transform{SX: 1, SY: 1} }

func (l *fieldLive) DropSpot(local fyne.Position) (render.DropSpot, bool) {
	if l.child != nil {
		return render.DropSpot{}, false
	}
	return render.DropSpot{Index: 0, Rect: render.NewRect(0, 0, l.form.Size().Width, l.form.Size().Height)}, true
}

// ------------------------------------------------------------------ table

// tableLive wraps the same TableWidget the classic widget API uses, so a
// scene table gets the identical title/filter/sort/pager chrome and script
// apps keep one look. Rows live in the component and are fed through the
// render.RowModel capability; the TableWidget getters page over them.
type tableLive struct {
	bc       *render.BuildContext
	tw       *tablewidget.TableWidget
	cols     []string
	rows     [][]string
	lastTd   *tablewidget.TableData // currentData: the page() result the table pages over
	widths   []string               // columnWidths prop: px strings, "" = auto
	btnCols  []string               // buttonColumns prop: column TITLES rendered as buttons
	iconCols []string               // iconColumns prop: column TITLES rendered as icons

	// icon column state: an icon cell names its wanted reference (want);
	// in-flight asset loads are deduplicated per reference (wait), and
	// loaded resources are kept so rebinds paint instantly (done).
	iconWait map[string][]*iconCell
	iconDone map[string]fyne.Resource
	iconDead bool
	iconMu   sync.Mutex // guards the three above and every iconCell.want
	id       string
	ps       int // current pageSize prop: pages per row window as well
	off      int // absolute offset of rows[0]; 0 for the whole-set form
	total    int // logical row count; -1 = len(rows) (the whole-set form)
}

func newTable(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	tw := tablewidget.NewTableWidget(bc.Str(n, "title", ""), tablePageSize(bc, n))
	tw.SetErrorSink(func(what string, err error) {
		bc.Statusf("table %s: %v", n.ID, err)
	})
	l := &tableLive{bc: bc, tw: tw, cols: bc.List(n, "columns"), id: n.ID,
		ps: tablePageSize(bc, n), total: -1}
	tw.RowCount = l.rowCount
	tw.Data = l.page
	// The tapped cell knows what it displays (text) and, through the row
	// IDs page() assigns, which source row it is — the displayed row is
	// page-local and shifts with filtering and sorting.
	tw.GetFlexTable().OnClick = func(c *tablewidget.TableCell) {
		dataRow := -1
		if r, err := strconv.Atoi(c.RowID()); err == nil {
			dataRow = r
		}
		bc.Emit(l.id, "cellTapped", map[string]any{
			"row": c.Id.Row, "col": c.Id.Col, "column": l.colName(c.Id.Col),
			"text": c.Text(), "dataRow": dataRow,
		})
	}
	l.widths = bc.List(n, "columnWidths")
	l.applyWidths()
	// Button columns switch the flextable into its widget mode (the same
	// path the classic script tables use): cells become real widgets, and
	// a button's tap emits the very same cellTapped event a text cell tap
	// would — the reducer cannot tell them apart. This is a build-time
	// property: flextable has no way back to string mode, so Update does
	// not toggle it.
	l.btnCols = bc.List(n, "buttonColumns")
	l.iconCols = bc.List(n, "iconColumns")
	l.iconWait = map[string][]*iconCell{}
	l.iconDone = map[string]fyne.Resource{}
	if len(l.btnCols) > 0 || len(l.iconCols) > 0 {
		ft := tw.GetFlexTable()
		ft.SetCreateCell(l.createCell)
		ft.SetUpdateCell(l.updateCell)
	}
	return l, nil
}

// applyWidths sets column widths from the columnWidths prop; entries are
// pixel numbers as strings, empty (or unparseable) means auto.
func (l *tableLive) applyWidths() {
	for i, w := range l.widths {
		f, err := strconv.ParseFloat(strings.TrimSpace(w), 64)
		if err != nil || f <= 0 {
			continue
		}
		l.tw.SetColumnWidth(i, float32(f))
	}
}

func (l *tableLive) isBtnCol(name string) bool {
	for _, c := range l.btnCols {
		if c == name {
			return true
		}
	}
	return false
}

func (l *tableLive) isIconCol(name string) bool {
	for _, c := range l.iconCols {
		if c == name {
			return true
		}
	}
	return false
}

// createCell/updateCell: widget-mode cells for button and icon columns.
// Buttons (re)bind their tap to the cell they currently display on every
// data generation, so paging, filtering and sorting re-point them at the
// right source row exactly like the text-cell OnClick path does.
func (l *tableLive) createCell(col, _ int) fyne.CanvasObject {
	name := l.colName(col)
	switch {
	case l.isBtnCol(name):
		return widget.NewButton("", nil)
	case l.isIconCol(name):
		return newIconCell()
	}
	return newLabelCell()
}

func (l *tableLive) updateCell(col, row int, obj fyne.CanvasObject) {
	// row is the flextable's mapped row: filter mapping already applied,
	// so it indexes the page data (currentData) the table pages over —
	// sort reorders that object in place, and its RowIds are the very
	// ones the OnClick path reads.
	td := l.lastTd
	if td == nil || col < 0 || col >= len(td.Columns) || row < 0 || row >= td.RowCount() {
		return
	}
	text := td.Get(col, row)
	dataRow := row
	if ids := td.RowIds; len(ids) == td.RowCount() {
		if r, err := strconv.Atoi(ids[row]); err == nil {
			dataRow = r
		}
	}
	emitTap := func() {
		l.bc.Emit(l.id, "cellTapped", map[string]any{
			"column": l.colName(col), "text": text, "dataRow": dataRow,
		})
	}
	switch o := obj.(type) {
	case *widget.Button:
		o.SetText(text)
		// "-" is the app convention for "this action does not apply to
		// this row" (a job without output, an image without docs).
		if text == "" || text == "-" {
			o.Disable()
		} else {
			o.Enable()
		}
		o.OnTapped = emitTap
	case *labelCell:
		o.label.SetText(text)
		o.onTap = emitTap
	case *iconCell:
		o.onTap = emitTap
		l.setIcon(o, text)
	}
}

// iconCell is one icon-column cell: a real widget hosting an icon, so the
// driver's hit test reaches it and a tap on an icon is a row tap like any
// other cell. want names the reference it should show; it is the staleness
// guard for async asset loads, which land on cells the table may have
// rebound to another row in the meantime.
type iconCell struct {
	widget.BaseWidget
	icon  *widget.Icon
	want  string
	onTap func()
}

func newIconCell() *iconCell {
	c := &iconCell{icon: widget.NewIcon(nil)}
	c.ExtendBaseWidget(c)
	return c
}

func (c *iconCell) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.icon)
}

func (c *iconCell) Tapped(_ *fyne.PointEvent) {
	if c.onTap != nil {
		c.onTap()
	}
}

// labelCell is a widget-mode text cell, also a real widget: in widget mode
// the flextable's string-mode tap path is gone, and an unregistered
// wrapper is invisible to the driver's hit test, so text columns would be
// dead space. The label carries its own tap instead.
type labelCell struct {
	widget.BaseWidget
	label *widget.Label
	onTap func()
}

func newLabelCell() *labelCell {
	c := &labelCell{label: widget.NewLabel("")}
	c.ExtendBaseWidget(c)
	return c
}

func (c *labelCell) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.label)
}

func (c *labelCell) Tapped(_ *fyne.PointEvent) {
	if c.onTap != nil {
		c.onTap()
	}
}

// iconTheme names: a few of fyne's own theme icons, which every table gets
// for free (and they follow the light/dark theme on their own). Any other
// icon-cell value is an asset reference, resolved against the document base
// and loaded like an image node's src.
func iconTheme(ref string) fyne.Resource {
	switch strings.ToLower(ref) {
	case "folder":
		return theme.FolderIcon()
	case "document", "file":
		return theme.DocumentIcon()
	}
	return nil
}

// setIcon paints ref into the cell: instantly for theme names and already
// loaded assets, otherwise through a per-reference deduplicated load.
// The icon bookkeeping (in-flight loads, loaded resources, each cell's
// want) is guarded by iconMu: finished loads are applied from the asset
// callback goroutine while the UI thread may be repainting cells.
func (l *tableLive) setIcon(c *iconCell, ref string) {
	l.iconMu.Lock()
	defer l.iconMu.Unlock()
	if c.want == ref {
		return
	}
	c.want = ref
	if ref == "" {
		c.icon.SetResource(nil)
		return
	}
	if r := iconTheme(ref); r != nil {
		c.icon.SetResource(r)
		return
	}
	if r, ok := l.iconDone[ref]; ok {
		c.icon.SetResource(r)
		return
	}
	if l.bc.Assets == nil {
		l.bc.Statusf("table %s: no asset resolver for icon %q", l.id, ref)
		return
	}
	if cells := l.iconWait[ref]; cells != nil {
		l.iconWait[ref] = append(cells, c) // a load for this ref is in flight
		return
	}
	l.iconWait[ref] = []*iconCell{c}
	c.icon.SetResource(nil)
	full := resolveAsset(l.bc, ref)
	go func() {
		res, err := l.bc.Assets.Open(l.bc.Context, full)
		guithread.Do(func() { l.iconLanded(ref, res, err) })
	}()
}

// iconLanded applies a finished asset load to every cell that still wants
// this reference (cells rebound away from it keep their new want and are
// skipped).
func (l *tableLive) iconLanded(ref string, res fyne.Resource, err error) {
	l.iconMu.Lock()
	defer l.iconMu.Unlock()
	cells := l.iconWait[ref]
	delete(l.iconWait, ref)
	if l.iconDead {
		return
	}
	if err != nil {
		l.bc.Statusf("table %s icon %s: %v", l.id, ref, err)
		return
	}
	l.iconDone[ref] = res
	for _, c := range cells {
		if c.want == ref {
			c.icon.SetResource(res)
		}
	}
}

// tablePageSize reads pageSize clamped to the spec range (1..1000).
func tablePageSize(bc *render.BuildContext, n *scene.Node) int {
	return min(max(int(bc.Num(n, "pageSize", 10)), 1), 1000)
}

func (l *tableLive) Object() fyne.CanvasObject { return l.tw.Instance }

func (l *tableLive) Update(n *scene.Node, _ scene.Fields) error {
	// Title and page size update in place: a rebuild would drop the rows
	// the script fed with SetRows.
	l.tw.Title = l.bc.Str(n, "title", "")
	l.cols = l.bc.List(n, "columns")
	l.widths = l.bc.List(n, "columnWidths")
	l.applyWidths()
	l.ps = tablePageSize(l.bc, n)
	l.tw.SetPageSize(l.ps) // refreshes
	return nil
}

// Destroy stops in-flight icon loads from touching this table's cells again.
func (l *tableLive) Destroy() {
	l.iconMu.Lock()
	l.iconDead = true
	l.iconMu.Unlock()
}

func (l *tableLive) colName(col int) string {
	if col >= 0 && col < len(l.cols) {
		return l.cols[col]
	}
	return ""
}

// columnNames resolves the column set for one page of TableData. Without
// declared columns the data's own width gets numbered names, which keeps
// AddStringRow's column alignment well-defined.
func (l *tableLive) columnNames(width int) []string {
	out := make([]string, width)
	for i := range out {
		if i < len(l.cols) {
			out[i] = l.cols[i]
		} else {
			out[i] = strconv.Itoa(i + 1)
		}
	}
	return out
}

// rowCount answers the TableWidget pager: the logical total when a window
// was fed (SetRowsWindow), else the loaded rows themselves.
func (l *tableLive) rowCount() int {
	if l.total >= 0 {
		return l.total
	}
	return len(l.rows)
}

// page builds one page of TableData (the TableWidget pulls it on Refresh).
// Sorting operates per page snapshot, matching the classic script tables.
// Every row gets its absolute index as row ID, so a tap can name the source
// row after filtering or sorting, and rows are padded to one width so short
// rows keep later columns aligned.
//
// The windowed form (SetRowsWindow): the pager counts against the total, so
// a page can ask for rows outside the fed window. The table then shows an
// empty page and asks for what it needs (the needRows event, once per
// Refresh while the gap stands — a script already fetching that window
// should ignore the repeat) until the rows arrive.
func (l *tableLive) page(offset, limit int) *tablewidget.TableData {
	td := tablewidget.NewTableData(l.id)
	if offset < 0 {
		offset = 0
	}
	if limit < 1 {
		limit = l.ps
	}
	end := offset + limit
	if l.total >= 0 {
		end = min(end, l.total)
	} else {
		end = min(end, l.off+len(l.rows)) // whole set: no rows past the end
	}
	if end <= offset { // past the end of the logical set: an empty page
		l.lastTd = td
		return td
	}
	if offset < l.off || end > l.off+len(l.rows) {
		l.bc.Emit(l.id, "needRows", map[string]any{
			"offset": offset, "limit": limit,
			"page": offset/l.ps + 1, // the table's own page number
		})
		l.lastTd = td
		return td
	}
	return l.buildPage(td, offset, end)
}

// buildPage renders l.rows[offset-l.off : end-l.off] into td, tagging
// every row with its absolute index.
func (l *tableLive) buildPage(td *tablewidget.TableData, offset, end int) *tablewidget.TableData {
	rows := l.rows[offset-l.off : end-l.off]
	width := len(l.cols)
	for _, r := range rows {
		width = max(width, len(r))
	}
	if width == 0 {
		l.lastTd = td
		return td
	}
	names := l.columnNames(width)
	cells := make([]string, width)
	for i, r := range rows {
		clear(cells)
		copy(cells, r)
		td.AddStringRow(names, cells)
		td.RowIds = append(td.RowIds, strconv.Itoa(offset+i))
	}
	l.lastTd = td
	return td
}

// SetRows replaces the whole row set (render.RowModel).
func (l *tableLive) SetRows(rows [][]string) {
	l.rows = make([][]string, len(rows))
	for i, r := range rows {
		l.rows[i] = append([]string(nil), r...)
	}
	l.off, l.total = 0, -1
	l.tw.Refresh()
}

// SetRowsWindow feeds a window of a larger total (render.RowWindow):
// rows[0] sits at absolute offset, and the logical result has total rows.
// The pager counts and pages against the total.
func (l *tableLive) SetRowsWindow(rows [][]string, offset, total int) {
	l.rows = make([][]string, len(rows))
	for i, r := range rows {
		l.rows[i] = append([]string(nil), r...)
	}
	l.off, l.total = max(offset, 0), max(total, 0)
	l.tw.Refresh()
}

// SetCell updates one in-range cell (render.RowModel).
func (l *tableLive) SetCell(row, col int, value string) bool {
	if row < 0 || row >= len(l.rows) || col < 0 {
		return false
	}
	for col >= len(l.rows[row]) {
		l.rows[row] = append(l.rows[row], "")
	}
	l.rows[row][col] = value
	l.tw.Refresh()
	return true
}

// -------------------------------------------------------------------- log

// logLive is the scene twin of the classic widget.Log (a virtual list with a
// bounded line buffer), so a scene log matches script-built logs.
type logLive struct {
	bc    *render.BuildContext
	box   *logBox
	list  *widget.List
	probe *widget.Label   // measures a row's height before the list has built one
	rows  []*widget.Label // the row labels the list has built: the copy menu asks them what is selected
	lines []string
	max   int
}

func newLog(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	l := &logLive{bc: bc, max: logMaxLines(bc, n)}
	l.probe = widget.NewLabel("")
	l.probe.Selectable = true
	l.list = widget.NewList(
		func() int { return len(l.lines) },
		l.newLine,
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(l.lines) {
				obj.(*widget.Label).SetText(l.lines[id])
			}
		},
	)
	l.box = newLogBox(l)
	l.setLines(bc.Str(n, "text", ""))
	return l, nil
}

// newLine builds one row of a log. It is a selectable label, which is what
// makes the text copyable: drag to select, double tap a word, triple tap the
// line, right-click for the Copy menu, and Ctrl+C once something is selected.
// A plain label in a virtual list cannot be selected at all, so a page's
// report - a container's error output, say - could only be read off the screen.
// The classic widget.Log builds its rows the same way.
//
// The rows are kept because the box's menu has to say what is selected: fyne
// gives no handle on a virtual list's rows, and it hands out a small pool of
// labels that it reuses as the log scrolls.
func (l *logLive) newLine() fyne.CanvasObject {
	line := widget.NewLabel("")
	line.Selectable = true
	l.rows = append(l.rows, line)
	return line
}

// logBox is the surface a log is mounted as. Its list paints the lines, but a
// reader who cannot find the one line they want has no way to get the report
// out at all, and the list itself is no place to ask: the driver stops every
// click at the list, which answers it with nothing. The box keeps the space
// the lines do not fill, takes the clicks that land there, and offers the
// menu: copy what is selected, and copy the whole buffer.
type logBox struct {
	widget.BaseWidget
	log *logLive
}

func newLogBox(l *logLive) *logBox {
	b := &logBox{log: l}
	b.ExtendBaseWidget(b)
	return b
}

func (b *logBox) CreateRenderer() fyne.WidgetRenderer {
	return &logBoxRenderer{box: b}
}

// logBoxRenderer gives the list only the space its lines take up, which is the
// reason the box exists. A fyne List answers every pointer event that lands
// inside it - it is a fyne.Focusable, so the driver stops there even over the
// list's empty viewport - and does nothing with it. At full height, a right
// click below the last line is one the list eats. Cut to the height of its
// lines, the space below them belongs to the box, and the box has a use for it.
type logBoxRenderer struct{ box *logBox }

func (r *logBoxRenderer) Layout(size fyne.Size) {
	h := r.box.log.contentHeight()
	if h > size.Height {
		h = size.Height
	}
	list := r.box.log.list
	list.Move(fyne.NewPos(0, 0))
	list.Resize(fyne.NewSize(size.Width, h))
}

func (r *logBoxRenderer) MinSize() fyne.Size { return r.box.log.list.MinSize() }
func (r *logBoxRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.box.log.list}
}
func (r *logBoxRenderer) Destroy() {}

// Refresh relayouts before it refreshes: lines come and go without anyone
// resizing the box, and the split of its height between list and box is
// exactly what those lines decide.
func (r *logBoxRenderer) Refresh() {
	r.Layout(r.box.Size())
	r.box.log.list.Refresh()
}

// contentHeight is what the list needs for the buffered lines: fyne's list
// starts rows at the top edge and steps each one by the row's height plus a
// padding-wide gap.
func (l *logLive) contentHeight() float32 {
	n := len(l.lines)
	if n == 0 {
		return 0
	}
	rowH := l.probe.MinSize().Height
	return float32(n) * (rowH + theme.Size(theme.SizeNamePadding))
}

// TappedSecondary is a right click anywhere in the box that a line does not
// claim. A right click on a line is answered by the line itself, with fyne's
// Copy; this is the same menu plus the item a single line can never offer.
func (b *logBox) TappedSecondary(ev *fyne.PointEvent) {
	if len(b.log.lines) == 0 {
		return // nothing buffered, nothing to copy
	}
	app := fyne.CurrentApp()
	c := app.Driver().CanvasForObject(b)
	if c == nil {
		return
	}

	items := []*fyne.MenuItem{}
	if sel, ok := b.selection(); ok {
		items = append(items, fyne.NewMenuItem("Copy", func() {
			app.Clipboard().SetContent(sel)
		}))
	}
	items = append(items, fyne.NewMenuItem("Copy all", func() {
		app.Clipboard().SetContent(strings.Join(b.log.lines, "\n"))
	}))
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", items...), c, ev.AbsolutePosition)
}

// selection returns the text selected in this log, if any.
func (b *logBox) selection() (string, bool) {
	for _, row := range b.log.rows {
		if text := row.SelectedText(); text != "" {
			return text, true
		}
	}
	return "", false
}

// logMaxLines reads maxLines clamped to the spec range (10..100000).
func logMaxLines(bc *render.BuildContext, n *scene.Node) int {
	return min(max(int(bc.Num(n, "maxLines", 1000)), 10), 100000)
}

func (l *logLive) Object() fyne.CanvasObject { return l.box }

func (l *logLive) Update(n *scene.Node, changed scene.Fields) error {
	l.max = logMaxLines(l.bc, n)
	if changed["text"] {
		l.setLines(l.bc.Str(n, "text", ""))
	} else {
		l.trim()
	}
	l.box.Refresh()
	return nil
}

func (l *logLive) Destroy() {}

// splitLines splits text into lines; one trailing newline only ends the
// last line, it does not add an empty one.
func splitLines(text string) []string {
	text = strings.TrimSuffix(text, "\n")
	return strings.Split(text, "\n")
}

func (l *logLive) setLines(text string) {
	if text == "" {
		l.lines = nil
		return
	}
	l.lines = splitLines(text)
	l.trim()
}

// trim drops the oldest lines beyond max.
func (l *logLive) trim() {
	if over := len(l.lines) - l.max; over > 0 {
		l.lines = l.lines[over:] // append reallocates, releasing the prefix
	}
}

// AppendText appends one or more lines (render.Appender); a trailing
// newline is optional.
func (l *logLive) AppendText(text string) {
	l.lines = append(l.lines, splitLines(text)...)
	l.trim()
	l.list.Refresh()
	l.list.ScrollToBottom()
}

// ------------------------------------------------------------------- list

type listLive struct {
	list  *widget.List
	bc    *render.BuildContext
	id    string
	items []string
}

func newList(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	l := &listLive{bc: bc, id: n.ID, items: bc.List(n, "items")}
	l.list = widget.NewList(
		func() int { return len(l.items) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			if i >= 0 && int(i) < len(l.items) {
				obj.(*widget.Label).SetText(l.items[i])
			}
		},
	)
	l.list.OnSelected = func(i widget.ListItemID) {
		item := ""
		if i >= 0 && int(i) < len(l.items) {
			item = l.items[i]
		}
		l.bc.Emit(l.id, "selected", map[string]any{"index": int(i), "item": item})
	}
	return newLeaf(l.list, func(n *scene.Node, _ scene.Fields) error {
		l.items = bc.List(n, "items")
		l.list.Refresh()
		return nil
	}), nil
}
