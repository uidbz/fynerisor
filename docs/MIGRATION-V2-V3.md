# Risor v2 → Risor v3: migration and support ladder

Status: **direction (settled 2026-12-08).** Risor v3 is the way forward. Risor
v2 is in maintenance and will eventually be dropped. This document states what
that means in practice: what is frozen, what keeps working, how to port a page,
and what breaks if you port it carelessly.

The page-model doctrine (document + sidecar, with the widget API as substrate)
is unchanged; see [DIRECTION.md](DIRECTION.md). This is the *language* axis:
the same document, run by a different kernel.

**In one sentence:** port a page when it benefits from checked code, bounded
events, or explicit state; keep working classic pages as they are. The new
page contract is [SCENE3.md](SCENE3.md); this document is the bridge.

## The ladder

| | classic kernel (`gui/scene`, Risor v2) | scene3 kernel (`gui/scene3`, Risor v3) |
|---|---|---|
| new pages | not recommended | **where new work goes** |
| new features | frozen: no new script-visible API, no new scene verbs | new verbs, events and host capabilities land here |
| bug fixes | yes — including the security-relevant ones in the shared renderer | yes |
| existing pages | keep running, indefinitely, in hosts that ship them | — |
| removal | only when a host has no v2 pages left; fynerisor keeps `gui/scene` until then | — |

Deprecation is **conditional, not calendared**: `gui/scene` is removed when the
hosts that embed fynerisor have no classic sidecars left to run. Until then it
is supported, unextended software. Two consequences worth internalising:

- A renderer fix that only makes sense with a checked page contract lands on
  the v3 side; the classic kernel gets the bug fix, not the feature. (Example:
  `rows` and `append` as actions are v3-only; the classic path keeps
  `Table.SetRows`/`Log.Append` on the node object.)
- New document features must be expressible from v3. If a feature can only be
  expressed with a v2 closure, it does not enter the document format.

Both kernels coexist in one binary and one `go.mod`
(`risor/v2` and `risor/go/v3` are separate modules), so a host can run a mixed
corpus while it migrates — that is how the migration is meant to happen: page
by page, with the old pages untouched.

## When porting is worth it

Port when a page needs one of: long-lived state reasoning (many handlers
touching shared state), validation before execution (a page that fails at open
instead of on the third click), bounds per interaction (a slow handler cannot
freeze the page), or static analysis (a tool, or a human, can read the page's
shape without running it).

Do not port a page that works, is small, and needs none of those. The classic
kernel is not going away under you.

## The recipe that has worked in production

An embedding host with three live v3 pages — one of them a port of a working
v2 page that kept its UI and its API calls unchanged — used exactly these
steps:

1. **Keep the document.** Add the kernel marker block (`kernel`,
   `kernelVersion`, `state`, `initial`, `windowSize`) and move per-deployment
   configuration (servers, URLs, endpoints) into `meta.initial`. Rename the
   sidecar to `page3.risor`. The host passes `state` to `Config.StateText`; a
   small page can omit it and start with `map<any>`, but a typed record is what
   catches field typos at page open.
2. **Handlers become entry points.** Each `page.Bind` handler
   `on_<node>_<event>` becomes `export const on_<node>_<event> =
   (doc: Doc, state: State, ev: Event): Outcome => ...`, wired by the document's
   own `call` actions instead of `page.Bind`.
3. **Closures become state.** The `let state = {...}` that handlers mutate
   becomes the state record: return a copy (`{...state, busy: true}`); guards
   read state instead of captured variables.
4. **`go(() => {...})` becomes host work + an event.** Start with
   `host().fetch(...)` / a host domain method; route the answer in a `match` on
   the synthetic event's `id`.
5. **Translate the API calls** (table below).
6. **Drop the v2 scaffolding**: the `require([...])` line (the kernel pins the
   spec version through `Config.Version`) and `window.Resize(...)`
   (`meta.windowSize`).
7. **Prove it.** A kernel test that reads the real files, repoints
   `meta.initial` at a fake backend, fills the live widgets and dispatches the
   real submit — the fake decodes the request body. Then open it once in the
   host: kernel tests do not run the host's document validator.

## Idiom translation

