# Changelog

## [Unreleased]

### Dependencies

- Nothing yet.

## [0.21.0] - 2026-12-18

### Added

- **`core3`: a headless Risor v3 runtime.** `core3.New` builds a v3
  environment for hosts without a window: `print`/`eprint`, `now()`, the
  `strings`, `filepath` and `os` namespaces (opaque handles, so a program
  writes `strings.trim(s)`), the json/time/math/base64 groups, the host's own
  `risor.Decl`s, limits with no run deadline, and context cancellation that
  reaches host functions. `Compile` reports every check error before any host
  function runs; `Pretty` renders diagnostics with the source line and
  carets. This is the runtime part of the v2 removal plan (V3-PLAN P5).

## [0.20.12] - 2026-12-16

### Fixed

- **Markdown nodes word-wrap.** `RichText` defaults to `Wrapping=Off`,
  which pins a markdown block's MinSize to its longest single line: a
  `scroll` around an answer-sized markdown block grew a horizontal
  scrollbar and never wrapped. The v2 kernel pages set Wrapping by hand
  on every markdown widget to work around this; the v3 document model
  has no imperative API, so the builtin now parses markdown with
  `Wrapping=TextWrapWord`. (Found porting the askbot chat page.)

## [0.20.11] - 2026-12-15

### Fixed

- **Icon and text cells in widget-mode tables are real widgets.** The
  first cut wrapped a label or icon in a plain struct with a `Tapped`
  method. Unit taps worked, but a real click never reached those cells:
  the driver's hit test only sees registered widgets, so the wrapper was
  invisible and the press fell through — icon and text columns were
  dead space in exactly the way the fix intended to cure. Both cells are
  proper `BaseWidget`s with renderers now; the table test drives the tap
  through the driver's own deepest-object hit test, the way the running
  glfw app sends a press. (v0.20.10 has the icon feature with this bug;
  v0.20.9 and v0.20.10 are superseded.)

## [0.20.10] - 2026-12-15

### Fixed

- **`needRows` is in the document event vocabulary.** The scene
  validator's known-event list (scene.Events) still missed the event the
  windowed table gained in v0.20.8, so any document wiring a table's
  `needRows` validated with a spurious "unknown event" warning.

## [0.20.9] - 2026-12-15

### Added

- **Table icon columns.** A scene table gained the `iconColumns` prop (a
  list of column titles, like `buttonColumns`): those cells paint their
  value as an icon instead of text. `folder` and `document`/`file` use
  fyne's theme icons; any other value is an image reference resolved like
  an image node's `src` — relative to the document, so an app can ship
  its icons beside its scene file and any host loads them from the app's
  own URL. Loads run off the UI thread, deduplicate per reference, and a
  missing reference reports once on the status line and stays blank.
- **Widget-mode cells are all tappable now.** A table that uses button
  or icon columns renders real widgets, and in that mode the tap path
  used by text cells was gone: text columns were dead space (a latent
  bug, not icon-specific). Every widget-mode cell — button, icon and
  text — now emits the same `cellTapped` (icon cells report the icon
  reference as `cell`), exactly like string-mode tables.

## [0.20.8] - 2026-12-15

### Added

- **Server-paged tables.** A scene table can now be fed a *window* of a
  larger result: the v3 `rows` action takes optional `offset` and `total`,
  the footer Count names the total (not the fed rows), and the built-in
  first/prev/next/last pager counts pages against it. When the pager
  moves onto a window the fed rows do not cover, the table shows an empty
  page and emits a `needRows` event (`{offset, limit, page}`) — the page
  script fetches that window and feeds it at that offset. `cellTapped`'s
  `dataRow` is the absolute row index in both forms, so a windowed table
  maps taps by subtracting its window offset. Go hosts see the new
  capability as `render.RowWindow` (`SetRowsWindow`), discovered like
  `render.RowModel`. This is what lets a search page drive its paging
  through the table's own buttons instead of scripting a second set.

## [0.20.7] - 2026-12-14

### Fixed

- **A log's Copy-all menu is now reachable by an actual mouse.** The box and
  the menu (v0.20.6) passed every test yet did nothing in a running window: the
  fyne driver's hit test gives a click to the deepest object answering at that
  point from a wider set than the tests used, and `widget.List` answers that
  set everywhere it covers - it implements `fyne.Focusable` - including its
  empty viewport. Every click below the last line was eaten by the list before
  the box could see it. The list is now laid out only as tall as its lines, so
  the space a log's lines do not fill belongs to the box and reaches its menu.
  Tests now assert the pick with the driver's own hit test - deepest of
  Tappable/SecondaryTappable/DoubleTappable/Focusable/Mouseable - so a full-height
  list shadowing the box fails the test.

## [0.20.6] - 2026-12-14

### Added

- **A log's whole report can be copied.** Making the lines selectable (v0.20.5)
  was half the job: every line is a row of a virtual list, so a drag selects
  within one line, and the list answers the pointer only where a line actually
  is. Below the last line, in the gaps between rows and on the scrollbar there is
  nothing to click, and a reader who wants the report as a whole - the full
  container output behind a page's "see the container report" - had nothing at
  all. A log is now mounted in a box, and a right-click anywhere the lines do not
  claim opens a menu with **Copy all**: the whole buffered line buffer goes to
  the clipboard. When a line has a selection the menu carries **Copy** too, so
  the click does not have to land in a particular place to do the right thing.
  Right-clicking a line itself still gives fyne's own Copy menu, and the buffer,
  the row height and the virtual list are unchanged.

## [0.20.5] - 2026-12-14

### Fixed

- **A scene page's log could not be copied.** The `log` component built its rows
  from plain labels, and a plain label inside a virtual list cannot be selected
  at all: not by dragging, not by right-click, not with Ctrl+C. A page's report -
  the container output that says why a run failed - could therefore be read off
  the screen and transcribed, and nothing else. Its rows are selectable labels
  now, exactly as the classic `widget.Log` has always built them, so fyne's text
  selection comes with them: drag to select, double tap a word, triple tap the
  line, right-click for the Copy menu, and Ctrl+C to put the selection on the
  clipboard. A test drives that path end to end (select, copy, clipboard) because
  the affordance, not the buffer, is the point of the component.

## [0.20.4] - 2026-12-14

### Removed

- **`cmd/fynerisor/FyneApp.toml` and `cmd/fynerisor-designer/FyneApp.toml`.**
  Both only fed `fyne package` for the two command-line tools, nothing in the
  code read them, and both still said `Version = "0.18.0"` because they had been
  left out of the release ritual since v0.18.0 - CLAUDE.md listed them, so every
  release reopened the question of whether the stale numbers meant something.
  Packaging those two binaries is a `go build` away, and `fyne package` takes
  `-app-id`/`-icon` on its command line when it is ever wanted.
  `cmd/fynerisor-browser/FyneApp.toml` stays and is not release metadata: it
  bakes the `HomeURL` custom metadata a mobile build cannot get any other way
  (`cmd/fynerisor-browser/main.go` reads `Metadata().Custom["HomeURL"]`) and
  carries the APK's name, ID and icon, which `build-android.sh` relies on. Its
  `Version` is set when that app is packaged. The release ritual now says that
  explicitly instead of listing packaging files.

## [0.20.3] - 2026-12-14

### Fixed

- **An ordinary control panel was reported as a document problem.** Putting a
  `vbox`, `form` or `hbox` in a `border` slot - the shape a form panel or a
  control column takes - printed `slot "top" is ignored inside an ordered
  container` from the validator, on every check of a correct page.
  The rule had been written against the node's own kind, but a slot is read by
  the *parent's* layout: the parent-kind rules already covered every case where
  a slot is meaningless (inside a free, ordered, or tab container) and every
  case where one is required or wrong (a `border`, split, scroll or card child).
  The extra check only mislabelled correct documents, which matters now because
  the sizing contract for a row of inputs is a `border` whose centre is an entry
  or a box.
- **`fynerisor check` failed on a scene3 page.** A document's sidecar was always
  compiled with the classic (Risor v2) front end, so a page whose script is v3
  source reported a parse error on perfectly good v3 syntax - a type alias was
  enough. A document with `meta.kernel: v3` is now parsed with the v3 parser,
  which is what the check can do without the host declarations a full v3 compile
  needs; a real syntax error in a v3 sidecar still exits 1.

### Added

- **`scene3.SetChooserDelayedFocus(enabled)`** lets an embedding host turn the
  file picker's post-paint focus retries off for the whole of its own test
  suite. Hosts that drive a page through `pickFolder`/`pickFile` leave a chooser
  open on the test window, and those retries' 40ms and 250ms timers then walk
  the same widget tree the test is driving - fyne's software test driver has no
  paint cycle to wait for and runs their queued work on the timer's goroutine,
  so the race detector reports a focus race between the timer and the test's
  next tap. The scene3 chooser tests have used this switch internally since
  v0.20.2; it was unreachable from outside the package. Production hosts change
  nothing: the retries stay on, and a real fyne driver queues them onto the GUI
  goroutine. The save chooser also honours the setting now - it was the one
  chooser path that always armed the timers.

### Documentation

- `docs/SCENES.md` states the sizing contract of the ordered containers: an
  `hbox` keeps every child at its own minimum width, a `vbox` stretches them
  across the axis, and a `grid` splits the width evenly between its columns - so
  the child that must fill a row belongs in a `border` centre, and a set of
  same-rank buttons belongs in a `grid`.

## [0.20.2] - 2026-12-14

### Fixed

- **Opening a file chooser could hang the host, and a host's chooser tests could
  not run under `-race`.** Both came from the file picker in fyne-addons, and
  fynerisor now deals with each. The picker retries focusing its name entry
  after a paint (40ms and 250ms timers) and serialized those retries with
  teardown using one mutex, which it held across `Canvas().Focus`. A focus call
  walking the widget tree can hand work back to the GUI thread, so a `Dismiss`
  running there - accepting or cancelling the dialog - waited on a lock held by
  a goroutine waiting for it: an embedding host's file-dialog test hung until
  its own timeout. The upstream fix keeps that mutex on the state the retries
  re-check and gives their canvas work a lock of its own. Separately, the flag
  that keeps the retries out of a test window was unexported, so a host driving
  the picker in its own tests had no way to ask for no timers, and the retry's
  queued work runs on the timer's goroutine under fyne's software test driver -
  which is what the race detector reported against the scene3 chooser tests.
  `kdefilepicker.SetDelayedFocus` is exported now, and the scene3 choosers turn
  the retries off for the duration of their tests.

### Dependencies

- fyne-addons `d33c854` (was `20d000e`): the two fixes above, plus a test that
  pins the mutex discipline with the retries left on as they are in production.

## [0.20.1] - 2026-12-14

### Fixed

- **A checkbox no longer replays its own `changed` handler at open.** fyne
  fires `OnChanged` for programmatic sets, and the check component was the one
  input that did not guard against it: a document shipping `checked: true` with
  `on.changed` wired called that handler while the page was being built, before
  anyone touched it. Select, radio and slider have guarded this since a filter
  select started fetching its fleet at boot; the checkbox was simply left out of
  that change. The initial value still reaches the widget, a setProps write
  still lands silently, and a tap still routes. For a scene3 page the phantom
  call was worse than noise: the run it started could overlap the mounting of
  the page it belongs to.

## [0.20.0] - 2026-12-14

### Added

- **`ScatterChart.AddRotatedEllipse`**, and `addRotatedEllipse(cx, cy, rx, ry,
  rot, color?, lineWidth?)` on the scene3 widget bridge's chart handles. A
  confidence ellipse computed from data (Hotelling T2 and friends) is generally
  rotated, and until now a page had to sample the outline itself with
  trigonometry because `AddEllipse` was axis-aligned. `AddEllipse` is the
  rotated case with `rot = 0`, so there is one geometry implementation.
- **`addSeries` takes an optional marker size.** A fitted line is a series with
  no markers; `addSeries(x, y, color, width, 0)` says that directly instead of
  reading `seriesCount()`, adding, then calling `setSeriesMarkerSize(index, 0)`.
  A supplied size is honoured even as 0 - presence is the signal, since a v3
  host function receives exactly the arguments the call gave.

## [0.19.0] - 2026-12-14

### Added

- **Chart series surface in the scene3 widget bridge.** A bridged chart is no
  longer limited to the one series its constructor takes. Scatter, line and bar
  charts now carry the operations that draw what a page's run computed:
  `setPoints`, `addSeries`, `clearSeries`, `seriesCount`, `setSeriesColor`,
  `setSeriesLineWidth`; scatter adds `setSeriesMarkerSize`,
  `setSeriesMarkerSizes`, `setSeriesPointColors`, `setSeriesPointLabels`,
  `addVLine` and `addEllipse`; bar adds `setBarValues`, `setBarData`,
  `setBarColor`, `setErrorBars`, `addHLine` and `removeHLines`. Colours are the
  document's vocabulary (a name or `#rrggbb`), an omitted colour or width means
  the chart's own default, and every operation but `seriesCount` returns the
  chart handle so a page writes one expression per picture. Asking the wrong
  chart kind for an operation fails the run with a reason naming both kinds.
- **`gui/chart`: an exported series API.** `ScatterChart`, `LineChart` and
  `BarChart` now expose their series, style and reference-geometry operations
  as ordinary Go methods: context-first, marshalled onto the GUI thread and
  waited on, with the same validation and the same messages the script-facing
  API has always produced.

### Changed

- The classic chart attributes are thin parsers over that exported API instead
  of carrying their own copies of the behaviour, so the classic kernel and the
  scene3 bridge drive one implementation.
- As a consequence, the chart operations that used to queue onto the GUI thread
  and return immediately (`SetColor`, `SetMarkerSize`, `SetLineWidth`,
  `ClearSeries` and the bar setters) now complete before the call returns. A
  script can no longer observe a half-painted chart, and an argument error that
  used to be swallowed surfaces as an error.

## [0.18.1] - 2026-12-14

### Fixed

- **`hostkit.Open` reported a rejected sidecar twice** — once with its own
  "page script:" prefix and once raw, because the data-only fallback repeated a
  status the caller had already sent. A host status line now carries the
  fallback reason exactly once (the `Diagnostic` still carries the unwrapped
  error).

## [0.18.0] - 2026-12-14

### Dependencies

