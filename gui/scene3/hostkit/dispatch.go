package hostkit

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/uidbz/fynerisor/gui/scene3"
)

// DefaultDispatchTimeout bounds the handoff of one synthetic event to the UI
// goroutine. A page opened during host boot queues its first answers instead of
// losing them, so the bound is generous; it exists so a wedged UI thread cannot
// keep a background goroutine alive forever.
const DefaultDispatchTimeout = 10 * time.Second

// DefaultPollInterval is how often a Pump drains its sources.
const DefaultPollInterval = 300 * time.Millisecond

// Dispatcher is the host-side door into a live page: the half of an embedding
// bridge that delivers asynchronous answers as page events. Every host that
// runs work off the run (a fetch, a command, a long-lived connection) needs
// the same guard rails, so they live here once:
//
//   - delivery is safe from any goroutine and after the page is gone;
//   - a page that died mid-run (a poisoned run at navigation) is expected, not
//     reported;
//   - every other delivery failure reaches Config.Status, so a page never
//     silently stops answering;
//   - completed deliveries are counted, which gives a host (and a host's tests)
//     a happens-before edge for reading widget state an event run wrote.
type Dispatcher struct {
	// Status receives delivery failures worth surfacing; nil drops them.
	Status func(string)

	// Timeout bounds one event handoff; zero uses DefaultDispatchTimeout.
	Timeout time.Duration

	mu        sync.Mutex
	page      *scene3.Page
	closed    bool
	delivered int64
}

// NewDispatcher returns a Dispatcher reporting failures to status.
func NewDispatcher(status func(string)) *Dispatcher {
	return &Dispatcher{Status: status}
}

// Attach makes p the page that receives events. Attach the dispatcher before
// the page's init run, so an init entry point can start host work too.
func (d *Dispatcher) Attach(p *scene3.Page) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.page = p
	d.closed = false
}

// Detach stops delivery: the page is being replaced or disposed. Background
// work may still be running; its answers are dropped from here on.
func (d *Dispatcher) Detach() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.page = nil
	d.closed = true
}

// Send delivers one event to a named entry point from any goroutine. It never
// blocks a page run and never returns an error: a host's background worker has
// nothing to do with a failed delivery except report it, which Status does.
func (d *Dispatcher) Send(handler string, ev map[string]any) {
	ctx, cancel := context.WithTimeout(context.Background(), d.timeout())
	defer cancel()
	if err := d.Deliver(ctx, handler, ev); err != nil && !errors.Is(err, scene3.ErrPoisoned) {
		d.report(handler, err)
	}
}

// Deliver is Send with an explicit context, for host work that already carries
// a deadline (a request client, a supervised process' stop window).
func (d *Dispatcher) Deliver(ctx context.Context, handler string, ev map[string]any) error {
	d.mu.Lock()
	p, closed := d.page, d.closed
	d.mu.Unlock()
	if closed || p == nil {
		return nil
	}
	if err := p.Dispatch(ctx, handler, ev); err != nil {
		return err
	}
	// Counted under the same lock the page state is read under, so a test that
	// waits for the count it expects also sees the run's widget writes.
	d.mu.Lock()
	d.delivered++
	d.mu.Unlock()
	return nil
}

// Delivered counts the events whose entry-point run completed.
func (d *Dispatcher) Delivered() int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.delivered
}

// Wait blocks until at least n events have been delivered, or the timeout
// passes. Hosts use it to read state an answer wrote; tests use it instead of
// sleeping. It returns the count reached.
func (d *Dispatcher) Wait(n int64, timeout time.Duration) int64 {
	deadline := time.Now().Add(timeout)
	for {
		got := d.Delivered()
		if got >= n || time.Now().After(deadline) {
			return got
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (d *Dispatcher) timeout() time.Duration {
	if d.Timeout > 0 {
		return d.Timeout
	}
	return DefaultDispatchTimeout
}

func (d *Dispatcher) report(handler string, err error) {
	if d.Status != nil {
		d.Status(oneLine(err) + " (" + handler + ")")
	}
}

// ---------- polling sources ----------

// Event is one synthetic page event: the entry point to run and its payload.
type Event struct {
	Handler string
	Payload map[string]any
}

// Poller returns the events one watched source has queued since the last call.
// The source itself (a connection, a supervised process, a queue) stays in the
// host: the pump only owns the draining loop and the delivery.
type Poller func() []Event

// Pump drains watched sources into page events on an interval, so host-side
// activity that has no request of its own (progress lines, state changes,
// incoming messages) reaches a v3 page as events without holding a script
// closure.
//
// A key identifies a source: watching the same key twice replaces the poller,
// and Unwatch stops one source without stopping the pump. That is how a host
// follows a resource the page started and may stop independently.
type Pump struct {
	d        *Dispatcher
	interval time.Duration

	stop     chan struct{}
	stopOnce sync.Once
	started  bool

	mu      sync.Mutex
	pollers map[string]Poller
}

// NewPump returns a pump delivering through d. A zero interval uses
// DefaultPollInterval.
func NewPump(d *Dispatcher, interval time.Duration) *Pump {
	if interval <= 0 {
		interval = DefaultPollInterval
	}
	return &Pump{d: d, interval: interval, stop: make(chan struct{}),
		pollers: map[string]Poller{}}
}

// Watch adds or replaces the poller registered under key.
func (p *Pump) Watch(key string, poll Poller) {
	if poll == nil {
		p.Unwatch(key)
		return
	}
	p.mu.Lock()
	p.pollers[key] = poll
	p.mu.Unlock()
}

// Unwatch removes the poller registered under key.
func (p *Pump) Unwatch(key string) {
	p.mu.Lock()
	delete(p.pollers, key)
	p.mu.Unlock()
}

// Start runs the drain loop on its own goroutine until Close. Calling it twice
// is harmless.
func (p *Pump) Start() {
	p.mu.Lock()
	if p.started {
		p.mu.Unlock()
		return
	}
	p.started = true
	p.mu.Unlock()
	go p.loop()
}

// Close stops the drain loop.
func (p *Pump) Close() {
	p.stopOnce.Do(func() { close(p.stop) })
}

// PollOnce drains every watched source now. Hosts call it when something just
// changed and the next tick would be too late.
func (p *Pump) PollOnce() {
	p.mu.Lock()
	pollers := make([]Poller, 0, len(p.pollers))
	for _, poll := range p.pollers {
		pollers = append(pollers, poll)
	}
	p.mu.Unlock()
	for _, poll := range pollers {
		for _, ev := range poll() {
			p.d.Send(ev.Handler, ev.Payload)
		}
	}
}

func (p *Pump) loop() {
	tick := time.NewTicker(p.interval)
	defer tick.Stop()
	for {
		select {
		case <-p.stop:
			return
		case <-tick.C:
			p.PollOnce()
		}
	}
}
