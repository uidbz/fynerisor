package scene3

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	"github.com/uidbz/fynerisor/gui/guithread"
)

// HostBase is the generic half of the script-visible "host" record that
// v3 pages reach through host(). It carries the capabilities every
// embedding page needs — filesystem helpers, csv/json/text utilities,
// exec (sync and async), fetch-to-disk, and modal dialogs — none of
// which know anything about the host's domain. An embedding host embeds
// or points at a HostBase, adds its domain methods to the same method
// table, and declares one merged Host record (HostDecl).
//
// The async capabilities follow the bridge contract: start work on a
// host goroutine and answer by dispatching a synthetic page event
// (onJob / onPicked / onConfirm); they never block a run. The event
// shapes are exported constructors (JobEvent, PickedEvent, ConfirmEvent)
// so domain methods reuse the same onJob vocabulary.
type HostBase struct {
	// Window hosts the modal dialogs; pick/confirm report an error
	// without one.
	Window fyne.Window

	// Emit dispatches a synthetic event onto the page. Set it to the
	// bridge's sender; it must be safe from any goroutine (Page.Dispatch
	// serializes runs itself).
	Emit func(handler string, ev map[string]any)

	// JobCtx bounds async work (startExec, fetchSave); cancelled when
	// the host page goes away so background jobs die with it. Nil means
	// Background.
	JobCtx context.Context

	// HTTP is the fetch client (auth/cookies are the host's to configure);
	// nil uses http.DefaultClient.
	HTTP *http.Client

	// Show* open the modal dialogs; tests replace them to answer without
	// a real dialog.
	ShowFolder  func(win fyne.Window, title, start string, cb func(path string))
	ShowFile    func(win fyne.Window, title, start string, cb func(path string))
	ShowSave    func(win fyne.Window, title, start string, cb func(path string))
	ShowConfirm func(win fyne.Window, title, body string, cb func(ok bool))
	ShowColor   func(win fyne.Window, title, start string, cb func(hex string))

	// OpenPath hands a local path to the desktop (file manager, registered
	// application). Nil means the host cannot open paths; the script then
	// gets an onJob failure rather than a silent no-op.
	OpenPath func(path string) error

	// dropHandler is the entry point receiving dropped paths (empty means
	// drops are off).
	dropHandler string
}

// NewHostBase returns a HostBase with the fyne dialog defaults wired.
func NewHostBase(win fyne.Window) *HostBase {
	return &HostBase{
		Window:      win,
		ShowFolder:  FolderChooser,
		ShowFile:    FileChooser,
		ShowSave:    SaveFileChooser,
		ShowConfirm: showConfirmDialog,
		ShowColor:   showColorDialog,
	}
}

// OpaqueType marks *HostBase itself as the opaque "Host" receiver, for
// hosts that expose the base without a domain wrapper object. Like every
// OpaqueType marker it is a constant: the kernel must not need a read
// on the receiver. Hosts with their own receiver (the bridge pattern)
// declare their own; keep the HostDecl typeName in sync with it.
func (*HostBase) OpaqueType() string { return "Host" }

func showConfirmDialog(win fyne.Window, title, body string, cb func(ok bool)) {
	guithread.Do(func() {
		dialog.ShowConfirm(title, body, func(ok bool) { cb(ok) }, win)
	})
}

func showColorDialog(win fyne.Window, title, _ string, cb func(hex string)) {
	guithread.Do(func() {
		dialog.ShowColorPicker(title, "", func(c color.Color) {
			if c == nil {
				return
			}
			r, g, b, a := c.RGBA()
			cb(fmt.Sprintf("#%02x%02x%02x%02x", r>>8, g>>8, b>>8, a>>8))
		}, win)
	})
}

// jobCtx resolves the async job context (Background when unset).
func (h *HostBase) jobCtx() context.Context {
	if h.JobCtx != nil {
		return h.JobCtx
	}
	return context.Background()
}

// send delivers a synthetic event; a HostBase without a sink drops it.
func (h *HostBase) send(handler string, ev map[string]any) {
	if h.Emit != nil {
		h.Emit(handler, ev)
	}
}

// ---------- event vocabulary (also for domain methods) ----------

