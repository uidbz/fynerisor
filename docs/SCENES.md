# Scene documents

A **scene** is a page described as data: a tree of components with positions,
sizes, properties, and event wiring. It is rendered by `scene/render` into live
Fyne widgets. A sidecar script can add behaviour, but a document with no script
runs no code at all.

That makes scenes the safe default for remote or untrusted pages: the layout is
data, and code execution is an explicit host decision.

```text
scene JSON ──► scene/render ──► live Fyne widgets ──► window / browser
     ▲                ▲
     │                └── optional sidecar script (behaviour)
     └── designer (WYSIWYG editing)
```

Scenes are the page format behind the point-and-click idea: a background image
with clickable hotspots that navigate to other scenes, media from tie
collections, and an Edit button on every page. The same format is the page
format of **tie-browser**, where documents and media are stored
content-addressed in tie.

## The three pieces

| Piece | What it is | Where it lives |
|---|---|---|
| **Document** | Layout, properties, events, actions | `page.scene.json` |
| **Sidecar script** | Optional behaviour, one function per event | `page.risor` (classic) or `page3.risor` (v3) |
| **Host** | Window, navigation, assets, permissions, async work | Go code |

The document is identical on both scene kernels. The **kernel** decides which
language runs the sidecar:

| Kernel | Package | Sidecar language | Behaviour model |
|---|---|---|---|
| Classic | `gui/scene` | Risor v2 | one long-running script; closures; `page.Bind` |
| **scene3** | `gui/scene3` | **Risor v3** | host-owned state; one checked run per event returning `{state, actions}` |

New page behaviour targets scene3. The classic kernel is supported and receives
fixes; see [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md). A page is on one kernel —
never both.

## A minimal document

```json
{
  "format": "fynerisor.scene/1",
  "title": "Hello",
  "root": {
    "id": "root",
    "type": "vbox",
    "children": [
      {"id": "title", "type": "label", "props": {"text": "Hello"}},
      {"id": "hello", "type": "button", "props": {"text": "Say hello"},
       "on": {"tapped": [{"do": "call", "handler": "on_hello_tapped"}]}}
    ]
  }
}
```

- `root` is a container. Here it is a vertical box; children stack in document
  order.
- `id` is how scripts and actions address the node. It is unique within the
  document and matches `[a-z0-9][a-z0-9-]*`.
- `props` is component-specific and validated against the component spec.
- `on` maps an event name to a list of declarative actions.

## Document format

The current format is `fynerisor.scene/1`.

### Top-level fields

| Field | Meaning |
|---|---|
| `format` | Format version. Unknown major versions are refused with a clear error. |
| `id` | Stable identity. In tie-browser this is the scene directory's `DirUID`; it survives edits and moves. |
| `title` | Human title (browser tab, outline, window). |
| `script` | Optional sidecar script, resolved relative to the document. In tie, a scene is a directory and the sidecar lives inside it. |
| `meta` | Free-form string map for hosts. Kernel markers and deployment config usually live here. |
| `root` | The root node. It must be a container. |

### Node fields

