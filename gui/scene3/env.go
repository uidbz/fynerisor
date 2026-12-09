package scene3

import (
	"time"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	"github.com/uidbz/fynerisor/scene/render"
	renderbuiltin "github.com/uidbz/fynerisor/scene/render/builtin"
)

// DefaultStateText is the state type used when Config.StateText is empty:
// an untyped record. Prefer a typed record for real pages; the default keeps
// the first page and small demos free of type boilerplate.
const DefaultStateText = "map<any>"

// Config configures one v3 scene page.
type Config struct {
	// StateText is the Risor type text of the page's state record, e.g.
	// "{count: int, status: string}". The host stores this value between
	// events; programs receive and return it. Empty means DefaultStateText
	// (map<any>); a typed record turns state typos into compile errors.
	StateText string

	// InitialState is the state at page start; it must conform to
	// StateText (checked in Init). nil passes null.
	InitialState any

	// Limits bounds every event run. Zero fields keep risor defaults;
	// DefaultLimits sets a page-appropriate envelope (100k steps/units,
	// 250 ms deadline) so one slow handler cannot freeze the page.
	Limits risor3.Limits

	// Registry, Assets, Embed, Base, Navigator and Opener configure the
	// scene renderer; nil Registry uses the standard built-in components.
	Registry  *render.Registry
	Assets    render.AssetResolver
	Embed     render.EmbedResolver
	Base      string
	Navigator render.Navigator
	Opener    render.Opener

	// Status receives page status lines (bad actions, host messages).
	Status func(string)

	// Widgets enables the v3 widget bridge: the script can create live Fyne
	// widgets with named entry-point handlers and mount them in a slot. The
	// bridge is host-gated because it is runtime-only and not designer
	// serialisable; leave it off for untrusted pages.
	Widgets bool

	// Decls extends the page environment with host-specific declarations:
	// host functions (risor.Func) and opaque types (risor.OpaqueType).
	// This is the extension point embedding hosts use — an embedding
	// host serves app globals (settings files, connection bridges, exec)
	// to v3 pages this way.
	// Keep names clear of the page contract (Doc/State/Event/Action/
	// Outcome/Node/Page, node(), page(), the core string helpers
	// trim/trimPrefix/trimSuffix/replaceAll/upper/lower/contains/
	// hasPrefix/hasSuffix/split/join, and the json namespace the kernel
	// turns on for every page): collisions surface as env builder errors
	// at page open, not at run time.
	Decls []risor3.Decl

	// Version pins the spec version the script compiles against, per the
	// versioning policy ("3.0"). Empty pins nothing (newest).
	Version string
}

// DefaultLimits is the per-event envelope for pages: generous for data work,
// short enough that a handler cannot block the UI behind it.
func DefaultLimits() risor3.Limits {
	return DefaultLimitsWithDeadline(0)
}

// DefaultLimitsWithDeadline is DefaultLimits with an explicit wall-clock
// deadline per event (0 keeps the default 250ms).
func DefaultLimitsWithDeadline(ms int) risor3.Limits {
	if ms <= 0 {
		ms = 250
	}
	return risor3.Limits{
		Steps:      100_000,
		Allocation: 100_000,
		Deadline:   time.Duration(ms) * time.Millisecond,
	}
}

// buildEnv declares the page contract: document, event and action types, the
// page state record, and the imperative Node/Page handles with their host
// accessors. Programs compile against it once; every event reuses it
// (03-host.md 3.2.2). The handles close over p; p.view is set after New
// builds the env, and the impls only read it at run time.
func buildEnv(cfg Config, p *Page) (*risor3.Env, error) {
	decls := []risor3.Decl{
		// The json group is on for every page: pages talk JSON to services,
		// so json.stringify (build a request body from a record) and
		// json.parse (read a text) belong to the page vocabulary. Without it
		// scripts hand-roll JSON by string concatenation, which is a
		// quoting footgun rather than a language limit. The other opt-in
		// groups (time, math, base64) are a host's to add through Decls.
		risor3.Groups("json"),
		risor3.NamedType("Anchor", AnchorTypeText),
		risor3.NamedType("Place", PlaceTypeText),
		risor3.NamedType("Style", StyleTypeText),
		risor3.NamedType("DocNode", DocNodeTypeText),
		risor3.NamedType("Doc", DocTypeText),
		risor3.NamedType("Event", EventTypeText),
		risor3.NamedType("Action", ActionTypeText),
		risor3.NamedType("State", cfg.StateText),
		risor3.NamedType("Outcome", outcomeText(cfg.StateText)),
		risor3.OpaqueType{Name: "Node", Methods: nodeHandleMethods()},
		risor3.OpaqueType{Name: "Page", Methods: pageHandleMethods()},
	}
	for _, fn := range hostFunctions(p) {
		decls = append(decls, fn)
	}
	if cfg.Widgets {
		decls = append(decls, risor3.OpaqueType{Name: "Widget", Methods: widgetHandleMethods()})
		for _, fn := range widgetFunctions(p) {
			decls = append(decls, fn)
		}
	}
	for _, fn := range coreFunctions() {
		decls = append(decls, fn)
	}
	decls = append(decls, cfg.Decls...)
	if cfg.Version != "" {
		decls = append(decls, risor3.Version(cfg.Version))
	}
	decls = append(decls, cfg.limitsOrDefault())
	return risor3.NewEnv(decls...)
}

func (c Config) limitsOrDefault() risor3.Limits {
	l := c.Limits
	if l.Steps == 0 && l.Allocation == 0 && l.Deadline == 0 && l.Depth == 0 {
		l = DefaultLimits()
	}
	return l
}

func (c Config) registry() *render.Registry {
	if c.Registry != nil {
		return c.Registry
	}
	return renderbuiltin.NewRegistry()
}

// status gives the configured sink, or a no-op. Never returns nil.
func (c Config) status() func(string) {
	if c.Status != nil {
		return c.Status
	}
	return func(string) {}
}
