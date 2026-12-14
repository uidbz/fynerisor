package risorchart

import (
	"context"
	"fmt"
	"image/color"

	"github.com/uidbz/fynerisor/gui/guithread"
)

// The exported series API of the line chart. Like the scatter chart's, it is
// the single implementation the classic attributes and the scene3 widget bridge
// both call. Every operation marshals onto the GUI thread and waits; pass a
// context to give up when the caller's run is already cancelled. A nil
// color.Color means the chart's default - the palette entry for that series, or
// red for a reference line.

// LineStyle is the optional style of a line series: nil colour means the
// palette entry for the series index, width 0 means the default width.
// The exported series API of the line chart. Like the scatter chart's, it is
// the single implementation the classic attributes and the scene3 widget bridge
// both call. Every operation marshals onto the GUI thread and waits; pass a
// context to give up when the caller's run is already cancelled. A nil
// color.Color means the chart's default - the palette entry for that series, or
// red for a reference line.

type LineStyle struct {
	Color color.Color
	Width float32
}

// SetPoints replaces the primary series' x and y values.
func (g *LineChart) SetPoints(ctx context.Context, xs, ys []float64) error {
	if err := sameLength(xs, ys); err != nil {
		return err
	}
	return guithread.DoAndWaitContext(ctx, func() {
		g.series[0].xvals, g.series[0].yvals = xs, ys
		g.clearHover()
		g.recomputeDomains()
		g.refresh()
	})
}

// AddSeries appends a line series and returns its index.
func (g *LineChart) AddSeries(ctx context.Context, xs, ys []float64, st LineStyle) (int, error) {
	if err := sameLength(xs, ys); err != nil {
		return 0, err
	}
	if st.Width < 0 || st.Width > 20 {
		return 0, fmt.Errorf("chart error: AddSeries: line width must be in [0, 20] (got %v)", st.Width)
	}
	idx := 0
	err := guithread.DoAndWaitContext(ctx, func() {
		sr := &lineSeries{col: paletteColor(len(g.series)), width: 2}
		if st.Color != nil {
			sr.col = st.Color
		}
		if st.Width != 0 {
			sr.width = st.Width
		}
		sr.xvals, sr.yvals = xs, ys
		g.series = append(g.series, sr)
		idx = len(g.series) - 1
		g.clearHover()
		g.recomputeDomains()
		g.refresh()
	})
	if err != nil {
		return 0, err
	}
	return idx, nil
}

// AddHLine adds a horizontal reference line at y across the data range (a
// control limit, for example) and returns its series index. A nil colour is
// red and width 0 is the default width.
func (g *LineChart) AddHLine(ctx context.Context, y float64, col color.Color, width float32) (int, error) {
	if width < 0 || width > 20 {
		return 0, fmt.Errorf("chart error: AddHLine: line width must be in [0, 20] (got %v)", width)
	}
	if col == nil {
		col = colorRed
	}
	if width == 0 {
		width = 1.5
	}
	idx := 0
	err := guithread.DoAndWaitContext(ctx, func() {
		x0, x1 := lineXSpan(g)
		sr := &lineSeries{col: col, width: width}
		sr.xvals, sr.yvals = []float64{x0, x1}, []float64{y, y}
		g.series = append(g.series, sr)
		idx = len(g.series) - 1
		g.recomputeDomains()
		g.refresh()
	})
	if err != nil {
		return 0, err
	}
	return idx, nil
}

// ClearSeries removes all series except the primary one.
func (g *LineChart) ClearSeries(ctx context.Context) error {
	return guithread.DoAndWaitContext(ctx, func() {
		if len(g.series) > 1 {
			g.series = g.series[:1]
			g.clearHover()
			g.recomputeDomains()
			g.refresh()
		}
	})
}

// SeriesCount is the number of plotted series (always >= 1).
func (g *LineChart) SeriesCount(ctx context.Context) (int, error) {
	var n int
	if err := guithread.DoAndWaitContext(ctx, func() { n = len(g.series) }); err != nil {
		return 0, err
	}
	return n, nil
}

// SetSeriesColor sets one series' colour.
func (g *LineChart) SetSeriesColor(ctx context.Context, i int, col color.Color) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesColor", i, len(g.series)); err != nil {
			return
		}
		g.series[i].col = col
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetSeriesLineWidth sets one series' line width.
func (g *LineChart) SetSeriesLineWidth(ctx context.Context, i int, width float32) error {
	if width < 0 || width > 20 {
		return fmt.Errorf("chart error: line width must be in [0, 20] (got %v)", width)
	}
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesLineWidth", i, len(g.series)); err != nil {
			return
		}
		g.series[i].width = width
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetColor sets the primary series' colour.
func (g *LineChart) SetColor(ctx context.Context, col color.Color) error {
	return guithread.DoAndWaitContext(ctx, func() {
		g.series[0].col = col
		g.refresh()
	})
}

// SetLineWidth sets the primary series' line width. A primary line is drawn,
// so unlike a series width its lower bound is 0.5, not 0.
func (g *LineChart) SetLineWidth(ctx context.Context, width float32) error {
	if width < 0.5 || width > 20 {
		return fmt.Errorf("chart error: line width must be in [0.5, 20] (got %v)", width)
	}
	return guithread.DoAndWaitContext(ctx, func() {
		g.series[0].width = width
		g.refresh()
	})
}
