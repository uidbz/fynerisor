# fynerisor — full guide

Risor bindings for the [Fyne](https://fyne.io/) GUI toolkit.

> **Canonical API reference:** [API.md](API.md) is generated from the compiled
> attribute registries and pinned by CI (`fynerisor docs`). The prose here is a
> guide; when it disagrees with API.md on a name or signature, API.md wins.

## Contents

- [Overview](#overview)
- [Choose your path](#choose-your-path)
- [V3 plan](V3-PLAN.md)
- [Installation](#installation)
- [Classic scripts (Risor v2)](#classic-scripts-risor-v2)
- [The window object](#the-window-object)
- [Widgets and containers at a glance](#widgets-and-containers-at-a-glance)
- [Modules](#modules)
- [Library embedding](#library-embedding)
- [CLI](#cli)
- [Scenes and the designer](#scenes-and-the-designer)
- [Concurrency](#concurrency)
- [Testing](#testing)
- [Architecture](#architecture)
- [Risor v2 syntax](#risor-v2-syntax)
- [Version requirements](#version-requirements)
- [License](#license)

## Overview

fynerisor has two script surfaces and one headless runtime:

| Surface | Package | Language | Model |
|---|---|---|---|
| **Scene pages** | `gui/scene3` + `scene` | Risor **v3** | a document for layout; one checked function per event returning `{state, actions}` |
| **Classic widgets** | `gui` | Risor **v2** | one script builds Fyne widgets directly; closures and data bindings |
| **Headless** | `core` | Risor **v2** | no Fyne dependency; modules and script imports |

Everything shares the same Fyne widgets. New *page* work targets scene3
(Risor v3); classic widgets and classic scene sidecars remain supported and
receive fixes. The full policy is in [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md).

**Current version:** 0.20.12 · **Fyne:** v2.8+ · **Risor:** v2.2+ (classic) and `go/v3` v3.0.0 (scene3)

## Choose your path

| You are building… | Use this | Read |
|---|---|---|
| A new page that a designer should be able to edit | Scene page on scene3 | [SCENE3.md](SCENE3.md), [SCENES.md](SCENES.md) |
| A quick tool or an existing classic app | `gui` widget scripts | this guide, [API.md](API.md) |
| A CLI, batch job, or server-side script | `core` | [Library embedding](#headless-context) |
| A browser that loads pages from URLs | `browser` + a scene renderer | [browser/README.md](../browser/README.md) |

The rest of this guide covers classic scripts first (they are the simplest way
to understand the widget API), then modules, embedding, and the CLI. Scene
pages have their own guide.

## Installation

```bash
go get github.com/uidbz/fynerisor
```

Install Fyne’s system prerequisites before building a GUI app:

- **Linux:** X11/Wayland development packages (`xorg-dev` or the Wayland
  equivalents)
- **Windows:** a C compiler (TDM-GCC or MSYS2)
- **macOS:** Xcode command-line tools

See [Fyne’s getting-started guide](https://docs.fyne.io/started/).

CLI:

```bash
go install github.com/uidbz/fynerisor/cmd/fynerisor@latest
go install github.com/uidbz/fynerisor/cmd/fynerisor-designer@latest
```

## Classic scripts (Risor v2)

A classic app is one Go host plus one Risor script. The host creates the
window; the script fills it.

```go
package main

import "github.com/uidbz/fynerisor/gui"

func main() {
    fw := gui.NewApp("My App",
        gui.WithHTTP(),
        gui.WithJSON(),
    )
    fw.LoadScript(`
        let button = widget.NewButton("Click me", () => {
            window.SetStatus("Clicked!")
        })
        window.SetContent(button)
    `)
    fw.Execute()
    fw.ShowAndRun()
}
```

The script sees factory globals. There is no window to create and no event loop
to start from script code:

- `window` — the host window: content, status, shortcuts, menus, drops, stdout
- `widget.*` — buttons, labels, entries, tables, lists, trees, charts, dialogs…
- `container.*` — VBox, HBox, Border, Grid, Stack, Split, Scroll, AppTabs…
- `canvas.*` — images, rectangles, circles, lines, text
- `dialog.*` — file pickers, confirms, color picker, forms, custom dialogs
- `chart.*` — bar, line, scatter, histogram, box plot, pie
- `binding.*` — String, Bool, Int, Float observable values
- `fyne.*` — menus, menu items, sizes, positions
- `constants.*` — wrapping, truncation, importance, alignment, orientation
- `app` — `app.name`, `app.version`, `app.Quit()`
- `print` / `eprint` — this runtime’s stdout/stderr
- `require` / `import` — optional dependency declaration and script modules

A classic script runs on its own VM goroutine. Widget calls marshal their own
UI work, so `label.SetText(x)` is safe from the top level, a callback, or
`go()`. See [Concurrency](#concurrency).

### Script imports

Split a script into reusable files with `import()`:

```risor
// utils.risor
let greet = (name) => "Hello, " + name

// main.risor
let utils = import("utils.risor")
window.SetContent(widget.NewLabel(utils.greet("world")))
```

- Imports are module-scoped: each import has its own namespace and does not
  pollute the caller’s globals.
- The same canonical path returns the same instance within one run.
- Imported modules can use the same globals as the main script (`widget`,
  `http`, …).
- Relative paths resolve against the source set with `LoadScriptFrom` (or the
  process working directory for `LoadScript`).
- HTTP(S) imports are opt-in with `gui.WithHTTPImport()` and are
  same-origin-checked.

For a complete example, see
[examples/14-module-imports](../examples/14-module-imports).

### Widgets and containers at a glance

The exact attributes and methods for every type are in [API.md](API.md). A
short map:

| Family | Constructors |
|---|---|
| Basic | `NewLabel`, `NewButton`, `NewEntry`, `NewMultiLineEntry`, `NewCheck`, `NewCheckGroup`, `NewSelect`, `NewSelectEntry`, `NewRadioGroup`, `NewSlider`, `NewDateEntry`, `NewCalendar` |
| Display | `NewIcon`, `NewHyperlink`, `NewSeparator`, `NewProgressBar`, `NewProgressBarInfinite`, `NewActivity`, `NewMarkdown`, `NewRichText`, `NewTextGrid`, `NewCard` |
| Data | `NewTable`, `NewList`, `NewTree`, `NewGridWrap`, `NewLog` |
| Structure | `NewForm`, `NewFormItem`, `NewAccordion`, `NewAccordionItem`, `NewToolbar`, `NewToolbarAction`, `NewToolbarSeparator`, `NewToolbarSpacer` |
| Dialogs | `dialog.ShowInformation`, `ShowError`, `ShowConfirm`, `ShowFileOpen`, `ShowFileSave`, `ShowFolderOpen`, `ShowColorPicker`, `ShowForm`, `ShowCustom` |
| Containers | `NewVBox`, `NewHBox`, `NewBorder`, `NewGridWithColumns`, `NewGridWithRows`, `NewGridWrap`, `NewStack`, `NewCenter`, `NewMax`, `NewPadded`, `NewHSplit`, `NewVSplit`, `NewScroll`, `NewAppTabs` |
| Canvas | `NewImageFromURI`, `NewRectangle`, `NewCircle`, `NewLine`, `NewText` |

Every widget also supports the shared canvas-object verbs where Fyne does:
`Show`, `Hide`, `Refresh`, `Resize`, `Move`, `MinSize`, `Visible`.

See [WIDGET_STATUS.md](WIDGET_STATUS.md) for coverage and
[examples/](../examples/) for runnable code.

## The window object

The `window` global is the host window. It is the only way a classic script
affects window-level state.

### Content and status

```risor
window.SetContent(widget.NewLabel("Hello"))
window.SetStatus("Loading…")
```

`SetContent` replaces the content. For an embedded `CanvasObject`, it replaces
only that object’s content. `SetStatus` calls the host’s status callback, if
one was installed.

### Shortcuts and menus

```risor
window.AddShortcut("Ctrl+S", () => { window.SetStatus("Saved") })
window.AddShortcut("Ctrl+Q", () => { app.Quit() })
window.RemoveShortcut("Ctrl+S")

let save = fyne.NewMenuItem("Save", () => { window.SetStatus("Saved") })
save.Shortcut = "Ctrl+S" // display only
let file = fyne.NewMenu("File", save)
window.SetMainMenu(fyne.NewMainMenu(file))
```

The menu shortcut text is display-only; register the actual shortcut with
`window.AddShortcut`. Cross-platform modifiers are `Ctrl`/`Control`,
`Alt`/`Option`, and `Super`/`Cmd`/`Command`.

### File drops

```risor
window.OnDropped((paths) => {
    print("dropped:", paths)
})
```

`window.DroppedPaths` also holds the last set of dropped paths.

### Print output and streams

`print` writes to this runtime’s stdout; it does not hijack the process stream.
A host can capture it with a log widget or a callback:

```risor
let log = widget.NewLog(100)
window.SetStdout(log)
print("this line lands in the log")
```

```go
view := gui.NewCanvasObject(script,
    gui.WithStdout(io.MultiWriter(os.Stdout, logBuf)),
    gui.WithStderr(logBuf),
    gui.WithErrorHandler(func(err error) { log.Printf("script: %v", err) }),
)
```

Scripts also get `io.stdin`, `io.stdout`, and `io.stderr` bound to their own
runtime: `read()`, `lines()`, `write(text)`, and `println(...)`. That makes a
script usable as a Unix filter:

```bash
cat data.csv | fynerisor --headless \
    -e 'print(json.marshal(csv.parse(io.stdin.read())))' | jq .
```

### Error handling

Builtins fail loudly: wrong arguments, wrong types, and I/O errors raise and
stop the script at the failing line. Catch explicitly when you want to
continue:

```risor
try {
    let b = widget.NewButton("Save") // missing callback: raises
} catch e {
    eprint("caught:", e.message())
}
```

## Modules

Modules are opt-in options shared by `gui` and `core`:

```go
fw := gui.NewApp("App", gui.WithHTTP(), gui.WithJSON(), gui.WithOS())
```

Scripts can declare what they expect, which gives a clear failure instead of a
missing-global error:

```risor
require(["v0.17", "@http", "@json"])
```

`require` is optional. It checks the fynerisor/app version and that the named
modules are enabled.

### Capability presets

Instead of listing modules, describe what a script may touch:

| Preset | Grants |
|---|---|
| `Safe()` | data modules: strings, filepath, time, json, csv |
| `Files(readOnly)` | io + os; `readOnly` removes mutating operations entirely |
| `Exec()` | the exec module |
| `HTTP()` | outbound HTTP |
| `Full()` | everything the CLI enables by default (SQL stays opt-in) |

Options are one mechanism: `gui.Option` is `core.Option`. `core.Module(name,
value)` and `core.NewOption(func(*core.Config))` register host-owned modules
and configuration steps.

### `@http`

```risor
let response = http.get("https://api.example.com/data")
print(response.status)  // status code
print(response.ok)      // true for 2xx
let data = response.json()

http.post(url, headers, body)
http.put(url, headers, body)
http.delete(url, headers)
http.fetch(url, {method: "GET", headers: {}, body: ""})
```

### `@json`

```risor
let value = json.parse(text)
let text = json.format(value)          // compact
let pretty = json.format(value, "  ")  // indented
json.marshal(value)
json.marshal_indent(value, "  ")
json.valid(text)
json.read(path)
json.write(path, value)
```

### `@csv`

```risor
let rows = csv.parse(text)             // header rows → list of maps
let text = csv.format(rows)
csv.parse(text, {header: false})
csv.parse(text, {delimiter: ";"})
csv.read(path)
csv.write(path, rows)
```

### `@io`

```risor
io.read(path)          // file path, bytes, or io.stdin → text
io.lines(path)         // file path or io.stdin → list of lines
io.write(path, text)   // file path or io.stdout/io.stderr → byte count
io.copy(src, dst)      // preserve mode
io.stdin.read()
io.stdout.write("text")
io.stderr.println("error")
```

### `@exec`

```risor
let out = exec("git", "status", "--short").stdout
let cmd = exec.command("sh", "-c", "echo hi")
cmd.run()
cmd.stdout
```

### `@time`

```risor
let now = time.now()
let date = time.date(2026, 12, 8)
let parsed = time.parse("2026-12-08")
let stamp = time.unix(0)
now.format("2006-01-02")
```

### `@os`

```risor
os.goos()                 // "linux", "windows", "darwin"
os.current_user()         // username, uid, home_dir, …
os.home_dir()
os.open_browser("https://example.com")

os.read_file(path)
os.write_file(path, text)
os.create(path)
os.copy_file(src, dst)
os.read_dir(path)
os.mkdir(path)
os.mkdir_all(path)
os.remove_all(path)
os.is_dir(path)
os.getwd()
os.args()
os.exec("command", "arg")
```

### `@strings`

```risor
strings.replace_all(s, old, new)
strings.trim(s)                 // whitespace
strings.trim(s, cutset)         // any of cutset from both ends
strings.trim_space(s)
strings.trim_prefix(s, prefix)
strings.trim_suffix(s, suffix)
strings.split(s, sep)
strings.join(list, sep)
strings.to_lower(s)
strings.to_upper(s)
strings.contains(s, sub)
strings.has_prefix(s, prefix)
strings.has_suffix(s, suffix)
```

### `@filepath`

```risor
filepath.join(parts...)
filepath.base(path)
filepath.dir(path)
filepath.ext(path)
filepath.abs(path)
filepath.clean(path)
```

### `@sql` and `@tie`

SQL lives in opt-in subpackages so drivers are linked only when imported:
`github.com/uidbz/fynerisor/core/db` and `.../gui/db`. Tie is enabled with
`WithTie()`; its full API is in [TIE_MODULE.md](TIE_MODULE.md).

## Library embedding

### Classic GUI app

```go
fw := gui.NewApp("My App", gui.WithHTTP())
fw.LoadScript(script)
fw.Execute()     // starts the script goroutine; returns immediately
fw.ShowAndRun()  // blocks in Fyne's event loop
```

For more control, create the Fyne app and window yourself:

```go
a := app.New()
w := a.NewWindow("My App")
fw := gui.NewWindow(w, gui.WithHTTP())
fw.LoadScript(script)
fw.Execute()
fw.ShowAndRun()
```

Use `LoadScriptFrom` when the script uses relative `import()` paths.

### Embedding a script in an existing Fyne app

`gui.NewCanvasObject` hosts a script in a `fyne.CanvasObject`; the surrounding
window stays under your control:

```go
view := gui.NewCanvasObject(script,
    gui.WithHostWindow(host), // optional: dialogs, shortcuts, menus
    gui.WithHTTP(),
)
view.Execute()

host.SetContent(container.NewBorder(
    widget.NewLabel("Native header"),
    nil, nil, nil,
    view,
))
host.ShowAndRun()
```

Without `WithHostWindow`, window-level script functions return clear errors
rather than panicking. `NewCanvasObject` never replaces the host window’s
content.

### Headless context

```go
ctx := core.NewContext(
    core.WithHTTP(),
    db.WithSQL(), // import "github.com/uidbz/fynerisor/core/db"
    core.WithOS(),
)

result, err := ctx.Eval(`
    let data = http.get("https://httpbin.org/get").json()
    print(data)
`)
```

`ctx.CompileScript(script)` checks syntax and requirements without running.
`LoadScriptFrom` resolves relative imports. For safe parallelism, use
`core.EvalBatch` (compile once, one VM per input); see
[CONCURRENCY.md](CONCURRENCY.md#headless-parallelism-coreevalbatch).

### Hosting a scene3 page

The full recipe is [SCENE3.md](SCENE3.md) and
[examples/46-scene3-page](../examples/46-scene3-page). The short version:

```go
page, _, err := scene3.Open(doc, script, scene3.Config{
    StateText:    `{count: int}`,
    InitialState: map[string]any{"count": int64(0)},
    Status:       setStatus,
}, attach, mount)
```

`attach` connects host events; `mount` puts `page.View()` on screen. `Open`
compiles before mounting and runs `init` on its own goroutine.

### Custom globals

```go
fw := gui.NewApp("My App",
    gui.WithGlobal("api", map[string]any{
        "fetchUser": func(id int) string {
            return fmt.Sprintf("User %d", id)
        },
    }),
)
```

Use `gui.WithRisorOptions(risor.WithEnv(...))` for opaque Risor VM options.
Functions that receive script callbacks should be `*object.Builtin` values; see
[CONCURRENCY.md](CONCURRENCY.md) and the
[agent reference](../skill/references/fynerisor-reference.md).

## CLI

```bash
fynerisor run     [flags] script.risor [args...]
fynerisor check           script.risor...
fynerisor analyze [--json] script.risor
fynerisor docs    [--json] [-o file]
fynerisor scene   [options] page.scene.json
fynerisor handlers [-write] [-json] page.scene.json
fynerisor                    script.risor [args...]   # alias for run
```

Useful `run` flags:

```bash
fynerisor run --core script.risor              # headless, no Fyne at all
fynerisor run --headless --gui script.risor    # GUI runtime on Fyne's test driver
fynerisor run --timeout 5s --max-steps 100000 script.risor
fynerisor run --title "My App" --width 1024 --height 768 script.risor
fynerisor run --watch script.risor             # reload on save
fynerisor run --globals data.json script.risor arg1 arg2
cat script.risor | fynerisor run -
```

`--core` runs through `core` with no Fyne dependency and wires the process’s
stdin/stdout/stderr to `io.stdin`/`io.stdout`/`io.stderr`. A script that uses
GUI globals or `require("@gui")` is refused under `--core`; use the GUI runtime
for it. `--headless` is the GUI runtime on Fyne’s test driver: useful for
testing scripts that build widgets without a display.

`check` prints `file:line:col: message` and exits 1 on errors. `analyze`
reports `require()`/`import()` sites without executing the script. `docs`
regenerates the API reference (CI fails on drift).

Exit codes: `0` success, `1` script error, `2` usage error.

## Scenes and the designer

A scene page is a `*.scene.json` document rendered by `scene/render`, plus an
optional sidecar script. The document can contain hotspots, layout containers,
forms, tables, logs, images, media, and declarative actions. A data-only scene
runs no code at all.

- [SCENES.md](SCENES.md) — document format, placement/scaling, components,
  actions, assets, stores, security.
- [SCENE3.md](SCENE3.md) — the Risor v3 page kernel (recommended for new pages).
- [HANDLERS.md](HANDLERS.md) — the `on_<node>_<event>` convention on both
  kernels.
- [DESIGNER.md](DESIGNER.md) — the WYSIWYG editor: gestures, inspector,
  outline, snapping, undo, saving, embedding.

```bash
fynerisor check page.scene.json
fynerisor scene page.scene.json
fynerisor handlers -write page.scene.json   # classic sidecar rewrite
fynerisor-designer page.scene.json
```

A browser host renders both page kinds through `browser.Config.LoadPage` and
`browser.Config.RenderScene`. Scene pages are recognized by URL suffix or by a
body whose `format` starts with `fynerisor.scene/`. Without a scene renderer, a
scene page reports an error instead of rendering.

## Concurrency

The short rules; the full model is [CONCURRENCY.md](CONCURRENCY.md).

- A Risor VM is single-threaded. Script code never runs on Fyne’s UI thread.
- Classic events are queued on the run’s VM goroutine. `go(fn)` queues `fn` on
  that same goroutine; it is **not** a parallel goroutine. The window stays
  responsive because the script never blocks the UI thread.
- Widget methods marshal their own UI work. `label.SetText(x)` is safe from the
  top level, a callback, or `go()`; no `window.Do` wrapper exists or is needed.
- Fyne getters (`List.Length`, `Table.Data`, …) run synchronously when the VM
  is free and return the last-known value when it is busy.
- Real parallelism belongs in Go: a host global or module does the work on its
  own goroutine and reports back through a callback/event.
- Scene3 runs are serialized per page; actions and handles marshal to the GUI
  thread. Host events re-enter through `Page.Dispatch`.

## Testing

```bash
go test ./...
go test -race ./...     # required for concurrency changes
```

Classic GUI tests use Fyne’s test driver:

```go
func TestMyWidget(t *testing.T) {
    a := test.NewApp()
    defer a.Quit()

    fw := gui.NewWindow(a.NewWindow("Test"))
    fw.LoadScript(`
        let label = widget.NewLabel("Test")
        window.SetContent(label)
    `)
    fw.Execute()

    // Wait for the main body to finish before reading widget state.
    if err := fw.Run(context.Background()); err != nil {
        t.Fatal(err)
    }
}
```

Use `Quiesce` (or `State()`/`Run(ctx)`) instead of sleeping where possible.
Widget state must be read after a happens-before edge with the VM goroutine.

Scene3 tests load the real document and program, call `Init`, then `Dispatch`
the entry points. `scene3.Page.Flush()` drains queued calls. See
[SCENE3.md](SCENE3.md#testing-a-page).

## Architecture

```text
cmd/fynerisor              CLI
cmd/fynerisor-designer     standalone designer
cmd/fynerisor-browser      reference browser
cmd/scene3-demo            reference scene3 host
core/                      headless Risor v2 runtime
gui/                       classic Risor v2 widget bindings
gui/scene/                 classic scene kernel (Risor v2)
gui/scene3/                scene3 kernel (Risor v3)
scene/                     document model, specs, validation, ops, stores
scene/render/              Fyne renderer (shared by both kernels + designer)
scene/builtin/             standard component specs
designer/                  WYSIWYG editor
modules/                   http, sql, os, io, json, csv, exec, tie, time, strings, filepath
browser/                   reusable browser UI
```

A classic script is executed by a per-run VM goroutine (`vmexec`). Widget
callbacks are queued as events; getters are synchronous with a last-known
fallback. A scene3 page compiles its program once and runs one bounded entry
point per event. Both use `guithread` to marshal Fyne access.

The document layer and the widget layer are intentionally separate: documents
are data (designer-editable, diffable, versionable), scripts are behaviour, and
the widget API is the substrate. See [DIRECTION.md](DIRECTION.md).

## Risor v2 syntax

These notes apply to **classic** scripts. Scene3 pages use the different v3
language; see [MIGRATION-V2-V3.md](MIGRATION-V2-V3.md).

- Variables: `let x = value`.
- Conditionals need parentheses: `if (x > 0) { ... }`; `else` must hug the
  closing brace: `} else {`.
- Arrow functions: `x => x * 2`, `(a, b) => a + b`.
- No C-style `for` loops. Use `.each()`, `.map()`, `.filter()`, `.reduce()`.
- Template strings: `` `Hello ${name}` ``, or `sprintf("Hello %s", name)`.
- `match` replaces `switch`; arms are single expressions and a default `_`
  arm is required.
- `import("file.risor")` returns a module namespace; `require([...])` checks
  version and module availability.

For v3 syntax rules (arrows, `match`, record blocks, `map<any>`), see
[MIGRATION-V2-V3.md](MIGRATION-V2-V3.md#v3-syntax-truths).

## Version requirements

Scripts can declare a minimum fynerisor/app version:

```risor
require("v0.2")          // at least v0.2.0
require("==v0.2.0")      // exactly v0.2.0
require("v1")            // major version
require(["v0.17", "@http", "@json"])
```

The version is the embedding application’s version when the host sets one
(`WithAppVersion`); otherwise it is the fynerisor library version. Version
mismatches fail before the script runs.

In Go:

```go
info := core.GetVersion()
fmt.Printf("fynerisor %s (Risor %s, Fyne %s)\n",
    info.Version, info.RisorCompat, info.FyneCompat)
```

## License

BSD 3-Clause License. See [LICENSE](../LICENSE).

Copyright (c) 2026, Johan Straarup (j@uid.bz).

## Contributing

Contributions are welcome. Please open an issue or a pull request on the
repository. For contributor/agent guidance, see [CLAUDE.md](../CLAUDE.md).