// JobEvent is the onJob answer: id names the script-side job, ok its
// success, code the process exit code (-1 when there was none), out the
// captured output/log text, result an optional payload (a daemon answer,
// a download locator).
func JobEvent(id string, ok bool, code int, out, result string) map[string]any {
	return map[string]any{"kind": "job", "id": id, "ok": ok,
		"code": int64(code), "out": out, "result": result}
}

// PickedEvent answers pickFolder/pickFile with the chosen path.
func PickedEvent(id, path string) map[string]any {
	return map[string]any{"kind": "picked", "id": id, "path": path}
}

// ConfirmEvent answers confirm with the user's answer.
func ConfirmEvent(id string, ok bool) map[string]any {
	return map[string]any{"kind": "confirm", "id": id, "ok": ok}
}

// DroppedEvent carries the paths the user dropped onto the window, in the
// order the desktop delivered them.
func DroppedEvent(paths []any) map[string]any {
	if paths == nil {
		paths = []any{}
	}
	return map[string]any{"kind": "dropped", "paths": paths}
}

// ProgressEvent reports movement in host-side work that has more than one
// step: name groups the events of one source (a supervised process, a
// transfer), event names what happened (started, progress, log, finished),
// seq orders the events within the source, msg and pct carry a human line and
// a percentage, and data carries the source's own payload as JSON text.
//
// Hosts whose domain work is long-lived publish this vocabulary rather than
// inventing a per-page shape, so a page that watches several sources reads them
// the same way.
func ProgressEvent(name, event string, seq int64, msg string, pct int64, data string) map[string]any {
	return map[string]any{"kind": "progress", "name": name, "event": event,
		"seq": seq, "msg": msg, "pct": pct, "data": data}
}

// ---------- generic implementations ----------

// Home returns the user's home directory.
func (h *HostBase) Home() (string, error) { return os.UserHomeDir() }

// Read returns a file's text.
func (h *HostBase) Read(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Write writes text, creating parent directories.
func (h *HostBase) Write(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// Mkdir creates a directory (and parents).
func (h *HostBase) Mkdir(path string) error { return os.MkdirAll(path, 0o755) }

// Remove deletes a file.
func (h *HostBase) Remove(path string) error { return os.Remove(path) }

// Exists reports whether a path exists.
func (h *HostBase) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Copy copies a file, creating the destination's parent directories.
func (h *HostBase) Copy(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

// WriteJson persists a record as indented JSON (the settings round-trip:
// write records here, read fields back with JsonGet).
func (h *HostBase) WriteJson(path string, value map[string]any) error {
	text, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, text, 0o644)
}

// CsvRows parses csv text (ragged rows allowed) into string rows.
func (h *HostBase) CsvRows(text string) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	return r.ReadAll()
}

// JsonGet returns one top-level key of a json object as text ("" when
// absent); numbers and bools are formatted, other values json-encoded.
func (h *HostBase) JsonGet(text, key string) (string, error) {
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		return "", err
	}
	v, ok := m[key]
	if !ok {
		return "", nil
	}
	return toText(v), nil
}

// JSONPath walks a dot path into decoded json ("" selects the root; a
// numeric part indexes an array) and formats the value found: strings
// pass through, numbers and bools are formatted, objects and arrays
// come back as compact json, a missing path yields "".
func (h *HostBase) JSONPath(text, path string) (string, error) {
	v, err := jsonWalk(text, path)
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", nil
	}
	return toText(v), nil
}

