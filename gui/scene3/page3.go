package scene3

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	scenedoc "github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// ErrNoSuchHandler is returned by Dispatch for a name the program does not
// export.
var ErrNoSuchHandler = errors.New("scene3: program has no such entry point")

// ErrPoisoned is returned when the page closed while a run was in progress:
// the program completed, but its actions were discarded (03-host.md 3.2.5
// item 7, the "poisoned run").
var ErrPoisoned = errors.New("scene3: run discarded, page closed")

// Page is one live scene page hosted on Risor v3. The host owns everything:
// the document, the state, the compiled program. A program holds nothing
// between runs. One run per event is the unit of execution (03-host.md
// 3.2.5); runs are serialized per page so events apply in order, matching
// the v2 kernel's queue guarantee even though v3 Programs are safe to run
// concurrently.
type Page struct {
	cfg  Config
	doc  *scenedoc.Document
	view *render.View

	env  *risor3.Env
	prog *risor3.Program

	mu       sync.Mutex // state + docValue snapshot + dispatch serialization
	state    any
	docValue any

	// ${...} property bindings, evaluated after every run against state.
	// Guarded by mu; refreshBindings runs with it held.
	bindings  []bindingProp
	bindProgs map[string]*risor3.Program
	bindErrs  map[string]error
	bindSig   string

	// Named dynamic listeners registered with node().on(): node -> event ->
	// off funcs. listenMu is separate from mu because registration runs
	// inside a run (mu held) and off may be called from any run.
	listenMu  sync.Mutex
	listeners map[string]map[string][]func()

	// entryParams maps each exported entry point to its parameter names;
	// the input record for CallRecord is built from them.
	entryParams map[string][]string

	// widgetSeq names runtime-created bridge widgets for event payloads.
	widgetSeq atomic.Int64

	// Dispatcher: events from Fyne (render.Caller) are queued, never run on
	// the UI thread (mirrors v2 Callback.Fire), and change-style events
	// coalesce to the latest value (mirrors v2 Callback.FireCoalesced).
	dctx      context.Context
	dcancel   context.CancelFunc
	pending   []queuedCall
	pmu       sync.Mutex
	wake      chan struct{}
	inflight  atomic.Int64
	closed    chan struct{}
	closeOnce sync.Once
	deadline  time.Duration
}

type queuedCall struct {
	handler string
	ev      map[string]any
	// coalesceKey is non-empty for change-style events: at most one such
	// call stays pending per key, always carrying the latest value (v2
	// issue #51 parity).
	coalesceKey string
}

// New decodes the document, builds the environment, and compiles the script.
// Nothing runs yet; call Init to run the "init" entry point (if any).
func New(docBytes []byte, script string, cfg Config) (*Page, error) {
	if cfg.StateText == "" {
		cfg.StateText = DefaultStateText
	}
	doc, err := scenedoc.Decode(docBytes)
	if err != nil {
		return nil, fmt.Errorf("scene3: decode document: %w", err)
	}

	dctx, dcancel := context.WithCancel(context.Background())
	p := &Page{
		cfg:         cfg,
		doc:         doc,
		state:       cfg.InitialState,
		docValue:    docData(doc),
		entryParams: map[string][]string{},
		dctx:        dctx,
		dcancel:     dcancel,
		wake:        make(chan struct{}, 1),
		closed:      make(chan struct{}),
	}
	p.deadline = cfg.limitsOrDefault().Deadline

	// The env closes over p (for the handle host functions); p.view is set
	// below and read only at run time.
	env, err := buildEnv(cfg, p)
	if err != nil {
		return nil, fmt.Errorf("scene3: build env: %w", err)
	}
	expr, err := risor3.Parse(script)
	if err != nil {
		return nil, fmt.Errorf("scene3: parse script: %w", err)
	}
	prog, err := env.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("scene3: compile script: %w", err)
	}
	p.env = env
	p.prog = prog

	for _, e := range prog.Entries() {
		names := make([]string, 0, len(e.Params))
		for _, pm := range e.Params {
			names = append(names, pm.Name)
		}
		p.entryParams[e.Name] = names
	}

	reg := cfg.registry()
	p.bindings = scanBindings(doc, reg)
	p.view = render.NewView(doc, render.Options{
		Registry:  reg,
		Assets:    cfg.Assets,
		Embed:     cfg.Embed,
		Base:      cfg.Base,
		Navigator: cfg.Navigator,
		Opener:    cfg.Opener,
		Status:    cfg.status(),
		// The page is its own caller from the first render: a component
		// that fires during tree construction (tab auto-selection) must
		// reach an entry point, not report "no script bound".
		Caller: p,
	})

	go p.dispatchLoop()
	return p, nil
}

// View returns the Fyne widget to place in a window.
func (p *Page) View() *render.View { return p.view }

// Program returns the compiled program (introspection, tests, tooling).
func (p *Page) Program() *risor3.Program { return p.prog }

// Entries lists the exported entry points of the page script.
func (p *Page) Entries() []risor3.Entry { return p.prog.Entries() }

