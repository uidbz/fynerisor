# Convergence plan: connect the document layer to production usage

Status: active plan (2026-11-12). Rationale and doctrine: [DIRECTION.md](DIRECTION.md).
The v3-only endgame, host bridge and full widget-coverage work are in
[V3-PLAN.md](V3-PLAN.md); this document remains the document/component
convergence plan. The problem this plan fixes is concrete: the scene stacks and the script stacks
did not serve each other's flagship workloads — `scene/builtin` lacked the
components production data-tool apps live on (`form`, `table`, `log`; added
in M1), and browser hosts have not all opted into scene pages even though
`fynerisor/browser` already carries both page kinds (`KindRisor`/`KindScene`).
Neither stack changes shape here; they get connected.

Owner key: **F** = fynerisor, **T** = tie-gui (tie-browser), **H** = browser
hosts in the wider ecosystem.

## M1 — Close the component gap: `form`, `field`, `table`, `log` (F)

**Status: done 2026-11-12** (fynerisor `5b05722`, tie-browser dogfood `6952831`).
Implemented with the deviations noted below (the shipped specs in
`scene/builtin/builtin.go` and docs/API.md are authoritative); the table
`data` static-rows question was resolved as recommended (script-fed rows only
in v1). Manual designer drag UX for `field` still worth an interactive pass.

Goal: a typical data-tool page is expressible as a scene document + sidecar.
Everything stays inside the existing schema machinery — spec in
`scene/builtin/builtin.go`, factory bound in `scene/render/builtin/registry.go`
(`RegisterFactories`), inspector editors driven by `PropKind`.

### `form` + `field`

- `form` — ordered container; children render as Fyne `widget.Form` rows.
- `field` — new single-child container, `Kind: Ordered`, `MaxChildren: 1`,
  props `label` (string), `help` (string). Renders as `widget.FormItem`; the
  single child (entry/select/check/slider/…) becomes the row's widget.
- Decision taken: composition via child nodes, **not** a `fields` array prop.
  A structured-data prop would need a new `PropKind` for object lists and a
  bespoke inspector editor; child nodes reuse existing nesting, palette and
  drag behaviour. Revisit only if the designer shows the wrapper is painful.

### `table`

- Props (v1): `columns` (`PropOptions`, header row). Rows are script-fed;
  declarative static `data` is deferred until the designer needs previews —
  and when it lands it must not invent an object-list `PropKind` without a
  real editor use-case. *Shipped:* also `title` and `pageSize` (1..1000),
  since the component wraps the classic `TableWidget` (filter, sort, pager).
- Script feed: extend `gui/scene` node wrappers with component-specific
  methods (DIRECTION rule 4): `table.SetRows(rows)` / `table.SetCell(r, c, v)`,
  `log.Append(text)`. Generated `docs/API.md` via `go generate .`.
  *Shipped:* the methods reach the component through `View.Live` and the
  `render.RowModelOf` / `render.AppenderOf` capabilities (not
  `View.LiveObject`); each call runs on the UI thread via
  `guithread.DoAndWaitContext` and refreshes the table directly — there is no
  coalesced refresh.

### `log`

- Leaf; props: `text` (initial content), `autoScroll` (bool, default true).
  Factory wraps `widget.Log`; script API `Append` (see above).
  *Shipped:* props `text` and `maxLines` (10..100000, default 1000) — no
  `autoScroll` (appends always scroll to the bottom); the factory wraps a
  `widget.List` over a bounded line buffer, the same shape as the classic
  `widget.Log`.

### M1 work items

| # | Repo | Task |
|---|---|---|
| 1.1 | F | Specs for `form`/`field`/`table`/`log` in `scene/builtin/builtin.go` (categories "Input"/"Data") |
| 1.2 | F | Factories in `scene/render/builtin/` (new `data.go`), wire in `registry.go` |
| 1.3 | F | `gui/scene`: `Log.Append`, `Table.SetRows`/`SetCell` (shipped via `View.Live` + `RowModelOf`/`AppenderOf`); `objattrs` method defs |
| 1.4 | F | Tests: spec validation (scene package), render smoke (fyne test app), node-method round-trip; `go test -race ./...` |
| 1.5 | F | Regenerate `docs/API.md`; update `docs/SCENES.md` component tables; CHANGELOG |
| 1.6 | F | Designer check: palette auto-lists new types (spec-driven); verify `field` single-child drag-in UX; fix gaps |
| 1.7 | T | tie-browser dogfood: rebuild against new registry, sample page with a table + log |

Acceptance: a scene document with form/table/log renders in tie-browser and in
`fynerisor-designer`; a sidecar script fills a table and appends to a log
without touching raw widgets.

## M2 — Browser hosts render scene pages (H, F)

**Status: first host landed 2026-11-13.** A production browser host now
renders both page kinds side by side (script pages and scene pages over
plain authenticated HTTP; sidecar version-gated, assets same-origin).
No new fynerisor API was needed — `LoadPage`/`RenderScene` plus
`guiscene.BuildPage` carried the whole host integration.

