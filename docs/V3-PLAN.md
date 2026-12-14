# V3 plan: host bridge, full widget coverage, and removing Risor v2

Status: **in progress** (started 2026-12-09). This document is the working
plan for finishing the move from the classic (Risor v2) widgets/scene kernel to
a **v3-only** fynerisor.

Progress:

- P0 — widget inventory and bridge spike: **mostly complete**.
  - `gui/scene3/coverage` records a v3 route for every classic script-visible
    type (component / bridge / host / state / exempt), and its test fails when
    a new classic type is unclassified.
  - the bridge spike now covers Button, Label, Entry, List, GridWrap,
    CheckGroup, SelectEntry, DateEntry, Calendar, ProgressBarInfinite,
    TextGrid, RichText, FileIcon, Toolbar and Tree: constructors, named
    events, property access, slot mounting and host gating (`Config.Widgets`).
  - still open: freeze the bridge spelling/package decision record.
- P1 — host bridge and standardized host integration: **largely complete**.
  - `gui/scene3/hostkit` added: metadata, state defaults, standard
    open/fallback/init/dispose, `DocDecls`, `hosttest`.
  - the bridge half of hostkit is in as well: `Dispatcher` (goroutine-safe
    event delivery, page-gone and poisoned-run handling, delivery accounting),
    `Pump`/`Poller` (draining long-lived host sources into page events) and the
    JSON↔page-value conversions (`JSONValue` and friends, whole numbers as
    `int64`, which is what `meta.initial` now parses through).
  - `scene/handlers` has v3 detection, naming and stub generation;
    `fynerisor handlers` uses it.
  - `browser` core no longer imports `gui.Window`; `browser.NativeWindow`
    supports scene-only hosts.
  - tie-browser uses hostkit and the native shell; its local `script3.go` and
    `scenehelpers.go` lifecycle helpers are gone, and the dependency is pinned
    to the hostkit commit.
  - tie-browser now runs the shared `hosttest` suite through its real
    `renderScene` path.
  - the private-host handoff is ready as a versioned Go contract plus
    `hosttest`; adoption happens in that host's own CI (source stays private).
  - still open: the P1 exit review and any private-host feedback.
- P2 — widget bridge and all-widget coverage: **bridge surface complete**.
  Button/Label/Entry/List/GridWrap/CheckGroup/SelectEntry/DateEntry/Calendar/
  ProgressBarInfinite/TextGrid/RichText/FileIcon/Toolbar/Tree and all five
  charts are reachable. Remaining: classic-style v3 pages and the converter.
- P3 — component/designer and host API parity: **started**. List is now a
  document component (not only a bridge widget), grid rows are supported, and
  the extra host dialogs/clipboard methods are in. Window drops reach a page
  (`enableDrops`/`disableDrops` + `DroppedEvent`), a page can hand a local path
  to the desktop (`openPath`), and `ProgressEvent` standardises multi-step host
  progress. Menus/shortcuts/window-control and `constants` are still open.
  Component promotion and designer coverage continue.
- P4 — not started.
- P5 — deliberately deferred; kept as the clear end goal while existing v2
  apps are migrated.

Related documents:

- [SCENE3.md](SCENE3.md) — the v3 page kernel guide
- [SCENES.md](SCENES.md) — the document format
- [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md) — the user-facing migration ladder
- [CONVERGENCE.md](CONVERGENCE.md) — the document/component convergence plan
- [DIRECTION.md](DIRECTION.md) — why documents, scripts and widgets coexist

Owner key: **F** = fynerisor, **T** = tie-browser, **H** = the private host.

---

## 1. Decision summary

1. **The target is v3-only.** Risor v2 and the classic `gui`/`gui/scene`
   bindings are removed when the gates in this plan are met. This is no longer
   an open-ended “maintenance forever” position.
2. **Start with the host bridge and host integration.** Both hosts must use
   one library-owned host contract instead of copying `scene3.Open`, state
   parsing, handler stubs, fallbacks and lifecycle logic.
