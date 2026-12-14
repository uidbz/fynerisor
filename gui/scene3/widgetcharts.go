package scene3

import (
	"fmt"
	"image/color"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	guicanvas "github.com/uidbz/fynerisor/gui/canvas"
	risorchart "github.com/uidbz/fynerisor/gui/chart"
)

// Chart series and geometry on a bridged chart widget.
//
// The constructors (widget.scatterChart, widget.lineChart, widget.barChart) take
// one series, which is all a static picture needs. A real analysis page draws
// what a run computed: a second series for a fitted line, per-point colours for
// classes, labels for named samples, a confidence ellipse, a control limit.
// Those are the chart kinds' own operations, re-exported here so both page
// kernels call the same implementation in gui/chart.
//
// Colours are names or #rrggbb strings, the same vocabulary the document and
// the classic scripts use. Every operation runs on the GUI thread inside
// gui/chart; the run's context is passed through, so a cancelled run stops
// waiting rather than queueing work for a page that is gone.
//
// Everything except seriesCount returns the chart handle, so a page writes one
// expression per picture rather than a statement per decoration. The series
// index gui/chart hands back is deliberately dropped: a v3 page that needs it
// reads seriesCount() before adding, which says the same thing without
// splitting the chain.

func chartHandleMethods() map[string]risor3.Function {
	return map[string]risor3.Function{
		"setPoints": {Type: "(x: float[], y: float[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			sc, lc, err := w.lineChartOwner("setPoints")
			if err != nil {
				return nil, err
			}
			xs, ys := toFloatSlice(args[1]), toFloatSlice(args[2])
			if sc != nil {
				err = sc.SetPoints(c.Context(), xs, ys)
			} else {
				err = lc.SetPoints(c.Context(), xs, ys)
			}
			if err != nil {
				return nil, err
			}
			return w, nil
		}},
		"addSeries": {Type: "(x: float[], y: float[], color?: string, lineWidth?: float, markerSize?: float) => Widget !",
			Impl: func(c *risor3.Call, args []any) (any, error) {
				w := args[0].(*widgetHandle)
				col, width, err := seriesStyle(args, 3)
				if err != nil {
					return nil, err
				}
				xs, ys := toFloatSlice(args[1]), toFloatSlice(args[2])
				// A supplied marker size is honoured even when it is 0 (markers
				// off, which is how a fitted line is drawn); an omitted one
				// leaves the chart's default.
				st := risorchart.ScatterStyle{Color: col, LineWidth: width}
				if len(args) > 5 {
					st.MarkerSize = float32(eventFloat(args[5]))
					st.MarkerSizeSet = true
				}
				switch ch := w.obj.(type) {
				case *risorchart.ScatterChart:
					if _, err := ch.AddSeries(c.Context(), xs, ys, st); err != nil {
						return nil, err
					}
				case *risorchart.LineChart:
					if _, err := ch.AddSeries(c.Context(), xs, ys, risorchart.LineStyle{Color: col, Width: width}); err != nil {
						return nil, err
					}
				default:
					return nil, chartKindErr("addSeries", "scatterChart or lineChart", w.kind)
				}
				return w, nil
			}},
		"clearSeries": {Type: "() => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			switch ch := w.obj.(type) {
			case *risorchart.ScatterChart:
				if err := ch.ClearSeries(c.Context()); err != nil {
					return nil, err
				}
			case *risorchart.LineChart:
				if err := ch.ClearSeries(c.Context()); err != nil {
					return nil, err
				}
			default:
				return nil, chartKindErr("clearSeries", "scatterChart or lineChart", w.kind)
			}
			return w, nil
		}},
		"seriesCount": {Type: "() => int !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			switch ch := w.obj.(type) {
			case *risorchart.ScatterChart:
				return ch.SeriesCount(c.Context())
			case *risorchart.LineChart:
				return ch.SeriesCount(c.Context())
			default:
				return nil, chartKindErr("seriesCount", "scatterChart or lineChart", w.kind)
			}
		}},
		"setSeriesColor": {Type: "(index: int, color: string) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			col, err := chartColor(strArg(args, 2))
			if err != nil {
				return nil, err
			}
			i := int(numArg(args, 1))
			switch ch := w.obj.(type) {
			case *risorchart.ScatterChart:
				err = ch.SetSeriesColor(c.Context(), i, col)
			case *risorchart.LineChart:
				err = ch.SetSeriesColor(c.Context(), i, col)
			default:
				return nil, chartKindErr("setSeriesColor", "scatterChart or lineChart", w.kind)
			}
			if err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setSeriesLineWidth": {Type: "(index: int, width: float) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			i, width := int(numArg(args, 1)), float32(eventFloat(args[2]))
			switch ch := w.obj.(type) {
			case *risorchart.ScatterChart:
				err := ch.SetSeriesLineWidth(c.Context(), i, width)
				if err != nil {
					return nil, err
				}
			case *risorchart.LineChart:
				err := ch.SetSeriesLineWidth(c.Context(), i, width)
				if err != nil {
					return nil, err
				}
			default:
				return nil, chartKindErr("setSeriesLineWidth", "scatterChart or lineChart", w.kind)
			}
			return w, nil
		}},
		// Marker size, per-point sizes, per-point colours and labels belong to a
		// scatter plot: they are how a page marks classes and names samples.
		"setSeriesMarkerSize": {Type: "(index: int, size: float) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			sc, err := w.scatterChart("setSeriesMarkerSize")
			if err != nil {
				return nil, err
			}
			if err := sc.SetSeriesMarkerSize(c.Context(), int(numArg(args, 1)), float32(eventFloat(args[2]))); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setSeriesMarkerSizes": {Type: "(index: int, sizes: float[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			sc, err := w.scatterChart("setSeriesMarkerSizes")
			if err != nil {
				return nil, err
			}
			fs := toFloat32Slice(args[2])
			if err := sc.SetSeriesMarkerSizes(c.Context(), int(numArg(args, 1)), fs); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setSeriesPointColors": {Type: "(index: int, colors: string[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			sc, err := w.scatterChart("setSeriesPointColors")
			if err != nil {
				return nil, err
			}
			parsed, err := chartColors(toStringSlice(args[2]))
			if err != nil {
				return nil, err
			}
			if err := sc.SetSeriesPointColors(c.Context(), int(numArg(args, 1)), parsed); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setSeriesPointLabels": {Type: "(index: int, labels: string[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			sc, err := w.scatterChart("setSeriesPointLabels")
			if err != nil {
				return nil, err
			}
			if err := sc.SetSeriesPointLabels(c.Context(), int(numArg(args, 1)), toStringSlice(args[2])); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"addHLine": {Type: "(y: float, color?: string, lineWidth?: float) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			col, width, err := seriesStyle(args, 2)
			if err != nil {
				return nil, err
			}
			y := eventFloat(args[1])
			switch ch := w.obj.(type) {
			case *risorchart.ScatterChart:
				_, err = ch.AddHLine(c.Context(), y, col, width)
			case *risorchart.LineChart:
				_, err = ch.AddHLine(c.Context(), y, col, width)
			case *risorchart.BarChart:
				err = ch.AddHLine(c.Context(), y, col, width)
			default:
				return nil, chartKindErr("addHLine", "a chart", w.kind)
			}
			if err != nil {
				return nil, err
			}
			return w, nil
		}},
		"addVLine": {Type: "(x: float, color?: string, lineWidth?: float) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			col, width, err := seriesStyle(args, 2)
			if err != nil {
				return nil, err
			}
			sc, err := w.scatterChart("addVLine")
			if err != nil {
				return nil, err
			}
			if _, err := sc.AddVLine(c.Context(), eventFloat(args[1]), col, width); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"addEllipse": {Type: "(cx: float, cy: float, rx: float, ry: float, color?: string, lineWidth?: float) => Widget !",
			Impl: func(c *risor3.Call, args []any) (any, error) {
				w := args[0].(*widgetHandle)
				col, width, err := seriesStyle(args, 5)
				if err != nil {
					return nil, err
				}
				sc, err := w.scatterChart("addEllipse")
				if err != nil {
					return nil, err
				}
				if _, err := sc.AddEllipse(c.Context(), eventFloat(args[1]), eventFloat(args[2]),
					eventFloat(args[3]), eventFloat(args[4]), col, width); err != nil {
					return nil, err
				}
				return w, nil
			}},
		"addRotatedEllipse": {Type: "(cx: float, cy: float, rx: float, ry: float, rot: float, color?: string, lineWidth?: float) => Widget !",
			Impl: func(c *risor3.Call, args []any) (any, error) {
				w := args[0].(*widgetHandle)
				col, width, err := seriesStyle(args, 6)
				if err != nil {
					return nil, err
				}
				sc, err := w.scatterChart("addRotatedEllipse")
				if err != nil {
					return nil, err
				}
				if _, err := sc.AddRotatedEllipse(c.Context(), eventFloat(args[1]), eventFloat(args[2]),
					eventFloat(args[3]), eventFloat(args[4]), eventFloat(args[5]), col, width); err != nil {
					return nil, err
				}
				return w, nil
			}},
		"setBarValues": {Type: "(values: float[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			bc, err := w.barChart("setBarValues")
			if err != nil {
				return nil, err
			}
			if err := bc.SetValues(c.Context(), toFloatSlice(args[1])); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setBarData": {Type: "(labels: string[], values: float[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			bc, err := w.barChart("setBarData")
			if err != nil {
				return nil, err
			}
			if err := bc.SetData(c.Context(), toStringSlice(args[1]), toFloatSlice(args[2])); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setBarColor": {Type: "(index: int, color: string) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			bc, err := w.barChart("setBarColor")
			if err != nil {
				return nil, err
			}
			col, err := chartColor(strArg(args, 2))
			if err != nil {
				return nil, err
			}
			if err := bc.SetBarColor(c.Context(), int(numArg(args, 1)), col); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"setErrorBars": {Type: "(errors: float[]) => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			bc, err := w.barChart("setErrorBars")
			if err != nil {
				return nil, err
			}
			if err := bc.SetErrorBars(c.Context(), toFloatSlice(args[1])); err != nil {
				return nil, err
			}
			return w, nil
		}},
		"removeHLines": {Type: "() => Widget !", Impl: func(c *risor3.Call, args []any) (any, error) {
			w := args[0].(*widgetHandle)
			bc, err := w.barChart("removeHLines")
			if err != nil {
				return nil, err
			}
			if err := bc.RemoveHLines(c.Context()); err != nil {
				return nil, err
			}
			return w, nil
		}},
	}
}

// scatterChart resolves the handle's chart, with an error a page can act on.
func (w *widgetHandle) scatterChart(op string) (*risorchart.ScatterChart, error) {
	sc, ok := w.obj.(*risorchart.ScatterChart)
	if !ok {
		return nil, chartKindErr(op, "scatterChart", w.kind)
	}
	return sc, nil
}

func (w *widgetHandle) barChart(op string) (*risorchart.BarChart, error) {
	bc, ok := w.obj.(*risorchart.BarChart)
	if !ok {
		return nil, chartKindErr(op, "barChart", w.kind)
	}
	return bc, nil
}

// lineChartOwner accepts either of the xy chart kinds, which share setPoints.
func (w *widgetHandle) lineChartOwner(op string) (*risorchart.ScatterChart, *risorchart.LineChart, error) {
	switch ch := w.obj.(type) {
	case *risorchart.ScatterChart:
		return ch, nil, nil
	case *risorchart.LineChart:
		return nil, ch, nil
	default:
		return nil, nil, chartKindErr(op, "scatterChart or lineChart", w.kind)
	}
}

func chartKindErr(op, want, got string) error {
	return fmt.Errorf("%s needs a %s (this widget is a %s)", op, want, got)
}

// seriesStyle reads the optional trailing (color, lineWidth) pair that the
// series and reference-line operations accept. An absent or empty colour means
// the chart's default; an absent width means the operation's own default.
func seriesStyle(args []any, at int) (color.Color, float32, error) {
	// A v3 host function receives exactly the arguments the call gave: an
	// omitted optional parameter is absent, not nil, so bounds come first.
	var col color.Color
	if at < len(args) {
		if s, ok := args[at].(string); ok {
			c, err := chartColor(s)
			if err != nil {
				return nil, 0, err
			}
			col = c
		}
	}
	width := float32(0)
	if at+1 < len(args) {
		width = float32(eventFloat(args[at+1]))
	}
	return col, width, nil
}

// chartColor parses the document's colour vocabulary (a name or #rrggbb); the
// empty string means "use the chart's default".
func chartColor(s string) (color.Color, error) {
	if s == "" {
		return nil, nil
	}
	c, err := guicanvas.ParseColor(s)
	if err != nil {
		return nil, fmt.Errorf("unknown color %q: %w", s, err)
	}
	return c, nil
}

// chartColors parses a per-point colour list; an empty entry uses the series
// colour, exactly as the classic SetSeriesPointColors does.
func chartColors(ss []string) ([]color.Color, error) {
	out := make([]color.Color, len(ss))
	for i, s := range ss {
		if s == "" {
			continue
		}
		c, err := chartColor(s)
		if err != nil {
			return nil, fmt.Errorf("point %d: %w", i, err)
		}
		out[i] = c
	}
	return out, nil
}

// toFloat32Slice reads a float list as the chart's per-point size list.
func toFloat32Slice(v any) []float32 {
	fs := toFloatSlice(v)
	out := make([]float32, len(fs))
	for i, f := range fs {
		out[i] = float32(f)
	}
	return out
}
