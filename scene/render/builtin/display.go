package builtin

import (
	"net/url"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// -------------------------------------------------------------------- label

func newLabel(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	l := widget.NewLabel("")
	apply := func(n *scene.Node) {
		l.Text = bc.Str(n, "text", "")
		l.TextStyle = fyne.TextStyle{
			Bold:      bc.Bool(n, "bold", false),
			Italic:    bc.Bool(n, "italic", false),
			Monospace: bc.Bool(n, "mono", false),
		}
		l.Alignment = render.TextAlign(bc.Str(n, "align", "left"))
		// Default no wrapping, like classic widget labels: a WRAPPED fyne
		// label reports a one-character MinSize, which collapses its slot
		// inside box/border layouts and lets neighbours draw over it.
		l.Wrapping = render.TextWrap(bc.Str(n, "wrap", "off"))
		l.Truncation = render.TextTruncate(bc.Str(n, "truncation", "off"))
		l.Refresh()
	}
	apply(n)
	return newLeaf(l, func(n *scene.Node, _ scene.Fields) error { apply(n); return nil }), nil
}

// --------------------------------------------------------------- canvas text

type scaledText struct {
	widget.BaseWidget
	obj   *canvas.Text
	base  float32
	scale float64
}

func newScaledText() *scaledText {
	t := &scaledText{obj: canvas.NewText("", render.Color("#ffffff", nil)), scale: 1}
	t.ExtendBaseWidget(t)
	return t
}

// CreateRenderer exposes the canvas text as the widget's only object. Like
// hintObject, this must be a real widget: the Fyne walkers and painters do not
// descend into plain CanvasObject wrappers.
func (t *scaledText) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.obj)
}

func (t *scaledText) SetScale(sx, sy float64) {
	s := sx
	if sy < s {
		s = sy
	}
	if s <= 0 {
		s = 1
	}
	if s == t.scale {
		return // a layout pass must not re-shape unchanged text
	}
	t.scale = s
	t.obj.TextSize = t.base * float32(s)
	t.obj.Refresh()
}

func newText(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	t := newScaledText()
	apply := func(n *scene.Node) {
		t.obj.Text = bc.Str(n, "text", "")
		t.base = float32(bc.Num(n, "size", 18))
		t.obj.TextSize = t.base * float32(t.scale)
		t.obj.Color = bc.ColorProp(n, "color", render.Color("#ffffff", nil))
		t.obj.TextStyle = fyne.TextStyle{
			Bold:      bc.Bool(n, "bold", false),
			Italic:    bc.Bool(n, "italic", false),
			Monospace: bc.Bool(n, "mono", false),
		}
		t.obj.Alignment = render.TextAlign(bc.Str(n, "align", "left"))
		t.obj.Refresh()
	}
	apply(n)
	return newLeaf(t, func(n *scene.Node, _ scene.Fields) error { apply(n); return nil }), nil
}

// ----------------------------------------------------------------- markdown

func newMarkdown(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	rt := widget.NewRichTextFromMarkdown(bc.Str(n, "text", ""))
	// Word-wrap by default: RichText's Wrapping=Off keeps MinSize at the
	// longest single line, so a Scroll around a markdown block grows a
	// horizontal scrollbar instead of wrapping (the v2 kernel hit exactly
	// this and set Wrapping by hand on every page). The document model has
	// no imperative API, so the builtin wraps the way answer text wants.
	rt.Wrapping = fyne.TextWrapWord
	return newLeaf(rt, func(n *scene.Node, _ scene.Fields) error {
		rt.ParseMarkdown(bc.Str(n, "text", ""))
		return nil
	}), nil
}

// -------------------------------------------------------------------- image

type imageLive struct {
	img   *canvas.Image
	stack *fyne.Container
	bc    *render.BuildContext
	gen   atomic.Int64
	ref   string
}

func newImage(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	img := canvas.NewImageFromResource(nil)
	img.FillMode = render.FillMode(bc.Str(n, "fill", "cover"))
	l := &imageLive{img: img, bc: bc}
	l.stack = container.NewStack(img, newTapSurface(bc, n.ID))
	l.apply(n)
	return l, nil
}

func (l *imageLive) apply(n *scene.Node) {
	l.img.FillMode = render.FillMode(l.bc.Str(n, "fill", "cover"))
	if src := l.bc.Str(n, "src", ""); src != l.ref {
		l.ref = src
		if src == "" {
			l.gen.Add(1)
			l.img.Resource = nil
			l.img.Refresh()
			return
		}
		loadAsset(l.bc, src, &l.gen, func(res fyne.Resource, err error) {
			if err != nil {
				l.bc.Statusf("image %s: %v", src, err)
				return
			}
			l.img.Resource = res
			l.img.Refresh()
		})
	}
}