3. **Then make every widget available in v3.** “Available” means a v3 page can
   reach the widget through a first-class scene component or the widget bridge.
   A CI coverage matrix enforces that no classic widget type is left behind.
4. **The bridge is an escape hatch, not the final authoring model.** Common
   widgets become document components (designer-visible, serializable).
   Dynamic/custom widgets use the script-created widget bridge, gated by the
   host.
5. **Classic script pages are not abandoned.** They migrate to v3 through the
   widget bridge (a blank scene plus v3 widget handles), then opportunistically
   become scene documents. There is no silent drop of working pages.
6. **Headless v2 is a separate removal track.** Dropping `risor/v2` also means
   replacing `core` and the v2 modules. That work is scoped here, not hand-waved
   away.

The sequence:

```text
P0  Baseline + decisions + conformance harness
P1  Host bridge + standardized host integration
P2  Widget bridge MVP + all-widget coverage
P3  Component/designer parity + page API parity
P4  Migration + hosts on the standard + freeze v2
P5  v3 headless/core + remove v2
```

P1 is the first implementation milestone, per the decision above.

---

## 2. Current state (2026-12-09)

### 2.1 What is shipped and working

- **scene3 kernel** (`gui/scene3`): host-owned state, compiled page program,
  one bounded run per event, actions, `Node`/`Page` handles, `${...}` property
  bindings, `HostBase`, `Open`, `Config.Decls`.
- **Shared renderer** (`scene/render`): both kernels and the designer render the
  same `fynerisor.scene/1` document.
- **Designer**: edits documents, validator, undo/redo, stores, embedding,
  handler open hooks.
- **tie-browser**: runs every scene sidecar on v3, no v2 fallback, tie store and
  assets, in-place editing.
- **Private host**: runs v3 pages on another machine; source not available here.
- **Docs**: the front door and the v3 guide now describe the v3 path first.

### 2.2 Surface numbers

- 86 script-visible classic types in the generated registry.
- 58 classic canvas-object types (F18 evidence).
- 41 built-in scene components, plus 8 external `tie.*` components.
- Inside the classic `widget.*` family: 38 concrete widget types.
- `container.*`: 13 concrete types; `canvas.*`: 6 concrete types;
  `chart.*`: 5 concrete types; `dialog.*`: 5 concrete dialog types.

These numbers matter because “all widgets” needs a countable target and a CI
check, not a vibe.

### 2.3 Current host integrations

#### tie-browser (`/go/src/github.com/uidbz/tie-gui`)

Current path:

- `browser.Config.LoadPage` loads the scene document and sidecar from the tie
  store.
- `browser.Config.RenderScene` calls `scene3.Open` directly.
- `script3.go` contains local v3 handler naming, stub generation, sidecar
  detection and data-only fallback.
- `scenehelpers.go` contains local `scene.parse` / `scene.encode` /
  `scene.new` declarations.
- State is a browser-wide `map<any>` with an empty initial map; there is no
  document `meta` contract.
- The browser shell is created with `gui.NewWindow`, even though no v2 script
  runs on it.
- No `attach` bridge is used; page lifecycle is `Open` + `Dispose`.

This is a good reference host, but it is also the source of the duplication
that must move into fynerisor.

#### Private host

Source is not available to this repository. The plan therefore treats it as an
external implementer of the same host contract. It needs:

- a stable, documented Go API;
- a conformance test package it can run in its own CI;
- a migration note for its current local wiring;
- no requirement to open-source its domain methods.

### 2.4 Why scene3 is the right target, but not yet enough

Scene3 is better than classic for document-shaped pages:

- the document is data, designer-editable, diffable and versionable;
- behaviour is compiled once and checked before the page opens;
- every event is one bounded run; no closure survives;
- the host owns state and capabilities, which is the right trust boundary;
- the same document works in both kernels during migration.

But it is not yet a full replacement:

