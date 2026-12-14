// Package hostkit is the standard host half of a scene3 page.
//
// A host supplies a document, its sidecar bytes, the renderer wiring and an
// optional async bridge. Hostkit owns the parts every host got wrong by hand:
// document metadata, kernel/version checks, state defaults, compile-failure
// fallback to a data-only program, the init goroutine and page disposal.
//
// The package deliberately does not know where pages come from. A tie store,
// an HTTP server, a local file or a test fixture all hand the same Request to
// Open.
//
// It also owns the host-side plumbing a bridge repeats: the JSON-to-page-value
// conversions (JSONValue), the door background work answers through
// (Dispatcher), and the drain loop for long-lived sources (Pump). A host's own
// domain capabilities stay in the host as declarations.
package hostkit

import (
	"errors"
	"fmt"
	"strings"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	"github.com/uidbz/fynerisor/gui/scene3"
	scenedoc "github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

const (
	// DefaultKernel is the kernel used when a document has no meta.kernel.
	DefaultKernel = "v3"
	// DefaultKernelVersion is the scene3 spec version used when a document has
	// no meta.kernelVersion.
	DefaultKernelVersion = "3.0"
	// DefaultStateText is the open state record used when a document has no
	// meta.state. A host that knows its pages can pass a typed state instead.
	DefaultStateText = scene3.DefaultStateText
	// DataOnlyProgram is the smallest valid v3 program. A page without a
	// sidecar, or with one that cannot run, still gets a render view and page
	// lifecycle; no entry point runs.
	DataOnlyProgram = "export const _noop = (): int => 1;\n"
)

// ErrUnsupportedKernel is returned by Open when a document explicitly asks for
// a kernel this package cannot run and the caller disabled data-only fallback.
// The standard Open path renders that document data-only instead.
var ErrUnsupportedKernel = errors.New("hostkit: unsupported page kernel")

// Meta is the host-owned page metadata stored in a scene document's meta map.
type Meta struct {
	Kernel        string
	KernelVersion string
	StateText     string
	// Initial is the state the first run receives. Whole numbers in
	// meta.initial are int64, the shape a state type that declares int
	// expects; see JSONValue.
	Initial    any
	WindowSize string
}

// UsesV3 reports whether the document asks for the scene3 kernel. A missing
// kernel means v3: new pages do not need a marker, and the marker exists for
// explicit legacy pages and for hosts that keep both kernels during migration.
func (m Meta) UsesV3() bool {
	switch strings.ToLower(strings.TrimSpace(m.Kernel)) {
	case "", "v3", "scene3", "3":
		return true
	default:
		return false
	}
}

// KnownVersion reports whether this package knows the document's spec version.
func (m Meta) KnownVersion() bool {
	v := strings.TrimSpace(m.KernelVersion)
	return v == "" || v == "3" || v == DefaultKernelVersion
}

// MetaFromDocument reads and validates the standard meta keys. A missing map
// or key keeps the v3 defaults. A malformed meta.initial is an error: the host
// can still render the document data-only, but it should not silently invent
// state.
func MetaFromDocument(doc *scenedoc.Document) (Meta, error) {
	m := Meta{
		Kernel:        DefaultKernel,
		KernelVersion: DefaultKernelVersion,
		StateText:     DefaultStateText,
		Initial:       map[string]any{},
	}
	if doc == nil {
		return m, errors.New("hostkit: nil document")
	}
	for key, value := range doc.Meta {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "kernel":
			if strings.TrimSpace(value) != "" {
				m.Kernel = strings.TrimSpace(value)
			}
		case "kernelversion":
			if strings.TrimSpace(value) != "" {
				m.KernelVersion = strings.TrimSpace(value)
			}
		case "state":
			if strings.TrimSpace(value) != "" {
				m.StateText = strings.TrimSpace(value)
			}
		case "initial":
			if strings.TrimSpace(value) == "" {
				continue
			}
			initial, err := JSONValue(value)
			if err != nil {
				return m, fmt.Errorf("hostkit: meta.initial: %w", err)
			}
			m.Initial = initial
		case "windowsize":
			m.WindowSize = strings.TrimSpace(value)
		}
	}
	return m, nil
}

