package scene3_test

import (
	"context"
	"errors"
	"testing"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"
	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// hostJob is a host-owned opaque value; scripts only ever see it as "Job".
// Like scene3's own handles, OpaqueType is a constant that does not read
// the receiver.
type hostJob struct{ lines []string }

func (*hostJob) OpaqueType() string { return "Job" }

// TestHostDeclsExtension proves the Config.Decls extension point: the
// embedding host injects a host function plus an opaque type, and that
// opaque state lives in Go and persists across runs (design 19-11). This
// is the exact shape the goto pilot bridge uses to hand a v3 page its
// job runner, daemon bridge and settings access.
func TestHostDeclsExtension(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	job := &hostJob{}

	decls := []risor3.Decl{
		risor3.OpaqueType{Name: "Job", Methods: map[string]risor3.Function{
			"feed": {Type: "(line: string) => int", Impl: func(_ *risor3.Call, args []any) (any, error) {
				h := args[0].(*hostJob)
				line, _ := args[1].(string)
				h.lines = append(h.lines, line)
				return int64(len(h.lines)), nil
			}},
			"last": {Type: "() => string !", Impl: func(_ *risor3.Call, args []any) (any, error) {
				h := args[0].(*hostJob)
				if len(h.lines) == 0 {
					return nil, errors.New("job has no lines")
				}
				return h.lines[len(h.lines)-1], nil
			}},
		}},
		// The accessor: fallible type `() => Job !` so scripts chain without
		// null-handling (same convention as node()).
		risor3.Function{Name: "job", Type: "() => Job !", Impl: func(_ *risor3.Call, _ []any) (any, error) {
			return job, nil
		}},
	}

	// The sidecar drives the runner across runs; a later run reads what
	// earlier runs fed through the host-held opaque value.
	script := `
export const feed = (state: State, ev: {kind: "tapped", node: string}): Outcome => {
  const n = job().feed(ev.node);
  ({state: {count: state.count + int(n)}, actions: []})
};

export const report = (state: State, ev: {kind: "tapped"}): Outcome =>
  {state: state, actions: [{do: "status",
    text: job().last() + ":" + string(state.count)}]};
`

	var status string
	page, err := scene3.New([]byte(counterDoc), script, scene3.Config{
		Version:      "3.0",
		StateText:    `{count: int}`,
		InitialState: map[string]any{"count": int64(0)},
		Decls:        decls,
		Status:       func(s string) { status = s },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()

	ctx := context.Background()
	if err := page.Dispatch(ctx, "feed", map[string]any{"kind": "tapped", "node": "hello"}); err != nil {
		t.Fatalf("feed 1: %v", err)
	}
	if err := page.Dispatch(ctx, "feed", map[string]any{"kind": "tapped", "node": "second"}); err != nil {
		t.Fatalf("feed 2: %v", err)
	}
	if got := len(job.lines); got != 2 {
		t.Errorf("host job lines = %d, want 2", got)
	}

	// The report run sees both earlier runs' writes: count = 1 + 2 = 3,
	// last line "second".
	if err := page.Dispatch(ctx, "report", map[string]any{"kind": "tapped"}); err != nil {
		t.Fatalf("report: %v", err)
	}
	if status != "second:3" {
		t.Errorf("status after report = %q, want %q", status, "second:3")
	}
}