- it cannot build arbitrary widgets from a page program;
- it lacks many classic widgets and dialogs;
- host integration is boilerplate-heavy and duplicated;
- classic script pages have no v3 migration target yet;
- `core` and the v2 modules are still Risor v2.

That is the gap this plan closes.

### 2.5 Issue register

| ID | Issue | Impact | Resolution |
|---|---|---|---|
| I1 | Each host copies `scene3.Open`, meta/state handling, fallback, handler stubs and lifecycle | Two divergent integrations; regressions in one host are invisible in the other | P1 host bridge + hostkit |
| I2 | `browser` and tie-browser depend on `gui.Window`; tie-browser creates it for chrome only | Risor v2 cannot be removed while shell code needs the v2 window | P1 browser decoupling, P5 removal |
| I3 | No library-owned document meta/kernel/state convention | Every host invents defaults; typed state and data-only fallback diverge | P1 `DocumentMeta` |
| I4 | v3 handler naming/stub logic lives in tie-browser | The private host and the designer cannot share it; drift is guaranteed | P1 `scene/handlers` v3 mode |
| I5 | Missing widgets: List, Tree, data GridWrap, SelectEntry, CheckGroup, DateEntry, Calendar, ProgressBarInfinite, RichText, TextGrid, Toolbar family, FileIcon, charts | A v3 page cannot express many real tools | P2 bridge, P3 components |
| I6 | No widget bridge or custom-widget path | Dynamic content, custom host widgets and classic script pages have no v3 home | P2 widget bridge |
| I7 | Dialog/menu/shortcut/clipboard parity is partial | Host-specific one-offs; v3 pages cannot do what v2 pages did | P2/P3 host API + declarations |
| I8 | `core` and `modules/*` are Risor v2 | “Drop v2 fully” is impossible without a v3 headless runtime | P5 |
| I9 | Classic widget script pages have no v3 target | Existing apps would break at removal | P2 bridge, P4 migration |
| I10 | `gui` is a monolith of v2 bindings plus shared infrastructure | Removing v2 also removes `guithread`/window/table building blocks used by render/browser | P5 package split |
| I11 | `browser` still has `KindRisor`, `LoadContent`, and `browser/risor.go` | The v2 script-page path stays alive by default | P1/P5 |
| I12 | No CI coverage gate for “all widgets” | New v2 widgets or new scene components can drift silently | P0 manifest, P2 gate |
| I13 | V3 handler tooling (`fynerisor handlers`, designer) is classic-only or host-local | Migration and designer “+ handler” cannot serve v3 uniformly | P1/P3 |
| I14 | Bridge-created widgets could become an unchecked second widget API | Reintroduces v2 complexity and unsafe remote pages | P2 design + host gating |
| I15 | Fyne `dialog`, `fyne.Menu`, `window`, `clipboard`, `constants` have no complete v3 surface | Pages silently lose features during a port | P2/P3 host parity |

### 2.6 Widget coverage snapshot

Current status of the classic families. “Component” means a scene component;
“bridge” means the planned v3 widget handle; “host” means a host function or
declaration; “state” means replaced by v3 state/bindings.

