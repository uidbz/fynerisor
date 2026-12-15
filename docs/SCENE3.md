# Scene3: scene pages on Risor v3

Status: in `main` since #75 (2026-12-08), running in production. The package is
[`gui/scene3`](../gui/scene3). This is the **guide**; the exact exported Go
surface is in [gui/scene3/README.md](../gui/scene3/README.md).

> **Direction:** Risor v3 is the way forward for page behaviour. Classic
> (Risor v2) scene sidecars and widget scripts keep working and receive fixes.
> For the support policy and a page-porting recipe, see
> [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md).

## The short version

A scene page is three pieces:

1. **A document** (`page.scene.json`) — layout, properties, and event wiring.
   It contains no code.
2. **A page program** (`page3.risor`) — one exported function per event. The
   function receives the document, the current state, and the event, and
   returns the next state plus a list of actions.
3. **A Go host** — owns the window, the state type, and the things a script is
   not allowed to do directly (HTTP, files, processes).

```text
tap ──► document call action ──► exported entry point
                                   (doc, state, ev)
                                        │
                                        ▼
                                 {state, actions}
                                        │
                          host stores state, applies actions
                                        │
                                        ▼
                                    live widgets
```

The important property: **nothing survives a run.** The script does not keep
closures, widgets, or mutable globals between events. The host keeps the state
record; every event is one bounded, statically checked function call. That is
what makes a v3 page safe to load from a remote host and inspect before it runs.

## How it differs from classic

| | Classic (`gui/scene`) | **scene3 (`gui/scene3`)** |
|---|---|---|
| Language | Risor v2 | **Risor v3** |
| Script lifetime | one long-running script | one run per event |
| State | variables in closures | a **state record owned by the host** |
| Wiring | `page.Bind({on_x_tapped})` | document `{"do":"call","handler":"on_x_tapped"}` |
| Page access | `page.Node(id)` widget wrapper | actions, plus `node()` / `page()` handles |
| Outside world | `http`, `io`, `go()`, modules | `host()` capabilities, answers arrive as events |
| Failure timing | often at click time | type errors at page open; each run is bounded |

Both kernels render the **same** `fynerisor.scene/1` document through
`scene/render`. The kernel is a host decision; a page is on exactly one kernel.
Do not mix v2 and v3 idioms in one page.

## A complete page

### 1. The document

```json
{
  "format": "fynerisor.scene/1",
  "title": "Counter",
  "root": {
    "id": "root",
    "type": "vbox",
    "children": [
      {"id": "count", "type": "label", "props": {"text": "count: 0"}},
      {"id": "inc", "type": "button", "props": {"text": "Increment"},
       "on": {"tapped": [{"do": "call", "handler": "on_inc_tapped"}]}}
    ]
  }
}
```

Node IDs are lowercase letters, digits, and dashes. The `on` map is the wiring
table: event name → actions. `call` invokes a named entry point in the page
program.

The full document language (placement, containers, components, assets) is in
[SCENES.md](SCENES.md).

### 2. The page program

```risor
export const init = (doc: Doc, state: State): Outcome => ({
  state: state,
  actions: [
    {do: "set", node: "count", prop: "text", value: "count: " + string(state.count)},
  ],
});

export const on_inc_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {...state, count: state.count + 1},
  actions: [
    {do: "set", node: "count", prop: "text", value: "count: " + string(state.count + 1)},
  ],
});
```

Read it as:

- `init` runs once after the page opens. It returns the starting state and any
  actions needed to paint the first view.
- `on_inc_tapped` runs once per tap. It returns a **new** state (spread keeps
  the fields it does not change) and actions for the host to apply.
- `Outcome` is always `{state: State, actions: Action[]}`.
- The document's `call` action is what connects the button to the function
  name. If the name changes in one place, it must change in the other.

### 3. The Go host

```go
guithread.Init(false) // record main as the GUI goroutine

a := app.New()
w := a.NewWindow("Counter")

page, _, err := scene3.Open(pageDoc, pageScript, scene3.Config{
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
```

`StateText` is the Risor type of the state record. It is what turns
`state.conut` into a compile error instead of a runtime surprise. It is
optional: when omitted, the state is `map<any>`, which is convenient for a
first experiment but gives up that check.

