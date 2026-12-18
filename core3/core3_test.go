package core3

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	risor "github.com/deepnoodle-ai/risor/go/v3"
)

func newRT(t *testing.T, opts ...Option) (*Runtime, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errb bytes.Buffer
	rt, err := New(append([]Option{WithStdout(&out), WithStderr(&errb)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return rt, &out, &errb
}

func TestPrintOrderAndFormat(t *testing.T) {
	rt, out, errb := newRT(t)
	v, err := rt.Run(context.Background(), `
const _ = print("a", 1, true, null);
const _ = print({k: [1, 2]});
const _ = eprint("warn");
"done"
`, "t", nil)
	if err != nil {
		t.Fatal(err)
	}
	if v != "done" {
		t.Errorf("result = %#v", v)
	}
	if got, want := out.String(), "a 1 true null\n{\"k\":[1,2]}\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if errb.String() != "warn\n" {
		t.Errorf("stderr = %q", errb.String())
	}
}

func TestCheckErrorBeforeAnyHostCall(t *testing.T) {
	rt, out, _ := newRT(t)
	_, err := rt.Compile("const _ = print(\"x\");\nconst y = nope;\ny", "run.script")
	var ce *Error
	if !errors.As(err, &ce) {
		t.Fatalf("want *Error, got %T %v", err, err)
	}
	if out.Len() != 0 {
		t.Error("nothing may run at compile time")
	}
	p := ce.Pretty()
	if !strings.Contains(p, "run.script") || !strings.Contains(p, "nope") {
		t.Errorf("pretty = %q", p)
	}
	if !strings.HasPrefix(ce.Error(), "run.script: ") {
		t.Errorf("one-line = %q", ce.Error())
	}
}

func TestParseErrorLetHint(t *testing.T) {
	rt, _, _ := newRT(t)
	_, err := rt.Compile("let x = 1\nx", "s")
	if err == nil || !strings.Contains(err.Error(), "const") {
		t.Fatalf("err = %v", err)
	}
}

type slow struct{}

func (*slow) OpaqueType() string { return "Slow" }
func (*slow) Wait(ctx context.Context, ms int64) (string, error) {
	select {
	case <-time.After(time.Duration(ms) * time.Millisecond):
		return "ok", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestCancelReachesHostCall(t *testing.T) {
	rt, _, _ := newRT(t, WithDecls(
		risor.Methods[*slow]("Slow", risor.ForMethod("Wait", risor.Signature("(ms: int) => string !"))),
		risor.Var("slow", "Slow"),
	))
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := rt.Run(ctx, `slow.wait(5000)`, "t", map[string]any{"slow": &slow{}})
	if err == nil || time.Since(start) > 2*time.Second {
		t.Fatalf("err=%v after %v", err, time.Since(start))
	}
	// no default deadline: a short call longer than any default would be fine
	v, err := rt.Run(context.Background(), `slow.wait(300)`, "t", map[string]any{"slow": &slow{}})
	if err != nil || v != "ok" {
		t.Fatalf("v=%v err=%v", v, err)
	}
}

func TestTryCatch(t *testing.T) {
	rt, _, _ := newRT(t, WithDecls(
		risor.Func("boom", func() (string, error) { return "", errors.New("kaput") }),
	))
	v, err := rt.Run(context.Background(), `try { boom() } catch (e) { "recovered" }`, "t", nil)
	if err != nil || v != "recovered" {
		t.Fatalf("v=%v err=%v", v, err)
	}
}
