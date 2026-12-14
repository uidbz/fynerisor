package risorchart

import (
	"context"
	"fmt"
	"image/color"

	"github.com/uidbz/fynerisor/gui/guithread"
)

// The exported series API of the charts. It exists so the two page kernels
// share one implementation: the classic (v2) attributes above parse their
// script arguments and call these, and the scene3 widget bridge calls them
// directly. Everything here marshals onto the GUI thread and waits, so a
// caller never touches chart state from a script goroutine; pass a context to
// give up if the caller's run is already cancelled.
//
// A nil color.Color means "use the chart's default" - the palette entry for
// that series index for a data series, red for a reference line.

// ScatterStyle is the optional style of a scatter series. Zero values mean the
// chart's defaults: the palette colour for the series, no connecting line, and
// the standard marker size.
type ScatterStyle struct {
	Color         color.Color
	LineWidth     float32
	MarkerSize    float32 // 0 leaves the default; MarkerSizeSet overrides
	MarkerSizeSet bool
}

// scatterStyle converts a ScatterStyle plus the series index into the chart's
// internal series style.
func scatterStyle(name string, i int, st ScatterStyle) (*scatterSeries, error) {
	sr := &scatterSeries{col: paletteColor(i), markerSize: 6}
	if st.Color != nil {
		sr.col = st.Color
	}
	if st.LineWidth != 0 {
		if st.LineWidth < 0 || st.LineWidth > 20 {
			return nil, fmt.Errorf("chart error: %s: line width must be in [0, 20] (got %v)", name, st.LineWidth)
		}
		sr.lineWidth = st.LineWidth
	}
	if st.MarkerSizeSet {
		if st.MarkerSize < 0 || st.MarkerSize > 30 {
			return nil, fmt.Errorf("chart error: marker size must be in [0, 30] (got %v)", st.MarkerSize)
		}
		sr.markerSize = st.MarkerSize
	}
	return sr, nil
}

// sameLength reports the error the chart API uses when x and y disagree.
func sameLength(xs, ys []float64) error {
	if len(xs) != len(ys) {
		return fmt.Errorf("chart error: x and y values must have same length (got %d x values, %d y values)", len(xs), len(ys))
	}
	return nil
}

// seriesAt validates a series index the way the script-facing API does, so the
// message a host sees is the message a script sees.
func seriesAt(name string, i, n int) error {
	if i < 0 || i >= n {
		return fmt.Errorf("chart error: %s: series index %d out of range [0, %d)", name, i, n)
	}
	return nil
}