| Classic family | Current v3 status | Target |
|---|---|---|
| Button, Label, Entry, Check, Select, Radio, Slider, Progress, Activity, Hyperlink, Icon, Separator, Markdown, Card, Form/FormItem, Table, Log, Accordion/Item, Tabs/AppTabs, Border, Center, Grid(columns), HBox, VBox, Stack, Padded, Scroll, Split, Free, Image, Rect, Circle, Line, Text | component | keep |
| hotspot, link, slot, embed | component | keep (slot becomes mountable from the bridge) |
| Calendar, CheckGroup, DateEntry, FileIcon, data GridWrap, List, Tree, RichText, SelectEntry, TextGrid, ProgressBarInfinite, Toolbar + actions/separators/spacers | bridge | component where designer value is high |
| Charts: bar, line, scatter, histogram, boxplot | bridge: constructors plus the series/style/reference-geometry operations (`addSeries`, per-point colours and labels, marker sizes, `addHLine`/`addVLine`/`addEllipse`, bar data and error bars) | chart tap/hover events; evaluate component data props later |
| PopUp, PopUpMenu | missing | host/bridge (transient UI) |
| Dialog: info, error, confirm, file open/save, folder, color, form, custom | partial host (confirm, file/folder) | host functions with full parity |
| Menus / MenuItem / MainMenu | missing | host menu API |
| Window / app / shortcut / clipboard | host events/host methods | host API, with `constants` group |
| Binding types | replaced by state + `${...}` | keep as v3 state |
| FormItem / AccordionItem / TabItem / TextStyle | composition/props | keep as spec shapes, not standalone widgets |

The bridge is what makes this table finish quickly. Components then replace the
bridge for widgets that belong in the designer.

---

## 3. Target architecture

```text
fynerisor v3
├── gui/scene3              page kernel: contract, actions, handles, bindings
├── gui/scene3/hostkit      NEW: host bridge + standard page lifecycle
│   ├── meta                kernel/version/state/initial/windowSize
│   ├── page                Open/Render/Dispose/Init, data-only fallback
│   ├── bridge              status, events, decls, host capability access
│   ├── widgets             widget bridge service (host-gated)
│   └── hosttest            conformance suite for hosts
├── gui/widgetbridge        NEW: opaque Widget handle + named events
├── scene/render            shared document renderer
├── scene/builtin           component specs (all designer-visible widgets)
├── scene/handlers          v2 + v3 handler tooling, then v3-only
├── browser                 browser shell without gui.Window/v2
├── designer                document editor + v3 handler hooks
└── core3                   NEW: v3 headless runtime + v3 modules
```

A host implements the bridge once:

```go
type Bridge interface {
    Status(string)
    Emit(handler string, ev map[string]any) // async host answers
    Decls() []risor3.Decl                   // host(), scene.*, domain methods
    Widgets() WidgetService                 // optional; nil disables the bridge
}
```

`hostkit.OpenPage` owns the common lifecycle: metadata, state, data-only
fallback, compile error reporting, mount/dispose, init tracking and status
normalization. A host keeps only its domain: store, assets, navigation,
opener, domain declarations and widget factories.

### 3.1 The two page surfaces

| Surface | Purpose | Serializable | Designer | Trust |
|---|---|---|---|---|
| **Component** | Normal page UI from the document | yes | yes | data-only safe |
| **Widget bridge** | Dynamic/custom content, classic-style pages | no | placeholder only | host-gated |
| **Host function** | Dialogs, menus, clipboard, window, external services | no | host chrome | host policy |

The rule for page authors:

> Use a component when one exists. Use the bridge when the page needs to build
> content at runtime or needs a widget the document cannot express. Use host
> functions for things that are not widgets.

The rule for fynerisor:

> Every classic widget type gets a component or a bridge entry, and a CI matrix
> proves it.

### 3.2 Bridge shape (to validate in P0/P2)

The exact spelling is a spike decision, but the shape is:

```risor
const save = widget.new("button", {text: "Save", importance: "high"})
save.on("tapped", "on_save_tapped")

const list = widget.new("list", {length: 0})
list.on("selected", "on_row_selected")

node("content-slot").setWidget(list)
```

- Constructors are generated from a widget manifest, so the v3 bridge and the
  v2 wrappers share one description of props, methods and events.
- Events are **names of exported entry points**, never closures.
- Widget handles are host-owned and live for the page lifetime; `setWidget`
  mounts them and page close destroys them.
- The bridge is enabled by the host (`Bridge.Widgets() != nil`) and can be
  disabled for untrusted pages.
- The bridge must not import the v2 wrapper objects. A small modality-neutral
  widget core is the preferred implementation; if that refactor is too large
  for the first milestone, the bridge may start with Fyne-level factories and
  converge on the core later.