// Config is the renderer and nudge configuration for one page. It mirrors the
// scene3.Config fields hosts actually set; state and kernel version come from
// the document metadata.
type Config struct {
	Registry  *render.Registry
	Assets    render.AssetResolver
	Embed     render.EmbedResolver
	Base      string
	Navigator render.Navigator
	Opener    render.Opener
	Status    func(string)
	Decls     []risor3.Decl
	Limits    risor3.Limits

	// Widgets enables the v3 widget bridge for this page. Leave it off for
	// untrusted pages; runtime-created widgets are not designer-serialisable.
	Widgets bool

	// DataOnlyScript overrides DataOnlyProgram. It must be a valid v3 program.
	DataOnlyScript string
}

func (c Config) status() func(string) {
	if c.Status != nil {
		return c.Status
	}
	return func(string) {}
}

func (c Config) dataOnlyScript() string {
	if strings.TrimSpace(c.DataOnlyScript) != "" {
		return c.DataOnlyScript
	}
	return DataOnlyProgram
}

// Request is one page to open. Document and Script are the bytes the host
// already fetched; URL is the page identity used for relative assets and
// navigation (Config.Base defaults to it).
type Request struct {
	// URL is the page reference (tie:/..., https://..., file:///...).
	URL string
	// Document is the fynerisor.scene/1 JSON body.
	Document []byte
	// Script is the optional sidecar. ScriptErr, when non-nil, is reported and
	// the page opens data-only.
	Script    []byte
	ScriptErr error
	// Meta overrides the document meta. Zero values keep the defaults; hosts
	// that do not read metadata can leave it untouched.
	Meta Meta
	// Config is the renderer wiring.
	Config Config
	// Attach, when set, runs before Init, after the page is compiled and before
	// it is mounted.
	Attach func(*scene3.Page)
}

// LivePage is an open page and the handles a host needs.
type LivePage struct {
	Page     *scene3.Page
	View     *render.View
	InitDone <-chan struct{}
	Meta     Meta
	// DataOnly is true when the sidecar was absent or could not be used and the
	// data-only program is running.
	DataOnly bool
	// Diagnostic explains a data-only fallback (missing script, compile error,
	// unsupported kernel or malformed metadata). Nil for a normal v3 page.
	Diagnostic error

	closed bool
}

