package scene3_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// The M0 deliverable: run/compile timing measured on fynerisor's own pages,
// not synthetic fixtures. The page under test is the repo's shipped scene
// example (examples/44-scene-page/page.scene.json) used verbatim, with its
// declarative hotspot actions and its {do: "call", handler: "hello"} wiring;
// the sidecar below is the v3 version of that example's page.risor.

// page44Script is the v3 sidecar for examples/44-scene-page. v2 bound hello
// through page.Bind and set two nodes; v3 returns the same two writes as
// data actions and keeps the tap count in host state.
const page44Script = `
export const init = (doc: Doc, state: State): Outcome => {
  state: {taps: state.taps},
  actions: [{do: "set", node: "title", prop: "text", value: "Scene example — ready"}],
};

/** The "Call the script" button: v3 port of the example's page.risor hello. */
export const hello = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {taps: state.taps + 1},
  actions: [
    {do: "set", node: "title", prop: "text", value: "Hello from the v3 sidecar"},
    {do: "set", node: "light", prop: "fill", value: "#22c55e"},
    {do: "status", text: "hello ran"},
  ],
};
`

func page44Config() scene3.Config {
	return scene3.Config{
		Version:      "3.0",
		StateText:    `{taps: int}`,
		InitialState: map[string]any{"taps": int64(0)},
	}
}

func example44Doc(tb testing.TB) []byte {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "examples", "44-scene-page", "page.scene.json"))
	if err != nil {
		tb.Skipf("example page not available: %v", err)
	}
	return b
}

// BenchmarkOpenPage44 measures the full page open: decode, doc→data
// snapshot, env build, sidecar parse+typecheck, and the renderer tree.
// This is what page navigation costs with the v3 kernel.
func BenchmarkOpenPage44(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	doc := example44Doc(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p, err := scene3.New(doc, page44Script, page44Config())
		if err != nil {
			b.Fatal(err)
		}
		p.Close()
	}
}

// BenchmarkOpenPage44NoScript opens the same page with a minimal program
// (the entries grammar needs at least one entry). The delta from
// BenchmarkOpenPage44 is the v3 cost proper: env build plus
// parse+typecheck of the real page script.
func BenchmarkOpenPage44NoScript(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	doc := example44Doc(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p, err := scene3.New(doc, "export const _noop = (): int => 1;", page44Config())
		if err != nil {
			b.Fatal(err)
		}
		p.Close()
	}
}

// BenchmarkInitPage44 measures the first run of the page (one CallRecord
// with {doc, state} plus action application), excluding open cost.
func BenchmarkInitPage44(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	doc := example44Doc(b)
	p, err := scene3.New(doc, page44Script, page44Config())
	if err != nil {
		b.Fatal(err)
	}
	defer p.Close()
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := p.Init(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkDispatchPage44 measures one event run: per-event context,
// CallRecord with {doc, state, ev}, outcome conform, state store, and
// action application — the tap-to-action latency the user feels.
func BenchmarkDispatchPage44(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	doc := example44Doc(b)
	p, err := scene3.New(doc, page44Script, page44Config())
	if err != nil {
		b.Fatal(err)
	}
	defer p.Close()
	if err := p.Init(context.Background()); err != nil {
		b.Fatal(err)
	}
	ev := map[string]any{"kind": "tapped", "node": "hello"}
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := p.Dispatch(ctx, "hello", ev); err != nil {
			b.Fatal(err)
		}
	}
}

// wideDoc builds a page with n label rows: the shape of a real data page
// (a table of items). Used to separate document-size cost from v3 cost.
func wideDoc(n int) []byte {
	var sb strings.Builder
	sb.WriteString(`{"format": "fynerisor.scene/1", "title": "wide", "root": {"id": "root", "type": "vbox", "children": [`)
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"id": "row%d", "type": "label", "props": {"text": "Row %d"}}`, i, i)
	}
	sb.WriteString(`]}}`)
	return []byte(sb.String())
}

// Two handlers with identical work: one takes the whole doc, one does not.
// CallRecord conforms the whole input record against the entry's types on
// every run, so the doc parameter — not the handler body — is what makes
// per-event cost grow with document size. Pages that do not read the doc
// should leave the parameter off.
const wideScript = `
export const onTap = (doc: Doc, state: State, ev: Event): Outcome => {
  state: {taps: state.taps + 1},
  actions: [{do: "set", node: "row0", prop: "text", value: "tapped " + string(state.taps + 1)}],
};

export const onTapNoDoc = (state: State, ev: Event): Outcome => {
  state: {taps: state.taps + 1},
  actions: [{do: "set", node: "row0", prop: "text", value: "tapped " + string(state.taps + 1)}],
};
`

func wideConfig() scene3.Config {
	return scene3.Config{
		Version:      "3.0",
		StateText:    `{taps: int}`,
		InitialState: map[string]any{"taps": int64(0)},
	}
}

// BenchmarkOpenWide200 shows how open cost grows with document size: the
// doc→data snapshot and the Fyne tree scale with the doc, the v3 part does
// not (the script is the same size).
func BenchmarkOpenWide200(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	doc := wideDoc(200)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p, err := scene3.New(doc, wideScript, wideConfig())
		if err != nil {
			b.Fatal(err)
		}
		p.Close()
	}
}

// BenchmarkDispatchWide200 measures a per-event run on a 200-row page with
// the doc parameter present: CallRecord conforms the whole input record per
// run, so this grows with document size (~1.5 µs per node on this machine).
func BenchmarkDispatchWide200(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	p, err := scene3.New(wideDoc(200), wideScript, wideConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer p.Close()
	ev := map[string]any{"kind": "tapped", "node": "row1"}
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := p.Dispatch(ctx, "onTap", ev); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkDispatchWide200NoDoc is the scaling fix: with the doc parameter
// dropped, per-event cost on the same 200-row page matches the small page —
// event cost then does not grow with document size.
func BenchmarkDispatchWide200NoDoc(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	p, err := scene3.New(wideDoc(200), wideScript, wideConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer p.Close()
	ev := map[string]any{"kind": "tapped", "node": "row1"}
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := p.Dispatch(ctx, "onTapNoDoc", ev); err != nil {
			b.Fatal(err)
		}
	}
}
