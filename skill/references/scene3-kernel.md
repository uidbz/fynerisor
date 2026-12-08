# scene3: the Risor v3 page kernel (operational guidance)

Guidance only — the authoritative v3 surface is `gui/scene3/README.md`, the
guide is `docs/SCENE3.md`, and the port recipe plus idiom table is
`docs/MIGRATION-V2-V3.md`. Do not invent v3 API names: when unsure, read
`gui/scene3/README.md`.

## Decide the kernel before writing anything

| | classic (`gui/scene`) | scene3 (`gui/scene3`) |
|---|---|---|
| language | Risor v2 | Risor v3 (`risor/go/v3`) |
| state | closures in one long-running script | a state record **owned by the host** |
| wiring | `page.Bind({on_x_tapped})` | document `call` actions → `export const on_x_tapped` |
| page access | `page.Node(id)` widget wrapper | `{state, actions}` + `node()`/`page()` handles |
| outside world | `http`, `io`, `go()`, modules | `host()` record, answers as events |

Never mix them in one page. Never answer a v3 question with v2 idioms (or the
reverse). New page work targets v3; classic is supported and in maintenance.

## The v3 page shape

```risor
export const init = (doc: Doc, state: State): Outcome =>
  ({state: {count: 0, status: "ready"},
    actions: [{do: "status", text: state.status}]});

export const on_go_tapped = (doc: Doc, state: State, ev: Event): Outcome =>
  ({state: {...state, count: state.count + 1},
    actions: [{do: "set", node: "count", prop: "text",
               value: string(state.count + 1)}]});
```

- One exported entry point per event handler; the document routes with
  `{"do": "call", "handler": "on_go_tapped"}`.
- The handler returns `{state: <new state>, actions: [...]}`; it mutates
  nothing. Shared state is the record, not a captured variable.
- The whole program is compiled once, at page open, against declared types —
  type errors surface with positions, before anything runs.
- Async host work answers as a synthetic event; declare its shape locally and
  `match` on its `id`:

  ```risor
  type JobEv = {kind: "job", id: string, ok: bool, code: int, out: string,
    result: string};
  export const onJob = (doc: Doc, state: State, ev: JobEv): Outcome =>
    match ev.id { "submit" => ..., _ => {state: state, actions: []} };
  ```

Actions are data: `navigate back show hide toggle set append rows open play
pause select status`. Handles are the escape hatch: `node("id")` (reads, `set
append show hide setName setPlace setRows setCell`, `on/off` with a **named**
entry point) and `page()` (`node values find root title`). `${expr}` prop
bindings re-evaluate against the state after every run.

## v3 syntax rules (all of these were paid for in lost hours)

- No `function` keyword, no `switch`, no loops: arrows, `map`/`filter`/`find`,
  and `match`.
- `const` lines end with `;` (including top-level strings); the **final
  expression of a block has no `;`**.
- Strictly use-after-declare at top level: helpers before entry points.
- A record literal in block-final or match-arm-final position must be
  parenthesised: `({...state, actions: []})`.
- `match` arms are comma-separated (block arms too: `},`), default arm is
  `_ =>`, a final `match` in a block carries no `;`.
- No early `return`: nest `match bool { true => ..., false => ... }`.
- Host calls inside a block are `const`-bound: `const req = host().fetch(...)`.
- Map type text is `map<V>`; `map<string,string>` is a parse error. Document
  `state` type text cannot reference script `type` lines. No generics.
- Node ids: lowercase letters, digits, dashes only (camelCase fails document
  validation).
- The `json` group is on: build request bodies with `json.stringify(record)`,
  never by concatenation. Binding the name `json` is a compile error, and so is
  stringifying a value that holds an opaque type.

## Traps seen in production ports

1. **`${...}` on typed props.** Property bindings are string-prop sugar; a host's
   document validator rejects a template where bool/int is declared. Put the
   plain value in the document and drive it with a `set` action.
2. **Request-body wrappers disappearing.** Encode a record; have the test's fake
   backend *decode* the body (a substring check hides a missing
   `{"parameters": {...}}` wrapper).
3. **Declared widths are minimums.** Forms and tables stretch to the pane; old
   fixed widths make content fight a split divider.
4. **A bare `log` has no frame** — inside a split pane it reads as empty; wrap it
   in a `card`.
5. **`init` failures are quiet by design** (document first, status line for the
   failure). A test that only checks "the page opened" proves nothing: wait for
   the init answer.
6. **Per-run limits.** The default envelope is 100k steps / 250 ms; handlers
   doing real data work need a deliberate larger deadline.
7. **Kernel tests skip the host's document validator.** Open the page in the
   host at least once.

## Testing a v3 page

Compile+init against the real files; repoint the endpoints in `meta.initial` at a
local fake; fill the live form widgets; dispatch the real submit so the body
travels through the bridge's HTTP client and the fake decodes it.
`go test ./gui/scene3/`, `go run ./cmd/scene3-demo`, `go run ./cmd/scene3-docs`.
