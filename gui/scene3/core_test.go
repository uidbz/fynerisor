package scene3_test

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// coreDoc: a log and a label; the log is the append target, the label
// proves append is rejected on non-appending components.
const coreDoc = `{
  "format": "fynerisor.scene/1",
  "title": "core",
  "root": {"id": "root", "type": "vbox", "children": [
    {"id": "lg", "type": "log", "props": {"max": 50}},
    {"id": "lbl", "type": "label", "props": {"text": "lbl"}}
  ]}
}`

// TestCoreStringHelpers proves the kernel-declared string set every page
// gets (v3 envs carry no builtins of their own).
func TestCoreStringHelpers(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	script := `
export const probe = (doc: Doc, state: State, ev: Event): Outcome => {
  const path = replaceAll("C:\\goto\\data ", "\\", "/");
  const cleaned = trim(path);
  const joined = join(split("a,b,c", ","), "-");
  const flags = contains(cleaned, "/goto") && hasPrefix(joined, "a-") && hasSuffix(joined, "-c")
                && upper("x") == "X" && lower("Y") == "y"
                && trimPrefix("--k", "--") == "k" && trimSuffix("k--", "--") == "k";
  ({state: {ok: flags}, actions: [
    {do: "status", text: (flags && joined == "a-b-c" && cleaned == "C:/goto/data")
                         ? "core-ok" : "core-FAIL"}]})
};
`

	var status string
	page, err := scene3.New([]byte(coreDoc), script, scene3.Config{
		Version:      "3.0",
		StateText:    `{ok: bool}`,
		InitialState: map[string]any{"ok": false},
		Status:       func(s string) { status = s },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()

	if err := page.Dispatch(context.Background(), "probe", map[string]any{"kind": "tapped", "node": "lg"}); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if status != "core-ok" {
		t.Errorf("status = %q, want core-ok", status)
	}
}

// TestAppendActionAndHandle wires render.Appender into both faces of the
// kernel: the append action and node().append(); a label must report.
func TestAppendActionAndHandle(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	script := `
export const write = (doc: Doc, state: State, ev: Event): Outcome => {
  const chain = node("lg").append("handle line");
  ({state: state, actions: [
    {do: "append", node: "lg", text: "action line"},
    {do: "append", node: "lbl", text: "must fail"}]})
};
`

	var statuses []string
	page, err := scene3.New([]byte(coreDoc), script, scene3.Config{
		Version:      "3.0",
		StateText:    `{ok: bool}`,
		InitialState: map[string]any{"ok": false},
		Status:       func(s string) { statuses = append(statuses, s) },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()

	if err := page.Dispatch(context.Background(), "write", map[string]any{"kind": "tapped", "node": "lg"}); err != nil {
		t.Fatalf("write: %v", err)
	}
	var rejected, unexpected int
	for _, s := range statuses {
		if s == "append lbl: not an appending component" {
			rejected++
		} else if s != "" {
			unexpected++
			t.Logf("unexpected status: %q", s)
		}
	}
	if rejected != 1 || unexpected != 0 {
		t.Errorf("statuses = %v, want exactly the label rejection", statuses)
	}
}
