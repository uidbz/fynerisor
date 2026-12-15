# Claude Code Guide for Fynerisor

This file provides context and guidelines for AI assistants working on fynerisor.

## Project Overview

Fynerisor provides Risor v2 language bindings for the Fyne GUI framework, enabling cross-platform desktop applications written in Risor scripts.

**Current Version:** 0.20.11
**Language:** Go 1.27+  
**Dependencies:** Fyne v2.8+, Risor v2.x

## Architecture

### Package Structure

```
fynerisor/
├── core/           # Headless Risor execution (no GUI deps)
├── gui/            # GUI functionality with Fyne
│   ├── widget/     # Widget wrappers
│   ├── container/  # Container wrappers
│   ├── canvas/     # Canvas object wrappers
│   ├── chart/      # Chart wrappers
│   ├── binding/    # Data binding wrappers
│   └── dialog/     # Dialog wrappers
├── scene/          # Scene document model, specs, validation, ops/stores (no Fyne)
│   ├── builtin/    # Standard component specs (pure data)
│   └── render/     # Fyne runtime: Registry, View, FreeLayout, actions
│       └── builtin/ # Fyne component factories
├── designer/       # WYSIWYG scene editor (overlay, inspector, outline, palette)
├── gui/scene/      # Classic scene kernel: opt-in Risor v2 binding for scenes (like gui/db)
├── gui/scene3/     # scene3 kernel: Risor v3 pages (checked {state, actions} runs, HostBase)
├── modules/        # Optional Risor modules (http, sql, os, etc.)
├── cmd/fynerisor/  # CLI tool
├── cmd/fynerisor-designer/
├── cmd/scene3-demo/  # reference host for the scene3 kernel
├── cmd/scene3-docs/  # dumps the surface the v3 checker exposes
├── examples/       # Example applications
└── docs/           # Documentation
```

### Critical Architectural Rules

1. **core package MUST have zero GUI dependencies**
   - Enables static compilation
   - Used for headless scripts, CLI tools, servers
   - Only imports: risor, standard library

2. **Shared functionality goes in core, not gui**
   - Version management → core/version.go
   - Script analysis → core/analyze.go
   - Module types → core/module.go
   - gui package imports from core when needed

3. **No import cycles between core and gui**
   - core never imports gui
   - gui can import core for shared types/functions

## Conventions

### Naming

- **Options:** `WithFeature()` for enabling features
  - `WithGlobal(name, value)` - Named globals (forwarded to modules)
  - `WithRisorOptions(opts...)` - Opaque Risor VM config (not forwarded)
- **Factory functions:** `New*()` (e.g., `NewWindow`, `NewApp`)
- **Wrapper types:** Match Fyne names (e.g., `Button`, `Label`, `MenuItem`)

### File Organization

