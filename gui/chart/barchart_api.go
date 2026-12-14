package risorchart

import (
	"context"
	"fmt"
	"image/color"

	"github.com/uidbz/fynerisor/gui/guithread"
)

// The exported series API of the bar chart: the data, the colours, the error
// whiskers and the horizontal reference lines a page or a host drives. As in
// the other chart files, every operation marshals onto the GUI thread and
// waits; a nil colour means the chart's default and red is the reference-line
// default.

// SetValues replaces the bar values, keeping the chart's labels.
func (g *BarChart) SetValues(ctx context.Context, values []float64) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if len(values) != len(g.labels) {
			err = fmt.Errorf("chart error: values length %d does not match labels length %d", len(values), len(g.labels))
			return
		}
		g.updateData(g.labels, values)
	}); derr != nil {
		return derr
	}
	return err
}

// SetData replaces both the labels and the values.
func (g *BarChart) SetData(ctx context.Context, labels []string, values []float64) error {
	if len(labels) != len(values) {
		return fmt.Errorf("chart error: labels and values must have same length (got %d labels, %d values)", len(labels), len(values))
	}
	return guithread.DoAndWaitContext(ctx, func() { g.updateData(labels, values) })
}

// SetValue sets one bar's value.
func (g *BarChart) SetValue(ctx context.Context, i int, v float64) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if i < 0 || i >= len(g.values) {
			err = fmt.Errorf("chart error: index %d out of range [0, %d)", i, len(g.values))
			return
		}
		g.values[i] = v
		g.clearHover()
		g.recomputeDomains()
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetLabel sets one bar's label.
func (g *BarChart) SetLabel(ctx context.Context, i int, label string) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if i < 0 || i >= len(g.labels) {
			err = fmt.Errorf("chart error: index %d out of range [0, %d)", i, len(g.labels))
			return
		}
		g.labels[i] = label
		g.clearHover()
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetColor sets the chart's base bar colour.
func (g *BarChart) SetColor(ctx context.Context, col color.Color) error {
	return guithread.DoAndWaitContext(ctx, func() {
		g.baseColor = col
		g.refresh()
	})
}

// SetBarColor sets one bar's colour, overriding the base colour.
func (g *BarChart) SetBarColor(ctx context.Context, i int, col color.Color) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if i < 0 || i >= len(g.values) {
			err = fmt.Errorf("chart error: index %d out of range [0, %d)", i, len(g.values))
			return
		}
		for len(g.colors) <= i {
			g.colors = append(g.colors, nil)
		}
		g.colors[i] = col
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetErrorBars sets symmetric error whiskers per bar (regression-coefficient
// confidence intervals, for example); an empty slice clears them.
func (g *BarChart) SetErrorBars(ctx context.Context, errs []float64) error {
	if len(errs) != 0 {
		for _, e := range errs {
			if e < 0 {
				return fmt.Errorf("chart error: error bar sizes must be >= 0 (got %v)", e)
			}
		}
	}
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if len(errs) != 0 && len(errs) != len(g.values) {
			err = fmt.Errorf("chart error: %d error bars for %d bars", len(errs), len(g.values))
			return
		}
		g.errBars = errs
		g.recomputeDomains()
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// AddHLine adds a horizontal reference line spanning the bars (a T2 or Q
// control limit) at y. A nil colour is red and width 0 is the default width.
func (g *BarChart) AddHLine(ctx context.Context, y float64, col color.Color, width float32) error {
	if width < 0 || width > 20 {
		return fmt.Errorf("chart error: AddHLine: line width must be in [0, 20] (got %v)", width)
	}
	if col == nil {
		col = colorRed
	}
	if width == 0 {
		width = 1.5
	}
	return guithread.DoAndWaitContext(ctx, func() {
		g.hLines = append(g.hLines, hLine{y: y, col: col, width: width})
		g.recomputeDomains()
		g.refresh()
	})
}

// HLineCount is the number of horizontal reference lines currently drawn.
func (g *BarChart) HLineCount(ctx context.Context) (int, error) {
	var n int
	if err := guithread.DoAndWaitContext(ctx, func() { n = len(g.hLines) }); err != nil {
		return 0, err
	}
	return n, nil
}

// RemoveHLines removes every horizontal reference line.
func (g *BarChart) RemoveHLines(ctx context.Context) error {
	return guithread.DoAndWaitContext(ctx, func() {
		g.hLines = nil
		g.recomputeDomains()
		g.refresh()
	})
}