// SetPoints replaces the primary series' x and y values.
func (g *ScatterChart) SetPoints(ctx context.Context, xs, ys []float64) error {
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

// AddSeries appends a scatter series and returns its index.
func (g *ScatterChart) AddSeries(ctx context.Context, xs, ys []float64, st ScatterStyle) (int, error) {
	if err := sameLength(xs, ys); err != nil {
		return 0, err
	}
	idx := 0
	var err error
	derr := guithread.DoAndWaitContext(ctx, func() {
		sr, serr := scatterStyle("AddSeries", len(g.series), st)
		if serr != nil {
			err = serr
			return
		}
		sr.xvals, sr.yvals = xs, ys
		g.series = append(g.series, sr)
		idx = len(g.series) - 1
		g.clearHover()
		g.recomputeDomains()
		g.refresh()
	})
	if derr != nil {
		return 0, derr
	}
	if err != nil {
		return 0, err
	}
	return idx, nil
}

// ClearSeries removes all series except the primary one.
func (g *ScatterChart) ClearSeries(ctx context.Context) error {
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
func (g *ScatterChart) SeriesCount(ctx context.Context) (int, error) {
	var n int
	if err := guithread.DoAndWaitContext(ctx, func() { n = len(g.series) }); err != nil {
		return 0, err
	}
	return n, nil
}

// SetSeriesColor sets one series' colour.
func (g *ScatterChart) SetSeriesColor(ctx context.Context, i int, col color.Color) error {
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

// SetSeriesMarkerSize sets one series' marker size; 0 hides its markers.
func (g *ScatterChart) SetSeriesMarkerSize(ctx context.Context, i int, size float32) error {
	if size < 0 || size > 30 {
		return fmt.Errorf("chart error: marker size must be in [0, 30] (got %v)", size)
	}
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesMarkerSize", i, len(g.series)); err != nil {
			return
		}
		g.series[i].markerSize = size
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetSeriesLineWidth connects one series' points with a line of the given
// width; 0 disables the line.
func (g *ScatterChart) SetSeriesLineWidth(ctx context.Context, i int, width float32) error {
	if width < 0 || width > 20 {
		return fmt.Errorf("chart error: line width must be in [0, 20] (got %v)", width)
	}
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesLineWidth", i, len(g.series)); err != nil {
			return
		}
		g.series[i].lineWidth = width
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetSeriesMarkerSizes gives one series per-point marker sizes, overriding
// SetSeriesMarkerSize for those points; 0 hides a point.
func (g *ScatterChart) SetSeriesMarkerSizes(ctx context.Context, i int, sizes []float32) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesMarkerSizes", i, len(g.series)); err != nil {
			return
		}
		if len(sizes) != len(g.series[i].xvals) {
			err = fmt.Errorf("chart error: SetSeriesMarkerSizes: %d sizes for %d points", len(sizes), len(g.series[i].xvals))
			return
		}
		for _, s := range sizes {
			if s < 0 || s > 30 {
				err = fmt.Errorf("chart error: SetSeriesMarkerSizes: sizes must be in [0, 30] (got %v)", s)
				return
			}
		}
		g.series[i].markerSizes = sizes
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetSeriesPointColors gives one series per-point colours; a nil entry uses the
// series colour.
func (g *ScatterChart) SetSeriesPointColors(ctx context.Context, i int, cols []color.Color) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesPointColors", i, len(g.series)); err != nil {
			return
		}
		if len(cols) != len(g.series[i].xvals) {
			err = fmt.Errorf("chart error: SetSeriesPointColors: %d colors for %d points", len(cols), len(g.series[i].xvals))
			return
		}
		g.series[i].pointCols = cols
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// SetSeriesPointLabels gives one series per-point text labels; empty strings
// are skipped.
func (g *ScatterChart) SetSeriesPointLabels(ctx context.Context, i int, labels []string) error {
	var err error
	if derr := guithread.DoAndWaitContext(ctx, func() {
		if err = seriesAt("SetSeriesPointLabels", i, len(g.series)); err != nil {
			return
		}
		if len(labels) != len(g.series[i].xvals) {
			err = fmt.Errorf("chart error: SetSeriesPointLabels: %d labels for %d points", len(labels), len(g.series[i].xvals))
			return
		}
		g.series[i].pointLabels = labels
		g.refresh()
	}); derr != nil {
		return derr
	}
	return err
}

// AddHLine adds a horizontal reference line at y across the data range and
// returns its series index. Markers are off; width 0 means the default.
func (g *ScatterChart) AddHLine(ctx context.Context, y float64, col color.Color, width float32) (int, error) {
	idx := 0
	var err error
	derr := guithread.DoAndWaitContext(ctx, func() {
		x0, x1, _, _ := g.dataExtent()
		sr, serr := scatterStyle("AddHLine", len(g.series), ScatterStyle{Color: col, LineWidth: width, MarkerSize: 0, MarkerSizeSet: true})
		if serr != nil {
			err = serr
			return
		}
		if sr.lineWidth == 0 {
			sr.lineWidth = 1.5
		}
		if col == nil {
			sr.col = colorRed
		}
		sr.xvals, sr.yvals = []float64{x0, x1}, []float64{y, y}
		g.series = append(g.series, sr)
		idx = len(g.series) - 1
		g.refresh()
	})
	if derr != nil {
		return 0, derr
	}
	if err != nil {
		return 0, err
	}
	return idx, nil
}

// AddVLine adds a vertical reference line at x across the data range and
// returns its series index.
func (g *ScatterChart) AddVLine(ctx context.Context, x float64, col color.Color, width float32) (int, error) {
	idx := 0
	var err error
	derr := guithread.DoAndWaitContext(ctx, func() {
		_, _, y0, y1 := g.dataExtent()
		sr, serr := scatterStyle("AddVLine", len(g.series), ScatterStyle{Color: col, LineWidth: width, MarkerSize: 0, MarkerSizeSet: true})
		if serr != nil {
			err = serr
			return
		}
		if sr.lineWidth == 0 {
			sr.lineWidth = 1.5
		}
		if col == nil {
			sr.col = colorRed
		}
		sr.xvals, sr.yvals = []float64{x, x}, []float64{y0, y1}
		g.series = append(g.series, sr)
		idx = len(g.series) - 1
		g.refresh()
	})
	if derr != nil {
		return 0, derr
	}
	if err != nil {
		return 0, err
	}
	return idx, nil
}

// AddEllipse adds an axis-aligned ellipse centred at (cx,cy) with data-space
// radii rx/ry and returns its series index.
func (g *ScatterChart) AddEllipse(ctx context.Context, cx, cy, rx, ry float64, col color.Color, width float32) (int, error) {
	return g.AddRotatedEllipse(ctx, cx, cy, rx, ry, 0, col, width)
}

// AddRotatedEllipse adds the same ellipse turned by rot radians. A confidence
// ellipse computed from data is generally rotated, and the chart draws an
// ellipse as a sampled closed polyline either way.
func (g *ScatterChart) AddRotatedEllipse(ctx context.Context, cx, cy, rx, ry, rot float64, col color.Color, width float32) (int, error) {
	if rx <= 0 || ry <= 0 {
		return 0, fmt.Errorf("chart error: AddEllipse: radii must be > 0 (got %v, %v)", rx, ry)
	}
	idx := 0
	var err error
	derr := guithread.DoAndWaitContext(ctx, func() {
		sr, serr := scatterStyle("AddEllipse", len(g.series), ScatterStyle{Color: col, LineWidth: width, MarkerSize: 0, MarkerSizeSet: true})
		if serr != nil {
			err = serr
			return
		}
		if sr.lineWidth == 0 {
			sr.lineWidth = 1.5
		}
		sr.xvals, sr.yvals = ellipsePointsRotated(cx, cy, rx, ry, rot, 64)
		g.series = append(g.series, sr)
		idx = len(g.series) - 1
		g.recomputeDomains()
		g.refresh()
	})
	if derr != nil {
		return 0, derr
	}
	if err != nil {
		return 0, err
	}
	return idx, nil
}

// SetColor sets the primary series' colour.
func (g *ScatterChart) SetColor(ctx context.Context, col color.Color) error {
	return guithread.DoAndWaitContext(ctx, func() {
		g.series[0].col = col
		g.refresh()
	})
}

// SetMarkerSize sets the primary series' marker size; 0 hides markers.
func (g *ScatterChart) SetMarkerSize(ctx context.Context, size float32) error {
	if size < 0 || size > 30 {
		return fmt.Errorf("chart error: marker size must be in [0, 30] (got %v)", size)
	}
	return guithread.DoAndWaitContext(ctx, func() {
		g.series[0].markerSize = size
		g.refresh()
	})
}
