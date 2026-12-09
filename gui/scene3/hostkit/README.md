# gui/scene3/hostkit — standard host lifecycle

`hostkit` is the host half of a scene3 page. A host supplies the document
bytes, sidecar bytes, renderer wiring and optional async declarations; hostkit
owns the parts every host otherwise copies:

- `meta.kernel`, `meta.kernelVersion`, `meta.state`, `meta.initial`,
  `meta.windowSize` parsing and defaults;
- state defaults and typed state;
- the standard compile → fallback → mount → init → dispose order;
- data-only fallback for a missing or invalid sidecar;
- explicit refusal of legacy (`kernel: "v2"`) documents;
- status/error normalization;
- the `scene.parse` / `scene.encode` / `scene.new` declarations;
- a conformance suite for hosts.

## Minimal host

```go
live, err := hostkit.Open(hostkit.Request{
    URL:       pageURL,
    Document:  docBytes,
    Script:    scriptBytes,
    ScriptErr: scriptErr,
    Config: hostkit.Config{
        Registry:  registry,
        Assets:    assets,
        Base:      pageURL,
        Navigator: nav,
        Opener:    opener,
        Status:    setStatus,
        Decls:     hostkit.DocDecls(),
    },
}, func(p *scene3.Page) {
    window.SetContent(p.View())
})
if err != nil {
    log.Fatal(err)
}
defer live.Close()

if live.Diagnostic != nil {
    setStatus("page opened data-only: " + live.Diagnostic.Error())
}
```

`live.InitDone` closes when the `init` entry point finishes. A host that needs
to show a banner or a loading state should use that edge, not a sleep.

## What the host owns

| Host responsibility | Library responsibility |
|---|---|
| Fetching document + sidecar | Kernel/version checks |
| Registry, assets, embed resolver | State defaults |
| Navigator, opener, status sink | Compile/fallback lifecycle |
| Domain `Decls` and `HostBase` | Init goroutine and dispose |
| Navigation to a new page | Data-only fallback |
| Host-specific widgets (later) | Standard doc helpers + conformance tests |

## Conformance

Use `hosttest.Run` in the host’s own CI:

```go
hosttest.Run(t, func(req hostkit.Request) (*hostkit.LivePage, error) {
    return hostkit.Open(req, myMount)
})
```

A host with more wiring (store, assets, navigation) should wrap its real open
path and run the same cases. The private host does not need to publish source
to use the suite.