### 3.3 Host adoption contract

Every host follows the same five steps; the library owns the rest:

1. **Load.** The host resolves a document and sidecar in its own transport
   (tie store, HTTP, local file), then hands the bytes and base URL to hostkit.
2. **Describe.** The host supplies render wiring: registry, assets, embed
   resolver, navigator, opener and status sink.
3. **Bridge.** The host implements `Bridge`: status, async event delivery,
   standard/host declarations, and an optional `WidgetService`.
4. **Open.** The host calls `hostkit.OpenPage` and mounts `LivePage.View()`. It
   never calls `scene3.Open` directly, and it does not reimplement data-only
   fallback.
5. **Prove.** The host runs `hosttest` in its own CI. Domain-specific code stays
   in the host through declarations; it does not fork the page lifecycle.

The private host can adopt this without publishing its source: `hosttest` is a
library package, and the host contract is versioned.

### 3.4 Host metadata convention

`hostkit.DocumentMeta` reads:

```json
"meta": {
  "kernel": "v3",
  "kernelVersion": "3.0",
  "state": "{count: int, status: string}",
  "initial": "{\"count\": 0, \"status\": \"Ready\"}",
  "windowSize": "1180x780"
}
```

Rules:

- missing `kernel` = v3 (the eventual default); explicit `kernel: "v2"` is only
  honored by hosts that still ship the classic kernel during migration;
- unknown `kernelVersion` = data-only render plus a status line, never a blank
  page;
- missing `state` = `map<any>`; missing `initial` = empty record;
- `initial` is JSON, so deployment configuration does not live in code;
- hosts may override defaults, but the library owns parsing and errors.

---

## 4. Phases

Estimates are indicative for one focused engineer on fynerisor. Host work is
tracked separately.

### P0 — Baseline and decisions (about 1 week)

Deliverables:

- A machine-readable **widget coverage manifest** generated from `objattrs` and
  the scene component specs, with an explicit status for every type:
  component / bridge / host / replaced-by-state.
- `go test` coverage gate: every `widget.*`, `container.*`, `canvas.*`,
  `chart.*` type must have a v3 mapping; unknown types fail.
- A bridge spike for 3 widgets: Button, Entry, List. It must prove:
  construction, props/methods, named events, mounting in a slot, destroy.
- A host contract review with tie-browser and the private host. Freeze the
  minimum `Bridge` interface and the metadata rules.
- Decision record: package names (`hostkit`, `widgetbridge`), bridge spelling,
  and whether the bridge starts on a neutral widget core or Fyne factories.
- Update this document with the decisions.

Exit gate: the manifest, the spike and the host contract are reviewed and
accepted.

### P1 — Host bridge and standard integration (about 2–3 weeks)

This is the first implementation milestone. Start with this order; do not start
the widget bridge until the P1 exit gate is met.

| Sprint item | Deliverable | Acceptance |
|---|---|---|
| P1.1 | `hostkit.Meta`, `PageRequest`, `LivePage`, `OpenPage`, data-only fallback | a fake host opens, runs init, dispatches an event and disposes |
| P1.2 | `hosttest` conformance suite and fake page source | the same suite passes in fynerisor and tie-browser CI |
| P1.3 | `browser.Shell` decoupling from `gui.Window` | `browser` builds with no `gui` import |
| P1.4 | `scene/handlers` v3 mode + CLI `handlers` support | v3 stubs are generated by the library, not by tie-browser |
| P1.5 | tie-browser uses hostkit only | no local `scene3.Open`, `sceneDecls`, `script3.go` lifecycle code |
| P1.6 | private host contract note + `hosttest` handoff | private host can run the suite without opening its source |

**F: `gui/scene3/hostkit`**

- `DocumentMeta` parser and defaults (`kernel`, `kernelVersion`, `state`,
  `initial`, `windowSize`).
