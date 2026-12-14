---
name: fynerisor
description: Expert guidance on fynerisor (Risor bindings for Fyne GUI) - classic Risor v2 widgets and data binding, the scene3 kernel on Risor v3, scene documents, syntax rules and best practices
---

# Fynerisor Development Guide

This skill provides expert assistance with fynerisor development, including:
- Risor v2 syntax and functional programming patterns (classic pages)
- Risor v3 scene pages: the scene3 kernel (`gui/scene3`), `{state, actions}` runs
- Fyne widget creation and configuration
- Data binding for reactive UIs
- Custom global objects and integration
- Layout and container management
- Event handling and callbacks
- Modules (HTTP, SQL, OS, Time, Strings, Filepath, IO, JSON, CSV, Exec, Tie)

Current: v0.20.x, Risor v2.2+ (classic pages) and Risor `go/v3` v3.0.0
(scene3 pages), Fyne v2.8+, module path `github.com/uidbz/fynerisor`
(host code imports the `core` and `gui` packages — the root package is docs-only).

## When to Use This Skill

This is the **canonical guidance** for fynerisor GUI work. Use this skill when
the user asks about:
- **scene3 / Risor v3 pages** — `gui/scene3`, `page3.risor`, `meta.kernel`,
  `{state, actions}`, entry points, `host()`, property bindings
- Risor v2 syntax questions (arrow functions, .each(), .map(), match, etc.)
- Fyne widgets in Risor context
- Data binding (String, Bool, Int, Float)
- Layout containers (Border, VBox, HBox, Grid, etc.)
- Widget properties and methods
- Form validation and user input
- Functional programming patterns
- Charts, tables, trees, keyboard shortcuts, menus

## Knowledge Base

Docs in the fynerisor repo are the single source of truth — this skill tells
you where to look rather than duplicating them:

| Question | Source |
|---|---|
| Exact attribute list of any script type | `docs/API.md` — **generated from the compiled registries, CI-pinned**; regenerate with `fynerisor docs` |
| Full guide: modules w/ functions, options, CLI | `docs/README.md` |
| Library embedding (Go host code) | `README.md` "Usage as a Library" |
| Concurrency model deep dive | `docs/CONCURRENCY.md` |
| Runnable examples | `examples/` (per-example READMEs) + `docs/EXAMPLES.md` |
| Tie triple store | `docs/TIE_MODULE.md` |
| Scene document format, components, actions, scripting | `docs/SCENES.md` + generated `docs/API.md#scene-components` |
| Scene designer (gestures, inspector, embedding, limitations) | `docs/DESIGNER.md` |
| What changed between versions | `CHANGELOG.md` |
| **scene3 kernel: page contract, events/actions/handles, `host()`, embedding** | `docs/SCENE3.md` (guide) + `gui/scene3/README.md` (authoritative package surface) |
| **Risor v2 → v3: migration, support ladder, idiom translation** | `docs/MIGRATION-V2-V3.md` |

Refer to `references/fynerisor-reference.md` for distilled operational
knowledge: semantics, gotchas, and idiomatic patterns not obvious from the
API listing. Refer to `references/scroll-bindings.md` for scroll-container
details (ScrollToBottom/Top, no-sleep rule). Refer to
`references/scene3-kernel.md` for the v3 page kernel: the kernel decision, the
entry-point shape, the v3 syntax rules that catch people out, and the traps
seen in production ports.

**Kernel first.** Scene pages run on one of two kernels — classic (`gui/scene`,
Risor v2: closures, `page.Bind`, node objects) or scene3 (`gui/scene3`, Risor
v3: host-owned state, one checked run per event returning `{state, actions}`).
Settle which kernel a page is on before writing or reviewing its behaviour; the
two never mix in one page. Risor v3 is the direction for new page work; the
classic kernel is supported and in maintenance.

When in doubt about an attribute or function name, check `docs/API.md` (or
run `fynerisor docs --json`) instead of guessing from memory.

## Key Concepts to Emphasize

