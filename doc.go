// Package fynerisor provides Risor language bindings for the Fyne GUI framework.
//
// Fynerisor enables building cross-platform desktop applications using Risor
// scripts with full access to Fyne's widget and container system. Create
// interactive GUIs with buttons, forms, tables, charts, and more through simple
// factory functions.
//
// Scene pages run on one of two kernels, both rendering the same
// fynerisor.scene/1 document through scene/render: the classic kernel
// (gui/scene, Risor v2 sidecars using page.Bind, closures and node objects)
// and the scene3 kernel (gui/scene3, Risor v3, where the host owns a state
// record and every event is one bounded, statically checked run returning
// {state, actions}). Risor v3 is the direction for new page work; the classic
// kernel is supported and in maintenance. See docs/SCENE3.md and
// docs/MIGRATION-V2-V3.md.
//
// # Package Structure
//
// Fynerisor is split into two packages:
//
//   - core: Headless Risor execution with no GUI dependencies (enables static compilation)
//   - gui: Full GUI capabilities with Fyne (requires dynamic linking for OpenGL/X11)
//   - scene: Headless scene-document model, component specs, validation, ops and stores
//   - scene/render: the Fyne runtime that renders scenes
//   - gui/scene: the classic scene kernel (Risor v2 sidecar bindings)
//   - gui/scene3: the scene3 kernel (Risor v3 page contract, HostBase, Open)
//   - designer: the WYSIWYG scene editor
//
// Always import the specific package you need: core for headless, gui for
// desktop applications, scene/designer for declarative pages and their editor.
//
// # Version
//
// Current Version: 0.17.0
// Risor Compatibility: v2.2+ for classic scripts (arrow functions required);
// go/v3 (currently v3.0.0-rc.3) for scene3 pages. The two are separate
// modules and coexist in one binary.
// Fyne Compatibility: v2.8+
//
// # API Reference
//
// The script-visible attribute surface of every wrapper type is generated
// from the compiled registries into docs/API.md (issue #47):
//
//	fynerisor docs --markdown -o docs/API.md    // or: go generate .
//
// CI regenerates and diffs that file, so it cannot drift from the code.
// The hand-written docs teach concepts and patterns; on signatures and
// attribute names, docs/API.md is authoritative.
//
// # Features
//
//   - 48+ widget bindings (100% coverage - all priority levels complete)
//   - Keyboard shortcuts (window.AddShortcut, MenuItem.Shortcut display)
//   - Data binding system (String, Bool, Int, Float)
//   - Dialog support (file, confirm, color, form, custom)
//   - Module-scoped imports with namespace isolation
//   - SQL module for MySQL, PostgreSQL, SQLite, SQL Server
//   - HTTP module for REST API calls
//   - Layout containers (VBox, HBox, Border, Split, Scroll, Grid, Stack, etc.)
//   - Canvas objects and charts (bar, line, scatter, histogram, box plot)
//   - Reusable browser package for loading Risor scripts from URLs (see browser/)
//   - Thread-safe callback handling
//   - Widget visibility control (Hide/Show methods)
//   - Constants global for Fyne enums
//
// # Quick Start
//
// Create a simple GUI application:
//
//	package main
//
//	import "github.com/uidbz/fynerisor/gui"
//
//	func main() {
//	    fw := gui.NewApp("Hello", gui.WithHTTP())
//
//	    script := `
//	        require(["v0.17", "@gui", "@http"])
//
//	        let btn = widget.NewButton("Click Me", () => {
//	            window.SetStatus("Button clicked!")
//	        })
//	        btn.Importance = constants.ImportanceHigh
//
//	        window.SetContent(btn)
//	    `
//
//	    fw.LoadScript(script)
//	    fw.Execute()
//	    fw.ShowAndRun()
//	}
//
// # Embedding in a Fyne App
//
// NewCanvasObject hosts a script as a regular fyne.CanvasObject, so an existing
// Fyne application can use Risor for one part of its UI without giving up
// ownership of the window:
//
//	view := gui.NewCanvasObject(script, gui.WithHostWindow(host))
//	view.Execute()
//	host.SetContent(container.NewBorder(header, nil, nil, nil, view))
//
// window.SetContent in the script renders inside view. WithHostWindow enables
// dialogs, shortcuts, menus and window.Close; without it those
// functions return script errors.
//
// # Headless Mode
//
// Use the core package for headless execution without GUI dependencies.
// This enables static compilation and is useful for CLI tools, batch processing,
// or server-side scripting:
//
//	package main
//
//	import "github.com/uidbz/fynerisor/core"
//
//	func main() {
//	    ctx := core.NewContext(
//	        core.WithHTTP(),
//	        db.WithSQL(), // opt-in: import "github.com/uidbz/fynerisor/core/db"
//	    )
//
//	    script := `
//	        require(["v0.17", "@http", "@sql"])
//	        let response = http.get("https://api.example.com/data")
//	        print(response.json())
//	    `
//
//	    result, err := ctx.Eval(script)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    fmt.Println(result)
//	}
//
// The core package excludes all GUI code, allowing your binary to be statically linked
// without OpenGL, X11, or other GUI dependencies.
//
// # Browser Package
//
// The browser package provides a reusable, browser-style UI for applications that
// load Risor scripts from HTTP(S) or file:// URLs. It handles navigation (address
// bar, back/forward/refresh/home), history, source view, and pluggable menu and
// authentication providers. Scripts loaded in the browser can navigate
// programmatically and read URL query parameters via a "browser" global:
//
//	browser.Open("https://example.com/page")  // Navigate to a URL
//	browser.GetURL()                           // Current URL
//	browser.params["myarg"]                    // Query parameter value
//
// See cmd/fynerisor-browser for a complete reference implementation, which can
// also be packaged as an Android app with "fyne package -os android".
//
// # Requirements
//
// Scripts can declare version and module requirements:
//
//	require(["v0.17", "@sql", "@http"]) // Multiple requirements
//	require("v0.17.0")                  // Minimum version
//	require("@sql")                     // Module must be enabled
//
// # Global Objects
//
// Risor scripts have access to the following global objects:
//
//   - window: Main window control (SetContent, SetStatus, AddShortcut, etc.)
//   - widget: Factory for all widgets
//   - container: Factory for layouts
//   - canvas: Factory for canvas objects
//   - chart: Factory for charts
//   - dialog: Dialog functions (file, confirm, color, etc.)
//   - binding: Data binding for reactive UIs
//   - constants: Fyne constants (button importance, etc.)
//   - fyne: Fyne utilities (NewMenu, NewMainMenu, etc.)
//   - app: Application metadata (app.name, app.version)
//   - print: Output function
//   - require: Version and module validation
//   - import: Module imports with namespace isolation
//
// # Options
//
// Enable additional modules using options:
//
//	fw := gui.NewApp("My App",
//	    gui.WithHTTP(),           // HTTP client
//	    guidb.WithSQL(),          // Database connectivity (import ".../gui/db")
//	    gui.WithTie(),            // Tie triple store database
//	    gui.WithOS(),             // OS utilities
//	    gui.WithIO(),             // File I/O (cp, etc.)
//	    gui.WithExec(),           // Execute commands
//	    gui.WithStrings(),        // String manipulation
//	    gui.WithFilepath(),       // Path utilities
//	    gui.WithTime(),           // Time operations
//	    gui.WithJSON(),           // JSON encoding/decoding
//	    gui.WithCSV(),            // CSV encoding/decoding
//	    gui.WithHTTPImport(),     // Import modules from URLs
//	    gui.WithGlobal("myapi", apiObject),  // Custom named global
//	    gui.WithStatusCallback(func(status string) {
//	        log.Println("Status:", status)
//	    }),
//	    gui.WithAppName("myapp"),
//	)
//
// # Risor v2 Syntax
//
// Fynerisor requires Risor v2 with arrow function syntax:
//
//	// Correct
//	let onClick = () => { print("clicked") }
//	let process = (x) => x * 2
//
//	// Wrong - func keyword not supported
//	func onClick() { print("clicked") }
//
// No for/while loops - use functional methods:
//
//	// Correct
//	let doubled = [1, 2, 3].map(x => x * 2)
//	list.each(item => print(item))
//
//	// Wrong - no loop keywords
//	for i in list { }
//	while (condition) { }
//
// # Thread Safety
//
// A Risor VM is single-threaded. Script code and widget callbacks run on the
// run's VM goroutine; widget methods marshal their own work to Fyne's UI
// thread, and Fyne getters use a synchronous call with a last-known fallback.
// Never enter the VM from a goroutine of your own; host work reports back
// through a callback/event. go(fn) queues fn on the same VM goroutine and is
// not parallel execution.
//
// See docs/CONCURRENCY.md for the full model.
//
// # SQL Module
//
// The SQL module supports MySQL, PostgreSQL, SQLite, and SQL Server.
// For headless core contexts it is opt-in via the core/db subpackage
// (db.WithSQL()), so binaries that do not use databases do not link the
// database drivers. GUI contexts use db.WithSQL() from the gui/db subpackage:
//
//	let conn = sql.connect("sqlite3::memory:")
//	conn.exec("CREATE TABLE users (id INT, name TEXT)")
//	conn.exec("INSERT INTO users VALUES (?, ?)", 1, "Alice")
//
//	// Query returns streaming iterator with .map() and .each()
//	let names = conn.query("SELECT * FROM users").map(row => row["name"])
//
//	// Or use .each() for side effects
//	conn.query("SELECT * FROM users").each(row => print(row["name"]))
//
//	// Or .collect() to load all into memory first
//	let rows = conn.query("SELECT * FROM users").collect()
//
//	conn.close()
//
// # HTTP Module
//
// Make HTTP requests from Risor scripts:
//
//	let response = http.get("https://api.example.com/data")
//	let data = response.json()  // parse JSON response
//	print(data["items"])
//
// # Examples
//
// See the examples/ directory for 21 complete working examples:
//
//   - 01-hello-world: Simple label display
//   - 02-button-callback: Interactive button with state
//   - 03-form-input: Form with validation
//   - 04-table-display: Paginated table
//   - 05-progress-widgets: Progress bars and sliders
//   - 11-list: Virtualized scrolling list
//   - 12-tree: Hierarchical tree widget
//   - 13-http-fetch: HTTP requests and JSON
//   - 14-module-imports: Module-scoped imports with namespaces
//   - 15-sql-test: Database connectivity
//   - 17-gridwrap: Grid layout
//   - 18-textgrid: Code display
//   - 19-richtext: Markdown formatting
//   - 20-button-importance: Button styling
//   - 21-form-validation: Entry validation
//   - 25-data-binding: Reactive UI with data binding
//   - 27-app-versioning: Application version checking
//   - 28-custom-struct: Expose custom Go types
//   - 30-dialogs: File, confirm, color picker dialogs
//   - 32-table-widgets: Widget mode for table cells
//   - 33-image-gallery: Images in table cells
//   - 34-keyboard-shortcuts: Global shortcuts and menu integration
//
// # CLI Tool
//
// The fynerisor command-line tool runs Risor GUI scripts:
//
//	fynerisor app.risor
//	fynerisor --watch app.risor              # auto-reload on changes
//	fynerisor --width 1024 --height 768 app.risor
//	fynerisor --headless app.risor           # for testing
//	fynerisor --globals data.json app.risor  # custom globals
//
// # Custom Globals
//
// Inject custom data or functions into scripts:
//
//	import (
//	    "github.com/deepnoodle-ai/risor/v2"
//	    "github.com/uidbz/fynerisor/gui"
//	)
//
//	customData := risor.WithEnv(map[string]any{
//	    "api": myAPIObject,
//	    "config": configData,
//	})
//
//	fw := gui.NewApp("My App",
//	    gui.WithRisorOptions(customData),
//	)
//
// Scripts can then access: api.someMethod() and config.someProperty
package fynerisor

//go:generate go run ./cmd/fynerisor docs -o docs/API.md