- `PageRequest` / `LivePage` / `OpenPage` with the documented boot order,
  data-only fallback, compile/init error taxonomy, dispose and init tracking.
- Standard declarations: `scene.parse` / `scene.encode` / `scene.new`,
  `HostBase`, core string helpers and the `json` group registration.
- `hosttest`: a fake host and a conformance suite covering open, init, action,
  event, data-only, typed/untyped state, bridge events and dispose.
- A `HostBridge` adapter that makes `HostBase` usable without importing v2.

**F: handler tooling**

- Move tie-browser's `isV3Sidecar`, `hasV3Export`, `fillV3Handlers`,
  `v3HandlerName` and stub generation into `scene/handlers` (or a v3 sibling)
  with tests.
- Make `fynerisor handlers` detect v3 sidecars and create `export const`
  stubs; keep the classic rewrite path during the transition.
- Designer “+ handler” and “Edit handler” use the same code.

**F: browser decoupling**

- Introduce a `browser.Shell`/window abstraction that needs only a
  `fyne.Window`, content container and status sink.
- Remove the `gui.Window` dependency from `browser` and tie-browser chrome.
- Keep `KindRisor`/`LoadContent` temporarily only for hosts that still run v2;
  mark them for removal in P5.

**T: tie-browser adoption**

- Replace local `renderScene`, `scene3.Open`, `sceneDecls`, `script3.go` and
  data-only fallback with hostkit.
- Keep only tie domain code: store, assets, navigation, opener, tie widgets.
- Add hostkit conformance tests to tie-browser CI.
- Remove `gui.NewWindow` from the chrome construction.

**H: private host readiness**

- Provide the host contract, a migration note and `hosttest` as a small module.
- The private host implements `Bridge` and runs the conformance suite in its
  own CI. No source publication required.

Exit gate:

- tie-browser has no local page-open/fallback/handler-stub code;
- its tests pass;
- the conformance suite passes for both tie-browser and the fake host;
- the private host has a signed-off compatibility checklist.

### P2 — Widget bridge MVP and all-widget coverage (about 4–6 weeks)

**F: widget bridge**

- `gui/widgetbridge` (or the decided name): opaque `Widget` handle,
  `setWidget`/`setContent` on slots, named event listeners, property/method
  access, lifecycle.
- Generate constructors, props, methods and events from the coverage manifest.
- Mount/destroy through the render view on the GUI thread with run-bounded
  contexts.
- Host gating and status errors: a disabled bridge is a clear script error, not
  a silent no-op.
- `hostkit.WidgetService`: register built-ins plus host/custom widgets.

**F: coverage waves**

- Wave 1 — missing data/input widgets: List, Tree, data GridWrap, SelectEntry,
  CheckGroup, DateEntry, Calendar, ProgressBarInfinite, RichText, TextGrid,
  FileIcon.
- Wave 2 — Toolbar family, PopUp, PopUpMenu, charts (bar, line, scatter,
  histogram, boxplot). Transient/dialog-like widgets may stay host functions if
  a document component does not make sense.
- Every bridge type gets a smoke test: construct, set/get, mount, fire a named
  event, destroy.

**F: classic-style pages**

- Support a blank/scene-slot page whose v3 program builds widgets through the
  bridge. This is the migration home for classic widget scripts before they
  become scene documents.
- Add a converter/codemod for the mechanical parts: callbacks to exported
  handler names, `let` state to the page state where possible, `window` calls
  to host actions.
- Document the manual steps that cannot be automated.

Exit gate:

- every concrete `widget.*`, `container.*`, `canvas.*` and `chart.*` type has a
  component or bridge mapping in CI;
- a v3 page can exercise each widget family end-to-end;
- classic widget scripts have a documented v3 bridge path.

### P3 — Component and designer parity (about 4–6 weeks)

**F: components**

- Promote bridge-only widgets to first-class components where the designer and
  serialization matter: List, Tree, data GridWrap, SelectEntry, CheckGroup,
  DateEntry, Calendar, RichText, TextGrid, ProgressBarInfinite, Toolbar,
  charts (as data-driven components where practical).