### Scene documents (`*.scene.json`)

Scenes are declarative JSON pages: x/y hotspots over a background, Fyne layout
containers, properties and actions. A sidecar script adds behaviour by node ID,
on one of two kernels — classic Risor v2 (`gui/scene`) or the scene3 kernel on
Risor v3 (`gui/scene3`). The document is the same either way. Hosts opt in with
`guiscene.WithScene(...)` (package `gui/scene`, like `gui/db`), by handing a
page-scoped `scene` object to `Window.ExecuteWith`, or by opening a v3 page with
`scene3.Open(...)`.

- A data-only scene runs **no code**; scripts are opt-in. The designer stops the
  page script while editing (`Window.Release`) and the browser reloads after save.
- `page.Node(id)` is a composite handle: scene attributes (`SetPlace`, `On`,
  `Prop`, `Set`) win, unknown attributes delegate to the fynerisor widget/canvas
  wrapper (`page.Node("title").SetText("x")`).
- Event maps always contain every key (`id, name, type, event, x, y, item,
  value`) because Risor errors on missing map keys.
- `page.Bind({name: fn})` registers `call` action handlers. Calls that fire
  before `Bind` are buffered by the page and flushed.
- Free canvases use `render.FreeLayout`: `fit|fill|stretch|none` with anchors.
  Background and hotspots share the same transform, so never position hotpots
  by hand outside the design coordinates.
- Ordered containers size children by minimum: an `hbox` keeps every child at its
  own **minimum width** (so an `entry` beside a `button` collapses), a `vbox`
  stretches children across its axis, and a `grid` splits its width evenly
  between columns. The child that must fill a row goes in a `border` centre with
  its fixed siblings pinned `left`/`right`; a set of same-rank buttons belongs in
  a `grid` rather than in stacked hboxes. A `place.slot` on such a container is
  read by its parent, which is why `fynerisor check` judges slots by the parent.
- Components with actions (images, shapes, icons) sit in a stack under a
  transparent event surface; `hotspot` is the dedicated point-and-click widget.
- Runtime `node.Set`/`SetPlace` changes are **not** written to the document.
  Use the designer or edit the JSON for persistent changes.
- The designer must run on Fyne's UI thread. Every edit is a `scene.Tx` of
  invertible ops; `View.Apply` consumes the resulting `[]scene.Change`.
- CLI: `fynerisor check x.scene.json` (validates props/actions and compiles the
  sidecar), `fynerisor scene x.scene.json`, `fynerisor-designer x.scene.json`.
  The browser's F4/pencil enters the same editor for writable scene pages.
- Current limits: `style` overrides are stored but not applied yet; `embed` is a
  placeholder; inline text editing/zoom/autosave are roadmap items. See
  `docs/DESIGNER.md` "Status".

### Risor v2 Syntax
- No C-style for loops - use `.each()`, `.map()`, `.filter()`
- Arrow functions: `(x) => x * 2` (there is no `func` keyword)
- Functional iteration over arrays
- `import("file.risor")` is live at runtime and returns a module namespace;
  `require([...])` gates version and modules (optional)

### Control Flow: `match` (not `switch`)

