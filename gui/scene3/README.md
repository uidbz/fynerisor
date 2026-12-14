# gui/scene3 — scene pages on Risor v3

`scene3` hosts [scene documents](../../docs/SCENES.md) on **Risor v3**. It is
the v3 page kernel: the host owns a state record, and every event is one
bounded, statically checked run returning `{state, actions}`. Nothing holds a
script closure between runs.

- The **guide** (page program, events, actions, host capabilities, embedding):
  [docs/SCENE3.md](../../docs/SCENE3.md).
- The **format** (document fields, placement, components): [docs/SCENES.md](../../docs/SCENES.md).
- The **package** surface: this file.

Status: in `main` since #75 (2026-12-08), used in production. The classic
kernel (`gui/scene`, Risor v2) is still supported and receives fixes; new page
behaviour targets this package.

## Minimal host

```go
import (
    "fyne.io/fyne/v2/app"
    "github.com/uidbz/fynerisor/gui/guithread"
    "github.com/uidbz/fynerisor/gui/scene3"
)

func main() {
    guithread.Init(false)

    a := app.New()
    w := a.NewWindow("Counter")

    page, _, err := scene3.Open(docBytes, script, scene3.Config{
        Version:      "3.0",
        StateText:    `{count: int}`,
        InitialState: map[string]any{"count": int64(0)},
    }, nil, func(p *scene3.Page) {
        w.SetContent(p.View())
    })
    if err != nil {
        log.Fatal(err)
    }
    defer page.Close()

    w.ShowAndRun()
}
```

A complete runnable host is
[examples/46-scene3-page](../../examples/46-scene3-page).

## Page program

Every event is one exported entry point. The document routes to it with
`{"do":"call","handler":"on_go_tapped"}`:

```risor
export const init = (doc: Doc, state: State): Outcome => ({
    state: state,
    actions: [{do: "status", text: "ready"}],
});

export const on_go_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
    state: {...state, count: state.count + 1},
    actions: [{do: "set", node: "count", prop: "text",
               value: "count " + string(state.count + 1)}],
});
```

`Outcome` is `{state: State, actions: Action[]}`. The whole program is compiled
once, at page open, against the declared types. A type error fails `New`/`Open`
with source positions; it never reaches the UI.

## Config

```go
type Config struct {
    StateText    string
    InitialState any
    Limits       risor3.Limits
    Widgets      bool
    Registry     *render.Registry
    Assets       render.AssetResolver
    Embed        render.EmbedResolver
    Base         string
    Navigator    render.Navigator
    Opener       render.Opener
    Status       func(string)
    Decls        []risor3.Decl
    Version      string
}
```

| Field | Meaning |
|---|---|
| `StateText` | Risor type text of the page state, e.g. `{count: int, status: string}`. Empty means `map<any>`. |
| `InitialState` | Starting state value. It must conform to `StateText`; a mismatch fails `init`. |
| `Limits` | Per-run envelope. `DefaultLimits()` = 100k steps, 100k allocation units, 250 ms; use `DefaultLimitsWithDeadline(ms)` for handlers doing real data work. |
| `Widgets` | Enables the runtime widget bridge (`widget.button`, … and `node.setWidget`). Off by default; the graph is not designer-serialisable. |
| `Registry`, `Assets`, `Embed`, `Base` | Scene renderer wiring. `nil` Registry uses the standard built-in components. |
| `Navigator`, `Opener` | Host actions for `navigate`/`back` and `open`/`play`/`pause`. |
| `Status` | Status line and handler/init error sink. Must be goroutine-safe. |
| `Decls` | Host functions (`risor3.Function`) and opaque types (`risor3.OpaqueType`). |
| `Version` | Spec version to pin (`"3.0"`). Empty pins nothing. |

`Config.Decls` names must stay clear of the page contract: `Doc`, `State`,
`Event`, `Action`, `Outcome`, `Node`, `Page`, `node()`, `page()`, the core
string helpers (`trim`, `trimPrefix`, `trimSuffix`, `replaceAll`, `upper`,
`lower`, `contains`, `hasPrefix`, `hasSuffix`, `split`, `join`), and the `json`
namespace. Collisions fail at page open.

## Opening a page

Hosts should normally use `hostkit.Open` (see
[hostkit/README.md](hostkit/README.md)): it standardizes metadata, state,
data-only fallback, init and dispose. The kernel-level entry points below are
for tests, tools, and hosts that deliberately own those decisions.

### `Open`

```go
func Open(doc []byte, script string, cfg Config,
    attach, mount func(*Page)) (page *Page, initDone <-chan struct{}, err error)
```

The boot order is load-bearing:

1. `New` decodes the document, builds the view, builds the environment, and
   compiles the program. A compile error returns here, before anything is
   wired.
2. `attach(page)` connects the host’s event emitters. It runs before any page
   run, so even `init` can start host work whose answers arrive as events.
3. `mount(page)` puts `page.View()` on screen.
4. `Init` runs the `init` entry point on its own goroutine. `initDone` closes
   when it finishes. A host navigating from its GUI thread must not run `Init`
   inline; see the `Page.Init` comment.

### `New` + `Init`

Use `New` directly in tests and tools that already control mounting and init:

```go
page, err := scene3.New(doc, script, cfg)
if err != nil { ... }
defer page.Close()
win.SetContent(page.View())
if err := page.Init(ctx); err != nil { ... }
```