A complete runnable version, including embedded files, is
[examples/46-scene3-page](../examples/46-scene3-page).

## How a page boots

`scene3.Open` encodes the startup order that is easy to get wrong:

```text
New          decode document, build view, build env, compile program
  │
attach       host connects its bridge (event sink, job pump, status)
  │
mount        host puts page.View() on screen
  │
Init         runs the init entry point on its own goroutine
```

- **Compile before mount.** A type error in the page program returns from
  `Open` before any host wiring or view mounting. The host decides whether to
  show an error or reopen the document data-only.
- **`init` is not run inline by `Open`.** `Open` is normally called while
  setting up the window; running `init` there would block the GUI queue that
  the run itself needs. `initDone` closes when the init event finishes.
- **`init` failures are quiet by design.** The page still opens (the document
  is data); the failure is reported through `Config.Status`. Tests should wait
  for the init answer, not just “the window appeared”.

If you do not need the attach/mount split, `scene3.New` + `page.Init(ctx)` is
the lower-level form. Use `Open` in real hosts; it is the recipe that survives
window boot and navigation.

## State

The state is a **Risor record** owned by the host. It is passed into every
entry point and returned from every entry point.

```risor
export const on_save_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {...state, busy: true, status: "Saving…"},
  actions: [{do: "set", node: "status", prop: "text", value: "Saving…"}],
});
```

Rules of thumb:

- Return a new record. `{...state, field: value}` is the short form; it keeps
  every field you did not name.
- Do not keep mutable script globals as a second state store. The host state is
  the state.
- Declare `StateText` as a record (`{count: int, status: string}`) for real
  pages. The compiler then checks field names and types in every handler.
- `StateText` must be self-contained: it cannot reference `type` declarations
  from the script. Use a literal record type, or `map<any>`.
- Initial state comes from Go (`InitialState`) or from a host convention such
  as `meta.initial` in the document. The kernel itself does not read `meta`.

The Go-side `Page.State()` snapshot is for hosts and tests. It is not a second
mutation channel; change state by returning it from a handler.

## Events

`Event` is a closed union tagged by `kind`. Every field a variant declares is
always present, so a handler can read `ev.value` without checking whether the
event kind has it.

| `kind` | Extra fields | Emitted by |
|---|---|---|
| `tapped`, `doubleTapped`, `secondaryTapped` | `x`, `y`, `item`, `value` | buttons, links, hotspots, images, shapes, icons |
| `hoverIn`, `hoverOut` | `x`, `y` | hotspots, images, shapes |
| `changed` | `value` | entry, check, select, radio, slider |
| `selected` | `index`, `item` | tabs, collections |
| `itemTapped`, `itemSelected` | `item`, `value` | tie components |
| `submitted` | `value` | entry (Enter), form submit row |
| `cancelled` | — | form cancel row |
| `clicked` | — | components that only report a click |
| `cellTapped` | `row`, `col`, `column`, `cell`, `dataRow` | table (`dataRow` is the absolute row index: from 0 for a whole table, from the window offset for a windowed one) |
| `needRows` | `offset`, `limit`, `page` | table with windowed rows (the built-in pager reached a window that was not fed) |
| `shortcut` | `key` | host shortcuts |
| `timer` | `name` | host timers |
| `page` | — | host page lifecycle |

Hosts can also dispatch **synthetic events** for asynchronous work. The generic
host helpers use a small, fixed vocabulary:

```risor
type JobEv = {kind: "job", id: string, ok: bool, code: int, out: string,
  result: string};

export const onJob = (doc: Doc, state: State, ev: JobEv): Outcome =>
  match ev.id {
    "submit" => ({...}),
    _        => ({state: state, actions: []}),
  };
```

`scene3.JobEvent`, `PickedEvent`, and `ConfirmEvent` build these payloads in Go,
so the host side and page side agree without a written protocol.

## Actions

Actions are data the host applies **on the GUI thread, in order**, after the
handler returns. They are the normal way to change the page.