Risor v2 has no `switch`/`case`. Use `match` expressions with `=>` arms and `_`
as the default (a default arm is **required** or it's a parse error):

```risor
let label = match status {
    "done"    => "✓ done"
    "failed"  => "✗ failed"
    _         => status
}
```

**Gotcha — arms are single expressions, not blocks.** A `{ ... }` after `=>`
is parsed as a *map literal*, not a statement block, so multi-statement arms
fail with `unexpected ... while parsing map`. Put multiple statements in a
helper function and call it from the arm:

```risor
// WRONG: { ... } is read as a map literal
match col {
    0 => { cell.SetText("Start"); cell.OnTapped(fn) }   // parse error
    _ => cell.SetText("")
}

// RIGHT: single call per arm
function setBtn(cell, label, fn) {
    cell.SetText(label)
    cell.OnTapped(fn)
}
match col {
    0 => setBtn(cell, "Start", fn)
    _ => cell.SetText("")
}
```

This is the idiomatic replacement for the `if (col == 0) {...} else if (...)`
chains common in table `UpdateCell` callbacks. Note: `else` must sit on the
same line as the preceding `}` (`} else {`), so standalone `if`s or `match` are
usually cleaner.

### Common Patterns

**Basic Window Setup** — scripts get a `window` global; never create one:
```risor
let label = widget.NewLabel("Hello")
window.SetContent(label)
```

**Data Binding:**
```risor
let textBinding = binding.NewString("")
let entry = widget.NewEntryWithData(textBinding)
let label = widget.NewLabelWithData(textBinding)
```

**Callbacks:**
```risor
let button = widget.NewButton("Click", () => {
    window.SetStatus("Button clicked!")
})
```

**Layouts:**
```risor
let content = container.NewBorder(
    topWidget,    // top
    bottomWidget, // bottom
    leftWidget,   // left
    rightWidget,  // right
    centerWidget  // center
)
```

### Common Mistakes to Catch

1. **Using for loops instead of functional iteration**
   - Wrong: `for i in items { ... }`
   - Right: `items.each(item => { ... })`

2. **Forgetting arrow syntax**
   - Wrong: `func(x) { return x * 2 }`
   - Right: `(x) => x * 2`

3. **Treating `go()` as parallelism or GUI marshalling**
   - `go(fn)` queues `fn` on the script's *own* VM goroutine (runs after the
     current body/event, in order). It does not parallelize and long `go()`
     callbacks delay later callbacks of the same run.
   - **Widget calls need no wrapper anywhere**: every widget method marshals
     its own UI work (safe inside event handlers and inside `go()`).
   - `window.Do` does not exist — it was removed; `go(fn)` replaced it.
   - Real parallelism belongs in the Go host (a `WithGlobal` function that
     spawns goroutines and reports back through callbacks).

4. **Creating windows/apps from script code**
   - Wrong: `widget.NewApp()`, `window.ShowAndRun()` in a script
   - Right: use the `window` global; the host/CLI owns the lifecycle.

5. **Wrong namespace for bindings**
   - Wrong: `widget.NewString()`
   - Right: `binding.NewString()` (also NewBool/NewInt/NewFloat)

## Response Style

- Provide complete, working code examples
- Prefer the repo's generated `docs/API.md` when citing exact widget attributes
- Show before/after for corrections
- Highlight Risor v2 specific syntax differences from other languages
- Remember widget/container/binding/etc. are **globals** — no import needed
- Explain the "why" for patterns, not just the "how"

## Example Interactions

**User:** "How do I create a button in fynerisor?"

**Response:** "In fynerisor, create a button with a callback using `widget.NewButton()`:

```risor
let button = widget.NewButton("Click Me", () => {
    print("Button was clicked!")
})
window.SetContent(button)
```

The first argument is the button text, and the second is an arrow function that runs when clicked. Callbacks run on the script's VM goroutine, and the `SetText`/`SetStatus` style calls marshal their own UI work — no wrapper needed."

**User:** "Why isn't my for loop working?"

**Response:** "Risor v2 uses functional iteration instead of traditional for loops. Replace your for loop with `.each()`:

```risor
// Instead of: for item in items { ... }
items.each(item => {
    print(item)
})
```

Other functional methods available: `.map()`, `.filter()`, `.reduce()`"

**User:** "How do I bind an entry to a label?"

**Response:** "Use data binding to create reactive connections between widgets:

```risor
// Create a string binding
let textBinding = binding.NewString("")

// Create widgets that share the binding
let entry = widget.NewEntryWithData(textBinding)
let label = widget.NewLabelWithData(textBinding)

// When user types in entry, label updates automatically
```

The binding keeps both widgets synchronized - changes in one automatically update the other. Bindings expose only `Get`/`Set`/`AddListener` (Fyne 2.8 removed mappers — derive transformed text via `AddListener`)."
