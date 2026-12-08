# Scene3: the Risor v3 page kernel

Status: **in `main` since #75 (2026-12-08), running in production.** The package
is `gui/scene3`; the package-level surface (every exported type, method and
prop) is in [gui/scene3/README.md](../gui/scene3/README.md). This document is
the *guide*: what the kernel is for, how a page is written, and how a host
embeds it.

Language direction: **Risor v3 is the way forward.** Classic (Risor v2) scene
sidecars and scripted pages keep working and are in maintenance; new behaviour
lands on the v3 kernel. See [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md) for the
port recipe and the deprecation ladder.

## One document, two kernels

A scene page is always the same artifact: a `fynerisor.scene/1` document plus a
sidecar script ([SCENES.md](SCENES.md)). What differs is the **kernel** that
runs the sidecar:

| Kernel | Package | Sidecar language | Model |
|---|---|---|---|
| classic | `gui/scene` | Risor v2 (`require(["@gui","@scene"])`) | one long-running script; closures live on; `page.Bind`, `page.Node(...)`, data bindings |
| **scene3** | `gui/scene3` | **Risor v3** (`github.com/deepnoodle-ai/risor/go/v3`) | the host owns the page state; every event is one bounded, statically checked run returning `{state, actions}` |

Both render the identical document through `scene/render`, so a document is
kernel-agnostic and can be moved between them. Which kernel a page uses is a
**host policy**, not a fynerisor policy: fynerisor ships both and chooses
neither. Hosts in practice read a marker in the document — the convention used
by the goto host is

```json
{
  "format": "fynerisor.scene/1",
  "script": "page3.risor",
  "meta": {
    "kernel": "v3",
    "kernelVersion": "3.0",
    "windowSize": "1180x780",
    "state": "{status: string, busy: bool, lastId: string}",
    "initial": "{\"status\": \"Ready\", \"busy\": false, \"lastId\": \"\"}"
  }
}
```

`state` is the Risor **type text** of the page state and must be
self-contained (it cannot reference `type` lines from the script); `initial` is
JSON (whole numbers arrive as `int`) and is the natural home for per-deployment
configuration — servers, endpoints, feature flags — which is exactly what makes
a page testable against a fake backend.

A host that does not know the v3 kernel renders such a page **data-only**: the
document still renders, the sidecar does not run, and the host says so. That is
a deliberate forward-compat property: publishing a v3 page never blanks a page
for an older client.

## The page contract

> The host owns the state record. Every event is one exported entry point that
> receives `(doc, state, event)` and returns `{state, actions}`. No closure
> outlives a run.

```risor
export const init = (doc: Doc, state: State): Outcome =>
  ({state: {count: 0}, actions: [{do: "status", text: "ready"}]});

export const on_go_tapped = (doc: Doc, state: State, ev: Event): Outcome =>
  ({state: {count: state.count + 1},
    actions: [{do: "set", node: "count", prop: "text",
               value: string(state.count + 1)}]});
```