## Page methods

| Method | Purpose |
|---|---|
| `View() *render.View` | The Fyne widget to place in a window. |
| `Init(ctx) error` | Run the `init` entry point (if any) and resolve initial bindings. Blocks like `Dispatch`. |
| `Dispatch(ctx, handler, ev) error` | Run one entry point synchronously with an event map; store state and apply actions. |
| `Call(handler, ev) bool` | Queue an entry point from the UI side (implements `render.Caller`). Never runs on the UI thread; change-style events coalesce. |
| `Flush()` | Wait for queued calls to drain (tests). |
| `State() any` | Host-side snapshot of the state record. |
| `Program()`, `Entries()` | Compiled program and its exported entry points (tooling, tests). |
| `Close()` | Stop the page; queued and later runs are discarded. |

`Dispatch` and `Init` are safe from any goroutine and serialize per page. Host
work should finish in Go and re-enter through `Dispatch` (or the event sink
from `HostBase`).

## Script environment

The environment is exactly what the host declares, plus the page contract:

- `Doc`, `DocNode`, `Place`, `Anchor`, `Style`, `Event`, `Action`, `State`,
  `Outcome` named types.
- `Node` and `Page` opaque handles: `node("id")` and `page()`.
- The `json` library group (`json.stringify`, `json.parse`).
- The core string helpers listed above.
- `Config.Decls`, including `HostBase`/`HostMethods`/`HostDecl`.

The event union, actions, handles, and property bindings are documented in
[SCENE3.md](../../docs/SCENE3.md). In short:

- `node("id")` reads `ID`, `type`, `name`, `prop`, `props`, `place`, `children`,
  `parent`, `visible`, `text`; writes with `set`, `append`, `show`, `hide`,
  `setName`, `setPlace`, `setRows`, `setCell`, `setWidget`; registers named listeners with
  `on(event, handlerName)` / `off(event)`.
- `page()` has `node`, `values`, `find`, `root`, `title`.
- A prop containing `${expr}` re-evaluates against the state after every run.

## Host records

`HostBase` is the generic half of the script-visible `host()` record: files,
JSON/CSV/text utilities, bounded `execWait`, async `startExec`/`fetch`/`fetchSave`,
file/folder/save/color choosers, confirm and message dialogs, clipboard read and
write, opening a local path with the desktop, and window drop delivery. Async
work answers as `onJob`, `onPicked` or `onConfirm` using `JobEvent`,
`PickedEvent` and `ConfirmEvent`; drops arrive as `onDropped` (`DroppedEvent`).

The script-visible methods:

| Group | Methods |
|---|---|
| files | `home read write mkdir remove exists copy writeJson` |
| data | `csvRows jsonGet jsonPath jsonRows` |
| process | `execWait` (bounded, quick commands) `startExec` (→ `onJob`) |
| network | `fetch(id, method, url, headers, body)` `fetchSave(id, url, path)` (→ `onJob`; the response body is kept even on error statuses) |
| dialogs | `pickFolder pickFile saveFile pickColor confirm info showError` (→ `onPicked`/`onConfirm`) |
| desktop | `copyText readText openPath(id, path)` (→ `onJob`) `enableDrops(handler)` `disableDrops()` |
| misc | `fmtTime` |

`enableDrops` installs a window-level drop listener, so a host that serves
several page kinds should route from its own listener instead and only call
`disableDrops` when the page goes away.

Long-lived host activity (a connection, a supervised process, a queue) publishes
`ProgressEvent(name, event, seq, msg, pct, data)`; hosts share that vocabulary so
a page watching several sources reads them one way.

`HostMethods` returns the generic method table. `HostDecl` merges it with host
methods into one opaque type and an accessor:

```go
base := scene3.NewHostBase(win)
methods := scene3.HostMethods()
methods["listJobs"] = risor3.Function{
    Type: "() => string[] !",
    Impl: func(*risor3.Call, []any) (any, error) { return jobs(), nil },
}
cfg.Decls = scene3.HostDecl("Host", "host",
    func() any { return myHost }, methods)
```

Every value handed to `host()` needs an `OpaqueType() string` marker method.
`HostBase` implements it for the base itself; a domain wrapper implements
`HostBase() *HostBase` so the generic methods can reach the base.

`DocData` converts a `scene.Document` to the v3 `Doc` value (for hosts exposing
`scene.parse` / `scene.encode`-style functions). The v3 `Doc` is data-only:
event wiring (`on`) and editor-only fields are host state and are not encoded.

## Threading

- Page runs are serialized per page on a dispatcher goroutine; they never run
  on the Fyne UI thread.
- Actions and handle reads/writes marshal to the GUI thread with the page
  context, so a closed page does not deadlock the UI.
- The host’s `Status` sink and event bridge must be safe from any goroutine.
- A page is on exactly one kernel: scene3 or classic, never both.

## Testing

```sh
go test ./gui/scene3
go test -race ./gui/scene3
go test ./examples/46-scene3-page
go run ./cmd/scene3-demo
```

The suite covers the counter/list/table pages, open ordering, compiled binding
programs, named listeners, static-check failures, coalescing, poisoned runs,
and the v2-parity event/action/handle surface. For the production testing
pattern (real files, fake backend, decode the request body), see
[docs/SCENE3.md#testing-a-page](../../docs/SCENE3.md#testing-a-page).