| `do` | Fields | Effect |
|---|---|---|
| `navigate` | `to` | Ask the host navigator to open a target (resolved against `Config.Base`) |
| `back` | — | Ask the host navigator to go back |
| `show` / `hide` / `toggle` | `node` | Change runtime visibility |
| `set` | `node`, `prop`, `value` | Set a property at runtime |
| `append` | `node`, `text` | Append a line to an appending component (`log`) |
| `rows` | `node`, `rows`, `offset?`, `total?` | Feed a table's rows; with `offset`/`total` the rows are a window of a larger result |
| `open` / `play` / `pause` | `ref` (defaults to the event item) | Media/external content through the host opener |
| `select` | `node` | Select a tab/collection item |
| `status` | `text` | Write the host status line |

`append` and `rows` are v3-only: they are deliberately not document wiring,
because they are runtime data streams. `call` is not an action a handler
returns; handlers call other handlers directly, in the same run.

**Server-paged tables.** A table fed `{do: "rows", node, rows, offset,
total}` shows the whole result set to the reader: the footer's Count names
`total`, and the built-in first/prev/next/last pager counts pages against
it. When the pager moves onto a window the fed rows do not cover, the
table shows an empty page and emits a `needRows` event (`{offset, limit,
page}`); the script fetches that window (the service's page number matches
the table's when `pageSize` equals the service limit) and feeds it with
another `rows` action at that `offset`. `cellTapped`'s `dataRow` is then
the absolute row index — subtract the fed window's offset to look it up.

**Icon columns.** A table with the `iconColumns` prop (a list of column
titles, like `buttonColumns`) renders those cells as icons. The cell value
is the icon: `folder`, `document`/`file` paint fyne's theme icons, anything
else is an image reference resolved like an image node's `src` — relative
to the document, so an app can ship its icons beside its scene file (e.g.
`icons/x-office-spreadsheet.svg`) and every goto loads them from its own
app URL. Loading is off-thread and deduplicated per reference; a missing
one says so on the status line and stays blank. Feeding icon keys as data
keeps everything else regular: windowing, filtering, sorting and export
see the key text, and a tap on an icon is a normal `cellTapped` for that
row (`cell` is then the icon reference) — like every other cell in a
widget-mode table, which routes taps through the widgets themselves.

Use actions first. Use handles (below) only when you need to read live widget
state or do several dependent writes inside one run.

## Handles: the imperative escape hatch

Actions are usually enough. When they are not, a run can use two opaque
handles:

```risor
node("title").set("text", "Saved")
const checked = bool(page().values().ok ?? false)
```

### `node(id)`

| Kind | Members |
|---|---|
| Reads | `ID`, `type`, `name`, `prop(name)`, `props`, `place`, `children`, `parent`, `visible`, `text` |
| Writes | `set(prop, value)`, `append(text)`, `show()`, `hide()`, `setName(name)`, `setPlace(place)`, `setRows(rows)`, `setCell(row, col, value)`, `setWidget(widget)` |
| Listeners | `on(event, handlerName)`, `off(event)` |

- `set` returns the node, so `node("title").set("text", "x").text()` works.
- `text` reads the live text of a label, entry, or button.
- `on` takes the **name** of an exported entry point, never a closure. The
  listener runs as a normal page event.
- `off(event)` removes every listener registered for that node/event.

`setWidget` mounts a widget created by the optional widget bridge in a
`slot` node. It is only meaningful when the host enabled `Config.Widgets`.

### `page()`

| Member | Meaning |
|---|---|
| `node(id)` | Node handle |
| `values()` | Live input snapshot, keyed by node ID (entry text, check state, select value, slider value) |
| `find({type, name, id, tag})` | Node handles matching a filter |
| `root()` | Root node handle |
| `title()` | Document title |

Handles are still bounded by the run: reads and writes marshal to the GUI
thread with the run's context, and a cancelled run gives up rather than
deadlocking the UI. They do not expose arbitrary Fyne widgets. In particular,
scene3 has **no widget constructors** and no `SetContent` escape hatch; a page
uses document components and host-provided components.

## Widget bridge (early)

A host can enable a small runtime widget bridge with `Config.Widgets`. It is the
escape hatch for content the document cannot express; it is **off by default**
because the widget graph is not serialised and cannot be edited in the designer.

```risor
export const init = (doc: Doc, state: State): Outcome => {
  const b = widget.button("Click");
  const wired = b.on("tapped", "on_button_tapped");
  const mounted = node("slot").setWidget(wired);
  ({state: state, actions: []})
};
```

- Constructors are namespaced under `widget.*`. The current slice covers
  Button, Label, Entry, List, GridWrap, CheckGroup, SelectEntry, DateEntry,
  Calendar, ProgressBarInfinite, TextGrid, RichText, FileIcon, Toolbar,
  Tree, and the bar/line/scatter/histogram/boxplot charts. The full list is
  the widget coverage manifest; chart events are the next chart refinement.
- Events are **named entry points**, never closures.
- `setWidget` mounts the result in a `slot` node; the slot owns the child.
- The bridge is runtime-only: it is not written to the document and the
  designer shows a placeholder for script-provided content.
- Leave it disabled for untrusted pages.

### Charts with more than one series

A constructor draws one series, which is all a static picture needs. An
analysis page draws what its run computed: a fitted line as a second series,
class colours, sample labels, a confidence ellipse, a control limit. The chart
kinds re-export their own operations for that, and both page kernels call the
same implementation in `gui/chart`.

```risor
const sc = widget.scatterChart("Scores", "t1", "t2", t1, t2);
const fit = sc.addSeries(fitX, fitY, "#dc2626", 1.5);        // the y = x line
const colored = fit.setSeriesPointColors(0, classColors);    // one colour per point
const named = colored.setSeriesPointLabels(0, sampleNames);  // name the outliers
const model = named.addEllipse(cx, cy, rx, ry, "#6b7280", 1.0);
const limit = model.addHLine(threshold);
const mounted = node("plot").setWidget(limit);
```

| operation | kinds | notes |
|---|---|---|
| `setPoints(x, y)` | scatter, line | replace the primary series |
| `addSeries(x, y, color?, lineWidth?, markerSize?)` | scatter, line | omitted colour takes the palette, omitted width the default; a supplied marker size is honoured even as 0 (markers off, which is how a fitted line is drawn) |
| `clearSeries()`, `seriesCount()` | scatter, line | the primary series always stays |
| `setSeriesColor(i, color)`, `setSeriesLineWidth(i, w)` | scatter, line | |
| `setSeriesMarkerSize(i, size)`, `setSeriesMarkerSizes(i, sizes)` | scatter | per-point sizes override the series size |
| `setSeriesPointColors(i, colors)`, `setSeriesPointLabels(i, labels)` | scatter | one entry per point; an empty colour uses the series colour |
| `addHLine(y, color?, lineWidth?)`, `addVLine(x, …)`, `addEllipse(cx, cy, rx, ry, …)`, `addRotatedEllipse(cx, cy, rx, ry, rot, …)` | see below | reference geometry; ellipses are scatter only, and a computed confidence ellipse is usually rotated |
| `setBarValues(values)`, `setBarData(labels, values)`, `setBarColor(i, color)`, `setErrorBars(errors)` | bar | |
| `addHLine(y, …)`, `removeHLines()` | bar | control limits, kept apart from the bars |

- Colours are the document's vocabulary: a name or `#rrggbb`. An empty or
  omitted colour means the chart's default.
- Everything except `seriesCount` returns the chart handle, so one expression
  draws one picture. The series index `gui/chart` hands back is dropped: read
  `seriesCount()` before adding if the index matters.
- Asking the wrong kind for an operation ("`setBarValues` needs a barChart
  (this widget is a scatterChart)") fails the run with that reason; the page
  keeps working.

## Property bindings

A document property containing `${...}` is re-evaluated against the page state
after every run.

```json
{"id": "status", "type": "label", "props": {"text": "Status: ${status}"}}
```

```risor
export const on_start_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {...state, status: "running"},
  actions: [],
});
```

- `${count}` reads `state.count`; `${state.count}` also works.
- An exact expression keeps its raw value for number/bool props. Mixed
  templates are stringified.
- In practice use bindings on **string** props. A host’s document validator may
  reject a `${...}` template where the component spec declares a bool or int.
  Drive typed props with `set` actions instead.
- There is no registration and no refresh call: the state is the binding
  source. A page with no `init` entry still resolves bindings on `Init`.
- Binding expressions are compiled and cached until the state key set changes.
  Errors go to the status sink like handler errors.

## Host capabilities

A v3 page has **no** `http`, `io`, `os`, `exec`, `window`, `widget`, `import`,
or `require` globals. Everything outside the page is a host capability, and
everything a host does asynchronously answers as an event.

`scene3.HostBase` is the generic half of the script-visible `host()` record:

| Group | Methods |
|---|---|
| Files | `home`, `read`, `write`, `mkdir`, `remove`, `exists`, `copy` |
| Data | `writeJson`, `csvRows`, `jsonGet`, `jsonPath(text, "a.b.0.c")`, `jsonRows(text, "list", "a,b")` |
| Process | `execWait(argv)` (quick, bounded), `startExec(id, argv)` → `onJob` |
| Network | `fetch(id, method, url, headers, body)`, `fetchSave(id, url, path)` → `onJob` |
| Dialogs | `pickFolder(id, …)`, `pickFile(id, …)`, `saveFile(id, …)`, `pickColor(id, …)` → `onPicked`, `confirm(id, …)` → `onConfirm`, `info(title, body)`, `showError(title, body)` |
| Desktop | `copyText(text)`, `readText()`, `openPath(id, path)` → `onJob`, `enableDrops(handler)`, `disableDrops()` |
| Misc | `fmtTime(secs, layout)` |

`fetch` never blocks a run: it starts the request and dispatches `onJob` with
`ok` (2xx), `code`, `out` (transport error), and `result` (the response body,
including error statuses). `jsonPath`/`jsonRows` are the short path for reading
service answers; `json.stringify(record)` builds a request body, and
`json.parse(text)` returns `any` for unusual shapes. The `json` library group is
on for every page; binding the name `json` is a compile error.

A document cannot wire a desktop drop, so a page asks for it:
`host().enableDrops("onDrop")` installs a window listener whose drops arrive as
`{kind: "dropped", paths: string[]}`. A desktop window carries one drop
listener, so a host that serves several page kinds routes from its own listener
instead and only clears it with `disableDrops`.

Host activity that has no request of its own (a connection, a supervised
process, a queue) publishes `ProgressEvent(name, event, seq, msg, pct, data)` so
several sources share one page-visible shape.

### Adding your own host methods

`Config.Decls` extends the page environment with `risor3.Function` and
`risor3.OpaqueType` values. A host typically embeds a `HostBase`, adds domain
methods, and declares one merged record:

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

Every Go value handed to `host()` needs an `OpaqueType() string` marker method,
or it arrives in the script as a plain map. Keep names clear of the page
contract (`Doc`, `State`, `Event`, `Action`, `Outcome`, `Node`, `Page`,
`node()`, `page()`, the core string helpers, and `json`). Collisions fail at
page open.

## Embedding

### Config

| Field | Purpose |
|---|---|
| `StateText` | Risor type text for the state record; empty = `map<any>` |
| `InitialState` | Starting state value (must conform to `StateText`) |
| `Limits` | Per-run step/allocation/deadline envelope; `DefaultLimits()` = 100k steps, 100k allocation units, 250 ms |
| `Version` | Spec version to pin (“3.0”); empty pins nothing |
| `Registry` | Scene component registry; nil uses the standard components |
| `Assets`, `Embed`, `Base` | Asset resolution, embedded scenes, relative navigation base |
| `Navigator`, `Opener` | Host actions for navigation and external media |
| `Status` | Status/error line sink; must be goroutine-safe |
| `Decls` | Host functions and opaque types (see above) |

### Choosing `Open`, `New`, or `hostkit`

- **`hostkit.Open`** — the normal host entry. It owns the standard metadata,
  state, compile/fallback, mount, init and dispose lifecycle. Hosts should use
  this unless they have a reason not to.
- **`scene3.Open`** — the kernel-level entry. It compiles, wires, mounts and
  runs `init`, but the host still owns metadata, fallback and host policy.
  Useful for tests and hosts that deliberately replace hostkit.
- **`scene3.New` + `Init`** — lower-level. Useful in tests, tools, and hosts
  that already control the mount and init goroutine.

The hostkit guide and package surface are in
[gui/scene3/hostkit/README.md](../gui/scene3/hostkit/README.md). It also ships
`hosttest`, the conformance suite a host runs in its own CI.

hostkit owns the plumbing a host otherwise rewrites per integration:

- `Dispatcher` — the goroutine-safe door background answers come back through
  (`Attach`/`Detach`/`Send`), with a completed-delivery counter for tests and
  hosts that need a happens-before edge.
- `Pump` — the drain loop for long-lived sources; each source registers a
  `Poller` under a key and returns the events queued since the last poll.
- `JSONValue`/`HostValue` and the value readers — decoded JSON to page values,
  with whole numbers as `int64` (the shape an `int` state field expects, and why
  `meta.initial` parses through them rather than plain `encoding/json`).

### Document marker convention

The kernel does not choose a kernel. Hosts usually read a marker from the
document's `meta` map:

```json
{
  "format": "fynerisor.scene/1",
  "script": "page3.risor",
  "meta": {
    "kernel": "v3",
    "kernelVersion": "3.0",
    "state": "{status: string, busy: bool}",
    "initial": "{\"status\": \"Ready\", \"busy\": false}",
    "windowSize": "1180x780"
  }
}
```

- `state` is the state type text; it must be self-contained.
- `initial` is JSON. It is the natural place for deployment configuration
  (servers, endpoints, feature flags) because it can be changed without
  touching the program.
- A host that does not know the v3 kernel should render the document
  data-only. It should not blank the page.

### Threading and limits

- Events are queued and serialized per page; they never run on the UI thread.
- Actions and handle calls marshal to the GUI thread and give up when the page
  closes.
- Each run is bounded by `Config.Limits`. A handler doing real data work needs
  a deliberate larger deadline (`DefaultLimitsWithDeadline(ms)`), not the
  default 250 ms.
- A page is on one kernel. Do not run classic and scene3 on the same page.

## Testing a page

```bash
go test ./gui/scene3                  # the kernel suite
go test ./examples/46-scene3-page     # the minimal host's page program
go run ./cmd/scene3-demo              # a live host for feel-checking
```

The pattern that catches the most bugs:

1. Load the **real** page files (not a hand-written miniature).
2. Repoint `meta.initial` (or `InitialState`) at a local fake backend.
3. Fill the live form widgets, then dispatch the real submit entry point.
4. Have the fake **decode** the request body; do not substring-match it.
5. Wait for `initDone` or the answer event, not just “the window exists”.

Kernel tests do not run a host’s document validator. Open the page once in the
real host, because rules such as “no `${...}` on a typed prop” only exist
there.

## Gotchas

These are the v3 language rules that cost the most time; the full list and the
v2 → v3 translation table are in [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md).

- No `function` keyword, no `switch`, no loops. Use arrows, `map`/`filter`/
  `find`, and `match`.
- `const` lines end with `;`; a block’s final expression carries no `;`.
- A record literal in block-final or match-arm-final position must be
  parenthesised: `({...state, actions: []})`.
- `match` arms are comma-separated, including block arms (`},`); the default
  arm is `_ =>`.
- No early `return`. Nest a `match` or use a ternary.
- Top-level declarations are strictly use-after-declare: helpers before the
  entry points that use them.
- Map type text is `map<V>`, not `map<K, V>`.
- Node IDs are lowercase letters, digits, and dashes. `camelCase` fails
  document validation.
- `${...}` bindings are string-prop sugar; typed props keep plain values and
  `set` actions.
- An `init` failure is reported on the status line, not as a blank page.
- A bare `log` inside a split pane has no frame; wrap it in a `card`.

## What v3 deliberately does not have

No closures that outlive a run, no `go()`, no direct HTTP/file/process
globals, no `window` sizing (the host owns the window), and no unbounded script
lifetime. Widget constructors only exist through the host-gated bridge above,
never as an always-on global. Those are not gaps to close: they are the
properties that make a page analyzable, bounded, and safe to host at scale.

Next: [SCENES.md](SCENES.md) for the document format,
[MIGRATION-V2-V3.md](MIGRATION-V2-V3.md) for porting, and
[gui/scene3/README.md](../gui/scene3/README.md) for the Go package surface.
