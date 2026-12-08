# 46 — Scene page on Risor v3

The smallest complete scene3 host. It shows the three pieces of a v3 page and
the state/action loop:

- `page.scene.json` — layout and event wiring; no code.
- `page3.risor` — one exported function per event. Each returns
  `{state, actions}`.
- `main.go` — a Go host that owns the app, the window, and the state type.

```bash
go run ./examples/46-scene3-page
# or, from this directory:
go run .
```

What to try:

- Tap **Increment** twice, then **Reset**.
- Change `StateText` to `map<any>` (or omit it) while keeping the initial map
  to see the untyped fallback. Typed state catches field typos at page open,
  so keep it for real pages.
- Rename `on_inc_tapped` in the script but not in the document. The page still
  opens (the document is data), and the status line reports the missing entry
  point when you tap.

Read next: [docs/SCENE3.md](../../docs/SCENE3.md) for the full contract, and
[docs/SCENES.md](../../docs/SCENES.md) for the document format.