| v2 classic sidecar | v3 scene3 |
|---|---|
| `require(["v0.17", "@gui", "@scene"])` | nothing (version pinned by the host) |
| `page.Bind({on_x_tapped})` | the document: `{"do": "call", "handler": "on_x_tapped"}` → `export const on_x_tapped` |
| `let count = 0` mutated by handlers | the state record: `{state: {...state, count: state.count + 1}, ...}` |
| `page.Node("t").SetText("x")` | `{do: "set", node: "t", prop: "text", value: "x"}` or `node("t").set("text", "x")` |
| `page.Find({type:"hotspot"}).each(...)` | `page().find({type: "hotspot"})` |
| `n.On("hoverIn", (evt) => ...)` | `node("n").on("hoverIn", "handler_name")` — a name, never a closure |
| `page.Values()` | `page().values()` |
| `Table.SetRows(rows)` | `{do: "rows", node: "t", rows: [...]}` or `node("t").setRows([...])` |
| `Log.Append(line)` | `{do: "append", node: "log", text: line}` |
| `page.BindValues(() => ({count}))` + `${count}` | the same `${...}` syntax; bindings evaluate against the state, no registration needed |
| `window.SetStatus(s)` | `{do: "status", text: s}` |
| `window.Resize(w, h)`, `window.SetContent(...)` | `meta.windowSize`; the host mounts `page.View()` |
| `go(() => { ... })` | host-side async work, answered as a synthetic event |
| `http.get/post(...)` + `resp.json()` | `host().fetch(id, method, url, headers, body)` + `host().jsonPath` / `host().jsonRows` |
| hand-built JSON request bodies | `json.stringify({parameters: {...}})` — the encoder handles quoting |
| `goto.CopyToClipboard(s)` (host global) | `host().copyText(s)` |
| Risor data bindings (`binding` objects) | state + `${...}` property bindings |

## v3 syntax truths

v3 is **not** v2 syntax with a few renames. Every rule below was learned the
expensive way on real pages; the checker reports them, but only after you write
them:

- No `function` keyword (arrows only), no `switch`, no loops — use
  `map`/`filter`/`find`/`reduce` over lists and `match` instead of `switch`.
- `const` lines end with `;`, including top-level string consts.
- Strictly use-after-declare at top level: helpers **before** entry points.
- A block is "const lines + exactly one final expression"; the final expression
  carries no `;`.
- A record literal in block-final or match-arm-final position must be
  parenthesised: `({...state, actions: []})`.
- `match` arms are comma-separated (including block-bodied arms: `},`); the
  default arm is `_ =>`; a final `match` in a block carries no `;`.
- No early `return`: nest `match bool { true => ..., false => ... }` or use
  ternaries.
- A host call inside a block is `const`-bound: `const req = host().fetch(...)`.
- Map type text is `map<V>` (`map<string,string>` is a parse error). Top-level
  `type Name = ...;` lines exist, but the *document's* `state` text cannot
  reference them. No generics.
- Node ids are lowercase letters, digits and dashes (camelCase fails document
  validation).
- Host values handed to `host()` need an `OpaqueType()` marker method, or they
  arrive as plain maps.

## Porting traps worth naming

1. **Bindings on typed props.** `${...}` is string-prop sugar; a document
   validator rejects it where a bool/int is declared. Put the plain bool in the
   document and drive it with a `set` action.
2. **Losing a wrapper in a request body.** Building a body as a record and
   encoding it is right; re-deriving the shape by hand while doing it is how a
   `{"parameters": {...}}` wrapper goes missing. Have the fake backend decode
   the body, not substring-match it.
3. **Layout widths in split panes.** Declared widget widths are *minimums*:
   forms and tables stretch to the pane. Giving them the old fixed widths makes
   content fight a split divider.
4. **Log/panel panes with no frame.** A bare log has no border; in a split pane
   it reads as empty. Wrap it in a `card`.
5. **`init` failures are quiet by design.** The page opens (document first),
   the kernel reports through the host's status line. A test that only checks
   "the page opened" proves nothing — wait for the init answer.
6. **Bounds.** A handler doing real data work needs a deliberate
   `DefaultLimitsWithDeadline`; the default 250 ms envelope will cut it off.

## Compatibility fixes the port surfaced (#74)

Two shared-renderer defaults changed with the v3 work, and they are visible to
classic pages too:

- **label `wrap` default: `word` → `off`.** A wrapped fyne label reports a
  one-character MinSize, which collapses its slot in box/border layouts and
  lets neighbours draw over it. Ask for wrapping explicitly.
- **quiet sets.** A host-driven value set (initial value, a `set`/`setProps`
  action) no longer replays the document's own `changed` handler — that fired
  at boot for filter selects and looped handlers that write their own select.
  A page that *relied* on a programmatic set firing `changed` behaves
  differently; none in the production corpus did.