- **options.go** - Option types and With* functions
- **widget/*.go** - One file per widget wrapper
- **module.go** - ImportedModule type for import system
- **import.go** - import() builtin implementation
- **require.go** - require() builtin implementation

## Common Tasks

### Adding a New Widget

1. Create `gui/widget/widgetname.go`
2. Implement wrapper struct with `object.Object` interface:
   ```go
   type WidgetName struct {
       instance *widget.WidgetName
       w        *Window  // Only if callbacks needed
   }
   ```
3. Implement required methods:
   - `Type()`, `Inspect()`, `Interface()`, `IsTruthy()`, `Cost()`
   - `GetAttr()`, `SetAttr()`, `Attrs()`
   - `Equals()`, `RunOperation()`, `MarshalJSON()`
4. Add factory function in `gui/widget.go`:
   ```go
   case "NewWidgetName":
       return object.NewBuiltin("widget.NewWidgetName", NewWidgetName(obj.w)), true
   ```
5. Add to `Attrs()` list
6. Create example in `examples/XX-widgetname/`
7. Test manually

### Adding a Module Option

1. Add to both `core/options.go` and `gui/options.go`:
   ```go
   func WithModuleName() Option {
       return moduleOption{
           fn: func(env map[string]any, userGlobals *[]risor.Option, modules map[string]bool) {
               env["modulename"] = modulename.Module()
               modules["modulename"] = true
           },
       }
   }
   ```
2. Import the module package at the top
3. Update documentation in comments
4. Add to examples where relevant

### Updating Version

The single source of truth for code is `core.Version` in `core/version.go`.
Both CLIs (`cmd/fynerisor`, `cmd/fynerisor-browser`) read it via `core.Version`,
so they never need a manual bump. Only these files carry a hardcoded copy:

1. Update `core/version.go` - `const Version = "X.Y.Z"` (authoritative)
2. Update the version strings in the docs (they cannot reference Go code):
   - `doc.go` - `Current Version:` comment
   - `llms.txt` - `Version:` line
   - `docs/README.md` - `**Current Version**:` line
   - `CLAUDE.md` - `**Current Version:**` line (top of this file)
3. Do **not** bump `cmd/fynerisor-browser/FyneApp.toml` as part of a release. It is
   not release metadata: it bakes the `HomeURL` custom metadata that mobile builds
   need (no command line there) and carries the APK name/ID/icon. Its `Version`
   only matters when that app is actually packaged - set it then, with
   `fyne package` or by editing the file for the build. The two other copies this
   ritual used to list (`cmd/fynerisor`, `cmd/fynerisor-designer`) were deleted:
   nothing read them, and they drifted two minor releases behind.
4. Update `CHANGELOG.md` - Add release notes under new version heading
5. Update examples that use `require()` if major/minor version changed

### Creating an Example

1. Create directory: `examples/NN-example-name/`
2. Create files:
   - `main.go` - Go code to load and run script
   - `main.risor` or `script.risor` - Risor script
   - `README.md` - What it demonstrates, how to run
3. Keep examples simple and focused on one concept
4. Use `require(["v0.6"])` at the top of scripts
5. Add to `examples/README.md` list

## Threading and Concurrency

**CRITICAL:** Read `docs/CONCURRENCY.md` before touching widget callbacks.

### Rules

1. **All Fyne GUI operations must run on UI thread**
   - Use `guithread.Do(func() { ... })` for UI updates from builtins
   - Use `guithread.DoAndWaitContext(ctx, ...)` for reads that return a value

2. **Risor VM is single-threaded per run (`gui/vmexec`)**
   - Script code runs only on the run's VM goroutine, never on the UI thread
   - Never call the `object.CallFunc` yourself and never start a goroutine
     that enters the VM — always go through `vmexec.NewCallback`

3. **Callback pattern for widgets:**
   ```go
   cb, err := vmexec.NewCallback(ctx, "widget.Thing.OnEvent", args[0])
   if err != nil {
       return nil, err
   }

   // Events (taps, changes, selections): async, ordered, recovered
   widget.OnEvent = func() { cb.Fire() }

   // Getters Fyne calls during layout: sync; ErrBusy -> last-known value
   cb.RefreshWhenBusy(func() { guithread.Do(widget.Refresh) })
   widget.Length = func() int {
       v, err := cb.Call()
       if err != nil {
           cb.Report(err) // silent for ErrBusy/ErrStopped
           return last
       }
       ...
   }
   ```

4. **Hosts use the typed lifecycle** (`State()`, `Run(ctx)`, `Start(ctx)`,
   `WithOnStateChange`), not the `"Ready!"`/`"ERROR: ..."` status text.

## Module Import System

### Architecture (v0.6+)

- **Module-scoped imports** with namespace isolation
- Each import creates an `ImportedModule` object
- Exported functions run in their own module VM
- Module cache prevents re-execution

### Key Files

- `core/module.go` - ImportedModule type (shared)
- `gui/import.go` - import() builtin for Window
- `core/import.go` - import() builtin for Context

### Important

- Modules receive the same `env` map as main script
- User globals from `WithRisorOptions()` are NOT forwarded (opaque)
- Named globals from `WithGlobal()` ARE forwarded (in env map)

## Testing

```bash
# Build all packages
go build ./...

# Run tests
go test ./...

# Race detector (what CI runs; required for any concurrency change)
go test -race ./...

# Run specific package tests
go test ./core
go test ./gui

# Run examples manually
cd examples/01-hello-world
go run main.go
```

## Risor v2 Patterns

### In Go Code

```go
// Invoke Risor closures: always go through vmexec (see docs/CONCURRENCY.md).
// Never call the object.GetCallFunc function directly.
cb, err := vmexec.NewCallback(ctx, "widget.Thing.OnEvent", args[0])
if err != nil {
    return nil, err
}
cb.Fire(arg)          // event: async, queued on the run's VM goroutine
cb.FireCoalesced(arg) // change-style event: latest value wins
result, err := cb.Call() // render getter: sync; ErrBusy -> keep last-known value

// Convert Go types to Risor objects
object.NewString("text")
object.NewInt(42)
object.NewFloat(3.14)
object.NewBool(true)
object.NewList([]object.Object{...})

// Convert Risor objects to Go types
str, err := object.AsString(obj)
num, err := object.AsInt(obj)
flt, err := object.AsFloat(obj)
bol, err := object.AsBool(obj)
```

### In Risor Scripts (Examples)

```javascript
// Use 'function' keyword at top/global scope
function processData(data) {
    return data.map(x => x * 2)
}

function handleClick() {
    print("Button clicked!")
}

// Use arrow functions for callbacks and inline functions
let button = widget.NewButton("Click", () => {
    print("Inline callback")
})

// Arrow functions in functional iteration
items.map(x => x * 2)
items.filter(x => x > 10)
items.each(x => print(x))

// Arrow functions assigned to variables
let onClick = () => { print("clicked") }
let transform = (x) => x * 2

// Module imports
let utils = import("utils.risor")
utils.myFunction()

// Requirements
require(["v0.6", "@http", "@sql"])
```

## Common Pitfalls

1. **Import cycles** - gui imports core (OK), core MUST NOT import gui
2. **MenuItem doesn't have Refresh()** - Just set properties, don't call Refresh
3. **Deprecated Fyne APIs** - Check Fyne deprecation warnings
4. **Module cache** - Imports are cached per run: same canonical path = same instance within one Execute; every Execute re-imports
5. **Thread safety** - Always go through `vmexec.NewCallback` (Fire/Call) for Risor callbacks
6. **WithGlobals vs WithGlobal** - Now called WithRisorOptions vs WithGlobal

## Git Workflow

```bash
# Build and test before committing
go build ./...
go test ./...

# Commit format
git commit -m "type: brief description

Detailed explanation if needed.

Co-Authored-By: Claude Opus 4.7 <noreply@anthropic.com>"

# Types: feat, fix, docs, refactor, test, chore
```

## Breaking Changes

When making breaking changes:
1. Document in commit message: `BREAKING CHANGE: ...`
2. Update CHANGELOG.md under Unreleased
3. Consider if major version bump is needed
4. Update all affected examples
5. Update documentation — route each fact to its owner (see Documentation Map)

## Documentation Map (one fact, one place)

Docs have drifted before by repeating themselves. When adding or changing
documentation, each kind of fact has exactly ONE owner:

| Kind of fact | Owner |
|---|---|
| Script-visible attribute lists (types, methods, args) | `docs/API.md` — **generated**, CI-pinned; change the Go `Define()`/Doc, then `go generate .` |
| Full tutorials, module functions, options, CLI | `docs/README.md` |
| Entry point + Go host embedding examples | `README.md` (keep short; link out, don't grow it back into a guide) |
| Threading model prose | `docs/CONCURRENCY.md` |
| Agent working guidance (syntax rules, gotchas, patterns) | `skill/` (SKILL.md + references/ — guidance only, points at docs/API.md, never duplicates API lists) |
| Version/breaking changes | `CHANGELOG.md` |
| Architecture doctrine (why documents + scripts coexist; the v2/v3 kernel axis) | `docs/DIRECTION.md` |
| Scene3 (Risor v3) page contract, events/actions/handles, host surface, embedding | `docs/SCENE3.md` (guide) + `gui/scene3/README.md` (package surface) |
| Risor v2 → v3 migration, support ladder, idiom translation, v3 syntax rules | `docs/MIGRATION-V2-V3.md` |
| V3-only endgame: host bridge, widget coverage, v2 removal plan | `docs/V3-PLAN.md` |
| Active cross-repo roadmap | `docs/CONVERGENCE.md` |
| LLM-reader index | `llms.txt` — links + one-liners only, no content dumps |
| Package docs for godoc | `doc.go` |

## Key Files to Know

- `CHANGELOG.md` - All version history (single source of truth)
- `doc.go` - Package documentation (godoc)
- `llms.txt` - LLM-reader index (links only; do not duplicate doc content into it)
- `docs/API.md` - Generated script API reference (CI-pinned; `go generate .`)
- `skill/` - The fynerisor agent skill (canonical home; installed via symlink)
- `docs/CONCURRENCY.md` - Threading guidelines
- `docs/SCENES.md` - Scene document format and runtime
- `docs/SCENE3.md` - The Risor v3 page kernel (guide); surface in `gui/scene3/README.md`
- `docs/MIGRATION-V2-V3.md` - Risor v2 → v3 ladder, port recipe, syntax rules
- `docs/V3-PLAN.md` - V3-only endgame: host bridge, all-widget coverage, v2 removal plan
- `docs/HANDLERS.md` - Scene handler convention (`fynerisor handlers`)
- `docs/DESIGNER.md` - Scene designer guide and architecture
- `docs/EXAMPLES.md` - Example descriptions
- `cmd/fynerisor/main.go` - CLI tool

## Resources

- Fyne docs: https://docs.fyne.io/
- Risor docs: https://risor.io/docs/
- This project: https://github.com/uidbz/fynerisor

## Questions?

If something is unclear:
1. Check existing code for patterns
2. Look at similar widgets/modules
3. For scene page work, settle the kernel first: classic (`gui/scene`, Risor v2,
   closures + `page.Bind`) or scene3 (`gui/scene3`, Risor v3, host-owned state +
   `{state, actions}`). Never mix the two in one page, and never apply v2 idioms
   to a v3 page. New page work targets v3: `docs/SCENE3.md`,
   `docs/MIGRATION-V2-V3.md`
4. Read docs/CONCURRENCY.md for threading
5. Check CHANGELOG.md for recent changes
6. Ask the user for clarification