- Fyne v2.8.3 (from v2.8.2): draggable scroll-bar gutter, Form validity
  fix, Table header-row keyboard navigation, Markdown line breaks and panic
  fixes, multiline Entry scroll fixes, text/scroll performance.
- **Risor `go/v3` v3.0.0** (new dependency): the language of the scene3 page
  kernel, now pinned at the first released v3 rather than a release candidate.
  v3.0.0 is source-identical to `v3.0.0-rc.3` (only its README changed), so
  nothing moved underneath; what changed is the promise — within 3.x, risor
  releases only add to the language and the host API, so a fynerisor pin is safe
  to bump. The classic Risor v2 dependency (v2.2.0) is unchanged: the two are
  separate modules and coexist in one binary, so a host can run classic and
  scene3 pages side by side.

### Added

- **hostkit bridge pieces.** The plumbing every embedding host re-implemented
  now lives in `gui/scene3/hostkit`: `Dispatcher` (the goroutine-safe door
  asynchronous host work answers through — attach/detach, a page that is gone is
  not touched, a run poisoned at navigation is not an error, other failures
  reach `Status`, completed deliveries are counted via `Delivered`/`Wait`),
  `Pump` + `Poller` (the drain loop that turns long-lived host sources into page
  events, keyed so a host can follow a resource the page started and stopped),
  and the JSON↔page-value conversions (`JSONValue`, `HostValue`, `Text`, `Int`,
  `Bool`, `Strings`, `First`, `FieldText`, `FieldInt`).
- **`HostBase`: desktop surface for pages.** `enableDrops(handler)` /
  `disableDrops()` deliver window drag-and-drop to a page entry point as
  `{kind: "dropped", paths: string[]}` (`DroppedEvent`); `openPath(id, path)`
  hands a local path to the desktop and answers `onJob`; `ProgressEvent(name,
  event, seq, msg, pct, data)` is the shared shape for host work with several
  steps, so a page watching several sources reads them one way.
- **`scene3.Config.StateText` is optional.** An empty state type now means
  `map<any>` instead of failing page open. Typed states remain the recommended
  default (they catch field typos at compile time); the fallback removes the
  type boilerplate from the first page and small demos.
- **`examples/46-scene3-page`** — the minimal Risor v3 scene host: document,
  page program, embedded files, and a compile/init/dispatch test. Linked from
  the README quick start.
- **Documentation front door and guide rewrite.** `README.md` now leads with
  the three ways to build (scene3 pages, classic widgets, headless), the v3
  quick start, and library embedding. `docs/README.md`, `docs/SCENE3.md`,
  `docs/SCENES.md`, `docs/HANDLERS.md`, and `gui/scene3/README.md` were
  restructured for human readers; the old widget catalogue moved to the
  API/examples where it belongs.
- **scene3: the Risor v3 page kernel** (`gui/scene3`, PR #75). The same
  `fynerisor.scene/1` document and `scene/render` renderer, with the sidecar on
  Risor v3 under a checked page contract: the host owns a state record, every
  event is one exported entry point that receives `(doc, state, event)` and
  returns `{state, actions}`, and nothing (no closure) outlives a run.
  - `scene3.New` compiles the program against the contract types (`Doc`,
    `Event`, `Action`, `Outcome`, `State`, and the `Node`/`Page` opaque
    handles) and builds the view; `scene3.Open` performs the boot ordering a
    host should not hand-roll (New → host `attach` → `mount` → `Init` off the
    UI goroutine, `initDone` as the happens-before edge).
  - Actions: `navigate back show hide toggle set append rows open play pause
    select status` (`append`/`rows` are v3-only streaming/table verbs). Events:
    the closed `kind`-tagged union, including table `cellTapped`. Handles:
    `node()`/`page()` with writes and dynamic listeners bound to **named**
    entry points. `${expr}` property bindings re-evaluate against the state
    after every run.
  - `HostBase` + `HostMethods()`/`HostDecl()`: the generic host half — fs,
    csv/json, `jsonPath`/`jsonRows`, bounded `execWait`/`startExec`,
    `fetchSave`/`fetch` (async HTTP answered as `onJob`, response body kept
    even on error statuses), pickers, confirm, clipboard, `fmtTime` — merged
    with a host's own methods into one `host()` record through
    `Config.Decls`. Exported event shapes: `JobEvent`/`PickedEvent`/
    `ConfirmEvent`.
  - The Risor v3 `json` library group is on for every page
    (`json.stringify`/`json.parse`); the other opt-in groups stay host policy.
  - Per-run envelope: `Config.Limits` / `DefaultLimits` (100k steps, 100k
    allocation units, 250 ms) so one slow handler cannot freeze the page.
  - `cmd/scene3-demo` (a runnable host) and `cmd/scene3-docs` (dumps the
    surface the checker sees). Guides: docs/SCENE3.md, docs/MIGRATION-V2-V3.md.
- **Table button columns.** Table `buttonColumns`/`columnWidths` props; a tap in
  a button column emits `cellTapped` with `row`, `col`, `column`, `cell`,
  `dataRow`. Tabs gained the `selected` event. `form` accepts `submit-text`/`cancel-text`;
  when set, the form shows Fyne's own standard submit/cancel button row
  (natural width, bottom of the form) and emits `submitted`/`cancelled`
  events — the conventional form-submit placement without a hand-placed
  button. (Supersedes the short-lived `submit` component from 1a007a3.)
- **Save-time handler rewrite.** `designer.Options.BeforeSave` runs before
  validation/encoding; the CLI designer and the reference browser host use
  `scene/handlers.ApplySidecar` to rewrite local sidecars and include any
  handler-name changes in the same save. Remote sidecars are skipped.
- **Designer handler actions.** The inspector's Events section gains
  “+ handler” and “Edit handler”. They create the `on_<node>_<event>` call
  action and invoke `designer.Options.EditHandler(script, handler)`; hosts
  open the sidecar in their editor or source pane. See docs/DESIGNER.md.
- **Scene property bindings.** A sidecar can register
  `page.BindValues(() => ({count}))`; scene props such as `"text": "${count}"`
  re-evaluate after every handler, so handlers change state instead of calling
  `SetText`. Exact placeholders keep their raw type for number/bool props;
  `page.RefreshBindings()` forces an update. See docs/HANDLERS.md#bindings.
- **Scene handler convention and `fynerisor handlers`.** Sidecar scripts use
  standalone `on_<node>_<event>` functions and one `page.Bind({...})` section
  at the bottom. `scene/handlers` moves inline `page.Bind` functions out,
  names empty `call` actions, and creates missing stubs; `fynerisor handlers
  [-write] page.scene.json` runs the pass. See docs/HANDLERS.md.
- `strings.trim_space(s)`; `strings.trim(s)` with one argument trims
  whitespace (the strict two-argument form silently killed whole GUI event
  handlers over a bare `trim(s)` call).
- `scene/handlers`: `NameFor` (collision-free handler names), `IsIdent`,
  and `WriteFile` (atomic write, mode kept).
- `render.View.RuntimeSetProps`; scene `cellTapped` events carry `dataRow`,
  the absolute row for `SetCell` (stable through paging, filter and sort);
  `tablewidget.SetPageSize`, `TableCell.RowID()`.
- Binding expressions see Risor's builtins (`${len(items)}`) and may contain
  braces; compiled expressions are cached.

### Changed

- **`hostkit` reads whole numbers in `meta.initial` as `int64`.** Plain
  `encoding/json` decoding left them as `float64`, which is not the shape a
  state type that declares `int` expects — so a page whose initial state carries
  counters or timestamps failed or mis-typed at open. Whole JSON numbers are now
  canonicalised through `hostkit.JSONValue`; write `42.0` for a field declared
  `float`. Hosts that parsed `meta.initial` themselves and normalised numbers
  already had this right; nothing changes for them.

**Behaviour changes that also affect classic (Risor v2) pages.** Both came out
of driving the renderer from a checked kernel; both are deliberate, and neither
appears in the production app corpus.

- **Label `wrap` default is `off` (was `word`).** A wrapped Fyne label reports a
  one-character MinSize, which collapses its slot inside box/border layouts and
  lets neighbouring objects draw over it. A label that wants wrapping now asks
  for it explicitly (`"wrap": "word"`), matching classic widget labels.
- **Host-driven value sets no longer replay the document's `changed` handler.**
  `Select.SetSelected`/`SetChecked`/`SetValue` and entry text sets fire
  `OnChanged` in Fyne even when nothing changed, so a page's initial value or a
  `set`/`setProps` action re-ran its own `changed` handler — a filter select
  refetched at boot, and a handler that writes its own select looped. `changed`
  is for user input. A page that relied on a programmatic set firing `changed`
  behaves differently; drive it with an explicit action instead.
- **Splits apply the document's `offset` at build time** (previously only after
  a property edit) and move children correctly between the `leading`/`trailing`
  slots.
