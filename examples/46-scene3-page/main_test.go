package main

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// TestPageProgram keeps the example honest: the document and the v3 program
// compile, init runs, and one event advances the host-owned state.
func TestPageProgram(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	page, err := scene3.New(pageDoc, pageScript, scene3.Config{
		Version:      "3.0",
		StateText:    `{count: int}`,
		InitialState: map[string]any{"count": int64(0)},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()

	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := page.Dispatch(context.Background(), "on_inc_tapped", map[string]any{
		"kind": "tapped", "node": "inc",
	}); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	state, ok := page.State().(map[string]any)
	if !ok {
		t.Fatalf("state is %T, want map[string]any", page.State())
	}
	if got, ok := state["count"].(float64); !ok || got != 1 {
		t.Errorf("count = %v (%T), want 1", state["count"], state["count"])
	}
}