The document routes events to entry points with `call` actions
(`"on": {"tapped": [{"do": "call", "handler": "on_go_tapped"}]}`); the handler
name must match an `export const`. The checker compiles the whole program once,
at page open, against the declared types (`Doc`, `Event`, `Action`, `Outcome`,
`State` = the document's `state` text, plus the `Node`/`Page` opaque handles).
A page with a type error never runs: it fails at open, with source positions.

### Events

`Event` is a closed union tagged by `kind`, and every field a variant declares
is always present:

- `tapped`, `doubleTapped`, `secondaryTapped` (`x`, `y`, `item`, `value`)
- `hoverIn`, `hoverOut` (`x`, `y`)
- `changed` (`value`), `selected` (`index`, `item`), `submitted` (`value`),
  `cancelled`, `clicked`
- `itemTapped`, `itemSelected` (`item`, `value`)
- `cellTapped` (`row`, `col`, `column`, `cell`, `dataRow`) — table button
  columns
- `shortcut` (`key`), `timer` (`name`), `page`

Hosts add **synthetic events** for their own asynchronous answers, and entries
declare their shapes locally:

```risor
type JobEv = {kind: "job", id: string, ok: bool, code: int, out: string,
  result: string};

export const onJob = (doc: Doc, state: State, ev: JobEv): Outcome =>
  match ev.id {
    "submit" => ...,
    _        => {state: state, actions: []},
  };
```

fynerisor fixes the vocabulary of the generic ones — `JobEvent`, `PickedEvent`,
`ConfirmEvent` (see `HostBase` below) — so a host's bridge and its pages agree
on the shape without a written protocol.

### Actions

Data, not code: `navigate`, `back`, `show`, `hide`, `toggle`, `set`
(node/prop/value), `append` (log lines), `rows` (replace table rows), `open`,
`play`, `pause`, `select`, `status` (the host's status line). `append` and
`rows` are v3-only streaming/table verbs. `navigate` resolves relative targets
against `Config.Base`.

### Handles

The imperative escape hatch, when an action would be clumsy — opaque handles
over the live page:

- `node("id")` → reads `ID type name prop props place children parent visible
  text`; writes `set append show hide setName setPlace setRows setCell`;
  dynamic listeners `on(event, handler)` / `off(event)` where `handler` is a
  **named entry point**, never a closure.
- `page()` → `node(id)`, `values()` (the form snapshot), `find(filter)`,
  `root()`, `title()`.

### Property bindings

A document prop string containing `${expr}` re-evaluates against the page state
after every run, so a handler that updates `state.status` updates every bound
label without a node write. In practice bindings are used on **string** props:
a host's document validator may reject a `${...}` template where the component
spec declares a bool or int, so typed props keep plain values in the document
and are driven by `set` actions.

## What a page can reach

v3 pages have no `http`, no file globals and no widget constructors. Everything
outside the checked run happens in Go and answers as an event.

`HostBase` (`gui/scene3/host.go`) is fynerisor's generic half of that surface,
exported as the opaque `Host` record through `host()`:

- fs: `home read write mkdir remove exists copy writeJson`
- data: `csvRows`, `jsonGet`, `jsonPath(text, "a.b.0.c")`, `jsonRows(text,
  "list", "a", "b")`
- process: `execWait` (bounded, quick commands only), `startExec` (→ `onJob`)
- network: `fetchSave(id, url, path)`, `fetch(id, method, url, headers, body)`
  — asynchronous, answers as `onJob` with `ok` (2xx), `code`, `out` (transport
  error) and `result` = the response body **even for error statuses**, because
  that is where an API explains itself
- dialogs: `pickFolder`, `pickFile` (→ `onPicked`), `confirm` (→ `onConfirm`)
- misc: `copyText`, `fmtTime`

The `json` library group is on for every page: `json.stringify(record)` is how
a page builds a request body — concatenating JSON by hand is a quoting footgun,
not a language limit. `json.parse(text)` returns `any` and throws on malformed
text; for reading service answers `jsonPath`/`jsonRows` are usually shorter.
The other opt-in groups (`time`, `math`, `base64`) are off; a host turns them
on through `Config.Decls` with `risor3.Groups(...)`. The name `json` is a
namespace: a script that binds `const json = ...` fails to compile.

Hosts add their own domain methods — a fleet runner's `lars*`, a supervisor's
`startDaemon`, and so on — and that is exactly what `Config.Decls` is for.

## Embedding

```go
base := scene3.NewHostBase(win)                 // fyne.Window for dialogs
page, initDone, err := scene3.Open(docBytes, script, scene3.Config{
    Version:      "3.0",                        // pinned spec version
    StateText:  meta["state"],                  // from the document
    InitialState: initial,
    Status:     setStatusLine,
    Base:       pageURL,
    Navigator:  nav, Opener: opener,            // scene render wiring
    Registry:   reg, Assets: assets, Embed: embed,
    Decls:      scene3.HostDecl("Host", "host",
                  func() any { return base }, scene3.HostMethods()),
}, bridge.attach, mount)
```

- `Open` is the boot ordering a host should not hand-roll: `New` (compile and
  build the view) → `attach` (the host connects its bridge: HTTP sink, job
  pump) → `mount` (the host puts `page.View()` on screen and sizes the window)
  → `Init` on its own goroutine, with `initDone` as the happens-before edge.
  A failing `init` reports through `Config.Status`, never as a blank page.
- `HostDecl` merges a host's own methods with fynerisor's generic ones into a
  **single** `Host` record, so pages see one `host()`; generic wrappers reach
  the base through the `HostBaseAccessor` interface. Any Go value handed to
  `host()` needs an `OpaqueType() string` marker method, or it converts to a
  plain map.
- Every run is bounded by `Config.Limits` (`DefaultLimits`: 100k steps, 100k
  allocation units, 250 ms deadline) — one slow handler cannot freeze the page.
  Raise the deadline deliberately (`DefaultLimitsWithDeadline`) for handlers
  that do real data work.
- Threading follows the same rule as everywhere in fynerisor
  ([CONCURRENCY.md](CONCURRENCY.md)): page state changes happen on the UI
  goroutine; host-side async work finishes in Go and re-enters the page through
  `Page.Dispatch(handler, event)` — the same door the bridge uses.

## Testing a v3 page

Compile-and-init tests are cheap and catch most document/script drift:

```sh
go run ./cmd/fynerisor check <script>      # syntax + requirement check
go test ./gui/scene3/                      # the kernel's own suite
go run ./cmd/scene3-demo                   # a live host: taps, state, actions
go run ./cmd/scene3-docs                   # dump the surface the checker sees
```

The pattern that has paid for itself in production hosts: load the **real**
app files, repoint the endpoints in `meta.initial` at a local fake server, fill
the live form widgets, and dispatch the real submit — so the request body
travels through the bridge's HTTP client and the fake *decodes* it. Note that
kernel tests do not run a host's document validator: open the page in the host
at least once, because document-level rules (e.g. no `${...}` on typed props)
only surface there.

## What v3 deliberately does not have

No `window` global (the host sizes the window: `meta.windowSize`), no
`go()`/closures (host work answers as events), no Risor data-binding objects
(state + property bindings replace them), no widget constructors (the document
plus actions plus handles is the page API), and no unbounded script runtime
(every event is one checked, limited run). Those are not gaps to close: they
are the properties that make a page analysable, diffable and safe to run at
browser scale.