func (l *imageLive) Object() fyne.CanvasObject { return l.stack }

func (l *imageLive) Update(n *scene.Node, _ scene.Fields) error {
	l.apply(n)
	return nil
}

func (l *imageLive) Destroy() { l.gen.Add(1) }

// --------------------------------------------------------------------- icon

func newIcon(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	icon := widget.NewIcon(render.IconResource(bc.Str(n, "name", "info")))
	stack := container.NewStack(icon, newTapSurface(bc, n.ID))
	return newLeaf(stack, func(n *scene.Node, _ scene.Fields) error {
		icon.SetResource(render.IconResource(bc.Str(n, "name", "info")))
		return nil
	}), nil
}

// ---------------------------------------------------------------- separator

func newSeparator(_ *render.BuildContext, _ *scene.Node) (render.Live, error) {
	return newLeaf(widget.NewSeparator(), nil), nil
}

// ----------------------------------------------------------------- progress

func newProgress(_ *render.BuildContext, _ *scene.Node) (render.Live, error) {
	p := widget.NewProgressBar()
	p.Min, p.Max = 0, 1
	return newLeaf(p, func(n *scene.Node, _ scene.Fields) error {
		v := n.FloatProp("value", 0.5)
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		p.SetValue(v)
		return nil
	}), nil
}

// ----------------------------------------------------------------- activity

func newActivity(_ *render.BuildContext, _ *scene.Node) (render.Live, error) {
	a := widget.NewActivity()
	a.Start()
	return newLeaf(a, nil), nil
}

// ------------------------------------------------------------------- shapes

func newRect(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	r := canvas.NewRectangle(render.Color("#3b82f6", nil))
	apply := func(n *scene.Node) {
		r.FillColor = bc.ColorProp(n, "fill", render.Color("#3b82f6", nil))
		r.StrokeColor = bc.ColorProp(n, "stroke", render.Color("#00000000", nil))
		r.StrokeWidth = float32(bc.Num(n, "strokeWidth", 0))
		r.CornerRadius = float32(bc.Num(n, "cornerRadius", 0))
		r.Refresh()
	}
	apply(n)
	stack := container.NewStack(r, newTapSurface(bc, n.ID))
	return newLeaf(stack, func(n *scene.Node, _ scene.Fields) error { apply(n); return nil }), nil
}

func newCircle(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	c := canvas.NewCircle(render.Color("#22c55e", nil))
	apply := func(n *scene.Node) {
		c.FillColor = bc.ColorProp(n, "fill", render.Color("#22c55e", nil))
		c.StrokeColor = bc.ColorProp(n, "stroke", render.Color("#00000000", nil))
		c.StrokeWidth = float32(bc.Num(n, "strokeWidth", 0))
		c.Refresh()
	}
	apply(n)
	stack := container.NewStack(c, newTapSurface(bc, n.ID))
	return newLeaf(stack, func(n *scene.Node, _ scene.Fields) error { apply(n); return nil }), nil
}

func newLine(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	l := canvas.NewLine(render.Color("#ffffff", nil))
	apply := func(n *scene.Node) {
		l.StrokeColor = bc.ColorProp(n, "color", render.Color("#ffffff", nil))
		l.StrokeWidth = float32(bc.Num(n, "width", 2))
		l.Refresh()
	}
	apply(n)
	return newLeaf(l, func(n *scene.Node, _ scene.Fields) error { apply(n); return nil }), nil
}

// ------------------------------------------------------------------ inputs

func newButton(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	btn := widget.NewButton(bc.Str(n, "text", "Button"), func() {
		bc.Emit(n.ID, "tapped", nil)
	})
	apply := func(n *scene.Node) {
		btn.Text = bc.Str(n, "text", "Button")
		btn.Importance = render.Importance(bc.Str(n, "importance", "medium"))
		btn.Icon = nil
		if name := bc.Str(n, "icon", ""); name != "" {
			btn.Icon = render.IconResource(name)
		}
		if bc.Bool(n, "disabled", false) {
			btn.Disable()
		} else {
			btn.Enable()
		}
		btn.Refresh()
	}
	apply(n)
	return newLeaf(btn, func(n *scene.Node, _ scene.Fields) error { apply(n); return nil }), nil
}

func newHyperlink(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	parse := func(s string) *url.URL {
		u, err := url.Parse(s)
		if err != nil {
			return &url.URL{}
		}
		return u
	}
	hl := widget.NewHyperlink(bc.Str(n, "text", "Link"), parse(bc.Str(n, "url", "")))
	hl.OnTapped = func() { bc.Emit(n.ID, "tapped", nil) }
	return newLeaf(hl, func(n *scene.Node, _ scene.Fields) error {
		hl.Text = bc.Str(n, "text", "Link")
		hl.URL = parse(bc.Str(n, "url", ""))
		hl.Refresh()
		return nil
	}), nil
}