- Add a generic `widget` component for host/custom widgets that should be
  placeable in the designer; its inspector uses the widget manifest.
- Define data capabilities for list/tree/table and chart components: row
  providers, cell content, series data, or a documented bridge fallback.
- Add `gridwithrows` and `max` container equivalents; map `AppTabs` to `tabs`.

**F: host API parity**

- Dialogs: information, error, confirm, file open/save, folder, color, form,
  custom.
- Menus (`Menu`, `MenuItem`, `MainMenu`), shortcuts, clipboard read/write,
  window size/title/close, `constants` group.
- All exposed through `Bridge.Decls`/`HostBase`, never hard-coded per host.

**F: designer/tooling**

- Palette and inspector pick up new components and the generic widget
  component.
- v3 handler stubs and event naming are shared with the browser/CLI.
- `fynerisor check` understands v3 page programs; `fynerisor docs` can emit the
  v3 page/widget surface or links to it.
- Placeholder rendering for bridge content in the designer: a node with a
  runtime widget shows a clear “script-provided content” state.

Exit gate:

- a typical data-tool page (form + table + log + chart/list) is authored with
  components, not the bridge;
- the designer can place and edit every planned component;
- Dialogs/menus/clipboard parity is tested in both hosts.

### P4 — Migration, host rollout, freeze v2 (about 3–4 weeks)

**F/T/H**

- Both hosts run on hostkit and pass conformance.
- tie-browser keeps its “v3 only, data-only fallback” behavior; the private host
  chooses its transition policy per page.
- Migrate the real corpus: tie-browser home scenes, private-host pages, examples
  and docs.
- Add migration reports: which pages are v3, data-only, or still v2; the report
  is the removal burn-down.
- Freeze classic: no new v2 features, docs send new work to v3, examples default
  to v3.
- Make v3 the default for missing `kernel` metadata.

Exit gate:

- no new v2 pages in the tracked corpus;
- all examples and docs that teach page building use v3;
- the two hosts have no local page-open logic;
- a removal date/decision is recorded.

### P5 — v3 headless and removal of Risor v2 (about 4–6 weeks)

This is the part that makes “drop v2 fully” true.

**F: v3 headless runtime**

- `core3` (name TBD): v3 environment, program compile/run, limits, host
  functions, text streams and cancellation.
- Port the modules that still matter as v3 declarations: HTTP, JSON, CSV, IO,
  OS, exec, time, strings, filepath, SQL, tie. Reuse `HostBase`/`hostkit`
  services where possible; SQL/tie may stay host-specific.
- `fynerisor run --core` uses the v3 runtime; `check`, `analyze` and `docs`
  understand v3 scripts.

**F: remove v2 packages**

- Delete `gui/scene` (classic kernel).
- Extract shared infrastructure out of `gui` and remove the v2 widget bindings,
  `vmexec`, `vmguard` (if unused), `browser/risor.go`, `core` v2 and the v2
  module objects.
- Keep `guithread`, the renderer, the document model, the designer, the v3
  kernel, the browser shell and a v3 headless runtime.
- Remove `github.com/deepnoodle-ai/risor/v2` from `go.mod` and `go.sum`.
- Archive v2 docs under a clearly labeled legacy section; keep the changelog
  history.

Exit gate — definition of done for v2 removal:

- `go.mod` has no `risor/v2`;
- `go list -deps ./...` cannot reach a v2 package;
- no `gui/scene`, `gui` classic binding, `browser.KindRisor` or v2 script path
  exists;
- both hosts build and pass conformance against the v3-only tree;
- the coverage gate is 100%: every classic widget type has a v3 component or
  bridge replacement, and the classic list is now the v3 list;
- docs, examples, CLI and tests are v3-only (CHANGELOG may keep v2 history).

---

## 5. Workstreams and ownership

