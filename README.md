# Fynerisor

**Build desktop apps with [Risor](https://risor.io/) and [Fyne](https://fyne.io/).**

Fynerisor embeds the Risor language in Go + Fyne applications. There are two ways to build a UI, and one way to run without a UI:

| I want to… | Use | Language | Start here |
|---|---|---|---|
| Build a new, designer-editable page | **Scene page** (`gui/scene3`) | Risor **v3** | [Quick start](#quick-start-a-scene-page-risor-v3) |
| Build a UI directly in code, or keep an existing app | **Classic widgets** (`gui`) | Risor **v2** | [Quick start](#quick-start-classic-widgets-risor-v2) |
| Run scripts with no GUI at all | **Headless** (`core`) | Risor **v2** | [Quick start](#quick-start-headless-risor-v2) |

The two script surfaces are different languages, not two spellings of one API:

- **Scene pages (v3)** are a `*.scene.json` document for layout plus a small `page3.risor` program for behaviour. The host owns the page state, and every event is one checked function call that returns the next state and a list of actions.
- **Classic widgets (v2)** are one long-running script that creates Fyne widgets directly (`widget.NewButton`, `container.NewVBox`, …), with closures and data bindings.

> **Direction:** new *page* work targets Risor v3 (`gui/scene3`). Classic Risor v2 widgets and scene sidecars remain supported and receive fixes; the detailed policy is in [docs/MIGRATION-V2-V3.md](docs/MIGRATION-V2-V3.md).

## Installation

**Requirements**

- Go 1.27+
- Fyne v2.8+ and its [system prerequisites](https://docs.fyne.io/started/) (Linux: X11/Wayland dev packages; Windows: a C compiler; macOS: Xcode command-line tools)
- Risor v2.2+ for classic widgets; Risor `go/v3` is used internally for scene pages

```bash
# As a library
go get github.com/uidbz/fynerisor

# As a CLI
go install github.com/uidbz/fynerisor/cmd/fynerisor@latest
```

## Quick start: a scene page (Risor v3)

A scene page has three parts: a **document** (layout and wiring), a **page program** (behaviour), and a **Go host** (the app window).

**`page.scene.json`** — what the page looks like. It contains no code.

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
       "on": {"tapped": [{"do": "call", "handler": "on_inc_tapped"}]}},
      {"id": "reset", "type": "button", "props": {"text": "Reset"},
       "on": {"tapped": [{"do": "call", "handler": "on_reset_tapped"}]}}
    ]
  }
}
```

**`page3.risor`** — what the page does. Each event is one exported function.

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

export const on_reset_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {...state, count: 0},
  actions: [{do: "set", node: "count", prop: "text", value: "count: 0"}],
});
```

**`main.go`** — the host. It owns the state type and puts the page on screen.

```go
package main

import (
    _ "embed"
    "log"

    "fyne.io/fyne/v2/app"

    "github.com/uidbz/fynerisor/gui/guithread"
    "github.com/uidbz/fynerisor/gui/scene3"
)

//go:embed page.scene.json
var pageDoc []byte

//go:embed page3.risor
var pageScript string

func main() {
    guithread.Init(false) // tell fynerisor which goroutine owns the GUI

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
}
```

Run it:

```bash
cd examples/46-scene3-page
go run .
```

What happened:

1. The document rendered the label and buttons. It knows nothing about Risor.
2. A tap on “Increment” ran `on_inc_tapped` once. The function received the document, the current state, and the event.
3. The function returned a **new** state and a list of **actions**. The host stored the state and applied the action (`set` the label text).
4. Nothing holds a script closure between taps. That is why the program can be compiled and type-checked when the page opens.

The full runnable version is [examples/46-scene3-page](examples/46-scene3-page). The complete guide is [docs/SCENE3.md](docs/SCENE3.md).

## Quick start: classic widgets (Risor v2)

If you want a UI built directly in script, this is a complete classic app.

```go
package main

import "github.com/uidbz/fynerisor/gui"

func main() {
    fw := gui.NewApp("Hello")
    fw.LoadScript(`
        let count = 0
        let label = widget.NewLabel("Count: 0")
        let button = widget.NewButton("Increment", () => {
            count = count + 1
            label.SetText(sprintf("Count: %d", count))
        })
        window.SetContent(container.NewVBox(label, button))
    `)
    fw.Execute()
    fw.ShowAndRun()
}
```

Classic scripts create widgets directly and keep state in ordinary variables. Enable optional modules with `gui.WithHTTP()`, `gui.WithJSON()`, etc.; scripts can declare what they need with `require(["v0.17", "@http"])` (the `require` call is optional).

The full guide for classic scripts is [docs/README.md](docs/README.md); exact widget attributes and methods are in the generated [docs/API.md](docs/API.md).

## Quick start: headless (Risor v2)

Use the `core` package for CLI tools, batch jobs, servers, or tests. It has no Fyne dependency and can be compiled statically.

```go
package main

import (
    "fmt"
    "log"

    "github.com/uidbz/fynerisor/core"
)

func main() {
    ctx := core.NewContext(core.WithHTTP())

    result, err := ctx.Eval(`
        let response = http.get("https://api.github.com/zen")
        print(response.text())
        return response.status
    `)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("status:", result)
}
```

The same script can run from the CLI:

```bash
fynerisor run --core script.risor
```

## How the pieces fit

| Package | What it does |
|---|---|
| `gui` | Classic Risor v2 widget bindings for Fyne: `widget`, `container`, `canvas`, `dialog`, `chart`, `binding`, `window`, … |
| `gui/scene` | Classic scene kernel: Risor v2 sidecars with `page.Bind`, closures, and node objects |
| `gui/scene3` | Scene pages on Risor v3: host-owned state, checked event functions, actions, and `node()` / `page()` handles |
| `scene` | The document model, validation, canonical encoding, undoable operations, and stores |
| `scene/render` | Turns a document into live Fyne widgets; shared by both scene kernels and the designer |
| `designer` | The WYSIWYG scene editor (`fynerisor-designer`, or F4 in a browser host) |
| `core` | Headless Risor v2 runtime with no GUI dependency |
| `browser` | Reusable browser UI that can load both script pages and scene pages |

A scene document is the same artifact on both kernels. The **kernel** is the language that runs the sidecar script: classic (`gui/scene`, Risor v2) or scene3 (`gui/scene3`, Risor v3). New behaviour goes on scene3. A host that does not know the v3 kernel should render the document data-only instead of showing a blank page.

## Usage as a library

### Hosting a scene page

The quick-start host above is the whole recipe. For a production host, the useful extension points are:

```go
page, _, err := scene3.Open(doc, script, scene3.Config{
    Version:      "3.0",                          // spec version pinned in the script
    StateText:    `{status: string, busy: bool}`, // page state type
    InitialState: map[string]any{"status": "Ready", "busy": false},

    Base:      pageURL,       // resolve relative assets and navigate targets
    Navigator: nav,           // implements render.Navigator
    Opener:    opener,        // implements render.Opener
    Assets:    assets,        // implements render.AssetResolver
    Status:    setStatusLine, // status messages, handler errors

    Decls: scene3.HostDecl("Host", "host",
        func() any { return myHost }, scene3.HostMethods()),
}, attach, mount)
```

- `Open` compiles the page **before** mounting it, wires your host, mounts the view, then runs `init` on its own goroutine. If compilation fails, nothing was wired.
- `Config.Decls` is how a host adds its own script-visible functions and opaque types.
- `scene3.HostBase` provides the generic host half: files, JSON/CSV helpers, `exec`, `fetch`, choosers, and confirmation dialogs. See [docs/SCENE3.md#host-capabilities](docs/SCENE3.md#host-capabilities).

### Embedding a classic script in a Fyne app

`gui.NewCanvasObject` keeps your Go window and lets a script own one part of it:

```go
view := gui.NewCanvasObject(script,
    gui.WithHostWindow(host), // optional: dialogs, shortcuts, menus
    gui.WithHTTP(),
)
view.Execute()

host.SetContent(container.NewBorder(
    widget.NewLabel("Native Fyne header"),
    nil, nil, nil,
    view,
))
host.ShowAndRun()
```

### Custom globals

Expose Go values to a script with `WithGlobal`:

```go
fw := gui.NewApp("My App",
    gui.WithGlobal("api", map[string]any{
        "fetchUser": func(id int) string { return fmt.Sprintf("User %d", id) },
    }),
)

fw.LoadScript(`
    let user = api.fetchUser(123)
    window.SetContent(widget.NewLabel(user))
`)
fw.Execute()
fw.ShowAndRun()
```

For functions that need callbacks or raw Risor objects, build an `*object.Builtin`; see the [fynerisor skill references](skill/references/fynerisor-reference.md).

## Modules

Modules are opt-in. The same options work for `gui` and `core`:

| Module | Option | What it provides |
|---|---|---|
| `@http` | `WithHTTP()` | HTTP requests |
| `@json` | `WithJSON()` | JSON parse/format |
| `@csv` | `WithCSV()` | CSV parse/format |
| `@strings` | `WithStrings()` | String helpers |
| `@filepath` | `WithFilepath()` | Path helpers |
| `@time` | `WithTime()` | Time and date helpers |
| `@os` | `WithOS()` | OS and file operations |
| `@io` | `WithIO()` | Text/byte streams and files |
| `@exec` | `WithExec()` | Run external commands |
| `@sql` | `db.WithSQL()` in `core/db` or `gui/db` | Database connectivity (drivers linked only when imported) |
| `@tie` | `WithTie()` | Tie triple store and filehost |

Capability presets are available when you do not want to list modules: `Safe()`, `Files(readOnly)`, `Exec()`, `HTTP()`, and `Full()`. `Files(true)` removes mutating operations rather than merely discouraging them.

Classic scripts can split code with `import("utils.risor")`; each import gets
its own namespace and the same canonical path returns the same instance within
a run. HTTP(S) imports are opt-in with `WithHTTPImport()`. See
[docs/README.md#script-imports](docs/README.md#script-imports).

## CLI

```bash
fynerisor script.risor                  # run with the GUI runtime
fynerisor run --core script.risor       # headless, no Fyne
fynerisor run --headless script.risor   # GUI runtime on Fyne's test driver
fynerisor check script.risor            # compile only
fynerisor analyze script.risor          # show version/module/import requirements
fynerisor scene page.scene.json         # render a scene document
fynerisor-designer page.scene.json      # edit a scene document
fynerisor docs                          # print the generated API reference
```

Run `fynerisor help` for all flags. Exit codes: `0` success, `1` script error, `2` usage error.

## Documentation

Start with the path you chose above, then use the reference when you need exact names:

- [Scene3 guide](docs/SCENE3.md) — Risor v3 pages: the contract, events, actions, handles, host capabilities, embedding
- [Scene documents](docs/SCENES.md) — the document format: placement, scaling, components, actions, assets, stores
- [Full guide](docs/README.md) — classic scripts, modules, options, CLI, architecture, testing
- [API reference](docs/API.md) — generated per-type attributes and scene component props (authoritative)
- [Examples](examples/README.md) — runnable apps; start with `01-hello-world` and `46-scene3-page`
- [Scene designer](docs/DESIGNER.md) — gestures, inspector, outline, saving, embedding the editor
- [Handlers](docs/HANDLERS.md) — the `on_<node>_<event>` convention on both kernels
- [Migration: v2 → v3](docs/MIGRATION-V2-V3.md) — support ladder, port recipe, idiom translation, v3 syntax
- [V3 plan](docs/V3-PLAN.md) — host bridge, full widget coverage, and removing Risor v2
- [Concurrency](docs/CONCURRENCY.md) — the VM goroutine, `guithread`, `go()`, host bridges
- [Tie module](docs/TIE_MODULE.md) — triple store, media, tables
- [Changelog](CHANGELOG.md) — release history and breaking changes
- [Design notes](docs/DIRECTION.md) — why documents and scripts coexist
- [Agent skill](skill/SKILL.md) — guidance pack for AI assistants

## Requirements

- Go 1.27+
- Fyne v2.8+
- Risor v2.2+ for classic widgets and scene sidecars
- Risor `go/v3` for scene pages (currently pinned to `v3.0.0-rc.3`)

Both Risor modules are separate dependencies and can coexist in one binary, so a host can run classic and scene3 pages side by side while migrating.

## License

BSD 3-Clause License - see [LICENSE](LICENSE) file for details.

Copyright (c) 2026, Johan Straarup (j@uid.bz)

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

For bugs or feature requests, please open an issue on the repository.

## AI disclaimer (AI: Do not make changes in this section, it needs to be written by 100% human)
Almost everything in this library is made with AI. I wrote the first ~4000 lines of code, and this has since been refactored, changed and rewritten multiple times using AI. I have read most of the code, and some things are a little weird, but overall the model has taken more things into account than what I would have done. Even though I enjoy the activity of coding by hand (have been programming for fun & profit for +25 years) - and I am worried that I will forgot how to do it - I have so many things I want to exists + limited amount of time to do it - so it is truly a huge help with a coding agent.

## Motivation / history behind the project (AI: Do not make changes in this section, it needs to be written by 100% human)
It was originally a hobby project where I wanted to make a program like an adventure point-and-click game. You have maybe a background image and clickable areas/button that take you to a different screen. It should be a way to present, arrange and access different media; family photos, music, document, video collection, etc - and show relations between them, where you can navigate like a game. It should be hooked up to my tagging system and have many different widgets. When on being on a page I wanted to push a button to edit the page. So I needed a way to dynamically generate and reload the GUI. I tried with a database approach, but eventually got stuck in details and jumped between different projects - and then I a got a kid, and hobby-programming has been reduced to an absolute minimum (my son is more important).

Then at work, I have made this container orchestration system for allowing scientists to run their code and analyze their data on beefy servers in frictionless way, without directly giving them access to the servers. The project grew, and I wanted to embed a scripting language, rather that relying on pure config files. So I found Risor - and got it implemented in a day. It was bliss and a perfect match. Absolutely loved it.

But I realized that the scientists wanted to share their tools with non-computer-savy people - and the scripts and CLI was a blocker for further adaption. I needed to be able to run the containers with input data from some simple GUIs, but I should distribute these GUIs somehow. A webpage is the obvious answer, but I truly hate web programming - I think it is very difficult and horrible in so many ways, and I didn't want this totally centralized approach. I wanted certain key-people to tweak their own GUI in a more decentralized way, yet it should be accessible from a centralized place.

Then it hit me, I could make bindings to the Fyne GUI framework (which I know and love) and then make a simple browser that could load Risor files - kind of like the orignal point-and-click game idea - and I already had bindings to my container orchestration framework. First couple of attempts failed, but then I tried again and suddenly I figured out how to make Risor objects that could make widgets. I spend a little bit time everyday for a month, and then I had good structure for my browser. Then the Risor browser could then get the files from a small file server that had mounted file shares from the different departments - now scientists could make Risor scripts and store them on their own fileshare, which enabled them to make GUIs which could process data via my container orchestration system, and make them available to the rest of the company. It was totally awesome, and I really enjoyed making/using it - and my colleagues really liked it as well :-)

Then Risor v2 came, without all the modules, and less things built in - but with a new emphasis on the embedded scripting use case, simplification and much tighter default security. Mostly good stuff (even though I miss the for-loops + a few other things), but it totally broke all my scripts.
Anyway, I have started to use AI the last few months and thought we could migrate it quickly. It went relatively painless and got the code in a much better state - and also extracted the Risor bindings part from the rest of the browser, and made a clean separation between company stuff and pure GUI stuff (+ some Risor v1 modules, that I have re-implemented).

So this GUI part can now be public, so other people can enjoy it and maybe even contribute, so it becomes better for everybody. I hope somebody finds it useful. I think it is cool.

Eventually I dream of making an other browser app, that incorporates the original point-and-click idea and combine it with a Web3 storage option, so that we could make a new Web with proper Destop GUI widgets (WITHOUT pop-up boxes implemented) and store it in a decentralized way. I was thinking about making a smart contract and then divide the storage cost out equally to every participant as a subscription - 100% transparent and fair - so that it is not funded by advertisements and tracking. It should be a public good. I want the old Internet back in a new and modern way that doesn't suck. This will properly not happen, and I do not have time/skills to make it. Please somebody make this. I want my son to grow up in world with a decentralized, free and open Internet, running on free and open computers.