Goal: any browser-style host can open a `.scene.json` page from wherever it
already fetches script pages — same transport, same auth — while its existing
script-page URLs keep working **forever, unchanged**.

Library support exists: `browser.Config.LoadPage`/`RenderScene`,
`browser.Page{URL, Kind, Body}` (`browser/page.go`); kind sniffing
(`isSceneURL`/`looksLikeScene`) is in `browser/editor.go`. tie-browser is the
reference implementation (`cmd/tie-browser/main.go`: `LoadPage: t.loadPage,
RenderScene: t.renderScene`).

| # | Repo | Task |
|---|---|---|
| 2.1 | F | Factor the reusable parts of tie-browser's scene wiring into a `browser` helper (view construction, navigation/status plumbing) if the duplication is non-trivial |
| 2.2 | F | Document the host recipe: `LoadPage` (fetch + kind sniff) and `RenderScene` (`render.NewView` with a host `AssetResolver`, `Navigator`, `Status`) in SCENES.md / DESIGNER.md |
| 2.3 | H | Each browser host switches `LoadContent` → `LoadPage` and implements `RenderScene`; script pages keep any script-specific validation they have |
| 2.4 | H | `AssetResolver`: resolve scene `asset` props relative to the page URL through the host's own transport/auth (hosts without tie use plain URLs; per-page cache lifetime is fine for v1) |
| 2.5 | H | Ship a demo scene app per host; regression-pass the existing script catalogue |

Acceptance: a host opens a scene page end-to-end; script pages behave exactly
as before; scene↔script navigation works both ways.

Effort note: M1 and the fynerisor side of M2 are each roughly a focused
evening in this codebase; the risk concentrates in host asset fetching (2.4)
and designer UX for `field` (1.6).

## M3 — Scene-first as the default for new pages (docs, hosts)

Policy, not new machinery:

- **New pages are scene documents** (`index.scene.json` + optional
  `page.risor`) as the default convention wherever fynerisor pages are
  authored or generated.
- **Generated pages (AI or scaffolding pipelines) emit scenes**, not raw
  widget scripts — the generated page is then *human-fixable in the
  designer*, the AI+designer loop DIRECTION.md promises.
- `docs/EXAMPLES.md` and `examples/`: label the scene-first path canonical
  for pages; script pages stay documented as "classic / escape hatch". No
  example deletions.
- **Migration of existing script apps: opportunistic only.** When someone
  revisits an app for a feature change, offer the scene rewrite. No bulk
  port; no date. A rewrite-recipe doc comes with the first real rewrite.
- Optional, decide at M2 exit: embed the designer inside browser hosts
  (save-back requires a host-side write endpoint; defer unless a real user
  wants it).

## M4 — Endgame only (do not start)

Scripts build scenes (DIRECTION.md long game). Entry point is growing
`gui/scene` (`scene.New/Parse/Doc/Page` already exist) toward a builder
surface, so every scripted page is serializable/designer-editable. Start only
after M1–M3 prove the document model against production data apps for a few
months. The raw widget API stays regardless, as embedding substrate.

## M5 — The language axis: scene3 on Risor v3 (**done 2026-12-08**)

Joined out of order because it is not another layer of the page model but a
second **kernel** for the sidecar: the same document, run by Risor v3 under a
checked contract (fynerisor #74 renderer work, #75 `gui/scene3`). What it
changed about this plan:

- M3's policy ("new pages are scene documents") gains a second half: **new page
  behaviour is written on the v3 kernel**, and the classic (v2) sidecar kernel is
  in maintenance toward eventual deprecation
  ([MIGRATION-V2-V3.md](MIGRATION-V2-V3.md)).
- The complexity budget got a language-level valve: new scene verbs land where
  the contract is checked (`rows`, `append` are v3-only), and a document feature
  that could only be expressed as a v2 closure does not enter the format.
- M4 is closer, not further: a v3 page is already "data + a checked program",
  so scripts *building* scenes and scripts *being* checked converge on the same
  property. M4 still does not start on its own.
- Forward compatibility proved in production: hosts without the v3 kernel render
  a v3 page data-only, never blank — so v3 pages can be published before every
  client has the kernel.

## Standing guardrails

1. `fynerisor.scene/1` is the frozen contract: additive props/components only;
   unknown majors refuse with a clear error (already the rule).
2. Hosts' existing script-page distribution contracts never break; script
   pages are supported forever.
3. New JSON features are refused by default in favour of a sidecar script
   (DIRECTION complexity budget).
4. A page is on **one** kernel: classic (`gui/scene`, Risor v2) or scene3
   (`gui/scene3`, Risor v3). Never mix them in one page; new page behaviour and
   new scene verbs land on scene3, while the classic kernel receives fixes, not
   features.
5. Every M-item lands with docs updated per the CLAUDE.md documentation map
   (API facts → generated API.md; format facts → SCENES.md; only these docs
   add plan/doctrine facts).