- `designer.Options.BeforeSave` runs on a copy of the document; changes to
  node `on` fields are applied as one undoable History step, any other change
  aborts the save (#62).
- `scene/handlers` edits `page.Bind` sections in place (comments and order
  are kept; an unchanged script round-trips byte for byte) instead of
  regenerating them; a sidecar that does not parse is left unchanged with a
  warning and no longer blocks saving the scene (#61, #62).
- Spawned console children (`exec` module, `os.exec`, `os.open_browser`) get
  `CREATE_NO_WINDOW` on Windows GUI hosts instead of `HideWindow`, which also
  hid GUI programs launched through `exec` (#67).
- Handler, `node.On` listener and binding errors always reach the run's error
  log; `Config.Status` additionally gets their first line. `Config.Status`
  must be goroutine-safe (#66).

### Deprecated

- **The classic page kernel (`gui/scene`, Risor v2 sidecars) is in
  maintenance.** It keeps running and keeps receiving bug and security fixes,
  but gets no new script-visible API and no new scene verbs; new page behaviour
  and new document features land on the scene3 kernel (`gui/scene3`, Risor v3).
  Removal is conditional rather than calendared: when the hosts embedding
  fynerisor have no classic sidecars left, the wrapper layer goes. Script pages
  (`KindRisor`) remain a supported page kind — what moves is the language they
  are written in. Policy, port recipe and idiom translation:
  docs/MIGRATION-V2-V3.md; doctrine update: docs/DIRECTION.md.

### Fixed

- **Data loss:** converting inline `page.Bind` handlers (the documented
  migration path, also run on every designer/browser save) deleted handler
  bodies whose name a `call` action referenced (#60).
- Non-identifier `page.Bind` keys and handler names produced unparsable
  scripts; quoted/template keys lost their key; `function`/`const`/multi-var
  declarations got duplicate stubs; handler names could collide
  (`HTTPDone` was `h_t_t_p_done`); raw strings were dedented; CRLF files got
  mixed line endings; "+ handler" appended duplicate call actions (#61, #62).
- Two `${}` bindings on one node clobbered each other, and runtime values
  were lost on rebuild; changing a table's `title`/`pageSize` wiped its rows;
  typing into an entry with a bound placeholder lost the text (#63).
- Scene table panicked when rows shrank while on a later page; `cellTapped`
  reported the wrong text on page 2+ and after filter/sort; short rows
  shifted cells; form field label/help changes never reached the form; log
  ignored `maxLines` changes and added a blank row for a trailing newline (#64).
- `BarChart.AddHLine` lost its validation errors off the UI thread (#65).
- The scene form `submit-text`/`cancel-text` props apply at initial build.
- `vmexec.FireThen` re-checks cancellation on the run-less path; data race in
  the handler-error test (#66).
- The risor canary CI job tested the pinned v2.2.0 tag instead of the `v2`
  branch head (#68).
- `core.Version` was still 0.15.5 on v0.16.0..v0.17.0 (#68).

## [0.17.0] - 2026-11-13

### Fixed

- File dialog lifecycle no longer races the picker's deferred-focus timers
  with overlay dismissal (uidbz/fyne-addons kdefilepicker: destroyed flag
  is now atomic and a dedicated mutex serializes the timers' canvas
  operations against Dismiss). `go test -race ./gui/dialog/` is clean.

### Added

- **Scene data components: `form`, `field`, `table`, `log`.** The document
  layer can now express the interactive data-tool page, not just
  point-and-click pages. `form` renders its `field` children as one Fyne
  form (aligned labels; a bare child degrades to an unlabeled row).
  `table` wraps the same `TableWidget` the classic widget API uses — title,
  filter, sorting, paging — declares `columns` and is fed by page scripts
  (`node.SetRows`, `node.SetCell`); tapping a cell emits `cellTapped`.
  `log` mirrors the script-built log and takes `node.Append(text)`.
  Feeding happens through the new optional `render.RowModel` /
  `render.Appender` capabilities (`RowModelOf`/`AppenderOf` unwrap the
  style/hint wrappers), keeping the script node API narrow by design
  (docs/DIRECTION.md complexity budget). Designer palette gained a "Data"
  category; see docs/CONVERGENCE.md M1.

## [0.16.1] - 2026-11-06

### Added

- **`BarChart.AddHLine` / `RemoveHLines`**: horizontal reference lines
  (T2/Q control limits on monitoring bar charts) spanning the category
  axis, defaulting to red 1.5 px; the y-domain accounts for them so a
  limit above the bars never clips. Completes the 0.16.0 reference-line
  set, which covered scatter and line charts only.

## [0.16.0] - 2026-11-06

### Added

- **Chart annotation primitives (chemometrics plot types).** Scatter charts
  gain per-point styling — `SetSeriesMarkerSizes`, `SetSeriesPointColors`
  and `SetSeriesPointLabels` — for outlier emphasis and named samples, plus
  reference geometries that land as ordinary polyline series (extent, hover
  and SVG export all treat them uniformly): `AddHLine`, `AddVLine` and
  `AddEllipse` (Hotelling confidence ellipses). Line charts gain
  `AddHLine` control limits. Bar charts gain `SetErrorBars`, symmetric ±
  whiskers with caps (regression-coefficient confidence intervals); the
  y-domain accounts for them.
- Labels near the plot top flip below their point so they are never
  clipped by the plot-area anchor guard.

### Fixed

- **Validation errors from chart methods were silently swallowed.** The
  `if err := guithread.DoAndWaitContext(...)` idiom shadowed the outer
  `err` that closures assign (bad colors, out-of-range series indices,
  length mismatches), so e.g. `AddSeries(..., "bogus")` returned a series
  index instead of an error. Affected scatter and line chart methods
  (since 0.15.1); now every closure-assigned error is checked after the
  UI-thread hop.

## [0.15.5] - 2026-11-05

### Fixed

- **`widget.Table.Refresh` re-reads its data again (issue #58).** The
  shared-canvas-verb consolidation (issue #38) silently dropped Table's
  bespoke Refresh, the only call path into `TableWidget.Refresh()`. The
  generic verb merely redraws the outer container, so script-side
  `table.Refresh()` never re-ran `RowCount`/`Data`/cell callbacks and
  dynamic tables (e.g. goto's lars-server) could never show new rows —
  paging was the only path that refetched. Table now registers its own
  Refresh before the generic verbs, and `objattrs` verb registrars skip
  names a type already defines (a duplicate Define used to panic).

## [0.15.4] - 2026-11-04

### Changed

- **kdefilepicker v0.1.2: file-picker responsiveness and correctness fixes.**
  Selecting files and hovering no longer re-parses theme SVG icons on every
  refresh (Fyne 2.8 re-decodes an image on every `canvas.Image.Refresh`;
  measured 580 ms → 135 ms for a click-select + hover sweep in a 1000-entry
  directory). Details-column dragging works correctly on desktop (it relied
  on `DragStart`, which the desktop driver never calls) and stays smooth
  while dragging. The path edit field now follows navigation: when the
  folder changes while the path is in edit mode, the field is refilled with
  the new path, fully selected (KDE behaviour).

## [0.15.3] - 2026-11-04

### Changed

- **kdefilepicker v0.1.1: picker performance and Windows fixes.** Text
  measurement in the picker is no longer quadratic (name fields, path bar,
  list elision), which removes the several-hundred-ms focus/selection/hover
  stalls seen on Windows; preview image decoding moved off the UI thread.
  The path bar now switches to edit mode when you click next to the path,
  and text in the name/path fields is selectable (drag, Shift+arrows,
  Ctrl+A). Details columns are resizable via header separator drag and
  sortable by header click. On Windows the Places sidebar's Devices group
  now lists fixed drives and mapped network drives.

## [0.15.2] - 2026-11-04

### Changed

- **File and folder pickers now use the KDE 6 file dialog** from
  `github.com/uidbz/fyne-addons/kdefilepicker` (v0.1.0) instead of Fyne's
  stock dialog. `dialog.NewFileOpen`, `dialog.NewFileSave`, `dialog.NewFolderOpen`
  and the one-shot `dialog.ShowFileOpen`/`ShowFileSave`/`ShowFolderOpen`
  present the Breeze-styled picker as an overlay on the window: places
  sidebar with KDE bookmarks and devices, breadcrumb navigation,
  details/compact/icon views, preview dock, type filters and KDE keyboard
  shortcuts (`Ctrl+L` path edit, `Ctrl+F` filter, `Ctrl+H` hidden files, ...).
  The script API is unchanged: same methods, same `(path, err)` callback
  contract, cancel still yields `(nil, nil)`. `SetFilter` now also accepts
  space/semicolon/comma-separated extension lists. fyne-addons v0.1.0
  gained the overlay presentation, shortcut teardown on dismiss and
  `SetOpenLabel`/`SetCancelLabel` for this.

## [0.15.1] - 2026-11-04

### Added

- **Multi-series charts.** `chart.scatterchart` and `chart.linechart` now
  hold a list of series instead of one implicit dataset. New verbs on both
  types: `AddSeries(xvalues, yvalues, color?, lineWidth?)` (returns the new
  series index; color is a name or `#rrggbb`, default cycles a fixed
  palette chosen to contrast the steel-blue primary), `ClearSeries()`
  (keeps the primary series), `SeriesCount()`, `SetSeriesColor(index,
  color)`, and per-type style: `SetSeriesMarkerSize(index, size)` and
  `SetSeriesLineWidth(index, width)` on scatter (a scatter series can be
  markers, a connecting line, or both), `SetSeriesLineWidth(index,
  width)` on line. Hover highlight, tooltips, hit-testing, domain fitting
  and SVG export are series-aware; line-chart hover snaps per series and
  keeps the series closest to the pointer. `SetPoints`/`SetColor`/
  `SetMarkerSize`/`SetLineWidth` keep working as primary-series (index 0)
  shorthands, so existing scripts are unchanged.

## [0.15.0] - 2026-11-03

### Added

- **Widget text scaling on free canvases.** `scaleText` (default true) now
  scales widget text and spacing with the canvas transform through a
  `ThemeOverride`, so the designer stage (laid out at ~60%) matches play mode
  instead of showing full-size text in shrunken boxes. The scale is quantized
  and the refresh is queued, so a window resize does not refresh the subtree
  per pixel.
- **`browser.Browser.Reload()`** re-fetches the current page without adding a
  history entry (hosts use it after changing a sidecar).
- **Asset prefetching**: `render.Prefetcher` is an optional resolver capability;
  `tieassets.Assets` implements it with four concurrent downloads, and the
  scene gallery and tie-browser picker warm their thumbnail caches after a
  listing instead of one metadata fetch per visible cell.

### Changed / performance

- **Async scene indexing**: `tiestore.Store.Save` returns after the pointer
  write and enqueues the `member-of`/`links-to`/dir-type pass on a single
  ordered worker (60 s budget, errors via `OnIndexError`). `Store.WaitIndex()`
  is a barrier for tests and hosts that need the edges immediately.
- **Asset loads are deduplicated** (single-flight) and the cache stays bounded;
  concurrent cells asking for the same hash share one download.
- **Chrome rectangles are pooled** in the designer overlay (no fresh objects
  per hover/drag frame).
- **Ordered/border geometry no longer walks the canvas per child**:
  `DirectLayout` containers sum child positions from the parent rect, cutting
  the O(N·T) hit-test/selection cost.

## [0.14.0] - 2026-11-03

### Added

- **The tie module grew a compute plane: `tie.runner`.** A handle on a
  tie-runner daemon: `r.run(image, inputHash)` submits a containerized
  job and returns a `tie.job` handle (`status()`, `wait()`,
  `cancel(deployKey)`, ...), `r.pipeline({...})` submits a step graph
  the runner sequences itself (`steps()`, `wait()`,
  `resume(deployKey, fromStep)`), plus `jobs()/queue()/active()`,
  `services()/start_service()/stop_service()`, `images()`, `version()`,
  `filehost()` and `upload(path)` for staging input trees. The
  bindings drive tie's `runclient` library — the same one the
  `tie-run` CLI speaks through — and status records carry the wire
  field names from tie's `docs/runner-api.md`, so script, CLI and
  protocol spec cannot drift. See `docs/TIE_MODULE.md`
  ("Runner (Compute Plane)").

### Changed

- tie dependency is v0.8.4, the first release carrying `runclient`
  and the runner engine the new `tie.runner` bindings drive.

## [0.13.0] - 2026-11-03

### Fixed — scenes were invisible and dead to input

- **The size-hint wrapper hid every node.** `hintObject` embedded the
  `fyne.CanvasObject` interface; Fyne's render/hit-test walkers only descend
  into `*fyne.Container` and `fyne.Widget`, and painters only draw concrete
  canvas types. Nothing below the wrapper was painted, hit-tested, registered
  with the canvas, or positioned absolutely — a blank page and an editor with
  selection boxes but no widgets. It is now a real widget with a renderer.
- **`text` components were invisible** for the same reason (`scaledText`).
- **Error scenes** rebuilt their padded container on every `Object()` call
  (unstable identity); it is built once.
- **A `border` with unoccupied slots panicked** on the first refresh (nil
  entries in the layout's object list).
- Added pixel and hit-test regression tests (`scene/render/paint_test.go`).

### Fixed — fluid drag and resize

- **No cascading refreshes on hot paths.** Drag previews, placements, inserts
  and `View.Apply` no longer call `Container.Refresh()`, which recursively
  refreshed every child and re-decoded every image (including the background)
  on every pointer event. `FreeLayout.LayoutObject` places one child;
  `canvas.Refresh` repaints without refreshing the tree.
- **The selection box follows the drag** instead of sitting at the committed
  position until release; it also refreshes on stage layout changes.
- **Panel rebuilds are deferred** until a gesture ends (mouse-down no longer
  rebuilds the inspector before the first drag event).
- **The overlay is no longer `DoubleTappable`**, so single taps are not delayed
  by the driver's 300 ms double-tap window; double-click is detected locally.
- **Resize uses edge maths**: the opposite edge stays fixed, snapping applies
  to the moving edge, the minimum size stops the edge, Shift keeps the aspect
  ratio and Alt disables snapping.
- **Palette drag drops under the pointer** at the default component size
  (it used the chip's top-left corner and a rubber-band rectangle).
- **Reparenting requires Alt**, so a drag over another container no longer
  moves the node by accident.
- Nudge key-repeat coalesces into one undo step; the inline text editor is a
  proper `editorEntry` (no duplicate renderer).

### Fixed — saving reliability

- **Ctrl/Cmd+S works from inspector fields.** The driver gives shortcuts to the
  focused widget, and `Entry` swallowed unknown ones; `editorEntry` forwards
  save/close (and F4) to the editor. Canvas shortcuts are installed while the
  editor is open.
- **Edits made during an async save stay dirty.** Saves checkpoint the history
  and mark exactly that state saved; a byte comparison covers undo/redo during
  the save.
- **Overlapping saves are queued**, not dropped; Done during a save waits for
  it (and saves once more if the document changed).
- **Leaving edit mode** (pencil/F4/Ctrl+E) goes through the save prompt, and
  the provider is always told when the editor closes (autosave stops).
- **No-op saves are skipped**, and there is a persistent save indicator via
  `Options.OnSaveState`/`OnSaveDone`.
- **Inspector fixes**: action fields no longer rebuild the inspector on every
  keystroke; the slot select no longer fires a no-op edit from `SetSelected`;
  event edits look nodes up by ID (the document is cloned on every Apply).
- **Dialogs**: Save/Discard/Cancel on close, Cancel on conflicts, a second
  confirmation before Reload discards edits, and "Later" keeps a draft.
- **Blocked saves are actionable**: the Problems tab comes forward and the
  first invalid node is selected.

### Fixed — tie store

- **Transport errors no longer look like a missing document.** `documentHash`
  returned `("", nil)` on any Get error, causing spurious save conflicts (whose
  Reload choice discarded edits) and making the browser overwrite the home
  scene with the starter page. Only `ErrNotFound` means "no document"; the
  dead `scene.json` child fallback (JSON is `unknown-file`, invisible to
  `ReadTieDir`) is gone.
- **Sidecar scripts load from inside the scene directory** (`LoadScript`,
  `SaveScript`); the old sibling resolution pointed at the parent directory and
  rendered scripted scenes blank.
- **Indexing**: asset-kind props only (when a schema is set), errors reach
  `OnIndexError`, and saves sync the collection.
- Thumbnails are serialized per store (concurrent saves cannot race on
  `thumbnail.png`). The client is behind a narrow interface so the error paths
  are unit-tested.

### Fixed — browser shell

- **F4 never fired**: the GLFW driver only builds custom shortcuts for keys
  with a modifier. Ctrl/Cmd+E is now the binding; F4 is handled as a plain key
  when nothing is focused and forwarded by the editor overlay/fields.
- **Errors show an in-page panel** with Retry (and Edit when the page is
  editable) instead of a blank page and a transient status line.
- **`tie:` relative URLs resolve like file paths** (`tie:/scenes/kitchen`), not
  as `tie:///…`.
- **Back/Forward ask the editor before moving the history cursor.**
- Pages expose `Dispose`, so a replaced scene view releases its async loads.

### Fixed — tie components and visuals

- Gallery honours the `tile` prop, guards recycled cells against stale loads,
  and shows query errors/empty results.
- `tie.audio`/`tie.video` have default play/open actions; `tie.related` output
  is sorted; the asset cache is bounded and names resources from the original
  filename (SVG decoding).
- `free` has a `backgroundColor` design-area fill (empty keeps the old
  letterbox look), and the designer draws high-contrast outlines for hotspots
  and slots in edit mode.

### Changed

- `browser.Page` gains `Script`, `ScriptErr` and `Dispose`.
- `designer.Options` gains `OnSaveState` and `OnSaveDone`.
- `scene/store/tie.Store.Client` is a narrow `Client` interface; `Store.Schema`
  restricts indexed asset props.

## [0.12.0] - 2026-11-02

### Added — remaining designer/tie roadmap

- **Async asset picker hook**: `designer.Options.AssetPick` now takes the
  property kind and a completion callback, so hosts can open dialogs without
  blocking the UI. tie-browser uses it for tag-query thumbnail grids (media)
  and scene-path selection (scene refs).
- **Multi-document story map**: the story map now loads linked scenes through
  the host `Embed`/store resolver (two levels) and draws scene-level cards and
  edges.
- **Touch-first editor layout**: mobile drivers get a vertical split with
  bottom Palette/Inspector/Outline/Problems tabs instead of side panels.
- **File-hosted scene thumbnails**: fynerisor-browser writes `thumbnail.png`
  beside a saved scene file using an offscreen Fyne render.
- **Tie image caching/picker fixes**, polygon validation/API polish, and docs
  for the completed roadmap.

tie-browser now includes media/scene asset pickers. Native pwplay/mpv playback
remains the main follow-up (the current opener uses the system handler).
## [0.11.1] - 2026-11-02

### Fixed / polished

- Polygon hotspot validation now caps points at the renderer's 16-vertex limit
  and warns when a polygon has fewer than three points.
- tie asset thumbnails are cached under the full content hash, so gallery cells
  no longer reload the same thumbnail on every refresh.
- Mobile device detection is nil-safe on test/embedded drivers.
- The designer inspector exposes `style` overrides (foreground, background,
  text size, bold, italic); changes rebuild only that node's subtree.
- Added tie component registration tests and a tie-browser home-scene
  integration test.

## [0.11.0] - 2026-11-02

### Added — designer and tie-browser roadmap

- **Inline text editing**: double-click a label/text/button node to edit its
  `text` property in place (Enter/focus-loss commits, Esc cancels).
- **Wrap/unwrap/convert**: put selected siblings into `vbox`, `hbox` or `free`
  from the context menu, unwrap a container, and convert free containers to
  layout containers (and back) while preserving the visual arrangement.
- **Autosave and conflict resolution**: a 30-second draft (restorable from the
  toolbar or on open), Overwrite/Reload on version conflicts, and explicit
  unsaved-change prompts.
- **Device and zoom previews**: Responsive/Desktop/Tablet/Phone frames,
  50–200% zoom with scrolling, and theme text scaling for layout-root scenes.
- **Palette drag-and-drop**, polygon hotspot point editing (draggable handles,
  add/remove point, points inspector), story map of outgoing scene links, and
  larger touch handle targets.
- **Style overrides** applied through a Fyne theme override; host-resolved
  `embed` scenes with a same-origin check; `render.StoreResolver`.
- **tie components**: `scene/render/tie` registers `tie.image`, `tie.gallery`,
  `tie.collection`, `tie.tags`, `tie.related`, `tie.document`, `tie.audio` and
  `tie.video`; `scene/store/tie` now indexes `member-of`/`links-to`, marks the
  dir-type `scene`, and stores save thumbnails.
- **tie-browser**: `tie-gui/cmd/tie-browser` — tie scene storage, home scene,
  F4 designer, source view, save/reload, indexing, thumbnails and a `tie.*`
  component palette. Native pwplay/mpv playback and tag/thumbnail pickers remain
  follow-ups.

## [0.10.0] - 2026-11-01

### Added — scenes and the scene designer

- **Scene documents** (`scene/`): a canonical, versioned JSON page format
  (`fynerisor.scene/1`) with a pure-Go document model, component specs and
  registry, validation, invertible operations, undo/redo history and
  file/HTTP/memory stores. Documents are limited to 2 MiB, 5000 nodes and depth
  32; unknown component types keep their data and render as placeholders.
- **Scene runtime** (`scene/render/`): component factories, incremental
  `View.Apply`, a `FreeLayout` with `none|fit|fill|stretch` scaling and
  WinForms-style anchors, action engine, async asset resolution, and the
  standard component set (layout, display, shapes, inputs, hotspot, link,
  embed placeholder, script slot). Unknown types degrade gracefully.
- **Designer** (`designer/`): in-place WYSIWYG editor with one input-shielding
  overlay, select/move/resize/marquee, container drop/reorder/reparenting,
  grid and sibling-edge snapping with guides, palette, outline (hide/lock),
  schema-driven inspector, event action editor, problems panel, clipboard
  fragments, duplicate/delete/z-order, undo/redo with coalescing, save with
  optimistic concurrency, and preview mode.
- **Risor binding** (`gui/scene/`): opt-in `WithScene`, `scene.Load/Parse/New`,
  `page.Node/Find/Bind/Values`, `node.On/Off/Set/SetPlace/SetContent`, and
  delegation to the existing widget/canvas wrappers. `call` actions that fire
  before `Bind` are buffered.
- **Browser**: page kinds (`.risor` and `.scene.json`), `LoadPage`,
  `RenderScene`, `EditorProvider`, `EnableEditor`, F4/pencil in-place editing,
  `Window.ExecuteWith` (run-scoped globals) and `Window.Release`.
- **CLI**: `fynerisor check` validates scene documents and compiles their
  sidecar scripts; `fynerisor scene` renders one; new
  `cmd/fynerisor-designer` standalone editor. `fynerisor docs` now includes
  generated scene component tables and the scene script types.
- **tie integration**: `scene/store/tie` stores a scene as a typed tie
  directory (stable DirUID, `scene-doc` pointer, content-addressed
  `scene.json` versions, conflict checks); `scene/render/tie` resolves
  `tie:<hash>` assets through the filehost with thumbnail preference. Both are
  integration-tested against the tie test environment (skipped when absent).
- **Docs/examples**: `docs/SCENES.md`, `docs/DESIGNER.md`, examples 44 and 45,
  and the generated API reference.

tie-browser (M6) builds on the same interfaces in `uidbz/tie-gui`; its storage
model and component plan are documented in `docs/SCENES.md`.

### Breaking

- **`Window.Status` is now an accessor, not a field.** `Window.Status()`
  returns the last status string; writes go through `SetStatus`. The field
  was written by the Execute goroutine and read by hosts/tests without
  synchronisation (a data race). `CanvasObject.Status()` is unchanged.
  (issue #15)
- **`go(() => {...})` no longer runs concurrently with the script.** The
  closure is queued on the script's VM goroutine and runs after the current
  body or event, in call order, serialized with all other callbacks. The old
  raw-goroutine form raced the single-threaded VM (the corruption class
  documented in `docs/CONCURRENCY.md`). This is the permanent semantics
  (issue #17): the GUI stays responsive while such work runs because script
  code never runs on Fyne's UI thread; real parallelism belongs in Go (a
  host global or module that does the work and reports back through a
  callback). (issues #15, #17)
- **`gui.safeCall` is gone**; use `vmexec.NewCallback` (issue #17).
- **`risorwidget.NewMultiLineEntry` takes the window** like the other entry
  constructors; multi-line entries previously panicked in `OnSubmitted`.
  (issue #36)
- **Relative `import()` paths resolve against the importing script, not the
  process working directory.** A host that tells fynerisor where a script
  came from (`LoadScriptFrom(script, source)` — now used by both CLI and
  browser) gets imports resolved against the script's own directory, or,
  for scripts loaded over HTTP(S), against the script's URL with a
  same-origin policy: relative imports fetch from the script's own server,
  cross-origin URLs are rejected, and local filesystem paths are never
  consulted for remote scripts. Cache and cycle-detection keys are
  canonicalised (absolute path / absolute URL), so `./a.risor` and
  `a.risor` are the same module. Scripts loaded via the old `LoadScript`
  keep the CWD behaviour. (issue #8)
- **`gui/vmguard` is removed; `gui/vmexec` replaces it.** The old guard
  was one process-wide variable; a `vmexec.Run` owns one VM goroutine,
  one reentrant guard and one event queue *per script run*. Widget code
  registers script functions with `vmexec.NewCallback` and calls `Fire`
  (events, async) or `Call` (render getters, sync, may return
  `vmexec.ErrBusy`). `window.Do(fn)` and shortcut handlers now run on the
  script's VM goroutine instead of being re-dispatched onto the UI thread
  (widget methods already marshal their own UI work). (issue #13)
- **Every widget callback goes through `vmexec.Callback`.** Event handlers
  that used to run synchronously on the UI thread (`Button.OnTapped`,
  `Tree`/`List`/`GridWrap` `OnSelected`/`OnUnselected`, `Table.SetOnClick`,
  `AppTabs.OnSelected`, `Markdown.SetOnTapped`, chart hover/click) are now
  queued on the script's VM goroutine like all other events. Passing a
  non-function where a callback is expected now *raises* an error instead
  of returning an error value. (issue #12)
- **Imported modules belong to a run.** Every `Execute` starts with an
  empty module cache, so a reload (`--watch`, browser refresh) imports
  modules again instead of reusing the previous run's instances — edited
  modules are picked up, and no module state or module-registered
  callback is shared with a stopped run. On re-`Execute` the previous
  run's keyboard shortcuts, script-installed main menu and
  drop/stdout-capture handlers are removed. (issue #16)
- **Script-visible errors now raise.** ~600 arity/type/argument/I-O
  checks across gui, modules, core and browser builtins returned error
  *values* (`return object.Errorf(...), nil`): a call like
  `widget.NewButton("Save")` (missing callback) handed the script an
  error object and execution continued, surfacing the failure later at
  `SetContent` far from its cause. All of them now *raise*
  (`return nil, object.Errorf(...)`): catchable with
  `try { … } catch e { e.message() }`, and without a catch the run
  stops at the failing line with the message. This matches Risor v2's
  own object convention and the json/http conversions from earlier
  releases. Scripts that tested results with `.Type() == "error"`
  should switch to `try`/`catch`. (issue #30)
- **Dead object methods removed.** `Cost() int` (43 impls) is not part
  of the Risor v2 `object.Object` interface — all removed. `MarshalJSON`
  stubs that only returned "unable to marshal" (~90 impls) removed; the
  json path goes through `internal/convert`, which already reports
  "no JSON representation". Real JSON forms are kept: `time.Time`
  (RFC3339), `io` stream handles, `exec.Result`. Also removed:
  `App.String`, the deprecated always-error stubs
  `core.Context.ImportScript`, `core.Context.EvalWithImports`,
  `gui.Window.ImportScript` (use the runtime `import()`), and the
  script-visible `window.Canvas` attribute, which returned the window
  itself — pass `window` where a popup parent is needed
  (`widget.NewPopUp(content, window)`). `gui.IsCanvasObject` is now an
  alias of `widget.IsCanvasObject` instead of a second definition.
  (issue #33)
- **`gui.WithSQL()` removed; use `gui/db` (issue #40).** Like core
  before it, `gui` no longer imports `modules/sql`, so embedding gui no
  longer links the MySQL/PostgreSQL/SQLite(cgo)/SQL Server drivers.
  Migrate: `import "github.com/uidbz/fynerisor/gui/db"`;
  `gui.NewWindow(w, db.WithSQL())`.
- **One option mechanism (issue #40).** `core.Option` is an exported
  interface over a neutral `core.Config`, applied in a single ordered
  pass; `gui.Option` is now an alias of it, so options interoperate:
  `core.WithHTTP()` configures a gui Window, `gui.WithStatusCallback`
  is a plain option accepted anywhere. The old two-pass, concrete-type
  application (new option types silently ignored) is gone. Existing
  `With*` calls keep working unchanged.
- **`gui` now composes `core` instead of copying it (issue #32).**
  `require()`, the `ScriptRunner` (now with the import-base pair:
  `LoadScriptFrom`/`Snapshot`, plus `core.EvalScript`), and the module
  import machinery (`core.WrapModuleExports`, `core.BindModuleFunction`,
  `core.LoadImportSource`, `core.IsHTTPURL`, `core.FetchScript`) have a
  single implementation shared by headless and GUI runtimes — bugs in
  that area are fixed once. `gui.ScriptRunner` is removed (use
  `core.NewScriptRunner`); `gui/require.go`, `gui/scriptrunner.go` and
  the duplicated import helpers are gone (~350 lines).
- **`browser` navigation is async; auth is a callback flow (issue #28).**
  `Config.LoadContent` now takes a `context.Context` (superseded
  navigations cancel their fetch instead of freezing the window up to
  the client timeout); 401s are the sentinel `browser.ErrUnauthorized`
  (match with `errors.Is`), not an error string; `AuthProvider` became
  `ShowAuthDialog(ctx, url, parent, done)` — the form that used to
  "return immediately with empty credentials" is now a real modal
  login dialog, so Basic-auth pages actually open. `History` is
  mutex-guarded; `CopyToClipboard` marshals to the UI thread; a repeated
  error on a later page is shown again (dedupe resets per navigation).
- **Registry-backed attrs for every script wrapper type (issue #38).**
  All ~100 wrapper types resolve attributes through `object.AttrRegistry`
  instead of hand-written `GetAttr` switches. Arity errors raised by
  registry methods now read
  `widget.Label.SetText: expected 1 argument, got 0` instead of
  `wrong number of arguments. got=1, want=2` (module-namespace factory
  builtins — `widget.NewButton` and friends — keep the old wording).
  `Tree`'s bespoke `Refresh` arity message is standardized to the shared
  canvas verb.
- **`window.Do` (script attribute) is removed.** After issue #17 it was a
  pure alias of `go()`: same callback queue, same ordering — and all
  script code can already touch widgets from anywhere, since widget
  methods marshal their own UI work (issue #49). Use `go(fn)`. The
  Go-side `Window.Do(func())` host API (host goroutine → VM goroutine
  marshalling) is unchanged and unrelated.

### Fixed

- Script access to Fyne objects no longer races with the UI thread. Every
  attribute read/write, `Inspect` and method call on a gui object (widgets,
  containers, canvas objects, dialogs, menus, bindings, the window and the
  factories) now runs on Fyne's UI thread — previously e.g. reading
  `entry.Text` while the user typed was an unsynchronized read on the
  script's goroutine. Builtins that do I/O (`canvas.NewImageFromURI`,
  chart `SaveImage`) are marked `guithread.OffUI` and only marshal their
  Fyne work; image downloads honour the run's context and a 30 s timeout.
  Tests can reproduce the real UI-thread split (`startUILoop`) instead of
  relying on Fyne's inline test driver (issue #49).
- A stopped or replaced run can no longer write window state: its
  `window.SetStatus`, `window.SetContent`, `window.SetMainMenu` and final
  "Ready!"/"ERROR" status are ignored, and its widgets' callbacks are
  dropped. `Execute()` called from inside a running script (as
  `browser.Open` does) returns immediately instead of waiting up to 2 s
  for its own goroutine. `window.SetMainMenu` now runs on the UI thread
  (issue #16).

- About 30 callback sites (Tree and GridWrap getters, `Button.OnTapped`,
  `MenuItem`, `Markdown`, `Hyperlink`, `Slider`, `SelectEntry`, `DateEntry`,
  `Calendar`, `Entry`, chart callbacks, bindings) called the VM directly:
  without panic recovery (a faulty handler crashed the process) and
  without the VM guard (getters ran concurrently with handlers). Tree and
  GridWrap getters now keep last-known values while the VM is busy and
  refresh once it is idle (issue #12).

- Two windows or embedded views no longer block each other: while view A
  runs a handler, view B's render getters (List/Table) answer instead of
  being rejected as "concurrent VM access" and showing stale data. Risor's
  lazily-created type registry is now initialized once, so two VMs
  starting at the same moment no longer race inside Risor (issue #13).
- fynerisor-browser no longer enables the `os` module for pages; remote
  scripts can no longer read, delete or exfiltrate local files or run
  commands (issue #7, security).
- `Execute()` now passes its run context to `risor.Eval`: `Stop()`,
  re-`Execute()` and browser navigation actually cancel the previous VM
  (issue #9).
- The callback loop starts before the main body, and event sends never
  block Fyne's UI thread; the 11th interaction after a script error, a
  long-running body, or `Stop()` no longer freezes the app (issue #10).
- `Entry.OnChanged` and `binding` listeners no longer spawn a goroutine
  per keystroke/change into the VM (issue #11).
- Data races: `Window.Status`, `ScriptRunner.LoadScript` vs `Eval`, the
  callback channel pointer, and successive `Execute()` runs are now
  synchronized; `go test -race ./...` passes (issue #15).
- `clipboard.Read()` returns the real clipboard content when called off
  the UI thread (new `guithread.DoAndWait`, also used by chart SVG
  exports) (issue #18).
- GUI `import()` of a URL answering 404/500 now fails loudly with the
  status code; the broken duplicate fetcher was deleted in favour of the
  shared `core.FetchScript` (timeout + size limit) (issue #19).
- `require("@")` no longer panics; the "module not enabled" hint names
  the real option (`WithHTTP`, `WithSQL`, …) (issue #20).
- `widget.NewForm` list arguments expand the current argument, not
  `args[0]` (issue #21).
- The CLI no longer calls the removed `ImportScript` for analysed
  imports; a script with a top-level `import(...)` line no longer makes
  it exit(1) (issue #22).
- Small inconsistencies: `widget.NewMuliLineEntry` typo, copy-pasted
  "button" error messages, wrong `want=` counts, `NewAccordionItem`
  detail argument now renders, `NewCalendar` rejects non-time arguments
  instead of silently defaulting (issue #36).
- Creating a window or embedded view from a background goroutine no
  longer re-records that goroutine as the GUI thread. fynerisor now uses
  `guithread.Init` (first caller wins, then a one-time `fyne.Do` probe
  records Fyne's real event-loop goroutine); `guithread.SetMain` remains
  as an explicit override for hosts and tests (issue #14).

### Added

- **`MultiLineEntry.SetMinRowsVisible(count)`** (issue #53). The entry
  wrapper now exposes Fyne's row-count setter, so scripted editors can choose
  their height instead of accepting Fyne's default of three rows.
- **`vmexec.Call` / `Run.Call` for host-dispatched script handlers
  (issue #54).** The helper installs the VM call function into the handler's
  context before invoking the closure, so a host event bridge (`window.Do` +
  a captured `object.CallFunc`) no longer needs `object.WithCallFunc`, and
  handlers can create widgets with callbacks without failing with "unable to
  get call function". `Run.Call` also rejects handlers from stopped runs.
  `vmexec.NewCallback` now makes the same context invariant explicit for
  fynerisor's own widget callbacks. `docs/CONCURRENCY.md` has a worked bridge
  example.
- **`fynerisor docs` generates the API reference (issue #47).**
  `fynerisor docs --markdown -o docs/API.md` (also `--json`; also
  `go generate .`) renders every script-visible type and attribute from
  the compiled attribute registries (#38) into `docs/API.md`. CI
  regenerates and diffs the file, so the reference cannot drift from the
  code. README's duplicated API listing was replaced with an overview +
  link; `docs/README.md`, `llms.txt` and `doc.go` point at the generated
  file as authoritative for signatures.
- **Typed script lifecycle.** `gui.RunState` (`StateIdle`, `StateRunning`,
  `StateReady`, `StateFailed`, `StateStopped`), `Window.State()`,
  `Window.Start(ctx) <-chan error`, `Window.Run(ctx) error` and
  `gui.WithOnStateChange(func(RunState, error))`, mirrored on
  `CanvasObject`. Hosts no longer need to parse the `"Ready!"` /
  `"ERROR: ..."` status strings, which scripts can also write with
  `window.SetStatus`; the status text remains for display. The CLI's
  `--headless` mode uses `Run` with a 30 s timeout instead of polling the
  status (exit code 0/1 as before), and fynerisor-browser shows its error
  page on `StateFailed` instead of on any "ERROR: " status (issue #39).
- **`gui/vmexec`**: the per-run script executor (`Run`, `Callback`) used
  by all widgets; see `docs/CONCURRENCY.md` (issue #37).
- **`gui.NewCanvasObject` for embedding in existing Fyne apps.** A script can
  now be hosted as a regular `fyne.CanvasObject` and placed anywhere a widget
  fits (containers, border slots, tabs, dialogs). `window.SetContent` renders
  inside the object instead of replacing the host window's content.
  `WithHostWindow(host)` opts the embedded script into window-level features
  (dialogs, shortcuts, main menu, `window.Canvas`, `window.Close`, drops);
  without it those functions return clear script errors rather than panicking.
  The object also exposes `Window()`, `LoadScript`, `CompileScript`, `Execute`,
  `Stop`, `Clear` and `Status`. See `examples/43-embedded-canvas-object`.
  `Window.Stop()` is now public for cancelling an execution from Go.

- **Interactive charts.** All five chart types (`chart.NewBarChart`,
  `NewLineChart`, `NewScatterChart`, `NewHistogram`, `NewBoxPlot`) are now
  live widgets built from Fyne canvas primitives instead of static PNG
  snapshots rendered by gonum/plot. On every chart, with no setup:
  hovering highlights the element and shows a label/value tooltip; the mouse
  wheel zooms around the cursor; dragging pans; double-click resets the view.
  New script API per chart: `OnTap/OnHover/OnSecondaryTap((i, label, value) => ...)`
  (right-click + `widget.NewPopUp` enables context menus), feature toggles
  (`ShowGrid`, `ShowValues`, histogram `ShowNormal`), zoom controls
  (`SetZoomEnabled`, `ResetZoom`), live data updates (`SetValue`, `SetData`,
  `SetPoints`, `SetBins`, `SetValues`, and `SetLabel`),
  appearance setters (`SetColor`, `SetBarColor`, `SetMarkerSize`,
  `SetLineWidth`), and `SetTitle`.
  See `examples/42-interactive-charts`.

- **OS module parity with plain risor (issue #1).** `os` gains `copy_file(src,
  dst)` (preserves mode), `remove_all(path)`, `mkdir(path[, mode])`,
  `create(path)`, `args()` (script arguments, like risor v1's `os.args`), and
  `home_dir()` (shortcut for `current_user().home_dir`). These restore names
  goto-apps expect from the v1 os module that fynerisor's trimmed module had
  dropped. `os.read_dir` entries now also carry a full `path` field next to
  `name`. Script arguments are populated by the `fynerisor` CLI automatically;
  embedding hosts use `core.WithScriptArgs(...)` / `fynerisor.WithScriptArgs(...)`
  (thin wrapper over `osmodule.SetScriptArgs`).

- **SVG chart export.** `SaveImage(path[, w, h])` and `WriteSVG([w, h])` on
  every chart serialize the exact scene being displayed (static, selectable
  text; crisp at any scale). PNG is intentionally not supported; SVG converts
  cleanly for reports (pandoc embeds it automatically). The old "chart as a
  generated image" use case is fully covered by exporting, so the static
  renderer was removed entirely; gonum/plot is no longer a dependency.

- **Modules compose like shell filters (issue #41).** `io` is now the one
  byte/text stream module: `io.read(path | bytes | io.stdin)`,
  `io.lines(path | io.stdin)`, `io.write(path | io.stdout | io.stderr, text)`
  (returns the byte count), and `io.copy(src, dst)` which preserves the
  source's mode. `json.format(v[, indent])` completes the parse/format
  transform pair next to `csv.parse`/`csv.format`. So
  `csv.parse(io.read(p))`, `json.parse(http.get(u).body)`,
  `csv.parse(exec("query.sh").stdout)` and `io.write(io.stdout, csv.format(rows))`
  all compose — data is no longer hard-wired to files.

- **Capability presets and custom options (issue #40).** `core.Safe()`
  (strings/filepath/time/json/csv), `core.Files(readOnly bool)` (io +
  os; read-only *removes* the mutating operations — `io.write`,
  `os.mkdir_all`, `os.exec`, ... raise "attribute not found"),
  `core.Exec()`, `core.HTTP()`, `core.Full()` (CLI default set, sans
  SQL). Hosts state policy — "read-only files, no exec" — instead of
  accepting all-or-nothing module grants. `core.Module(name, value)`
  and `core.NewOption(func(*core.Config))` let hosts register their own
  modules and configuration steps on the same mechanism.

### Changed

- **Chart engine internals (`gui/chart/`).** New shared engine: `scale.go`
  (linear scales with clamped zoom/pan and nice-tick generation), `scene.go`
  (serializable primitive scene + clip-aware painter + SVG writer),
  `core.go` (widget/renderer, pooled canvas objects, axes/grid/tooltip
  chrome), `interact.go` (hover/tap/scroll/drag handling + shared Risor
  verbs; the interactive surface — `OnTap`/`OnHover`/`OnSecondaryTap`/
  `ShowGrid`/`ShowValues`/`SetZoomEnabled`/`ResetZoom`/`SetTitle`/
  `WriteSVG` — is now a generic `addInteractive` registrar over each
  chart type's attr registry). Chart types supply geometry + hit-testing only.
- **Introspection everywhere (issue #38).** `Attrs()` is populated for
  every wrapper type (it returned `nil` for 81 of 88), so scripts, tests
  and tooling can enumerate each object's attributes; this is the base
  for the generated API reference (issue #47). Canvas wrappers gain the
  consistent `Resize`/`Move`/`MinSize`/`Visible` verb set via
  `gui/objattrs` (some widgets previously lacked some of them), layout
  containers share `Append`/`Remove`, and the module namespaces
  (`widget`, `container`, `dialog`, `binding`, `chart`, `canvas`) are
  registry-driven too.
- **Chart errors are real Risor exceptions.** Chart builtins now return Go
  errors (which throw and are catchable with `try/catch`) instead of the
  previous silently-returned error objects. Constructor validation is
  unchanged.
- **Box plot visuals.** Now a Tukey box plot (IQR box, median, 1.5*IQR
  whiskers, mean marker, outlier points) instead of box + fitted normal
  curve overlay. The histogram normal curve remains (togglable via
  `ShowNormal`).
- **`log.Fatalf` removed from chart construction** (bad data no longer
  crashes the process; it raises a Risor error).

### Added

- **`clipboard` global** with `clipboard.Copy(text)` and `clipboard.Read()`.
  Wraps fyne's `app.Clipboard` through `guithread.Do`. Handy for copy buttons on
  non-selectable widgets (e.g. Markdown/RichText, which fyne cannot select).

- **`canvas.NewText(text, color)`.** A colored, non-wrapping text object (wraps
  fyne's `canvas.Text`, which has a `Color` field — unlike `widget.Label`, whose
  color only follows theme Importance). Settable attrs: `Text`, `Color`
  (name/hex), `Size`. Use to tint a heading to match a custom background.

- **`Selectable` attribute on `widget.Label`.** Maps to fyne's `Label.Selectable`
  (2.6+); `lbl.Selectable = true` makes label text selectable/copyable. Note
  fyne's `RichText`/`Markdown` has **no** selection support, so markdown text
  cannot be made selectable — use a selectable `Label` if selection matters more
  than markdown formatting.

- **`Wrapping` / `Truncation` attributes on the `Markdown` widget.** fyne's
  `RichText` (which Markdown wraps) defaults to `Wrapping=Off`, whose MinSize
  width is the longest paragraph on one line — inside a `container.Scroll` that
  grows a horizontal scrollbar instead of wrapping. Setting
  `md.Wrapping = constants.TextWrapWord` collapses the MinSize width so the
  scroll sizes to the viewport and markdown text autowraps.

- **`canvas.NewRectangle(fillColor, cornerRadius)`.** Rounded/filled rectangles
  for card and chat-bubble backgrounds. Colors accept names or hex
  (`#RGB`/`#RRGGBB`/`#RRGGBBAA`); `FillColor`, `StrokeColor`, `StrokeWidth` and
  `CornerRadius` are settable attributes. Combine with
  `container.NewStack(bg, container.NewPadded(content))` for a rounded card.

- **`ScrollToBottom()` / `ScrollToTop()` on `container.Scroll`.** Wraps Fyne's
  `Scroll.ScrollToBottom`/`ScrollToTop` through `guithread.Do`, so scripts can
  keep a chat or log view pinned to the newest content after appending to a
  scroll (e.g. `s.ScrollToBottom()` right after `window.SetContent(...)`).

- **Relation value types in the `@tie` module.** `db.value_types()` returns the
  value type declared for each relation in the collection (`relation -> type`
  string map; `string` is the default and is omitted), and
  `db.set_value_types({...})` declares the type of the named relations, merging
  into whatever the collection already holds — relations not named are left
  alone. Types are advisory annotations on a *relation*, not a constraint on
  stored values: the store keeps values as plain strings and never validates a
  value against its relation's declared type. This types table columns for free,
  since a column's key is a relation.
- **`numeric` option in `tie.query`.** `db.query({sort_by_value: "mass",
  numeric: true})` reads the sorted values as numbers instead of strings, so 9
  precedes 10. Values that do not parse sort last in either direction. It is the
  ordering half of the value-types feature: declare a numeric relation with
  `set_value_types`, then sort on it with `numeric`.

### Changed

- **SQL is now opt-in in the headless `core` package.** `core.WithSQL()` was
  removed: importing `core` pulled go-sql-driver/mysql, lib/pq,
  microsoft/go-mssqldb and mattn/go-sqlite3 into every binary through
  `modules/sql`, even when no database was used. Headless users now import
  `github.com/uidbz/fynerisor/core/db` and pass `db.WithSQL()`; binaries that
  do not import it link without the DB drivers (several MB smaller static
  builds). `gui.WithSQL()` is unchanged.

- Upgraded the tie dependency to the per-collection value-type registry commit
  (410474f, `v0.5.2-0.20260904115826-410474f21ff3`), which `value_types` and the
  `numeric` query option build on. The `@tie` module's public API is otherwise
  unchanged.

- **Item templates are never faked while the VM is busy (issue #50).**
  `List`/`GridWrap` `CreateItem`, `Tree` `CreateNode` and the `Table`'s
  `CreateCell` are render getters: when the script's VM was busy they
  answered with a placeholder `widget.Label`, which Fyne pools for the
  row's whole life — every later `UpdateItem` then handed the script that
  Label instead of its widget, permanently. They now hand Fyne an empty
  slot (or, for the table, leave the cell empty) that takes the script's
  real widget the first time an update getter runs with a free VM. As a
  side effect `Tree.UpdateNode` now passes non-Label node widgets (Card,
  Button, ...) as their proper wrapper type instead of `nil`.

- **The script-event queue never drops events; change events coalesce
  (issue #51).** The per-run queue was bounded at 100 with dropped events;
  fast typing during a long body could lose the last `OnChanged` forever.
  Discrete events (taps, submits, selections, dialogs) are now queued
  without bound — a backlog deeper than `vmexec.Config.QueueSize` is
  reported once instead of dropped. Change-style events (Entry,
  SelectEntry, DateEntry and Slider `OnChanged`, binding listeners) are
  coalesced per callback: at most one is pending, always carrying the
  latest value, so a burst can neither fill the queue nor lose the final
  state. `vmexec.ErrQueueFull` is gone; `Callback.FireCoalesced` /
  `Run.EnqueueCoalesced` is the new registration API for change events.

### Added

- **CI now runs the race detector (issue #45).** `.github/workflows/ci.yml`
  runs gofmt, `go vet`, `go build` and `go test -race -count=1 ./...` on
  every push and pull request. This is the acceptance criterion from the
  October 2026 review; the `-race` failures it guards against were already
  fixed on main (issue #15), so the suite is green from the first run.
- **Regression tests for run reclamation and binding thread safety
  (issue #45).** `TestReplacedRunIsReclaimed` proves a replaced run's VM
  environment and its window-side registrations (shortcuts, drop/stdout
  hooks, the current-run pointer, queued events) become garbage-collectable
  after a new `Execute` — no leak, and no finalizer or manual `Destroy`
  needed anywhere. `TestBindingConcurrentWritesKeepLatestValue` and
  `TestBindingBoundWidgetSyncFromHostGoroutines` hammer a script-visible
  binding from many host goroutines while listeners and bound widgets are
  live, pinning down the contract: hosts may read and write bindings from
  any goroutine (Fyne's storage is internally locked), while script
  handlers always run on the run's VM goroutine and always see the last
  value written.

### Changed

- **The data-binding thread-safety contract is documented**
  (`docs/CONCURRENCY.md`): the wrappers are stateless pass-throughs over
  Fyne's locked bindings, script access is UI-thread-routed like every
  other attribute access, and listener notifications coalesce through the
  run queue. This closes the old roadmap item "per-object mutexes in the
  binding layer" — the issue #49 routing made those mutexes unnecessary.
- **Stale docs refreshed (issue #46).** `docs/README.md` no longer claims
  callbacks "execute on the GUI thread via a function queue" (they run on
  the run's VM goroutine; the UI thread never blocks), the `CLAUDE.md`
  callback snippet now shows `vmexec.NewCallback` instead of raw
  `object.GetCallFunc`, and `docs/IMPROVEMENTS.md` is marked as a
  historical, superseded plan. `docs/CONCURRENCY.md` gained the "Multiple
  runs, one UI thread" and "Data bindings" sections covering the
  multi-window model (one queue + guard per run, one UI thread per
  process).

### Changed

- **`@http` rewritten (issue #25).** Requests carry the builtin's
  context: stopping a script aborts an in-flight HTTP request
  (`http.NewRequestWithContext`). All requests share one client and
  connection pool (30s timeout per request). The auth/header option
  parsing that was copy-pasted five times is one helper, and `fetch` is
  now the only method that honours an options `method` override. Response
  bodies are capped at `MaxResponseBytes` (32 MiB), and `body_bytes`
  gives the exact bytes (binary bodies are no longer mangled by the
  string form). `response.json` is built into the map before wrapping —
  the old post-hoc mutation is gone. Script args/type errors now *raise*
  (issue #30 convention) instead of returning uncaught error values.
  `gui`'s dead `loadScriptFromPath/File/URL` loaders (untimed
  `http.Get`s, never called; imports already go through `core.FetchScript`)
  are removed.
- **`@json` and `@http` share one converter (issue #34).** New
  `internal/convert`: integral JSON numbers decode to **ints**
  (`{"id": 3}` → `3`, not `3.0` — decoding uses `json.Number`), unknown
  types raise instead of being stringified with `%v`, and the two
  drifted copy-pasted converters are gone. Runtime failures raise
  (catchable with `try`) instead of handing the script an error value
  (issue #30 convention).
- **`@sql` queries are cancellable (issue #26).** `ExecContext` /
  `QueryContext` bind statements to the script's context, so `Stop()`
  aborts an in-flight query (regression test with a multi-minute
  recursive CTE); the non-streaming path no longer swallows `rows.Err()`,
  and the sqlite cgo requirement is documented.
- **tablewidget copy uses Fyne's clipboard (issue #35).** The second cgo
  clipboard stack (`golang.design/x/clipboard`, X11 headers, separate
  init) and its mobile build-tag split are gone; the dependency was
  dropped from go.mod.
- **stdout/stderr are per-runtime writers (issue #24).** `print` writes
  to the window's `Stdout()`; the old `CaptureStdout` hijacked the
  process-global `os.Stdout` with a pipe (leaking into host output and
  across CanvasObjects, owning goroutines per capture). New:
  `WithStdout`/`WithStderr` options, Go `SetStdout`/`SetStderr`, and a
  script `window.SetStdout(log|closure|nil)` (`CaptureStdout` still
  accepted as the old name). A redirect belongs to the run that set it
  and is dropped on reload. The `Log` widget implements `io.Writer`
  (line-buffered) and its line store is now mutex-guarded — `AppendGo`
  had been mutating it from non-UI goroutines while list callbacks read
  it. Script-visible argument errors in these builtins now *raise*
  (issue #30 convention).
- **Runtime diagnostics reach a per-window error sink (issue #31).**
  Library code no longer prints its own errors: callback failures,
  panics, dropped callbacks and event-backlog warnings flow through
  `Window.Report` into the `WithErrorHandler(func(error))` handler, or
  by default into the window's `Stderr()` writer — never the process
  stdout, so CLI pipelines keep clean data and capture widgets show
  only script output. The `tablewidget` diagnostics (the last
  `fmt.Println` sites in the library) gained an error sink wired from
  the widget factory.
- **Script args and app version are per-runtime (issue #44).**
  `WithScriptArgs` no longer writes a process-global: core and gui
  carry the args in the runtime's eval context, so two runtimes in one
  process each answer `os.args()` from their own configuration.
  `WithAppVersion` (new) does the same for `require(["vX.Y"])` checks
  and `app.version`. `core.SetAppVersion` and `os.SetScriptArgs` are
  deprecated and remain only as the fallback default for hosts that
  still call them.
- **Scripts get standard text streams (issue #42).** New `io.stdin`
  (`read()`, `lines()`), `io.stdout`/`io.stderr` (`write`, `println`)
  and an `eprint` builtin, all bound to the runtime's own streams;
  `WithStdin` (gui) and `WithStdin`/`WithStdout`/`WithStderr` (core)
  configure them. `print` writes to the runtime's stdout writer in
  core too. The CLI gained `-e '<code>'` (inline script; stdin stays a
  data stream), so `cat data.csv | fynerisor --headless -e '...' | jq`
  is a clean filter.
- **Imported modules see exactly the globals their VMs get (issue
  #27).** Modules used to be *compiled* with the main script's options
  (including opaque `WithRisorOptions` envs) but *run* with only the
  shared environment: a module referencing such a name compiled fine
  and failed at runtime. Compilation now uses the same environment as
  the module VM, so those references fail at import with a clear
  "undefined variable" error. `WithRisorOptions` is documented as VM
  tuning only. The CLI passes its `args` global and `--globals` JSON
  per key through `WithGlobal`, making them genuinely visible to
  imported modules.
- **The `fynerisor` CLI is a composable tool (issue #43).** New
  subcommands: `check` (compile-only, no execution), `analyze
  [--json]` (requirements/imports as text or JSON), and explicit
  `run`; `fynerisor script.risor` stays an alias. Exit codes are 0
  success / 1 script error / 2 usage error; script errors print as
  `file:line:col: message` on stderr. `run` gained `--timeout`,
  `--max-steps`, and `--core` — a Fyne-free headless runtime wired to
  the process streams, so `cat data.csv | fynerisor run --core -e ...
  | jq` needs no test driver; `--headless` keeps the GUI-on-test-driver
  semantics for widget scripts, and GUI-global usage is auto-detected
  so `--headless` picks the core runtime for plain scripts (use
  `--gui` to pin). `fynerisor-cli` is no longer referenced in docs;
  the binary is `fynerisor`.
- **`AnalyzeRequirements` is a real parser walk (issue #23).** It used
  to Eval each line starting with `require(`/`import(`: it missed
  `let m = import("m.risor")` and multi-line `require([...])`, could
  *execute* arbitrary expressions during "analysis", never reported
  errors, and matched `require(` inside comments. Now the script is
  parsed once (Risor's own parser) and the AST walked: static string/
  list arguments are collected, non-literal arguments are reported in
  the new `Dynamic` field with line numbers instead of evaluated, and
  syntax errors are returned.
- **Module responsibilities separated (issue #41).** `io` owns byte and
  text streams; `json` and `csv` are pure string↔value transforms; `os`
  keeps process/environment info and directory structure. Deprecated for
  removal in the next release: `os.read_file`/`os.write_file`/`os.copy_file`
  (use `io.read`/`io.write`/`io.copy`), `os.exec` (fire-and-forget without
  context; use the `exec` module), `json.read`/`json.write` and
  `csv.read`/`csv.write` (use `json.parse(io.read(p))` /
  `io.write(p, json.format(v))`, same for csv), and `io.cp` (now an alias
  of `io.copy`, which preserves the source mode). All still work as thin
  fallbacks this release.

## [0.9.0] - 2026-10-19

### Breaking
- **tie dependency v0.7.3.** `tie.associated()` now flattens the flat
  `[]tiedb.Row` reply internally; the Risor-visible list of
  `{key, value1, value2}` maps is unchanged, but callers embedding the
  Go client must target tie v0.7.3.
- **SQL is opt-in in headless `core`.** `core.WithSQL()` was removed;
  import `github.com/uidbz/fynerisor/core/db` and pass `db.WithSQL()`
  to opt in. Binaries that never touch SQL now link zero database
  drivers (verified against the lars static build). `gui.WithSQL()`
  is unchanged.

## [0.8.2] - 2026-09-03

### Added

- **Multi-row (hierarchical) table headers in the `@tie` module.**
  `db.insert_table` now accepts a list of header *rows* as well as a flat list of
  labels, so a two-row header (`Temperature (20°C)` over
  `Replicate 1 | Replicate 2`) survives storage instead of having to be flattened
  by hand, and `db.read_table` returns a new `header_levels` key holding those
  rows. Adding a map key is non-breaking: `headers` still reports the flat column
  keys every cell is stored under, and a one-row header reports one row in
  `header_levels`, so existing scripts need no change. See
  [TIE_MODULE.md](docs/TIE_MODULE.md).
- **`table.HeaderLevels(fn)`** renders a multi-row header above the columns, so a
  hierarchical table shows its levels instead of the joined column keys. The
  callback returns the header rows row-major — the shape `db.read_table` reports
  `header_levels` in — and a parent repeated across the columns it covers is drawn
  once across the run, restoring the merged cell of the source sheet. Display only:
  `Columns` stays the identity used for sorting, filtering and export, and the
  header row grows taller by itself. A table that sets no levels renders exactly as
  before. See `examples/41-table-header-levels`.

### Changed

- Upgraded the tie dependency to v0.5.1, which stores a table's header levels and
  reads them back with its columns in one call — the storage half of the two
  features above. v0.5.0 migrated the module path from `git.sr.ht/~uid/tie` to
  `github.com/uidbz/tie`; the `@tie` module's public API is unchanged. Note:
  upstream renamed the server binary `tie-daemon` to `tie-triplestore`.

## [0.8.1] - 2026-08-28

### Added

- `tie.delete_table` to drop a table via the `@tie` module
- `tie.query` now accepts `sort_by_value` and `descending` options
- Dialog `Resize(width, height)` on `CustomDialog`, `ConfirmDialog` and `FormDialog`,
  plus a `window.Size` getter (returns `{width, height}`) so scripts can size dialogs
  relative to the window
- `ProgressBarInfinite` now starts idle (created hidden); `Start()` shows and spins it,
  `Stop()` stops and hides it, so it is visible only while running

### Fixed

- FlexTable now resets its scroll offset on `SetData`
- Table getters stay resilient under VM contention
- List stays resilient under VM contention; `ErrConcurrentAccess` is now exported

### Changed

- Upgraded Fyne to v2.8.1

## [0.8.0] - 2026-08-21

### Added

**Parallel batch execution (`core.EvalBatch`):**
- `core.EvalBatch(ctx, script, inputs, cfg, opts...)` compiles a Risor script once
  and runs it over many inputs concurrently, each on its own isolated `Context`+VM
  ("compile once, run many"). Real multi-core throughput for headless data work.
- Each input `map[string]any` is exposed to the script as global variables; results
  are index-aligned with inputs via `[]core.BatchResult{Value, Err}`. Per-input
  failures are isolated in `BatchResult.Err`; the returned error covers only setup
  (e.g. compilation) failures.
- `core.BatchConfig{Concurrency}` bounds parallelism (defaults to `GOMAXPROCS`).
- Headless only (no GUI dependency). See [docs/CONCURRENCY.md](docs/CONCURRENCY.md)
  for the isolation model and why a script-level `parallel()` builtin was not added.
- Example: `40-concurrent-batch`

**Tie Module (`@tie`):**
- Client for the [tie](https://github.com/uidbz/tie) triple store, storing and querying
  `(key, relation, value)` triples. Enable with `core.WithTie()` / `gui.WithTie()`;
  require with `require(["@tie"])`.
- `tie.connect(url, opts?)` - Connect to a tie-daemon (optional `{username, password}`)
- Writes: `db.add`, `db.set`, `db.update`, `db.delete`, `db.sync`
- Reads: `db.get`, `db.query` (returns `{rows, total_count}` for pagination),
  `db.expand([keys])`, `db.associated`, `db.exists`
- Bulk: `db.batch()` with `batch.add/set/update/delete/run()`
- Tables: `db.insert_table` / `db.read_table`
- Maintenance: `db.dump`, `db.dump_stream(callback)` (memory-efficient streaming),
  `db.restore`, `db.drop`
- Documentation: [docs/TIE_MODULE.md](docs/TIE_MODULE.md)
- Examples: `36-tie-headless` (core) and `37-tie-gui`

**JSON Module (`@json`):**
- `json.parse(text)` - Parse a JSON string into a Risor value
- `json.marshal(obj)` - Encode a Risor value to a compact JSON string
- `json.marshal_indent(obj, indent="  ")` - Encode to a pretty-printed JSON string
- `json.valid(text)` - Report whether a string is valid JSON
- `json.read(path)` / `json.write(path, obj, indent?)` - Read/write JSON files
- Enable with `core.WithJSON()` / `gui.WithJSON()`; require with `require(["@json"])`

**CSV Module (`@csv`):**
- `csv.parse(text, opts?)` - Parse CSV. By default row 1 is treated as headers and
  rows are returned as a list of maps; pass `{header: false}` for a list of lists.
  Supports `{delimiter: ";"}`.
- `csv.format(rows, opts?)` - Encode a list of maps or list of lists to CSV. For map
  rows, columns default to alphabetical order; pass `{columns: [...]}` to control order,
  `{header: false}` to omit the header row, and `{delimiter: ";"}`.
- `csv.read(path, opts?)` / `csv.write(path, rows, opts?)` - Read/write CSV files
- Enable with `core.WithCSV()` / `gui.WithCSV()`; require with `require(["@csv"])`
- Examples: `38-csv-headless` and `39-json-headless` (both core, headless)

**Widgets & Containers:**
- `AppTabs.OnSelected` callback, invoked when the selected tab changes
- Alternating row colors in tables, adapting to light and dark themes

### Changed

- Upgraded Risor language runtime to v2.2.0
- Depend on published `tie` v0.4.3 (dropped the local `replace` directive)

### Fixed

- Correct `file://` URL handling for Windows filesystem paths
- Route status bar updates onto the GUI thread (opt into `fyne.Do`)
- Guard `TableData.Sort` against a missing sort column
- Enable text clipping in table cells to prevent overflow

## [0.7.0] - 2026-07-13

### Added

**Browser Package:**
- **browser/** - Generic, reusable browser UI for fynerisor applications
  - Navigation: address bar, back/forward/refresh/home buttons
  - History management with browser-style back/forward stacks
  - URL handling: automatic normalization and relative path resolution
  - Source view toggle: split layout showing content and source code side-by-side
  - **Programmatic navigation from scripts:**
    - `browser.Open(url)` - Navigate to a URL from Risor scripts
    - `browser.GetURL()` - Get current URL
    - `browser.SetStatus(text)` - Set status bar text
  - **URL query parameters:**
    - `browser.params` - Map of the current URL's query parameters, e.g. `https://server/page?myarg=value` exposes `browser.params["myarg"]`
    - `browser.GetParam(name)` - Get a single query parameter value (empty string if absent)
    - Available to external apps via `Browser.GetParams()` and `Browser.GetParam(name)`
  - Hybrid plugin system:
    - MenuProvider interface for custom menu items
    - AuthProvider interface for custom authentication UI
    - SourceViewProvider interface for source code display
    - Callbacks for navigation lifecycle (OnNavigate, OnError, etc.)
  - Built on fynerisor's gui.Window for seamless integration

**Reference Browser:**
- **cmd/fynerisor-browser/** - Reference implementation demonstrating browser package usage
  - Loads Risor scripts from HTTP(S) or file:// URLs
  - Shows plugin architecture and integration patterns
  - Programmatic navigation enabled via `browser` global object
  - Serves as starting point for custom browser applications
  - ~350 lines with clear comments
  - **Android/mobile packaging support:**
    - Uses `app.NewWithID` so preferences and storage work on mobile
    - Startup (home) URL resolved from `HomeURL` custom app metadata, since
      mobile apps receive no command-line arguments; set it in `FyneApp.toml`
      or via `fyne package --metadata HomeURL=...`
    - `FyneApp.toml` + `Icon.png` added; `fyne package -os android` builds an APK
      (auto-generated manifest already grants the `INTERNET` permission)
    - Table widget clipboard copy is now behind build tags: on mobile the
      `golang.design/x/clipboard` dependency pulls in `golang.org/x/mobile/app`,
      which clashes with Fyne's mobile driver (duplicate C symbols). It is
      excluded on android/ios, where table clipboard copy is a no-op.

**Charts:**
- **New chart types** - Added to the `gui/chart` package alongside the existing bar chart
  - **chart.NewLineChart** - Show trends over continuous data
  - **chart.NewScatterChart** - Visualize individual data points
  - **chart.NewHistogram** - Distribution of numerical data with an automatic normal-distribution overlay (fitted from the data's mean and standard deviation)
  - **chart.NewBoxPlot** - Compare distributions across groups (five-number summary plus fitted normal-distribution curves)
  - Statistical helpers (mean, standard deviation, normal PDF) in `gui/chart/stats.go`
  - Example: 35-charts

**Concurrency & Safety:**
- **VM access guard (`gui/vmguard`)** - Detects concurrent access to the single-threaded Risor VM
  - Non-blocking guard that surfaces concurrent-access bugs instead of corrupting the VM stack
  - Reentrant per-goroutine, so nested calls on the same goroutine are allowed
  - Recovers from panics in script callbacks and reports them as errors

**Time Module:**
- **time.unix(seconds)** - Construct a time value from a Unix timestamp (seconds since epoch)

**Window Enhancements:**
- **window.RegisterGlobal(name, value)** - Add global objects after window creation
  - Useful for objects that need to reference window or components created after initialization
  - Example: registering browser object for programmatic navigation

**Error Handling:**
- **Script execution error display** - Errors now show in clean UI with "Copy Error to Clipboard" button
- **browser.CopyToClipboard(text)** - Copy text to system clipboard from scripts
- **Terminal error logging** - All errors logged to terminal for debugging

**Widget Enhancements:**
- **widget.Select** - Added `Selected` and `SelectedIndex` getters

### Fixed

**Canvas Image Loading:**
- **canvas.NewImageFromURI()** - Better error messages for invalid URIs
  - Relative paths now return clear error: "relative paths are not supported, use absolute file:// URI or HTTP(S) URL"
  - Panic recovery for malformed URIs prevents crashes
  - Empty URI check with helpful error message

**Browser URL Handling:**
- **file:// directory URLs** - Now append `/index.risor` to file:// directory paths
  - Previously only HTTP(S) URLs got `/index.risor` appended
  - Now `file:///path/to/dir` → `file:///path/to/dir/index.risor`
  - Consistent behavior across all URL schemes

### Changed
- **Fyne upgraded to v2.8.0**
- **Table column resize performance** - Resizing a column no longer performs a
  per-cell `UpdateCell` VM round-trip, making resizes smoother on large tables

### Security
- **IO module disabled by default in fynerisor-browser** - The reference browser
  no longer enables the IO module (filesystem write access) by default, reducing
  the attack surface when loading untrusted remote scripts

## [0.6.1] - 2026-06-23

### Fixed

**Goroutine Safety:**
- **Fixed concurrent VM access in goroutines** - go() spawned goroutines that call GUI
  functions (e.g., `label.SetText()`) no longer cause concurrent VM access panics.
  GUI updates from goroutines are now properly routed through fyne.Do() to ensure
  thread-safe execution on the main UI thread.
- **Fixed stdout capture deadlock** - Large output from spawned goroutines no longer
  causes deadlocks when stdout capture is enabled. Output lines longer than buffer
  size are now handled gracefully.
- **Panic recovery in callbacks** - Script callbacks (button clicks, form submits, etc.)
  that panic are now caught and logged instead of crashing the application.

### Changed
- Goroutine stdout capture now routes through Go channel to avoid concurrent VM access
- Long output lines are truncated with warning instead of blocking

## [0.6.0] - 2026-06-15

### Added

**Keyboard Shortcuts:**
- **window.AddShortcut(shortcut, callback)** - Register global keyboard shortcuts
  - Simple string-based API: `"Ctrl+S"`, `"Alt+Shift+N"`, etc.
  - Works without menus - shortcuts are always active
  - Supports all modifier keys: Ctrl, Alt, Shift, Super/Cmd
  - Cross-platform modifier aliases: Ctrl/Control, Alt/Option, Super/Cmd/Command
  - Supports letters (A-Z), numbers (0-9), function keys (F1-F12)
  - Special keys: Return, Escape, Tab, Space, Backspace, Delete, arrows, etc.
  - Multi-modifier shortcuts: `"Ctrl+Shift+S"`, `"Alt+Shift+F1"`
- **window.RemoveShortcut(shortcut)** - Remove registered shortcuts dynamically
- **MenuItem.Shortcut** - Display shortcut hints in menu items
  - Shows shortcut text like "Ctrl+S" next to menu item labels
  - Display-only property (actual shortcuts registered via window.AddShortcut)
  - Example: 34-keyboard-shortcuts with menu integration

### Fixed

**Module Imports (`import()`):**
- **Module-level references now work** - Functions in an imported module can
  reference other module-level variables and functions (e.g.
  `let circleArea = (r) => PI * square(r)`). Previously such references resolved
  against the wrong globals array, returning incorrect values or crashing with
  `index out of range`. Exported functions are now executed inside their own
  module VM where global references resolve correctly.
- **Modules receive host globals** - Imported module VMs are now seeded with the
  same merged environment as the main script, so module functions can use
  `widget`, `http`, `os`, `sql`, etc. Use `WithGlobal("name", value)` (singular)
  for custom globals that imported modules should also access; opaque
  `WithRisorOptions(risor.WithEnv(...))` values are not forwarded into module VMs.

## [0.5.1] - 2026-06-12

### Added

**Widget Table Cells:**
- **Widget mode for tables** - Use any Fyne widget type in table cells
  - CreateCell callback for widget creation (called once per cell position)
  - UpdateCell callback for data binding (maps filtered rows automatically)
  - Supports all widget types: Button, Icon, Label, Entry, Check, Select, etc.
  - Canvas image support for displaying images in table cells
  - Example: 32-table-widgets with interactive buttons and icons
  - Example: 33-image-gallery with thumbnail images in tables

**Table Export Enhancements:**
- **Multi-format export** - Export table data to CSV, XLSX, or JSON
  - CSV: Standard comma-separated format
  - XLSX: Excel-compatible spreadsheet format
  - JSON: Structured data with column names as keys
  - Configurable export path and filename
  - Column selection for export
  - Export current page or all data
  - Default export directory: ./exports (current working directory)

**OS Module Enhancements:**
- **os.read_dir(path)** - List directory contents
  - Returns list of maps with entry.name and entry.is_dir fields
  - Available via gui.WithOS() option
- **os.getwd()** - Get current working directory
- **os.exec(command, args)** - Execute external commands

### Fixed

**Table Filtering with Widgets:**
- **Automatic row mapping** - Filtering now works correctly with widget mode
  - Filtered rows automatically map to original data indices
  - Widget state preserved during filtering
  - No script changes required - mapping is transparent
  - Widget placeholder columns (e.g., "[Icon]", "[Button]") excluded from filter search

### Changed
- Export functionality integrated into table widget footer
- Widget cells cached and reused for better performance

### Added

**Dialog Support:**
- **Dialog package** - Full Fyne dialog support for user interactions
  - Show* convenience functions: ShowInformation, ShowError, ShowConfirm, ShowFileOpen, ShowFileSave, ShowFolderOpen, ShowColorPicker, ShowForm, ShowCustom, ShowCustomConfirm
  - New* constructors for advanced control: NewFileOpen, NewFileSave, NewConfirm, NewCustom, NewColorPicker, NewForm
  - Dialog wrapper types with full API: FileDialog (SetFileName, SetFilter, SetLocation), ConfirmDialog (SetConfirmImportance), CustomDialog (SetButtons), ColorPickerDialog (Advanced mode, SetColor), FormDialog (Submit)
  - All callbacks properly marshalled to GUI thread
  - File dialogs return paths as strings, color picker returns RGB map
  - Example: 30-dialogs with both basic and advanced usage

**Widget Visibility Control:**
- **Hide() and Show() methods** - Added to all 48 widgets and containers
  - Dynamic visibility control for all UI elements
  - Thread-safe via fyne.Do()
  - Consistent API across buttons, labels, entries, forms, tables, containers, etc.

**Command Execution:**
- **Exec module** - Run external commands from Risor scripts
  - exec(["command", "args"]) - Execute and return result with stdout/stderr/pid
  - exec.command(["ls", "-la"]) - Create command object with control methods
  - exec.look_path("cmd") - Find command path in PATH
  - Result and Command types with methods: run(), output(), json()
  - Configuration via options map: dir, env, stdin, stdout, stderr
  - Available in both core and gui packages via WithExec()

## [0.5.0] - 2026-05-29

### Breaking Changes

**Package Restructure for Static Compilation:**
- Split fynerisor into `core` (headless) and `gui` (GUI) packages
- **All imports must be updated** - root package no longer provides functionality
- Use explicit package imports: `github.com/uidbz/fynerisor/gui` or `github.com/uidbz/fynerisor/core`

### Added

**Headless Mode with Static Compilation:**
- **`core` package** - Risor execution with zero Fyne dependencies
  - `core.NewContext()` for headless script execution
  - All modules available: HTTP, SQL, OS, Strings, Filepath, Time, IO
  - Enables static compilation without OpenGL/X11 dependencies
  - Perfect for CLI tools, batch processing, server-side scripts
- **`gui` package** - Full GUI capabilities with Fyne framework
  - All original functionality preserved
  - `gui.NewWindow()` and `gui.NewApp()` for GUI applications
  - Subpackages: widget, binding, container, canvas, chart
- **Backward compatibility** - Root package re-exports gui functionality
  - Existing imports continue to work: `import "github.com/uidbz/fynerisor"`
  - No code changes required for existing applications

### Changed
- Moved NAMING_CONVENTIONS.md to docs/ directory
- Updated documentation for new package structure
- Updated example 16-context-builder to use `core` package

### Migration Guide

**Update all imports - REQUIRED:**

```go
// OLD (v0.4.x)
import "github.com/uidbz/fynerisor"
fw := fynerisor.NewApp("My App", fynerisor.WithHTTP())
core.SetAppVersion("1.0.0")

// NEW (v0.5.0) - GUI applications
import (
    "github.com/uidbz/fynerisor/core"
    "github.com/uidbz/fynerisor/gui"
)
fw := gui.NewApp("My App", gui.WithHTTP())
core.SetAppVersion("1.0.0")
```

**For headless/static compilation:**
```go
// Use core package for CLI tools and server-side scripts
import "github.com/uidbz/fynerisor/core"
ctx := core.NewContext(core.WithHTTP(), core.WithSQL())
result, err := ctx.Eval(`print("Hello!")`)
```

## [0.4.2] - 2026-05-19

### Fixed
- **CLI installation** - Fixed `go install github.com/uidbz/fynerisor/cmd/fynerisor@latest` 
  - Previous v0.4.1 tag was cached incorrectly by Go proxy
  - CLI tool now properly installable via go install
- **Missing example** - Added 01-hello-world example that was blocked by .gitignore
- **Documentation** - Added syntax highlighting to all Risor code blocks (using js highlighting)
- **Git author** - Fixed commit attribution for GitHub

### Added
- **CLI theme flag** - Added `--theme` flag to CLI for dark/light theme selection
- **Logo and screenshot** - Added visual assets to README
- **Prerequisites documentation** - Added link to Fyne prerequisites in installation section

### Summary
**Patch Release - CLI Installation Fix**
- ✅ CLI tool now works with `go install`
- ✅ All 29 examples included
- ✅ Complete and production-ready

## [0.4.1] - 2026-05-07 [YANKED]

**Note:** This version had issues with Go module proxy caching. Use v0.4.2 instead.

### Added

**Custom Struct Support:**
- **WithGlobal(name, object)** - Expose custom Go types with methods as global variables in Risor scripts
  - Implement `object.Object` interface on your Go types
  - Scripts can call methods on your custom objects (e.g., `db.query("SELECT * FROM users")`)
  - Example: 28-custom-struct - Complete pattern with UserDatabase

**Application Versioning:**
- **SetAppVersion(version)** - Allow embedding applications to control their own version checking
  - Separates application version from fynerisor library version
  - Scripts can use `require(["v2.5"])` to check compatibility with the host application
  - Example: 27-app-versioning

### Fixed
- Fixed custom-struct example to use Risor v2 syntax (`.each()` instead of for loops)
- Fixed example numbering - moved 28-imports to 14-imports to fill gap
- Added status callback to custom-struct example for better error visibility

### Documentation
- Added comprehensive custom struct integration guide
- Documented Risor v2 functional iteration patterns
- Added debugging section with status callback examples
- Updated WithGlobal() documentation in options.go

### Examples
- All 29 examples tested and working
- 28 widget/feature examples
- 1 custom struct integration example

### Summary
**Backward Compatible Release**
- ✅ Custom Go type integration via WithGlobal()
- ✅ Application versioning support via SetAppVersion()
- ✅ All examples updated and verified working
- ✅ Fully backward compatible with v0.4.0

### Added

**Custom Struct Support:**
- **WithGlobal(name, object)** - Expose custom Go types with methods as global variables in Risor scripts
  - Implement `object.Object` interface on your Go types
  - Scripts can call methods on your custom objects (e.g., `db.query("SELECT * FROM users")`)
  - Example: 28-custom-struct - Complete pattern with UserDatabase

**Application Versioning:**
- **SetAppVersion(version)** - Allow embedding applications to control their own version checking
  - Separates application version from fynerisor library version
  - Scripts can use `require(["v2.5"])` to check compatibility with the host application
  - Example: 27-app-versioning

### Fixed
- Fixed custom-struct example to use Risor v2 syntax (`.each()` instead of for loops)
- Fixed example numbering - moved 28-imports to 14-imports to fill gap
- Added status callback to custom-struct example for better error visibility

### Documentation
- Added comprehensive custom struct integration guide
- Documented Risor v2 functional iteration patterns
- Added debugging section with status callback examples
- Updated WithGlobal() documentation in options.go

### Examples
- All 29 examples tested and working
- 28 widget/feature examples
- 1 custom struct integration example

### Summary
**Backward Compatible Release**
- ✅ Custom Go type integration via WithGlobal()
- ✅ Application versioning support via SetAppVersion()
- ✅ All examples updated and verified working
- ✅ Fully backward compatible with v0.4.0

## [0.4.0] - 2026-05-06

### Added

**🎉 Data Binding System (Complete):**
- **binding.NewString()** - String data binding with optional initial value
- **binding.NewBool()** - Boolean data binding with optional initial value
- **binding.NewInt()** - Integer data binding with optional initial value
- **binding.NewFloat()** - Float data binding with optional initial value
- All bindings support: `Get()`, `Set(value)`, `AddListener(callback)`

**Widgets with Data Binding:**
- **widget.NewLabelWithData(binding.String)** - Auto-updating labels
- **widget.NewCheckWithData(label, binding.Bool)** - Bound checkboxes
- **widget.NewSliderWithData(min, max, binding.Float)** - Bound sliders
- Enables automatic two-way synchronization between data and UI

**Container Types (Complete 100% Coverage):**
- **container.NewCenter** - Center-aligned content layout
- **container.NewMax** - Maximum size layout (fills available space)
- **container.NewStack** - Layered stack of widgets
- **container.NewPadded** - Padded container with standard spacing
- **container.NewGridWithColumns** - Fixed column grid layout
- **container.NewGridWithRows** - Fixed row grid layout
- All 10 standard Fyne container types now available

**Widget Enhancements:**
- **Label.SetText()** - Method variant for setting label text
- **Button.SetText()** - Method variant for setting button text
- **Entry.OnChanged()** - Callback fires on every text change
- **Label Properties** - Wrapping, Truncation, Alignment, Importance now fully supported

**Constants & Enums:**
- **TextAlign** - Leading, Center, Trailing constants
- Complete constants example (example 24-constants)

**Examples:**
- 25-data-binding: Basic data binding with Label + Entry
- 26-data-binding-types: Comprehensive demo of all binding types

### Fixed
- Menu example (23-menu): Simplified to use button trigger instead of right-click
- Popup example (22-popup): Fixed variable scope issues in closures
- Constants example (24-constants): Added missing Label properties
- GridWrap example (17-gridwrap): Fixed overlapping text with proper Button sizing
- All 26 examples now working correctly

### Summary
**100% Feature Complete!**
- ✅ All high, medium, and low priority widgets (37 widgets)
- ✅ All container types (10/10)
- ✅ Complete data binding system (4 types)
- ✅ 26 working examples
- ✅ Production ready!

## [0.3.0] - 2026-05-06

### Added

**Advanced Widgets (95% Coverage Complete):**
- **GridWrap Widget** - Grid layout with virtualized rendering
  - `Length()`, `CreateItem()`, `UpdateItem()` callbacks
  - `Select()`, `Unselect()`, `UnselectAll()` methods
  - `OnSelected()`, `OnUnselected()` event handlers
  - Example: 17-gridwrap
  
- **TextGrid Widget** - Monospace text grid for code/tabular data
  - Line numbers and whitespace display options
  - Row operations: `SetRow()`, `Row()`, `RowCount()`
  - Configurable tab width
  - Example: 18-textgrid
  
- **RichText Widget** - Formatted text with markdown support
  - `ParseMarkdown()` for dynamic content
  - Text wrapping and truncation control
  - Scrollable content
  - Note: Direct segment manipulation not exposed (use markdown)
  - Example: 19-richtext

**Widget Enhancements:**
- **Button.Importance** - Visual hierarchy and semantic meaning
  - Standard levels: `ImportanceHigh`, `ImportanceMedium`, `ImportanceLow`
  - Semantic levels: `SuccessImportance`, `WarningImportance`, `DangerImportance`
  - Example: 20-button-importance
  
- **Button.Disabled** - Enable/disable button state programmatically
  
- **Entry.SetValidator()** - Custom validation with visual feedback
  - Return error string for invalid input
  - Return `nil` for valid input
  - Fyne shows red border automatically
  - Example: 21-form-validation

**Constants Global:**
- New global object `constants` for Fyne enums
- Currently provides button importance values
- Extensible for future constants

### Changed
- CLI module renamed from `fynerisor-cli` to `fynerisor`
- Installation instructions updated with `go install` command
- Documentation examples fixed for current API

### Fixed
- Module options (WithOS, WithHTTP, etc.) now work correctly in NewContext
- SQL query example no longer uses `.collect()` incorrectly
- Non-GUI usage examples corrected

## [0.2.1] - 2026-05-05

### Added
- **IO Module**: File operations support
  - `io.cp(src, dst)` - Copy files
  - Enabled via `WithIO()` option
  - Require with `@io` in scripts
  
- **App Metadata Object**: `app.name` global
  - Exposes embedding application name to scripts
  - Set via `WithAppName("myapp")` option
  - Default value: `"fynerisor"`
  - Enables conditional logic based on runtime environment
  
- **Go Function**: Spawn goroutines from scripts
  - `go(() => { ... })` - Run closure in background
  - Replaces removed `go` keyword from Risor v1
  - Safe for long-running operations
  
- **Window.Do()**: Queue GUI updates from background threads
  - `window.Do(() => { ... })` - Execute on GUI thread
  - Matches Fyne's threading model
  - Safe alternative to direct widget updates from goroutines
  
- **Window.Clear()**: Clear accumulated scripts
  - Clears all loaded scripts and imports
  - Critical for navigation-based apps (like goto)
  - Prevents script accumulation when loading new pages

### Fixed
- **window.OnDropped()**: Now properly registers with Fyne window
  - Fixed missing `SetOnDropped()` call
  - Drag-and-drop now works correctly
  
- **Options application order**: Fixed initialization sequence
  - AppName and callbacks applied before globals
  - Module options applied after base globals
  - Fixes issue where custom globals weren't available

### Changed
- Documentation restructured to `docs/` directory
- Updated README with current API and examples

## [0.2.0] - 2026-05-04

### Breaking Changes
- **Risor v2 Migration**: All scripts must use arrow function syntax
  - `func()` keyword removed, use `() => {}` or `(x) => x`
  - No `for`/`while` loops, use `.map()`, `.each()`, `.filter()`, `.reduce()`

### Added
- **ContextBuilder for non-GUI usage**
  - `NewContext()` creates Risor contexts without GUI dependencies
  - Access to all modules (HTTP, SQL, OS, etc.) and import system
  - `.Eval()` and `.EvalWithImports()` methods
  - Context-specific options: `WithContextHTTP()`, `WithContextSQL()`, etc.
  - Enables headless scripts, CLI tools, and server applications
  - Example: 16-context-builder
- **SQL Module**: Database connectivity support
  - MySQL, PostgreSQL, SQLite, SQL Server drivers
  - Connection via `sql.connect(dsn)`
  - Query execution: `conn.query()`, `conn.exec()`
  - Row iterator with `.collect()` method for list conversion
  - Example: 15-sql-test
  - Integrated into CLI with `fynerisor.WithSQL()` option

- **Tree widget** with hierarchical data support
  - ChildUIDs, IsBranch, CreateNode, UpdateNode callbacks
  - OpenBranch, CloseBranch, Select, Unselect methods
  - Example: 12-tree

- **List widget** for scrolling lists
  - Length, CreateItem, UpdateItem, OnSelected callbacks
  - Example: 13-list

- **SQL row iterator streaming methods**
  - `.map(fn)` - Transform rows in single pass (efficient)
  - `.each(fn)` - Iterate with side effects
  - `.collect()` - Load all rows into list (when needed)

- **Enhanced require() function**
  - Accepts string or list of requirements
  - Version requirements: `require("v0.2.0")` or `require("==v0.2.0")`
  - Module requirements: `require("@sql")`, `require("@http")`, etc.
  - Combined: `require(["v0.2", "@sql", "@http"])`
  - Validates enabled modules at script startup

- **AnalyzeRequirements() function**
  - Parse script source to extract requirements
  - Returns Requirements struct with version and module info
  - Useful for external tools and script validation
  - Example: `reqs, _ := fynerisor.AnalyzeRequirements(script)`

- **NewApp() convenience function**
  - One-line creation of Fyne app and fynerisor window
  - Simplifies common use case of creating a new application
  - Example: `fw := fynerisor.NewApp("My App", fynerisor.WithHTTP())`
  - Use NewWindow() for advanced scenarios requiring app customization

- **Window.Resize() method**
  - Set custom window size after creation
  - Example: `fw.Resize(800, 600)`
  - Works with both NewApp and NewWindow

- **import() global function**
  - Scripts can declare imports: `import("utils.risor")` or `import(["a.risor", "b.risor"])`
  - Supports local files and HTTP URLs
  - No-op at runtime (marker for static analysis)
  - CLI automatically handles imports via AnalyzeRequirements
  - Imports loaded in declaration order before script execution

- **AnalyzeRequirements() returns imports**
  - Requirements.Imports field lists all import paths/URLs
  - Enables automatic dependency resolution
  - Example: `reqs.Imports = ["utils.risor", "http://..."]`

- CLI error reporting without --verbose flag
  - All ERROR messages now display by default
  - --verbose still shows full execution status

- Comprehensive llms.txt for LLM code generation
  - Complete widget reference
  - Risor v2 syntax examples
  - Example prompts for GUI creation
  - Common patterns and constraints

### Fixed
- **CRITICAL**: Fixed race condition in Tree and List widgets causing VM stack corruption
  - Changed UpdateNode, OnSelected, OnUnselected in Tree to synchronous calls
  - Changed UpdateItem, OnSelected in List to synchronous calls
  - Issue: Mixed sync/async callbacks caused concurrent VM access
  - Symptom: `panic: index out of range [-1]` at `vm.pop()` after 30-100 interactions
  - See CONCURRENCY.md for details and guidelines
  
- Fixed Tree widget map access for Risor v2
  - Use `.get()` method instead of direct indexing (which throws errors)
  - Risor v2 throws errors on missing keys, unlike Risor v1
  
- Fixed accordion example (08-accordion)
  - Removed `while` loops (not supported in Risor)
  - Risor only supports functional iteration (for...in, map, filter)
  - Simplified example to focus on core accordion features

### Changed
- All Tree and List widget callbacks now use synchronous pattern
- Updated version requirement system
  - `require("v0.2")` for minimum version
  - `require("==v0.2.0")` for exact match
  - Added clear error messages for version mismatches

### Documentation
- Added CONCURRENCY.md with threading guidelines for widget development
- Added comprehensive widget audit (all 28 widgets checked)
- Updated examples with Risor v2 syntax
- Added version checking to relevant examples

## Previous Releases

See git history for earlier changes.
