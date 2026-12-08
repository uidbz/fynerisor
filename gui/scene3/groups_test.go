package scene3_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// TestJSONGroupIsOn proves the json library group is part of the page
// vocabulary: a page builds a request body from a record with
// json.stringify (quoting handled by the encoder, which is what pages
// would otherwise hand-roll) and reads JSON text with json.parse.
func TestJSONGroupIsOn(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	script := `
export const encode = (doc: Doc, state: State, ev: {kind: "tapped"}): Outcome => {
  const body = {parameters: {input_dir: "s3://bucket/a\"b", n: 2,
    resume: true}, task_id: "t-1"};
  ({state: state, actions: [{do: "status", text: json.stringify(body)}]})
};

export const decode = (doc: Doc, state: State, ev: {kind: "tapped"}): Outcome => {
  const v = json.parse("{\"a\": [1, 2], \"b\": \"x\"}");
  ({state: state, actions: [{do: "status", text: json.stringify(v)}]})
};
`

	var status string
	page, err := scene3.New([]byte(counterDoc), script, scene3.Config{
		Version:      "3.0",
		StateText:    `{count: int}`,
		InitialState: map[string]any{"count": int64(0)},
		Status:       func(s string) { status = s },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()

	ctx := context.Background()

	// stringify: the embedded quote is escaped, so the body stays valid.
	if err := page.Dispatch(ctx, "encode", map[string]any{"kind": "tapped"}); err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !json.Valid([]byte(status)) {
		t.Fatalf("encode status is not valid JSON: %q", status)
	}
	if !strings.Contains(status, `a\"b`) {
		t.Errorf("encode status %q does not escape the quote", status)
	}
	if !strings.Contains(status, `"n":2`) || !strings.Contains(status, `"resume":true`) {
		t.Errorf("encode status %q lost a number or a bool", status)
	}

	// parse: a JSON text becomes a value the page can re-encode (its fields
	// are `any`, so pages that read them narrow first — host().jsonPath
	// stays the shorter road for service answers).
	if err := page.Dispatch(ctx, "decode", map[string]any{"kind": "tapped"}); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var back map[string]any
	if err := json.Unmarshal([]byte(status), &back); err != nil {
		t.Fatalf("decode status %q: %v", status, err)
	}
	if back["b"] != "x" {
		t.Errorf("decoded map = %v, want b=x", back)
	}
}