// State returns the host-owned state snapshot.
func (p *Page) State() any {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// Init runs the "init" entry point when the script exports one, conforming
// to the entry contract: it runs against the configured initial state and
// applies the resulting actions. It BLOCKS on the page lock like any
// Dispatch.
//
// A host that dispatches from other goroutines (a bridge answering host
// work) must therefore not call Init from its GUI thread: a worker holding
// the page lock waits for the GUI queue to drain, and the GUI thread
// cannot drain while it sits inside Init — deadlock. Under Fyne this means:
// navigate callbacks that open a page start Init on their own goroutine.
func (p *Page) Init(ctx context.Context) error {
	if _, ok := p.entryParams["init"]; ok {
		return p.Dispatch(ctx, "init", nil)
	}
	// No init entry point: still resolve ${...} props against the initial
	// state, so a page script that only exports handlers renders its
	// bindings before the first event.
	p.mu.Lock()
	defer p.mu.Unlock()
	p.refreshBindings(ctx)
	return nil
}

// Dispatch runs one event: handler entry point with {doc, state, ev}, then
// stores the returned state and applies the returned actions. Safe from any
// goroutine; runs serialize per page. This is the synchronous face of the
// model; document `call` actions reach the queued face via Call.
func (p *Page) Dispatch(ctx context.Context, handler string, ev map[string]any) error {
	params, ok := p.entryParams[handler]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoSuchHandler, handler)
	}
	// Per-event wall-clock bound (03-host 3.2.5 item 5): a slow handler
	// cannot hold the page. Derived from the page context so Close cancels.
	if p.deadline > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.deadline)
		defer cancel()
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	input := make(map[string]any, len(params))
	for _, name := range params {
		switch name {
		case "doc":
			input["doc"] = p.docValue
		case "state":
			input["state"] = p.state
		case "ev":
			if ev == nil {
				ev = map[string]any{"kind": "page"}
			}
			input["ev"] = ev
		default:
			return fmt.Errorf("scene3: entry %s has unsupported parameter %q (want doc/state/ev)", handler, name)
		}
	}

	out, err := p.prog.CallRecord(ctx, handler, input, nil)
	if err != nil {
		return fmt.Errorf("scene3: run %s: %w", handler, err)
	}

	// Poisoned run: if the page closed while the program computed, discard
	// its outcome whatever it is (03-host 3.2.5 item 7).
	if p.dctx.Err() != nil {
		return ErrPoisoned
	}

	state, actions, err := outcome(out)
	if err != nil {
		return fmt.Errorf("scene3: outcome of %s: %w", handler, err)
	}
	// Actions touch live widgets, and Dispatch runs on the page dispatcher
	// goroutine: with a real Fyne driver the apply phase must happen on the
	// GUI thread, exactly like the M2 handle methods. (The test driver
	// inlines cross-thread Do calls onto the caller, so test behavior is
	// unchanged.)
	//
	// The handoff waits on the PAGE context, not the per-event one: the
	// deadline bounds handler execution, never the wait for the GUI thread.
	// A booting glfw app has not started its event loop yet, so an apply
	// queued during boot sits in the main queue until Run begins — a
	// first-load answer dispatched then must survive that wait, or the
	// page stays at its initial text until the user pokes it.
	if err := guiWait(p.dctx, func() {
		p.state = state
		p.applyActions(actions, ev)
	}); err != nil {
		if p.dctx.Err() != nil {
			return ErrPoisoned // closed mid-wait: same discard as above
		}
		return err
	}
	// Bindings reflect the new state and run after explicit actions, matching
	// the v2 kernel's refresh-after-handler order.
	p.refreshBindings(p.dctx)
	return nil
}

// Call implements render.Caller: a document `call` action (or any Fyne-side
// trigger) queues a run instead of blocking the caller. It never runs the
// program on the UI thread. The payload uses the render event vocabulary
// (id/name/type/event/x/y/item/value); this adapts it to the v3 Event union
// (kind/node/…), dropping keys the closed variant would reject.
func (p *Page) Call(handler string, evt map[string]any) bool {
	if _, ok := p.entryParams[handler]; !ok {
		return false
	}
	select {
	case <-p.closed:
		return true // dropped: the page is gone (v2 parity: stopped runs drop)
	default:
	}

	v3ev := convertEvent(evt)
	key := ""
	if kind, _ := v3ev["kind"].(string); kind == "changed" {
		node, _ := v3ev["node"].(string)
		key = handler + "\x00" + node + "\x00changed"
	}

	p.pmu.Lock()
	if key != "" {
		// Latest value wins: replace a still-pending changed for the same
		// handler+node instead of piling up (v2 issue #51 parity).
		replaced := false
		for i := range p.pending {
			if p.pending[i].coalesceKey == key {
				p.pending[i].ev = v3ev
				replaced = true
				break
			}
		}
		if !replaced {
			p.pending = append(p.pending, queuedCall{handler, v3ev, key})
			p.inflight.Add(1)
		}
		// Replaced: the existing pending entry already accounts for it.
	} else {
		if len(p.pending) >= 256 {
			p.pmu.Unlock()
			p.cfg.status()("scene3: event backlog too deep; dropping " + handler)
			return true
		}
		p.pending = append(p.pending, queuedCall{handler, v3ev, ""})
		p.inflight.Add(1)
	}
	p.pmu.Unlock()

	select {
	case p.wake <- struct{}{}:
	default:
	}
	return true
}

