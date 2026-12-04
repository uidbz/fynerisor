package scene3_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/test"
	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// sinkHost collects the synthetic events a HostBase emits.
type sinkHost struct {
	base *scene3.HostBase
	evs  chan map[string]any
}

func newSinkHost() *sinkHost {
	h := &sinkHost{evs: make(chan map[string]any, 32)}
	h.base = scene3.NewHostBase(nil)
	h.base.Emit = func(handler string, ev map[string]any) {
		ev = map[string]any{"handler": handler, "ev": ev}
		h.evs <- ev
	}
	return h
}

// waitEvent drains events until one carries kind k (each event wrapper:
// {handler, ev}); returns the inner event.
func (h *sinkHost) waitEvent(t *testing.T, k string) map[string]any {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case w := <-h.evs:
			ev := w["ev"].(map[string]any)
			if ev["kind"] == k {
				return ev
			}
		case <-deadline:
			t.Fatalf("no %q event within 5s", k)
		}
	}
}

func call(t *testing.T, name string, args ...any) any {
	t.Helper()
	fn := scene3.HostMethods()[name]
	out, err := fn.Impl(nil, args)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

func TestHostMethodWrappers(t *testing.T) {
	dir := t.TempDir()
	base := scene3.NewHostBase(nil)

	call(t, "write", base, filepath.Join(dir, "sub", "a.txt"), "hello")
	if v := call(t, "read", base, filepath.Join(dir, "sub", "a.txt")); v != "hello" {
		t.Fatalf("read = %v", v)
	}
	if v := call(t, "exists", base, filepath.Join(dir, "sub", "a.txt")); v != true {
		t.Fatalf("exists = %v", v)
	}
	call(t, "copy", base, filepath.Join(dir, "sub", "a.txt"), filepath.Join(dir, "b.txt"))
	call(t, "remove", base, filepath.Join(dir, "sub", "a.txt"))
	if v := call(t, "exists", base, filepath.Join(dir, "sub", "a.txt")); v != false {
		t.Fatalf("exists after remove = %v", v)
	}
	call(t, "writeJson", base, filepath.Join(dir, "s.json"),
		map[string]any{"dir": "/x", "count": int64(3)})
	text, err := os.ReadFile(filepath.Join(dir, "s.json"))
	if err != nil {
		t.Fatal(err)
	}
	if v := call(t, "jsonGet", base, string(text), "count"); v != "3" {
		t.Fatalf("jsonGet count = %v", v)
	}
	if v := call(t, "jsonGet", base, string(text), "absent"); v != "" {
		t.Fatalf("jsonGet absent = %v", v)
	}

	rows := call(t, "csvRows", base, "a,b\nc")
	rr := rows.([]any)
	if len(rr) != 2 || len(rr[0].([]any)) != 2 || len(rr[1].([]any)) != 1 {
		t.Fatalf("csvRows ragged = %v", rows)
	}

	if v := call(t, "fmtTime", base, int64(0), "15:04"); v != "" {
		t.Fatalf("fmtTime(0) = %q", v)
	}
	if v := call(t, "fmtTime", base, int64(1700000000), "2006-01-02"); v != "2023-11-14" {
		t.Fatalf("fmtTime = %q", v)
	}
}

func TestHostExecAndWait(t *testing.T) {
	base := scene3.NewHostBase(nil)
	res := call(t, "execWait", base, []any{"sh", "-c", "echo hi"}).(map[string]any)
	if res["code"] != int64(0) || !strings.Contains(res["out"].(string), "hi") {
		t.Fatalf("execWait = %v", res)
	}

	h := newSinkHost()
	h.base.StartExec("j1", []string{"sh", "-c", "echo done"})
	ev := h.waitEvent(t, "job")
	if ev["id"] != "j1" || ev["ok"] != true || !strings.Contains(ev["out"].(string), "done") {
		t.Fatalf("onJob = %v", ev)
	}
	h.base.StartExec("j2", nil)
	if ev := h.waitEvent(t, "job"); ev["id"] != "j2" || ev["ok"] != false {
		t.Fatalf("empty argv onJob = %v", ev)
	}
}

func TestHostFetchSave(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "404") {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("payload"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	base := scene3.NewHostBase(nil)
	base.HTTP = srv.Client()
	h := &sinkHost{base: base, evs: make(chan map[string]any, 8)}
	base.Emit = func(handler string, ev map[string]any) {
		h.evs <- map[string]any{"handler": handler, "ev": ev}
	}

	path := filepath.Join(dir, "out", "f.bin")
	base.FetchSave("d1", srv.URL+"/file", path)
	ev := h.waitEvent(t, "job")
	if ev["ok"] != true {
		t.Fatalf("fetchSave onJob = %v", ev)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "payload" {
		t.Fatalf("saved file = %q, %v", data, err)
	}

	base.FetchSave("d2", srv.URL+"/404", filepath.Join(dir, "g.bin"))
	if ev := h.waitEvent(t, "job"); ev["ok"] != false || ev["id"] != "d2" {
		t.Fatalf("404 fetchSave onJob = %v", ev)
	}
}

func TestHostDialogs(t *testing.T) {
	h := newSinkHost()
	h.base.ShowFolder = func(_ fyne.Window, title, start string, cb func(string)) {
		cb("/picked/folder")
	}
	h.base.ShowConfirm = func(_ fyne.Window, title, body string, cb func(bool)) {
		cb(true)
	}
	call(t, "pickFolder", h.base, "p1", "Choose", "")
	if ev := h.waitEvent(t, "picked"); ev["id"] != "p1" || ev["path"] != "/picked/folder" {
		t.Fatalf("onPicked = %v", ev)
	}
	call(t, "confirm", h.base, "c1", "Delete?", "sure?")
	if ev := h.waitEvent(t, "confirm"); ev["id"] != "c1" || ev["ok"] != true {
		t.Fatalf("onConfirm = %v", ev)
	}
}

// domainHost mirrors the embedding pattern: its own object is the opaque
// receiver; generic methods reach the base through HostBase().
type domainHost struct {
	base *scene3.HostBase
}

func (d *domainHost) HostBase() *scene3.HostBase { return d.base }
func (d *domainHost) OpaqueType() string         { return "Host" }

// TestHostDeclMergedOnPage proves the merged record on a real page:
// generic host methods plus a domain method coexist on host(), and the
// generic wrappers find the base through the accessor interface.
func TestHostDeclMergedOnPage(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	dh := &domainHost{base: scene3.NewHostBase(nil)}

	methods := scene3.HostMethods()
	methods["ping"] = risor3.Function{Type: "() => string",
		Impl: func(_ *risor3.Call, a []any) (any, error) {
			return "pong", nil
		}}

	doc := []byte(`{"format":"fynerisor.scene/1","title":"t","root":
		{"id":"root","type":"label","props":{"text":"x"}}}`)
	script := `export const init = (doc: Doc, state: State): Outcome =>
		({state: state, actions: [{do: "status", text: host().ping() + ":" +
		  host().fmtTime(0, "15:04") + ":" +
		  string(len(host().csvRows("a,b\nc")))}]});`

	var got []string
	page, err := scene3.New(doc, script, scene3.Config{
		Version:      "3.0",
		StateText:    "{n: int}",
		InitialState: map[string]any{"n": int64(0)},
		Status:       func(s string) { got = append(got, s) },
		Decls:        scene3.HostDecl("Host", "host", func() any { return dh }, methods),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer page.Close()
	if err := page.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if len(got) != 1 || got[0] != "pong::2" {
		t.Fatalf("status = %v, want [pong::2]", got)
	}
}
