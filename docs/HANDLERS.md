# Scene handlers

A scene page can stay declarative. When it needs behaviour, one small naming
convention connects a document event to a function:

- one function per node event, named `on_<node>_<event>`;
- the document points at it with a normal `call` action;
- the function name is the contract between the document and the script.

```json
"on": {
  "tapped": [{"do": "call", "handler": "on_submit_btn_tapped"}]
}
```

Node IDs use lowercase letters, digits, and dashes. A dash becomes `_` in the
handler name, and camelCase event names become snake_case:

| Node | Event | Handler |
|---|---|---|
| `submit-btn` | `tapped` | `on_submit_btn_tapped` |
| `name-entry` | `changed` | `on_name_entry_changed` |
| `table` | `cellTapped` | `on_table_cell_tapped` |

The naming convention is shared by both kernels; the function shape is not.

## scene3 (recommended for new pages)

On the v3 kernel, a handler is an **exported constant entry point**:

```risor
export const on_inc_tapped = (doc: Doc, state: State, ev: Event): Outcome => ({
  state: {...state, count: state.count + 1},
  actions: [
    {do: "set", node: "count", prop: "text", value: string(state.count + 1)},
  ],
});
```

- There is no `page.Bind`. The document’s `call` action names the function.
- There is no `page.BindValues` / `page.RefreshBindings`. `${name}` properties
  read the page **state** record; the next state returned by the handler is the
  update.
- The function receives `(doc, state, ev)` and returns `{state, actions}`.
  Nothing is captured between runs.
- The handler name must match the document’s `handler` string exactly.

The designer’s “+ handler” creates the call action and asks the host to open
the handler (`designer.Options.EditHandler`). The handler-rewrite tooling below
targets classic sidecars; a v3 page only needs the names to agree.

See [SCENE3.md](SCENE3.md) for the full page contract.

## Classic (Risor v2)

On the classic kernel, handlers are ordinary `let` functions listed in a
`page.Bind({...})` section:

```risor
require(["v0.17", "@gui", "@scene"])

let count = 0

let on_inc_tapped = (evt) => {
    count = count + 1
}

page.Bind({
    on_inc_tapped,
})
```

A handler name must be a Risor identifier to be declared as a `let` and used as
a shorthand binding. Validation warns about other names (`my-handler`); they
work only with a quoted key, `page.Bind({"my-handler": fn})`, and the rewrite
tool leaves them alone.

Different node/event pairs can map to the same name (`table-cell`/`tapped` and
`table`/`cellTapped`, or `a-b` and `a--b`). When the rewrite or the designer
generates a name that another node event already uses, it adds a suffix
(`on_table_cell_tapped_2`) and reports a warning.

### Bindings (classic)

Classic handlers change state; bindings show it without a `SetText` call in
every handler:

```risor
let count = 0

let on_inc_tapped = (evt) => {
    count = count + 1
}

page.Bind({
    on_inc_tapped,
})

page.BindValues(() => ({
    count,
}))
```

In the document:

```json
"props": {"text": "${count}"}
```

`page.BindValues` takes a closure returning a map. The page re-evaluates it
after every `page.Bind` handler and `node.On` listener, and updates every
property containing `${name}`.

- `${name}` can be an expression over the map fields and Risor’s builtins,
  such as `${count + 1}` or `${len(items)}`.
- A property that is exactly one placeholder receives the raw value for
  number/bool props; every other property receives its string form.
- Code that changes state outside a handler (a timer, for example) calls
  `page.RefreshBindings()`.
- Until `page.BindValues` runs, the raw `${...}` text shows. Expression errors
  are reported like handler errors.

Keep binding expressions pure: read values, no side effects. That is the subset
that moves cleanly to v3, where the state record replaces the values map.

### Converting an existing classic page

Older pages often put handlers inline:

```risor
page.Bind({
    hello: (evt) => {
        page.Node("title").SetText("Hello")
    }
})
```

Run the rewrite pass:

```sh
fynerisor handlers page.scene.json            # show the result
fynerisor handlers -write page.scene.json     # write script and document
```

`-json` prints the report (created, converted, bound, warnings) as JSON.

It will:

- give every `{"do":"call"}` action a handler name if it has none;
- move inline `page.Bind` functions to standalone `let` declarations directly
  above their `page.Bind` call, leaving a shorthand entry (`hello,`) in place;
- create a stub for a handler that is neither declared nor bound;
- add names that are not bound yet to the first `page.Bind({...})` map, or
  append a new `page.Bind` section when there is none.

The rewrite edits the script in place. Each `page.Bind` call stays where it is,
comments and formatting are kept, and a script that needs no change is not
rewritten. A lifted function keeps its body; only its indentation changes
(multi-line strings excepted). It leaves these alone and reports a warning
where it matters:

- an inline function whose name is already declared (a `let`, `const`,
  `function`, or an earlier lifted handler) stays inline;
- keys that are not identifiers (`"a-b"`, template keys) and spreads;
- `page.Bind` calls inside a function or block, and calls whose argument is not
  a map literal;
- a script that does not parse: the document still gets its handler names and
  the script is unchanged, so a half-written handler never blocks a save.

Files are replaced atomically and keep their mode; CRLF files stay CRLF.

The CLI designer and the reference browser host run the same pass on save
through `designer.Options.BeforeSave` and `scene/handlers.ApplySidecar`. Local
sidecars are rewritten next to the document; remote sidecars are left to the
host, but empty handler names are still filled in. The designer records those
name changes as an undoable edit.

## Why this shape

- The handler is easy to find by name: node and event are in the name.
- The document is the wiring table; the script has no hidden registrations.
- The designer can create/open a handler without parsing arbitrary inline code.
- A classic handler file reads top to bottom: state, handlers, bindings.
- On v3, the same naming convention survives the migration; only the function
  body changes from “mutate a closure” to “return the next state and actions”.