func (p *Page) dispatchLoop() {
	for {
		select {
		case <-p.closed:
			return
		case <-p.wake:
		}
		for {
			p.pmu.Lock()
			if len(p.pending) == 0 {
				p.pmu.Unlock()
				break
			}
			qc := p.pending[0]
			p.pending = p.pending[1:]
			p.pmu.Unlock()

			err := p.Dispatch(p.dctx, qc.handler, qc.ev)
			p.inflight.Add(-1)
			if err != nil && !errors.Is(err, ErrPoisoned) {
				p.cfg.status()(fmt.Sprintf("scene3: %v", err))
			}
			if p.dctx.Err() != nil {
				p.drainPending()
				return
			}
		}
	}
}

func (p *Page) drainPending() {
	p.pmu.Lock()
	p.inflight.Add(-int64(len(p.pending)))
	p.pending = nil
	p.pmu.Unlock()
}

// Flush waits until queued and in-progress runs have completed (tests and
// shutdown).
func (p *Page) Flush() {
	for p.inflight.Load() > 0 {
		time.Sleep(time.Millisecond)
	}
	p.mu.Lock()
	p.mu.Unlock()
}

// Close stops the dispatcher. Events queued after Close are dropped; queued
// runs are cancelled and discarded (poisoned).
func (p *Page) Close() {
	p.closeOnce.Do(func() {
		close(p.closed)
		p.dcancel()
		p.drainPending()
		p.listenMu.Lock()
		p.listeners = nil
		p.listenMu.Unlock()
	})
}

// outcome unpacks a handler result against the Outcome shape
// ({state, actions}); the compiler already enforced the types.
func outcome(out any) (state any, actions []any, err error) {
	m, ok := out.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("expected a record, got %T", out)
	}
	state = m["state"]
	if l, ok := m["actions"].([]any); ok {
		actions = l
	}
	return state, actions, nil
}

// convertEvent maps a render.EmitEvent payload to a v3 Event record. The
// "event" key carries the name; "id" is the node. Only keys the matching
// closed union variant declares are emitted.
func convertEvent(evt map[string]any) map[string]any {
	kind, _ := evt["event"].(string)
	node, _ := evt["id"].(string)
	if kind == "" {
		kind = "tapped"
	}
	out := map[string]any{"kind": kind, "node": node}
	switch kind {
	case "tapped", "doubleTapped", "secondaryTapped":
		copyEventXY(out, evt)
		copyEventString(out, evt, "item")
		copyEventString(out, evt, "value")
	case "hoverIn", "hoverOut":
		copyEventXY(out, evt)
	case "changed":
		if v, ok := evt["value"]; ok {
			out["value"] = v
		} else {
			out["value"] = ""
		}
	case "selected":
		if item, ok := evt["item"]; ok {
			out["item"] = item
		} else {
			out["item"] = ""
		}
		if idx, ok := evt["index"]; ok {
			out["index"] = idx
		}
	case "itemTapped", "itemSelected":
		copyEventString(out, evt, "item")
		copyEventString(out, evt, "value")
	case "cellTapped":
		// Table cell taps keep their coordinates and content (table spec:
		// row/col display position, dataRow index into the fed rows).
		// The render layer names the displayed text "text"; the union
		// calls it "cell" to keep "text" out of event records generally.
		if s, ok := evt["text"].(string); ok && s != "" {
			out["cell"] = s
		}
		if s, ok := evt["column"].(string); ok && s != "" {
			out["column"] = s
		}
		for _, key := range []string{"row", "col", "dataRow"} {
			switch n := evt[key].(type) {
			case int:
				out[key] = int64(n)
			case int64:
				out[key] = n
			}
		}
	case "needRows":
		// A server-paged table's window ask keeps its absolute row
		// coordinates (table spec: offset, limit, page).
		for _, key := range []string{"offset", "limit", "page"} {
			switch n := evt[key].(type) {
			case int:
				out[key] = int64(n)
			case int64:
				out[key] = n
			}
		}
	case "submitted":
		if v, ok := evt["value"]; ok {
			out["value"] = v
		} else {
			out["value"] = ""
		}
	case "shortcut":
		out["key"], _ = evt["key"].(string)
	case "timer":
		out["name"], _ = evt["name"].(string)
	}
	return out
}

// copyEventXY carries pointer coordinates into the closed union variant.
// Components emit float32 positions; the generic event payload defaults them
// to float64 zero.
func copyEventXY(out, evt map[string]any) {
	out["x"] = eventFloat(evt["x"])
	out["y"] = eventFloat(evt["y"])
}

func eventFloat(v any) float64 {
	switch n := v.(type) {
	case float32:
		return float64(n)
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

// copyEventString carries an item/value pair, defaulting to "" so a declared
// field is always present (the v2 kernel's every-key-present contract).
func copyEventString(out, evt map[string]any, key string) {
	s, _ := evt[key].(string)
	out[key] = s
}