// Open opens a scene page with the standard lifecycle. It returns a page even
// when the sidecar cannot run: the document renders data-only and Status gets
// the reason. A document that cannot be decoded at all is an error.
//
// mount runs on the UI thread after New and before Init, exactly like
// scene3.Open. Hosts that need to wrap the view (an error banner, a browser
// content container) do it there. A nil mount is allowed for tests and
// headless tooling; Init still runs on its own goroutine.
func Open(req Request, mount func(*scene3.Page)) (*LivePage, error) {
	doc, err := scenedoc.Decode(req.Document)
	if err != nil {
		return nil, fmt.Errorf("hostkit: decode document: %w", err)
	}
	meta := req.Meta
	if meta.Kernel == "" || meta.KernelVersion == "" || meta.StateText == "" {
		fromDoc, metaErr := MetaFromDocument(doc)
		if metaErr != nil {
			meta = fromDoc
			meta.KernelVersion = DefaultKernelVersion
			return openDataOnly(req, meta, mount, metaErr)
		}
		if meta.Kernel == "" {
			meta.Kernel = fromDoc.Kernel
		}
		if meta.KernelVersion == "" {
			meta.KernelVersion = fromDoc.KernelVersion
		}
		if meta.StateText == "" {
			meta.StateText = fromDoc.StateText
		}
		if meta.Initial == nil {
			meta.Initial = fromDoc.Initial
		}
		if meta.WindowSize == "" {
			meta.WindowSize = fromDoc.WindowSize
		}
	}

	if !meta.UsesV3() {
		return openDataOnly(req, meta, mount,
			fmt.Errorf("%w: document requests %q", ErrUnsupportedKernel, meta.Kernel))
	}
	if !meta.KnownVersion() {
		return openDataOnly(req, meta, mount,
			fmt.Errorf("%w: kernel version %q", ErrUnsupportedKernel, meta.KernelVersion))
	}
	if req.ScriptErr != nil {
		return openDataOnly(req, meta, mount,
			fmt.Errorf("hostkit: sidecar: %w", req.ScriptErr))
	}
	script := string(req.Script)
	if strings.TrimSpace(script) == "" {
		return openDataOnly(req, meta, mount, nil)
	}

	cfg := scene3.Config{
		Version:      meta.KernelVersion,
		StateText:    meta.StateText,
		InitialState: meta.Initial,
		Limits:       req.Config.Limits,
		Registry:     req.Config.Registry,
		Assets:       req.Config.Assets,
		Embed:        req.Config.Embed,
		Base:         req.Config.Base,
		Navigator:    req.Config.Navigator,
		Opener:       req.Config.Opener,
		Status:       req.Config.status(),
		Decls:        req.Config.Decls,
		Widgets:      req.Config.Widgets,
	}
	if cfg.Base == "" {
		cfg.Base = req.URL
	}

	page, initDone, openErr := scene3.Open(req.Document, script, cfg, req.Attach, mount)
	if openErr != nil {
		// openDataOnly reports the reason once, with this wording: a failed
		// compile is the common case and the page still opens data-only.
		return openDataOnly(req, meta, mount, fmt.Errorf("page script: %w", openErr))
	}
	return &LivePage{
		Page:     page,
		View:     page.View(),
		InitDone: initDone,
		Meta:     meta,
	}, nil
}

// openDataOnly mounts the document with the no-op program. A fallback that
// itself fails is a real error: the document bytes were accepted by Decode but
// the renderer could not build them.
func openDataOnly(req Request, meta Meta, mount func(*scene3.Page), reason error) (*LivePage, error) {
	if reason != nil {
		req.Config.status()(oneLine(reason))
	}
	cfg := scene3.Config{
		Version:      DefaultKernelVersion,
		StateText:    meta.StateText,
		InitialState: meta.Initial,
		Limits:       req.Config.Limits,
		Registry:     req.Config.Registry,
		Assets:       req.Config.Assets,
		Embed:        req.Config.Embed,
		Base:         req.Config.Base,
		Navigator:    req.Config.Navigator,
		Opener:       req.Config.Opener,
		Status:       req.Config.status(),
		Decls:        req.Config.Decls,
		Widgets:      req.Config.Widgets,
	}
	if cfg.Base == "" {
		cfg.Base = req.URL
	}
	if cfg.StateText == "" {
		cfg.StateText = DefaultStateText
	}
	page, initDone, err := scene3.Open(req.Document, req.Config.dataOnlyScript(), cfg,
		req.Attach, mount)
	if err != nil {
		return nil, fmt.Errorf("hostkit: data-only fallback: %w", err)
	}
	return &LivePage{
		Page:       page,
		View:       page.View(),
		InitDone:   initDone,
		Meta:       meta,
		DataOnly:   true,
		Diagnostic: reason,
	}, nil
}

// Close stops the page and destroys its view. It is safe to call more than
// once; a host replacing a page should call it after mounting the next page or
// before dropping the last reference.
func (p *LivePage) Close() {
	if p == nil || p.closed {
		return
	}
	p.closed = true
	if p.Page != nil {
		p.Page.Close()
	}
	if p.View != nil {
		p.View.Destroy()
	}
}

func oneLine(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	const max = 220
	if len(s) > max {
		s = s[:max] + "…"
	}
	return s
}
