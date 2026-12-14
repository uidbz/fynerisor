package scene3_test

import (
	"context"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	risorchart "github.com/uidbz/fynerisor/gui/chart"
	"github.com/uidbz/fynerisor/gui/scene3"
)

// The chart series surface is what makes a bridged chart useful: a page builds
// the picture its run computed - a fitted line as a second series, class
// colours, sample labels, a confidence ellipse, control limits - and does it
// through the chart's own operations, the same ones the classic kernel drives.
//
// The assertions read the live chart objects through gui/chart's own accessors
// (SeriesCount, HLineCount), found by walking the mounted view: the test proves
// the operations reached the widget that is actually on screen, not a copy.

const chartDoc = `{
  "format": "fynerisor.scene/1",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "plot", "type": "slot", "place": {"w": 500, "h": 360}},
    {"id": "bars", "type": "slot", "place": {"w": 500, "h": 300}},
    {"id": "bad", "type": "button", "props": {"text": "wrong kind"},
     "on": {"tapped": [{"do": "call", "handler": "onBad"}]}}
  ]}
}`

const chartScript = `
// Every host call is const-bound (a v3 block is consts plus one final
// expression), and the operations that report an index - addSeries, the
// reference-line additions - bind that index without breaking the chain: the
// chart handle stays the receiver of the next call.
export const init = (doc: Doc, state: State): Outcome => {
  const sc = widget.scatterChart("Scores", "t1", "t2", [1.0, 2.0], [3.0, 4.0]);
  const fit = sc.addSeries([0.0, 3.0], [0.0, 3.0], "#ff0000", 1.5, 0.0);
  const colors = sc.setSeriesPointColors(0, ["#111111", "#222222"]);
  const labels = colors.setSeriesPointLabels(0, ["alpha", "beta"]);
  const sizes = labels.setSeriesMarkerSizes(0, [8.0, 2.0]);
  const marker = sizes.setSeriesMarkerSize(1, 5.0);
  const width = marker.setSeriesLineWidth(1, 2.0);
  const ellipse = width.addRotatedEllipse(1.5, 3.5, 0.4, 0.5, 0.61, "#888888", 1.0);
  const hline = ellipse.addHLine(3.5);
  const vline = hline.addVLine(1.5, "#00aa00", 1.0);
  const count = vline.seriesCount();
  const mounted = node("plot").setWidget(vline);

  const bc = widget.barChart("Coefficients", "beta", ["a", "b"], [1.0, -2.0]);
  const values = bc.setBarValues([1.5, -2.5]);
  const data = values.setBarData(["x", "y"], [0.5, 1.5]);
  const barCol = data.setBarColor(0, "#ff8800");
  const bars = barCol.setErrorBars([0.2, 0.3]);
  const first = bars.addHLine(1.0, "#ff0000", 2.0);
  const cleared = first.removeHLines();
  const second = cleared.addHLine(0.75);
  const barMounted = node("bars").setWidget(second);
  ({state: {}, actions: []})
};

// onBad asks a bar-chart operation of a scatter chart: the run must fail with
// an error naming the kind, and the page must stay usable.
export const onBad = (doc: Doc, state: State, ev: Event): Outcome => {
  const other = widget.scatterChart("x", "a", "b", [1.0], [2.0]);
  const mounted = node("plot").setWidget(other);
  const wrong = other.setBarValues([1.0]);
  ({state: {}, actions: []})
};
`

// mounted returns the object a slot node is showing; the chart assertions read
// the widget that is actually on screen.
func mounted(t *testing.T, page *scene3.Page, id string) fyne.CanvasObject {
	t.Helper()
	obj, ok := page.View().LiveObject(id)
	if !ok {
		t.Fatalf("no live node %q", id)
	}
	return obj
}

// findScatter walks the mounted tree for the first scatter chart.
func findScatter(o fyne.CanvasObject) *risorchart.ScatterChart {
	if c, ok := o.(*risorchart.ScatterChart); ok {
		return c
	}
	if cont, ok := o.(*fyne.Container); ok {
		for _, child := range cont.Objects {
			if got := findScatter(child); got != nil {
				return got
			}
		}
	}
	return nil
}

func findBar(o fyne.CanvasObject) *risorchart.BarChart {
	if c, ok := o.(*risorchart.BarChart); ok {
		return c
	}
	if cont, ok := o.(*fyne.Container); ok {
		for _, child := range cont.Objects {
			if got := findBar(child); got != nil {
				return got
			}
		}
	}
	return nil
}

func TestWidgetBridgeChartSeries(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var statuses []string
	page, err := scene3.New([]byte(chartDoc), chartScript, scene3.Config{
		Widgets:      true,
		InitialState: map[string]any{},
		Status:       func(s string) { statuses = append(statuses, s) },
	})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer page.Close()
	win := test.NewWindow(page.View())
	defer win.Close()
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("init: %v (statuses %v)", err, statuses)
	}
	if len(statuses) != 0 {
		t.Fatalf("init reported failures: %v", statuses)
	}

	sc := findScatter(mounted(t, page, "plot"))
	if sc == nil {
		t.Fatal("no scatter chart in the mounted slot")
	}
	// primary series + the fitted line + the ellipse + the h line + the v line
	n, err := sc.SeriesCount(context.Background())
	if err != nil {
		t.Fatalf("SeriesCount: %v", err)
	}
	if n != 5 {
		t.Errorf("series = %d, want 5 (primary, fitted line, ellipse, h line, v line)", n)
	}

	bc := findBar(mounted(t, page, "bars"))
	if bc == nil {
		t.Fatal("no bar chart in the mounted slot")
	}
	// removeHLines then one new limit: the earlier control limit is gone.
	hn, err := bc.HLineCount(context.Background())
	if err != nil {
		t.Fatalf("HLineCount: %v", err)
	}
	if hn != 1 {
		t.Errorf("bar reference lines = %d, want 1", hn)
	}
}

func TestWidgetBridgeChartWrongKind(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var statuses []string
	page, err := scene3.New([]byte(chartDoc), chartScript, scene3.Config{
		Widgets:      true,
		InitialState: map[string]any{},
		Status:       func(s string) { statuses = append(statuses, s) },
	})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer page.Close()
	win := test.NewWindow(page.View())
	defer win.Close()
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("init: %v", err)
	}

	// A bar operation on a scatter chart is a page bug, not a crash: the run
	// fails with a reason that names both the operation and what the widget
	// actually is, and the page stays usable afterwards.
	err = page.Dispatch(context.Background(), "onBad", map[string]any{"kind": "tapped", "node": "bad"})
	if err == nil {
		t.Fatal("want an error from the wrong-kind operation")
	}
	if !strings.Contains(err.Error(), "needs a barChart") || !strings.Contains(err.Error(), "scatterChart") {
		t.Errorf("err = %v, want the operation, the kind it needs and the kind it got", err)
	}
	if err := page.Dispatch(context.Background(), "onBad", map[string]any{"kind": "tapped", "node": "bad"}); err == nil {
		t.Error("the page stopped answering after one failed run")
	}
}

// The chart surface is host-gated like the rest of the widget bridge: with
// Config.Widgets off, the constructors are not in the environment at all.
func TestWidgetBridgeChartsGated(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	_, err := scene3.New([]byte(chartDoc), chartScript, scene3.Config{
		InitialState: map[string]any{},
	})
	if err == nil {
		t.Fatal("widgets built with Config.Widgets off")
	}
	if !strings.Contains(err.Error(), "widget is not defined") {
		t.Errorf("err = %v, want widget to be absent from the environment", err)
	}
}