// JSONRows selects a json ARRAY at the dot path and returns one row per
// element: the comma-separated fields of each object, formatted like
// JSONPath formats values. Elements that are not objects fail the
// call — the caller asked for the wrong shape.
func (h *HostBase) JSONRows(text, path, fields string) ([][]string, error) {
	v, err := jsonWalk(text, path)
	if err != nil {
		return nil, err
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("jsonRows: %q is not an array", path)
	}
	keys := strings.Split(fields, ",")
	rows := make([][]string, 0, len(list))
	for _, e := range list {
		obj, ok := e.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("jsonRows: element is not an object")
		}
		row := make([]string, len(keys))
		for i, k := range keys {
			row[i] = toText(obj[strings.TrimSpace(k)])
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// jsonWalk decodes json text and follows the dot path (nil when the
// path misses).
func jsonWalk(text, path string) (any, error) {
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return nil, err
	}
	if path == "" {
		return v, nil
	}
	for _, part := range strings.Split(path, ".") {
		switch node := v.(type) {
		case map[string]any:
			v = node[part]
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(node) {
				return nil, nil
			}
			v = node[i]
		default:
			return nil, nil
		}
	}
	return v, nil
}

// CopyText places text on the system clipboard (the v2
// goto.CopyToClipboard parity), marshalled onto the GUI thread.
func (h *HostBase) CopyText(text string) {
	guithread.Do(func() {
		fyne.CurrentApp().Clipboard().SetContent(text)
	})
}

// toText renders a decoded json value as script text.
func toText(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// ExecWait runs a command inline. It is for QUICK commands only: the
// 150ms bound keeps it inside the page's per-event deadline; anything
// longer belongs in StartExec.
func (h *HostBase) ExecWait(argv []string) (map[string]any, error) {
	if len(argv) == 0 {
		return nil, errors.New("empty argv")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	out, _ := cmd.CombinedOutput()
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	return map[string]any{"code": int64(code), "out": string(out)}, nil
}

// StartExec runs a command to completion on a host goroutine; the page
// learns about it through onJob only.
func (h *HostBase) StartExec(id string, argv []string) {
	if len(argv) == 0 {
		h.send("onJob", JobEvent(id, false, -1, "empty argv", ""))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(h.jobCtx(), 30*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		out, err := cmd.CombinedOutput()
		code := -1
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		} else if err != nil {
			out = append(out, []byte("\n"+err.Error())...)
		}
		h.send("onJob", JobEvent(id, code == 0, code, string(out), ""))
	}()
}

// FetchSave downloads url to path on a host goroutine, answering with
// onJob. The body is capped at 200MB; the response must be HTTP 200.
func (h *HostBase) FetchSave(id, url, path string) {
	go func() {
		client := h.HTTP
		if client == nil {
			client = http.DefaultClient
		}
		ctx, cancel := context.WithTimeout(h.jobCtx(), 10*time.Minute)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			h.send("onJob", JobEvent(id, false, -1, err.Error(), ""))
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			h.send("onJob", JobEvent(id, false, -1, "fetch "+url+": "+err.Error(), ""))
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			h.send("onJob", JobEvent(id, false, -1,
				fmt.Sprintf("fetch %s: HTTP %d", url, resp.StatusCode), ""))
			return
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
		if err != nil {
			h.send("onJob", JobEvent(id, false, -1, "read "+url+": "+err.Error(), ""))
			return
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			h.send("onJob", JobEvent(id, false, -1, err.Error(), ""))
			return
		}
		if err := os.WriteFile(path, data, 0o755); err != nil {
			h.send("onJob", JobEvent(id, false, -1, err.Error(), ""))
			return
		}
		h.send("onJob", JobEvent(id, true, 0, fmt.Sprintf("saved %s (%d bytes)", path, len(data)), ""))
	}()
}

// Fetch performs an HTTP request on a host goroutine and answers with
// onJob: ok is the 2xx verdict, code the response status (0 when the
// request itself failed), out the transport error text, and result the
// response body — present for error statuses too, because API errors
// carry their reason in the body. Bodies are capped at 32MB. This is
// the v3 counterpart of the v2 @http global: headers and body are
// strings, JSON shaping happens with the json helpers.
func (h *HostBase) Fetch(id, method, url string, headers map[string]string, body string) {
	go func() {
		client := h.HTTP
		if client == nil {
			client = http.DefaultClient
		}
		ctx, cancel := context.WithTimeout(h.jobCtx(), 2*time.Minute)
		defer cancel()
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, url, rdr)
		if err != nil {
			h.send("onJob", JobEvent(id, false, 0, err.Error(), ""))
			return
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			h.send("onJob", JobEvent(id, false, 0, method+" "+url+": "+err.Error(), ""))
			return
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		if err != nil {
			h.send("onJob", JobEvent(id, false, resp.StatusCode, "read "+url+": "+err.Error(), ""))
			return
		}
		ok := resp.StatusCode >= 200 && resp.StatusCode < 300
		out := ""
		if !ok {
			out = fmt.Sprintf("%s %s: HTTP %d", method, url, resp.StatusCode)
		}
		h.send("onJob", JobEvent(id, ok, resp.StatusCode, out, string(data)))
	}()
}

// PickFolder opens a folder chooser; the answer is onPicked. The send is
// never inline: a chooser callback can land while a run is in progress
// (in tests it can be synchronous) and would deadlock on the page lock.
func (h *HostBase) PickFolder(id, title, start string) {
	if h.ShowFolder == nil {
		return
	}
	h.ShowFolder(h.Window, title, start, func(path string) {
		go h.send("onPicked", PickedEvent(id, path))
	})
}

// PickFile opens a file chooser; the answer is onPicked.
func (h *HostBase) PickFile(id, title, start string) {
	if h.ShowFile == nil {
		return
	}
	h.ShowFile(h.Window, title, start, func(path string) {
		go h.send("onPicked", PickedEvent(id, path))
	})
}

// Confirm opens a yes/no dialog; the answer is onConfirm.
func (h *HostBase) Confirm(id, title, body string) {
	if h.ShowConfirm == nil {
		return
	}
	h.ShowConfirm(h.Window, title, body, func(ok bool) {
		go h.send("onConfirm", ConfirmEvent(id, ok))
	})
}

// FmtTime formats unix seconds with a Go layout; 0 (never) is "".
func FmtTime(secs int64, layout string) string {
	if secs == 0 {
		return ""
	}
	return time.Unix(secs, 0).Format(layout)
}

// ---------- declarations ----------

// HostBaseAccessor lets a host whose opaque receiver is its own object
// expose the embedded base to the generic method wrappers.
type HostBaseAccessor interface {
	HostBase() *HostBase
}

// baseOf resolves the HostBase behind a script receiver: the base
// itself, or a host object that points at it.
func baseOf(v any) *HostBase {
	switch t := v.(type) {
	case *HostBase:
		return t
	case HostBaseAccessor:
		return t.HostBase()
	}
	return nil
}

func hostMethod(t string, fn func(*risor3.Call, []any) (any, error)) risor3.Function {
	return risor3.Function{Type: t, Impl: fn}
}

func strArg(args []any, i int) string { s, _ := args[i].(string); return s }

func strSliceArg(v any) []string {
	switch l := v.(type) {
	case []string:
		return l
	case []any:
		out := make([]string, 0, len(l))
		for _, e := range l {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func numArg(args []any, i int) int64 {
	switch n := args[i].(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}

// Info opens an information dialog. It is UI-only; no answer event is sent.
func (h *HostBase) Info(title, body string) {
	guithread.Do(func() { dialog.ShowInformation(title, body, h.Window) })
}

// ShowError opens an error dialog. It is UI-only; no answer event is sent.
func (h *HostBase) ShowError(title, body string) {
	guithread.Do(func() { dialog.ShowError(errors.New(body), h.Window) })
}

// ReadText returns the system clipboard text.
func (h *HostBase) ReadText() string {
	var text string
	guithread.DoAndWait(func() {
		if app := fyne.CurrentApp(); app != nil {
			text = app.Clipboard().Content()
		}
	})
	return text
}

// SaveFile opens a save-file chooser; the answer is onPicked.
func (h *HostBase) SaveFile(id, title, start string) {
	if h.ShowSave == nil {
		return
	}
	h.ShowSave(h.Window, title, start, func(path string) {
		go h.send("onPicked", PickedEvent(id, path))
	})
}

// PickColor opens a colour picker; the answer is onPicked with a hex string.
func (h *HostBase) PickColor(id, title string) {
	if h.ShowColor == nil {
		return
	}
	h.ShowColor(h.Window, title, "", func(hex string) {
		go h.send("onPicked", PickedEvent(id, hex))
	})
}

// EnableDrops makes the window's drag-and-drop feed the page: a drop is
// dispatched to handler (onDropped when empty) as a dropped event carrying the
// local paths. A page cannot wire a drop in its document, so the entry point is
// named here.
//
// A desktop window carries one drop listener. Installing this one replaces
// whatever the host had; a host that serves several page kinds should route
// from its own listener instead, and call DisableDrops when the page goes away.
func (h *HostBase) EnableDrops(handler string) {
	if handler == "" {
		handler = "onDropped"
	}
	h.dropHandler = handler
	if h.Window == nil {
		return
	}
	h.Window.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		go h.send(h.dropKind(), DroppedEvent(dropPaths(uris)))
	})
}

// DisableDrops stops feeding drops to the page and leaves the window with no
// drop listener.
func (h *HostBase) DisableDrops() {
	h.dropHandler = ""
	if h.Window != nil {
		h.Window.SetOnDropped(nil)
	}
}

func (h *HostBase) dropKind() string {
	if h.dropHandler != "" {
		return h.dropHandler
	}
	return "onDropped"
}

// dropPaths turns dropped URIs into local paths: a file URI contributes its
// path, anything else (a URI a desktop hands over for an unknown target) keeps
// its string form so the page can still show or reject it.
func dropPaths(uris []fyne.URI) []any {
	out := make([]any, 0, len(uris))
	for _, u := range uris {
		if u == nil {
			continue
		}
		if p := u.Path(); p != "" {
			out = append(out, p)
			continue
		}
		out = append(out, u.String())
	}
	return out
}

// OpenLocal opens a local path with whatever the desktop uses for it (a folder
// in the file manager, a file in its registered application). Hosts set
// OpenPath; the answer is onJob so a failure can be shown on the page.
func (h *HostBase) OpenLocal(id, path string) {
	go func() {
		if h.OpenPath == nil {
			h.send("onJob", JobEvent(id, false, -1, "openPath: not available in this host", ""))
			return
		}
		if err := h.OpenPath(path); err != nil {
			h.send("onJob", JobEvent(id, false, -1, err.Error(), ""))
			return
		}
		h.send("onJob", JobEvent(id, true, 0, "", path))
	}()
}

// HostMethods returns the generic method table, keyed by the script
// names. Hosts merge it with their domain methods into one OpaqueType.
func HostMethods() map[string]risor3.Function {
	return map[string]risor3.Function{
		"home": hostMethod("() => string !", func(_ *risor3.Call, _ []any) (any, error) {
			return os.UserHomeDir()
		}),
		"read": hostMethod("(path: string) => string !", func(_ *risor3.Call, a []any) (any, error) {
			return baseOf(a[0]).Read(strArg(a, 1))
		}),
		"write": hostMethod("(path: string, text: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			return nil, baseOf(a[0]).Write(strArg(a, 1), strArg(a, 2))
		}),
		"mkdir": hostMethod("(path: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			return nil, baseOf(a[0]).Mkdir(strArg(a, 1))
		}),
		"remove": hostMethod("(path: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			return nil, baseOf(a[0]).Remove(strArg(a, 1))
		}),
		"exists": hostMethod("(path: string) => bool", func(_ *risor3.Call, a []any) (any, error) {
			return baseOf(a[0]).Exists(strArg(a, 1)), nil
		}),
		"copy": hostMethod("(from: string, to: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			return nil, baseOf(a[0]).Copy(strArg(a, 1), strArg(a, 2))
		}),
		"writeJson": hostMethod("(path: string, value: map<any>) => null", func(_ *risor3.Call, a []any) (any, error) {
			rec, ok := a[2].(map[string]any)
			if !ok {
				return nil, errors.New("writeJson: value is not a record")
			}
			return nil, baseOf(a[0]).WriteJson(strArg(a, 1), rec)
		}),
		"csvRows": hostMethod("(text: string) => string[][] !", func(_ *risor3.Call, a []any) (any, error) {
			rows, err := baseOf(a[0]).CsvRows(strArg(a, 1))
			if err != nil {
				return nil, err
			}
			out := make([]any, len(rows))
			for i, row := range rows {
				cells := make([]any, len(row))
				for j, c := range row {
					cells[j] = c
				}
				out[i] = cells
			}
			return out, nil
		}),
		"jsonGet": hostMethod("(text: string, key: string) => string !", func(_ *risor3.Call, a []any) (any, error) {
			return baseOf(a[0]).JsonGet(strArg(a, 1), strArg(a, 2))
		}),
		"jsonPath": hostMethod("(text: string, path: string) => string !", func(_ *risor3.Call, a []any) (any, error) {
			return baseOf(a[0]).JSONPath(strArg(a, 1), strArg(a, 2))
		}),
		"jsonRows": hostMethod("(text: string, path: string, fields: string) => string[][] !",
			func(_ *risor3.Call, a []any) (any, error) {
				rows, err := baseOf(a[0]).JSONRows(strArg(a, 1), strArg(a, 2), strArg(a, 3))
				if err != nil {
					return nil, err
				}
				out := make([]any, len(rows))
				for i, row := range rows {
					cells := make([]any, len(row))
					for j, c := range row {
						cells[j] = c
					}
					out[i] = cells
				}
				return out, nil
			}),
		"copyText": hostMethod("(text: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).CopyText(strArg(a, 1))
			return nil, nil
		}),
		"enableDrops": hostMethod("(handler: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).EnableDrops(strArg(a, 1))
			return nil, nil
		}),
		"disableDrops": hostMethod("() => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).DisableDrops()
			return nil, nil
		}),
		"openPath": hostMethod("(id: string, path: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).OpenLocal(strArg(a, 1), strArg(a, 2))
			return nil, nil
		}),
		"fetch": hostMethod("(id: string, method: string, url: string, headers: map<any>, body: string) => null",
			func(_ *risor3.Call, a []any) (any, error) {
				hdrs := map[string]string{}
				if m, ok := a[4].(map[string]any); ok {
					for k, v := range m {
						hdrs[k] = toText(v)
					}
				}
				baseOf(a[0]).Fetch(strArg(a, 1), strings.ToUpper(strArg(a, 2)),
					strArg(a, 3), hdrs, strArg(a, 5))
				return nil, nil
			}),
		// execWait is for quick commands only (the run deadline is the
		// bound); anything longer goes through startExec.
		"execWait": hostMethod("(argv: string[]) => {code: int, out: string} !", func(_ *risor3.Call, a []any) (any, error) {
			return baseOf(a[0]).ExecWait(strSliceArg(a[1]))
		}),
		"startExec": hostMethod("(id: string, argv: string[]) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).StartExec(strArg(a, 1), strSliceArg(a[2]))
			return nil, nil
		}),
		"fetchSave": hostMethod("(id: string, url: string, path: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).FetchSave(strArg(a, 1), strArg(a, 2), strArg(a, 3))
			return nil, nil
		}),
		"pickFolder": hostMethod("(id: string, title: string, start: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).PickFolder(strArg(a, 1), strArg(a, 2), strArg(a, 3))
			return nil, nil
		}),
		"pickFile": hostMethod("(id: string, title: string, start: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).PickFile(strArg(a, 1), strArg(a, 2), strArg(a, 3))
			return nil, nil
		}),
		"confirm": hostMethod("(id: string, title: string, body: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).Confirm(strArg(a, 1), strArg(a, 2), strArg(a, 3))
			return nil, nil
		}),
		"info": hostMethod("(title: string, body: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).Info(strArg(a, 1), strArg(a, 2))
			return nil, nil
		}),
		"showError": hostMethod("(title: string, body: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).ShowError(strArg(a, 1), strArg(a, 2))
			return nil, nil
		}),
		"readText": hostMethod("() => string", func(_ *risor3.Call, a []any) (any, error) {
			return baseOf(a[0]).ReadText(), nil
		}),
		"saveFile": hostMethod("(id: string, title: string, start: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).SaveFile(strArg(a, 1), strArg(a, 2), strArg(a, 3))
			return nil, nil
		}),
		"pickColor": hostMethod("(id: string, title: string) => null", func(_ *risor3.Call, a []any) (any, error) {
			baseOf(a[0]).PickColor(strArg(a, 1), strArg(a, 2))
			return nil, nil
		}),
		"fmtTime": hostMethod("(secs: int, layout: string) => string", func(_ *risor3.Call, a []any) (any, error) {
			return FmtTime(numArg(a, 1), strArg(a, 2)), nil
		}),
	}
}

// HostDecl declares one merged host record plus its accessor: methods is
// the complete table (generic merged with domain), instance returns the
// opaque receiver the methods get. The accessor name ("host") is how
// scripts reach the record; like every OpaqueType the receiver must not
// read on the Go side beyond method dispatch.
func HostDecl(typeName, accessorName string, instance func() any,
	methods map[string]risor3.Function) []risor3.Decl {
	return []risor3.Decl{
		risor3.OpaqueType{Name: typeName, Methods: methods},
		risor3.Function{
			Name: accessorName,
			Type: "() => " + typeName,
			Impl: func(_ *risor3.Call, _ []any) (any, error) {
				return instance(), nil
			},
		},
	}
}
