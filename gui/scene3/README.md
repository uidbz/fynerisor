# gui/scene3 — Risor v3 scene pages (prototype)

`scene3` hosts fynerisor scene documents on Risor v3. It is the Track-2
prototype from the v3 migration plan; the v2 kernel (`gui/scene`) is unchanged
and remains the supported path.

The model is host-owned state plus data:

```go
page, initDone, err := scene3.Open(docJSON, script, scene3.Config{
    Version:      "3.0",
    StateText:    `map<any>`,          // the page's state record type
    InitialState: map[string]any{},
    Registry:     registry,
    Assets:       assets,
    Base:         "tie:/scenes/home",  // relative asset/navigate base
    Navigator:    nav,
    Opener:       opener,
    Status:       status,
    Decls:        hostDecls,           // host functions / opaque types
}, attach, mount)
```

`Open` compiles the page before mounting, wires the host emitters, mounts the
view, then runs the `init` entry point on its own goroutine. A host that
navigates from its GUI thread must not run `Init` inline; see the `Page.Init`
comment.

## Page program

Every event is one exported entry point. Nothing holds a script closure
between runs:

```risor
export const init = (doc: Doc, state: State): Outcome => ({
    state: {count: 1},
    actions: [{do: "set", node: "title", prop: "text", value: "ready"}]
});

export const on_go_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
    state: {count: state.count + 1},
    actions: [{do: "set", node: "count", prop: "text",
               value: "count " + string(state.count + 1)}]
});
```

The document's `on: {tapped: [{do: "call", handler: "on_go_tapped"}]}` routes
to the entry point. `Outcome` is `{state: State, actions: Action[]}`.

## Events

`EventTypeText` is a closed union tagged by `kind`:

- `tapped`, `doubleTapped`, `secondaryTapped` — `x`, `y`, `item`, `value`
- `hoverIn`, `hoverOut` — `x`, `y`
- `changed` — `value`
- `selected` — `index`, `item`
- `itemTapped`, `itemSelected` — `item`, `value`
- `submitted` — `value`
- `cancelled`
- `clicked`
- `cellTapped` — `row`, `col`, `column`, `cell`, `dataRow`
- `shortcut` — `key`
- `timer` — `name`
- `page`

Every field a variant declares is always present in the converted event.
Pointer positions arrive as `float`; tie component items arrive as
`item` (content hash) and `value` (display name).

## Actions

Handler-returned data actions: `navigate`, `back`, `show`, `hide`, `toggle`,
`set`, `append`, `rows`, `open`, `play`, `pause`, `select` and `status`.
`open`/`play` default to the event item (`ref` is optional; `to` is the legacy
fallback), and `navigate` resolves relative targets against `Config.Base`.
`append` and `rows` are v3-only streaming/table verbs.

## Handles

The imperative escape hatch is a pair of opaque handles:

- `node("id")` → `Node`
  - reads: `ID`, `type`, `name`, `prop`, `props`, `place`, `children`,
    `parent`, `visible`, `text`
  - writes: `set`, `append`, `show`, `hide`, `setName`, `setPlace`,
    `setRows`, `setCell`
  - dynamic listeners: `on(event, handler)`, `off(event)`
- `page()` → `Page`
  - `node`, `values`, `find`, `root`, `title`

`Node.on` registers a named entry point; the render view queues it through
`Page.Call`, so dynamic listeners never store a script closure. `off` removes
all listeners for that node/event.

## Script library

Pages get the `json` opt-in group of the Risor v3 library on by default:

- `json.stringify(x: any) => string` — the JSON text of a value, quoting
  handled. This is how a page builds a request body for `HostBase.fetch`;
  hand-rolling JSON by concatenation is a quoting footgun, not a language
  limit. A value that holds an opaque type (a `Node`, `Page` or a host
  record) fails at compile time, not at run time.
- `json.parse(s: string) => any !` — the value a JSON text describes; it
  throws on malformed text. Its fields are `any`, so reading them means
  narrowing; `HostBase.jsonPath`/`jsonRows` stay the shorter road for
  service answers.

The name `json` is then a namespace: a script that binds `const json = ...`
fails to compile ("json is a namespace and cannot be bound"). The other
opt-in groups (`time`, `math`, `base64`) are off; an embedding host turns
them on through `Config.Decls` with `risor3.Groups(...)`.

## Property bindings

A prop containing `${...}` is re-evaluated against the page state after every
run. `${count}` reads `state.count`; `${state.count}` also works. An exact
expression keeps its raw value for number/int/bool props; mixed templates are
stringified. Programs are compiled per expression and cached until the state
key set changes. A page with no `init` entry still resolves bindings on
`Init`. Note for embedding hosts: their document validator may reject a
`${...}` template where the component spec declares a bool or int prop, so
in practice bindings are for string props and typed props keep plain values
driven by `set` actions.

## Host declarations

`Config.Decls` extends the environment with `risor3.Function` and
`risor3.OpaqueType` values. `HostBase`/`HostMethods`/`HostDecl` provide the
generic file, csv/json, exec, fetch, chooser and confirm half of a host
record; hosts add domain methods and own the `Emit` sink.

`DocData` converts a `scene.Document` to the v3 `Doc` value. tie-browser uses
it for its `scene.parse`/`scene.encode`/`scene.new` host functions. The `Doc`
type is the data-only view scripts receive: event wiring (`on`) and
editor-only fields are host state, so encoding a Doc does not serialise them.

## Testing

```sh
go test ./gui/scene3
go test -race ./gui/scene3
```

The tests cover the counter/list/table pages, open ordering, compiled
binding programs, named listeners, static-check failures, coalescing,
poisoned runs and the v2-parity event/action/handle surface.