| Field | Meaning |
|---|---|
| `id` | Unique ID within the document. Scripts and actions address nodes by it. |
| `type` | Component type (see [Components](#components)). |
| `name` | Display name in the outline; classic scripts see it in the event payload. |
| `place` | Placement, interpreted by the **parent's** container kind. |
| `props` | Component properties, validated against the component spec. |
| `style` | Subtree style override: foreground, background, text size, bold, italic. Applied through a Fyne theme override. |
| `on` | Event → list of declarative actions. |
| `hidden` | Hidden at start. |
| `locked` | Editor-only: clicks pass through the node, so a background image can be locked while its hotspots stay selectable. |
| `children` | Child nodes. Free parents use document order as z-order; ordered parents use it as layout order. |

Property names are lowerCamelCase and must not be Risor keywords (`in`, `for`,
`let`, `if`, `from`, `import`, …), because scripts receive them as maps. Keys
starting with `$` are reserved for expressions/bindings.

### Canonical encoding

`scene.Encode` writes documents canonically:

- JSON object keys sorted; struct fields in a fixed order; zero values omitted;
- numbers rounded to `0.01` design units;
- two-space indentation, LF line endings, trailing newline.

The same document always produces the same bytes. That keeps diffs stable and
makes content-addressed storage meaningful: a document's version is its hash.

## Placement

The parent's container kind decides how a child's `place` is interpreted:

| Parent kind | Components | `place` fields | Children order |
|---|---|---|---|
| `free` | `free` | `x`, `y`, `w`, `h`, optional `anchor` | z-order (later = on top) |
| ordered | `vbox hbox grid gridwrap stack center padded` | `minW`, `minH` | layout order |
| slots | `border hsplit vsplit scroll card` | `slot` (+ `minW`, `minH`) | one per slot |
| tabs | `tabs accordion` | `title`, `icon` | one per tab/section |

The editor validates place fields against the parent: a `slot` in a `vbox` is a
warning, a child of a `border` without a slot is an error, and duplicate slots
are errors.

### Free canvases and scaling

`free` is the point-and-click canvas. Its props:

| Prop | Default | Meaning |
|---|---|---|
| `designW`, `designH` | 1600, 900 | Design-unit coordinate space. |
| `scale` | `fit` | `none` (1:1, anchors), `fit` (uniform, letterboxed), `fill` (uniform, cropped), `stretch` (non-uniform). |
| `background` | — | Asset reference drawn behind the children. |
| `backgroundFill` | `stretch` | `stretch`, `contain`, `cover`, `original`. |
| `letterbox` | `#000000` | Color behind/around the design rectangle. |
| `backgroundColor` | — | Background fill for the design area. Empty keeps the historic look (the letterbox shows through). |
| `clip` | false | Clip children to the container. Changing it rebuilds the node. |
| `scaleText` | true | Widget text and spacing follow the scale (canvas text always does), so the editor stage and play view match. |

`render.FreeLayout` computes one transform from the window size:

```text
fit:     s = min(W/dw, H/dh);  ox = (W - dw*s)/2;  oy = (H - dh*s)/2
fill:    s = max(W/dw, H/dh);  ox/oy centered (negative = crop)
stretch: sx = W/dw; sy = H/dh
none:    sx = sy = 1
```

Children and the background use the **same transform**, so a hotspot stays on
the right pixel of the background at every window size. This is the most
important invariant of point-and-click scenes. Set `designW/H` to the image's
natural size, or use the designer's fit command when available.

With `scale: none`, anchors keep edges fixed on resize:

| `anchor.h` | Effect |
|---|---|
| `left` | keep the left offset |
| `right` | keep the right offset |
| `center` | keep the offset from the center |
| `stretch` | keep both margins; the node grows |

`anchor.v` is `top`, `bottom`, `center`, or `stretch`. Anchors are ignored in
scaled modes because scaling already preserves the composition.

### Nesting

Containers nest in both directions:

```text
free root (fit)
├── hotspot                       x/y over the background
├── vbox "photo wall"             a layout container placed at x/y
│   ├── label
│   └── slot
└── tabs "drawer"
    ├── free "map"                a free canvas inside a tab
    └── vbox "list"
```

Fyne has no height-for-width pass. A free container inside a `vbox`/`hbox` only
sees a minimum size along the main axis, so give it `place.minH` or use a
`border` center, `stack`, `split`, or tab (they hand it the remaining space).

An `hbox` also keeps its children at their **minimum** width across the axis,
which is the usual reason a field suddenly looks tiny: an `entry` next to a
button in an `hbox` collapses to the entry's minimum. When one child should
fill the row, make the row a `border` and put that child in the `center` slot
with the fixed children pinned to `left`/`right`. A `vbox` does stretch its
children across the axis, and a `grid` splits the width evenly between its
columns, so a small set of same-rank buttons belongs in a `grid`, not in a row
of `hbox`es.

## Components

The authoritative component list — every property, default, event, and slot —
is generated into [API.md](API.md#scene-components) from `scene/builtin`. The
families are:

| Category | Components |
|---|---|
| Layout | `free`, `vbox`, `hbox`, `grid`, `gridwrap`, `stack`, `center`, `padded`, `border`, `hsplit`, `vsplit`, `scroll`, `card`, `tabs`, `accordion` |
| Display | `label`, `text`, `markdown`, `image`, `icon`, `separator`, `progress`, `activity` |
| Shapes | `rect`, `circle`, `line` |
| Input | `button`, `hyperlink`, `entry`, `check`, `select`, `radio`, `slider`, `form`, `field` |
| Data | `table`, `list`, `log` |
| Navigation | `hotspot`, `link`, `embed`, `slot` |
| tie (tie-browser) | `tie.image`, `tie.gallery`, `tie.collection`, `tie.audio`, `tie.video`, `tie.document`, `tie.tags`, `tie.related` |

Useful details:

- **`hotspot`** is the point-and-click primitive. It emits `tapped`,
  `doubleTapped`, `secondaryTapped`, `hoverIn`, and `hoverOut`, shows a pointer
  cursor, and is invisible in play mode unless `showInPlay` is set. With
  `shape: polygon`, `points` is a list of normalized `{x,y}` vertices (0..1);
  the designer shows draggable point handles.
- **`link`** is a button that navigates to its `to` prop when it has no
  `tapped` action.
- **`slot`** is a runtime hole. In edit mode it shows its `hint`. In classic
  play mode a script fills it with `page.Node(id).SetContent(widget)`. In
  scene3, a host that enables `Config.Widgets` can mount a bridge widget with
  `node(id).setWidget(widget)`; otherwise use document components or a
  host-provided component.
- **`embed`** hosts a nested scene document. The host supplies a
  `render.EmbedResolver`; the default `StoreResolver` loads file/http docs with
  a same-origin check.
- Images, shapes, and icons get an invisible event surface when they carry
  actions; entering or leaving a shape emits hover events.
- **`log`** lines are selectable text: drag to select, double tap a word, triple
  tap the whole line, right-click for the Copy menu, and Ctrl+C once something is
  selected. Each line is its own row, so a drag selects within one line only.
  Right-clicking anywhere in the box that the lines do not claim - below the last
  line, in the gaps, on the scrollbar - opens a menu with **Copy all**, which
  puts the whole buffered report on the clipboard; it also carries the current
  selection when there is one. A page's report is meant to be copied out, not
  transcribed - which is the difference a virtual list makes, since a plain label
  row in a list cannot be selected at all.

## Events and actions

Events are declared on a node. Actions are declarative behaviour stored in the
document.

```json
"on": {
  "tapped": [
    {"do": "navigate", "to": "../kitchen"},
    {"do": "hide", "node": "help"},
    {"do": "set", "node": "title", "prop": "text", "value": "Kitchen"},
    {"do": "call", "handler": "on_toggle_music_tapped"}
  ]
}
```

Actions run on the UI thread, in order, before any script listener for the same
event.

| `do` | Fields | Effect |
|---|---|---|
| `navigate` | `to` | Resolve `to` against the document URL and ask the host navigator to open it. |
| `back` | — | Ask the host navigator to go back. |
| `show`, `hide`, `toggle` | `node` (empty = self) | Change runtime visibility. |
| `set` | `node`, `prop`, `value` | Set a property at runtime (not saved to the document). |
| `call` | `handler` | Invoke a page handler: a classic `page.Bind` function, or a scene3 exported entry point. |
| `open` | `ref` (default: event item) | Ask the host opener to open media/external content. |
| `play`, `pause` | `ref` for play | Media control through the host opener. |
| `select` | — | Reserved for editor selection; a no-op in play mode. |
| `append` | `node`, `text` | **scene3 handler outcome only:** append a line to a log-like component. |
| `rows` | `node`, `rows` | **scene3 handler outcome only:** replace a table's rows. |
| `status` | `text` | **scene3 handler outcome only:** write the host status line. |

Validation rejects unknown verbs and missing `to`/`handler`/`prop` fields.
Classic `call` actions that run before `page.Bind` are buffered and flushed when
the handler is registered. `append`, `rows`, and `status` are returned by a
scene3 handler; they are not document `on` wiring. `call` is document wiring,
not something a handler returns.

### Events

| Event | Emitted by |
|---|---|
| `tapped` | buttons, links, hotspots, images, shapes, icons, hyperlinks |
| `doubleTapped`, `secondaryTapped` | hotspots, images, shapes |
| `hoverIn`, `hoverOut` | hotspots, images, shapes (desktop pointer) |
| `changed` | entry, check, select, radio, slider (coalesced by the widget) |
| `submitted` | entry (Enter / Shift+Enter), form submit button |
| `cancelled` | form cancel button |
| `cellTapped` | table; adds `row`/`col` (displayed position), `column`, `text`, and `dataRow` (index into the table's rows) |
| `itemTapped`, `itemSelected` | tie components |
| `selected` | tabs/collections that expose a selection |
| `clicked` | components that only report a click |
| `shortcut`, `timer`, `page` | host events (scene3) |

`changed` means user input. fyne fires `OnChanged` for programmatic sets as
well - `Select.SetSelected`, `Check.SetChecked`, `Slider.SetValue` fire even when
nothing changed - so the render layer keeps its own writes silent: a document's
initial value and a `{do:"set"}`/setProps write land on the widget without
calling the handler. Otherwise a document shipping `selected: "all"` or
`checked: true` would replay its own handler at open, and a handler writing its
own widget would loop.

The payload shape depends on the kernel:

- **Classic** events are maps with every key present
  (`id`, `name`, `type`, `event`, `x`, `y`, `item`, `value`). Risor v2 treats a
  missing map key as an error, so components fill unused keys with zero values.
- **scene3** events are a closed union tagged by `kind`; every field a variant
  declares is always present. See [SCENE3.md](SCENE3.md#events).

## Scripting

### scene3 (recommended for new pages)

The sidecar is a Risor v3 program. Each event is one exported function:

```risor
export const init = (doc: Doc, state: State): Outcome => ({
  state: state,
  actions: [],
});

export const on_toggle_music_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {...state, musicOn: !state.musicOn},
  actions: [{do: "set", node: "radio-glow", prop: "text",
             value: state.musicOn ? "On" : "Off"}],
});
```

There is no `page.Bind` and no `page.Node`: the document's `call` action names
the function. State is host-owned, so a handler returns the next state instead
of mutating a captured variable. See [SCENE3.md](SCENE3.md) for the full guide.

### Classic (Risor v2)

The sidecar is an ordinary Risor v2 page script. The host injects a `page`
global and, in the browser, a `scene` namespace scoped to the page URL:

```risor
require(["v0.17", "@gui", "@scene"])

let musicOn = false

let on_toggle_music_tapped = (evt) => {
    musicOn = !musicOn
    if (musicOn) {
        page.Node("radio-glow").Show()
    } else {
        page.Node("radio-glow").Hide()
    }
}

page.Node("wall-title").SetText(sprintf("Summer %d", 2014))
page.Find({type: "hotspot"}).each((n) => {
    n.On("hoverIn", (evt) => { browser.SetStatus(evt.name) })
})

page.Bind({
    on_toggle_music_tapped,
})
```

Use the standalone-handler convention: one `on_<node>_<event>` function per
event and one `page.Bind({...})` section. `fynerisor handlers` converts older
inline `page.Bind` code. See [HANDLERS.md](HANDLERS.md).

Properties can contain `${name}` bindings. The classic sidecar registers a
values closure with `page.BindValues(() => ({name}))`; the page re-evaluates it
after every handler and `node.On` listener. Code outside a handler (for
example a timer) calls `page.RefreshBindings()`.

Classic script API summary (exact attributes are in [API.md](API.md#scene)):

| Object | Members |
|---|---|
| `scene` | `Load(ref)`, `Parse(json)`, `New()` |
| `scene.Page` | `Root`, `Title`, `Node(id)`, `Find(filter)`, `Bind(handlers)`, `BindValues(values)`, `RefreshBindings()`, `Values()` |
| `scene.Node` | `ID`, `Type`, `Name`, `Props`, `Place`, `Children`, `Parent`, `Prop(name)`, `Set(name, value)`, `SetPlace(map)`, `SetName(name)`, `Show()`, `Hide()`, `On(event, fn)`, `Off(event)`, `SetContent(object)`; on `table`: `SetRows(rows)`, `SetCell(row, col, value)`; on `log`: `Append(text)` |
| `scene.Doc` | `Title`, `Encode()`, `Validate()`, `Page()` |

`page.Node(id)` is a **composite handle**: scene attributes win (`SetPlace`,
`On`, `Prop`), and unknown attributes delegate to the familiar widget wrapper.
So `page.Node("title").SetText("x")` works for a label and
`page.Node("img").FillMode` works for an image.

`page.Values()` reads live input widgets, which makes forms easy:

```risor
let on_run_tapped = (evt) => {
    let v = page.Values()
    print(sprintf("sample=%s threshold=%d", v.sample, v.threshold))
}

page.Bind({
    on_run_tapped,
})
```

### Dynamic content

In the classic kernel, use a `slot` node and `node.SetContent(widget)` for
content a script builds with the full widget API (charts, custom controls).
Data grids do not need slots: declare a `table` and feed it with
`node.SetRows([[...], ...])` / `node.SetCell(row, col, value)`, or declare a
`log` and append with `node.Append(text)`.

In scene3, use document components and v3 actions (`rows`, `append`, `set`).
There is no widget constructor in a v3 page.

Runtime changes are not written back to the document; the designer edits the
saved document. A runtime value stays in effect when other properties of the
node change later and when the node is rebuilt; a table keeps its rows when its
`title` or `pageSize` changes.

Handler, listener, and binding failures go to the run's error log (the window's
stderr) and to the host status sink when one is installed.

## Assets

Asset references (image/background, `scene.Load` arguments) accept:

- `tie:<hash>` — a content-addressed tie blob (host resolver; tie-browser
  streams from the filehost and can serve thumbnails);
- `https://…` / `http://…` — fetched with a 30 s timeout and a size cap;
- `file:///…` — a local file;
- a path relative to the document, resolved with `scene.ResolveRef`.

`render.LocalAssets` caches successful loads per run. The viewer never blocks
the UI thread on I/O. For `tie:` references, `scene/render/tie`
(`tieassets.Assets`) downloads through the tie filehost, preferring the item's
server-cached `thumbnail` relation and falling back to the original blob. Hosts
choose the resolver when they build the render options.

## Stores and versions

| Store | Use |
|---|---|
| `scene.FileStore` | local files; atomic temp-file + rename; conflict detection by content hash |
| `scene.HTTPStore` | GET, and WebDAV-style PUT when writable; `If-Match`/ETag conflicts |
| `scene.MemoryStore` | tests and previews |
| `scene/store/tie` (`tiestore.Store`) | a scene directory in a tie collection: stable DirUID, `scene-doc` pointer, `scene.json` versions |

`Store.Load` returns a `Snapshot{Ref, Version, Data, Writable}`.
`Store.Save(ref, data, baseVersion)` refuses to overwrite a newer version and
returns `ErrConflict`. `scene.ResolveRef` implements browser-style relative
resolution for file/http/tie URLs, including same-origin checks in the HTTP
store.

Document validation is available without Fyne:

```sh
fynerisor check page.scene.json      # validates props, slots, actions, sidecar
fynerisor scene page.scene.json      # render it
fynerisor-designer page.scene.json   # edit it
```

## tie-browser storage model

A scene is a first-class tie subject:

```text
tie:/scenes/house/living-room/        DirUID D (dir-type "scene")
  scene.json                          H1 (versions in _prev)
  page3.risor                         H2 (optional sidecar)
  thumbnail.png                       H3 (rendered offscreen on save)

(D, scene-doc, H1)                    pointer read with one Get
(D, scene-script, H2)
(D, thumbnail, H3)
(D, name, "Living room")  (D, tag, family)  (D, added-at, …)
(M, member-of, D)                     every media item the scene presents
(D, links-to, D2)                     derived from navigate actions
("scenes", "home", D)                 start page
```

- The directory DirUID is the stable identity for tags, `member-of`, and
  `links-to`; the document hash is the version.
- Saves write a new `scene.json` (history from tie's `_prev`), update index
  edges in one batch, and write the `scene-doc` pointer last.
- `tie:` URLs are paths (`tie:/scenes/house/living-room`); navigation resolves
  relative links like files, and media refs are `tie:<hash>`.
- `scene/store/tie` implements the store; `scene/render/tie` implements the
  asset resolver and the `tie.*` component family.
- `tie-gui/cmd/tie-browser` is the app shell: home scene creation, F4 editor,
  source view, save/reload, and system media opening.

## Security and limits

- Data-only scenes execute no code.
- A host decides whether a sidecar runs at all. A foreign or decentralized
  scene should load data-only, or run with the `Safe()` capability preset.
- Classic `scene.Load` resolves relative references against the page and
  applies the same-origin policy (HTTP pages cannot read local files through
  it).
- `open` on external URLs is a host policy hook; the reference browser opens in
  the system browser, tie-browser can confirm or block.
- Document limits: 2 MiB, 5000 nodes, depth 32; unknown major versions are
  refused.

## Status

Implemented since v0.15.0:

- document model/specs/registry, canonical codec with limits, validation,
  invertible ops and undo/redo;
- file/http/memory/tie stores;
- `FreeLayout` with fit/fill/stretch and anchors, background and text scaling;
- the standard component set, hotspot/action engine, polygon hotspots,
  incremental rendering, style overrides, host-resolved embeds;
- the designer: overlay/palette/outline/inspector/problems, inline text,
  wrap/convert, autosave/drafts, device/zoom previews, palette drag, story map,
  touch-sized handles;
- browser page kinds and Ctrl+E/F4 editing, CLI `check`/`scene`, standalone
  designer;
- tie store async indexing/thumbnails, tie components, and tie-browser.

Added with the v3 work (#74, #75):

- the scene3 kernel (`gui/scene3`): checked `{state, actions}` runs, `Open`,
  `Config.Decls`, `HostBase`;
- renderer updates required by it: table `cellTapped` and button columns, tabs
  `selected`, split offset/slot handling, label `wrap` default `off`, quiet
  programmatic sets;
- v3-only `rows`/`append` actions and `${...}` state bindings.

Roadmap: native pwplay/mpv playback in tie-browser, further component polish, a
decentralized asset/store backend, and the ongoing v2 → v3 migration
([MIGRATION-V2-V3.md](MIGRATION-V2-V3.md)).
