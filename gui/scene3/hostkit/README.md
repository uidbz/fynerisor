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

## Bridge pieces a host reuses

A host that runs work off the page run (a request, a command, a long-lived
connection) needs the same delivery plumbing every time. It lives here so hosts
do not each write it:

- **`Dispatcher`** — the door background work answers through. `Attach` the live
  page before its init, `Detach` when the page is replaced, then `Send(handler,
  event)` from any goroutine. Delivery is guarded against a page that is gone, a
  run poisoned at navigation is not reported as an error, every other failure
  reaches `Status`, and completed deliveries are counted (`Delivered`, `Wait`)
  so a host or its tests have a happens-before edge for reading widget state an
  event run wrote.
- **`Pump`** — drains watched sources into page events on an interval. A source
  stays in the host: it registers a `Poller` under a key and returns the events
  queued since the last poll. `Watch`/`Unwatch` follow a resource the page
  started and may stop independently.
- **`JSONValue`/`HostValue`/`Text`/`Int`/`Bool`/`Strings`/`First`/`FieldText`/
  `FieldInt`** — the conversions between decoded JSON and page values. Whole
  JSON numbers become int64, which is the shape a state type that declares `int`
  expects (`meta.initial` goes through them for exactly that reason); numbers
  that arrived as a Go `float64` stay float.

```go
disp := hostkit.NewDispatcher(setStatus)
pump := hostkit.NewPump(disp, 0)            // 0 → DefaultPollInterval
pump.Watch("reader", func() []hostkit.Event {
    var out []hostkit.Event
    for _, line := range reader.Drain() {
        out = append(out, hostkit.Event{Handler: "onProgress",
            Payload: scene3.ProgressEvent("reader", line.Event, line.Seq,
                line.Msg, line.Pct, line.Data)})
    }
    return out
})
pump.Start()
defer func() { pump.Close(); disp.Detach() }()
```

`Open` takes the same `Request`; the dispatcher is the host’s, not the page’s,
because a host may replace pages while background work is still running.