| Workstream | Owner | Main deliverables |
|---|---|---|
| Host bridge / hostkit | F | metadata, lifecycle, bridge, `hosttest`, declarations |
| Host adoption | T + H | tie-browser and private host on hostkit; conformance |
| Widget bridge | F | manifest, handles, named events, mount/destroy, gating |
| Component coverage | F | missing components, data capabilities, generic widget component |
| Host API parity | F | dialogs, menus, shortcuts, clipboard, constants |
| Tooling/migration | F | v3 handler tooling, codemod, check/docs/CLI |
| Browser/package split | F | remove `gui.Window` coupling, eventual `gui` split |
| Headless v3 | F | `core3`, v3 modules, CLI |
| Docs | F | v3-first docs; legacy archive |

---

## 6. Risks and mitigations

| Risk | Mitigation |
|---|---|
| The bridge becomes a second unchecked widget API | Host-gated; named events only; components remain the default; bridge types are in the same manifest and tests |
| “All widgets” is declared done without coverage | CI manifest gate; every type has an explicit component/bridge/host/replaced status |
| Host integration API churns under the private host | Freeze the interface after P1; version it; `hosttest` is the contract |
| Browser decoupling breaks tie-browser | Do it in P1 before v2 removal; keep browser tests; migrate tie-browser in the same change |
| v3 headless is underestimated | Treat P5 as its own project; do not remove `core` until `core3` passes the same module/function tests |
| v3 language changes under us | `risor/go/v3` is released (v3.0.0, source-identical to rc.3) and its versioning policy promises additive 3.x releases; still pin it, keep the canary job, and keep `Config.Version`/limits pinned |
| Classic script pages have no owner | Make the bridge migration path a P2 exit gate and track the burn-down in P4 |
| Designer cannot edit runtime-created widgets | Explicit placeholder for bridge content; common widgets must become components |
| Removing v2 deletes shared infrastructure used by v3 | The package split is a P5 task with an import graph test; `guithread`/render/table building blocks are preserved |

---

## 7. Open decisions

1. **Bridge spelling and package name.** `widget.new("button", props)` plus
   `on(name, handler)` is the recommended shape. Decide in P0 after the spike.
2. **Neutral widget core vs Fyne-level bridge.** The long-term clean path is a
   modality-neutral widget model shared by v2 and v3; if the first bridge uses
   Fyne-level factories, record the convergence plan.
3. **Is the bridge page-level or document-level?** Recommended: page-level
   script handles for dynamic content, plus a generic `widget` component for
   designer placeable host widgets.
4. **Does `core`/headless v3 stay in scope?** The stated goal “drop v2 fully”
   requires it. If it is descoped, the plan must rename the goal to “drop v2
   from the GUI” and keep `core` v2 explicitly.
5. **Default kernel for missing metadata.** Recommended: v3. During transition,
   hosts that need classic pages require an explicit `kernel: "v2"` marker.
6. **Private host compatibility window.** How long can it run the old wiring
   while adopting `hostkit`? Recommend one release cycle after the P1 contract
   freeze.

---

## 8. Acceptance summary

The plan is complete when all of these are true:

- [ ] Both hosts use one host bridge and pass the same conformance suite.
- [ ] Every classic widget type has a v3 component or bridge mapping in CI.
- [ ] A typical data-tool page can be built with components; dynamic/custom
      content can be built with the bridge.
- [ ] Classic script pages have a working v3 bridge migration path.
- [ ] Dialogs, menus, shortcuts, clipboard and window operations have v3 host
      parity.
- [ ] `fynerisor check`, `fynerisor handlers`, the designer and the docs know
      v3.
- [ ] A v3 headless runtime replaces `core` and the v2 modules.
- [ ] `risor/v2` and the classic GUI packages are gone from the module graph.

If the project stops before the last two items, it has dropped v2 from the GUI
but not from the library. That is a valid checkpoint, but it is not “v2 fully
removed”.