func newEntry(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	entry := widget.NewEntry()
	if bc.Bool(n, "multiline", false) {
		entry = widget.NewMultiLineEntry()
	}
	if bc.Bool(n, "password", false) {
		entry.Password = true
	}
	entry.SetText(bc.Str(n, "text", ""))
	entry.SetPlaceHolder(bc.Str(n, "placeholder", ""))
	entry.OnChanged = func(s string) {
		bc.Emit(n.ID, "changed", map[string]any{"value": s})
	}
	entry.OnSubmitted = func(s string) {
		bc.Emit(n.ID, "submitted", map[string]any{"value": s})
	}
	multiline, password := bc.Bool(n, "multiline", false), bc.Bool(n, "password", false)
	return newLeaf(entry, func(n *scene.Node, f scene.Fields) error {
		changed := fields(f)
		if bc.Bool(n, "multiline", false) != multiline || bc.Bool(n, "password", false) != password {
			return render.ErrRebuild
		}
		// Only an explicit text change may replace what the user typed:
		// updating another prop (a bound placeholder) must not reset it.
		if changed.has("text") && entry.Text != bc.Str(n, "text", "") {
			entry.SetText(bc.Str(n, "text", ""))
		}
		entry.SetPlaceHolder(bc.Str(n, "placeholder", ""))
		return nil
	}), nil
}

func newCheck(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	var live bool
	c := widget.NewCheck(bc.Str(n, "text", "Check"), func(on bool) {
		if live {
			bc.Emit(n.ID, "changed", map[string]any{"value": on})
		}
	})
	c.SetChecked(bc.Bool(n, "checked", false))
	live = true
	return newLeaf(c, func(n *scene.Node, f scene.Fields) error {
		c.Text = bc.Str(n, "text", "Check")
		if fields(f).has("checked") {
			setQuiet(&live, func() { c.SetChecked(bc.Bool(n, "checked", false)) })
		}
		c.Refresh()
		return nil
	}), nil
}

// setQuiet performs a programmatic value set with fyne's change callback
// inert. fyne fires OnChanged for host-driven sets too — Select.SetSelected
// and Check.SetChecked fire even when nothing changes — so a build-time
// initial value or a setProps action would otherwise replay the document's own
// `changed` handler at the page (a filter select re-fetching at boot; a
// checkbox defaulting to on writing its own state before the page's first
// event; a handler that writes its own select looping). The `changed` wiring is
// for user input only.
func setQuiet(live *bool, set func()) {
	*live = false
	set()
	*live = true
}

func newSelect(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	opts := bc.List(n, "options")
	var live bool
	sel := widget.NewSelect(opts, func(s string) {
		if live {
			bc.Emit(n.ID, "changed", map[string]any{"value": s})
		}
	})
	sel.SetSelected(bc.Str(n, "selected", ""))
	live = true
	return newLeaf(sel, func(n *scene.Node, f scene.Fields) error {
		sel.Options = bc.List(n, "options")
		if fields(f).has("selected", "options") {
			setQuiet(&live, func() { sel.SetSelected(bc.Str(n, "selected", "")) })
		}
		sel.Refresh()
		return nil
	}), nil
}

func newRadio(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	var live bool
	rg := widget.NewRadioGroup(bc.List(n, "options"), func(s string) {
		if live {
			bc.Emit(n.ID, "changed", map[string]any{"value": s})
		}
	})
	rg.SetSelected(bc.Str(n, "selected", ""))
	live = true
	return newLeaf(rg, func(n *scene.Node, f scene.Fields) error {
		rg.Options = bc.List(n, "options")
		if fields(f).has("selected", "options") {
			setQuiet(&live, func() { rg.SetSelected(bc.Str(n, "selected", "")) })
		}
		rg.Refresh()
		return nil
	}), nil
}

func newSlider(bc *render.BuildContext, n *scene.Node) (render.Live, error) {
	min := bc.Num(n, "min", 0)
	max := bc.Num(n, "max", 100)
	s := widget.NewSlider(min, max)
	s.Step = bc.Num(n, "step", 1)
	var live bool
	s.OnChanged = func(v float64) {
		if live {
			bc.Emit(n.ID, "changed", map[string]any{"value": v})
		}
	}
	s.SetValue(bc.Num(n, "value", 0))
	live = true
	return newLeaf(s, func(n *scene.Node, f scene.Fields) error {
		s.Min = bc.Num(n, "min", 0)
		s.Max = bc.Num(n, "max", 100)
		s.Step = bc.Num(n, "step", 1)
		if fields(f).has("value") {
			setQuiet(&live, func() { s.SetValue(bc.Num(n, "value", 0)) })
		}
		s.Refresh()
		return nil
	}), nil
}
