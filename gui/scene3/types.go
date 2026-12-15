// Package scene3 hosts scene documents on Risor v3. The host owns all state,
// each event runs one compiled entry point (risor.Program.CallRecord), and the
// program's result is data — the next state plus a list of actions the host
// applies through the existing scene/render layer. No script closure outlives
// a run.
//
// The pattern is Risor v3's 03-host.md 3.2.5 ("hosts that live long"):
//
//	one *risor.Env per page kind (built once)
//	one *risor.Program per saved script (immutable, shared)
//	per event: CallRecord(handler, {doc, state, ev}) → {state, actions}
//	host stores the new state and applies actions on the GUI thread
//
// Document events reach entry points through the existing declarative
// `call` action: a node's on: {tapped: [{do: "call", handler: "onTap"}]}
// routes to the entry point named "onTap". Page implements render.Caller,
// so scene documents and the designer keep their current event vocabulary.
// A prop containing ${...} is a binding re-evaluated against host state after
// every run, and node().on/off register named entry points dynamically (the
// handler name is data; no script closure outlives a run).
//
// Risor v3 is the direction for new page behaviour. The classic v2 kernel
// (gui/scene) remains supported for existing pages; both render the same
// document and can coexist in one binary. The guide is docs/SCENE3.md.
package scene3

// Type-text for the page contract, as Risor v3 type text. The document tree
// travels as pure data (Doc); state and actions are data too. Only handles
// (M2) are opaque values.

// DocTypeText is the scene document as a checked, recursive value (Risor v3
// F17 recursive named types). The editor-only fields (on, locked) are
// deliberately absent: behaviour wiring is the host's, not the program's.
const DocTypeText = `{format: string, id?: string, title?: string,
	script?: string, meta?: map<string>, root: DocNode}`

// DocNodeTypeText is one scene node. Props values stay map<any>: per-component
// prop typing is emitted with the component registry in a later milestone.
const DocNodeTypeText = `{id: string, type: string, name?: string,
	place?: Place, props?: map<any>, style?: Style,
	hidden?: bool, children?: DocNode[]}`

// PlaceTypeText mirrors scene.Place. Zero-valued geometry is omitted on
// conversion, so every key is optional.
const PlaceTypeText = `{x?: float, y?: float, w?: float, h?: float,
	anchor?: Anchor, slot?: string, title?: string, icon?: string,
	minW?: float, minH?: float}`

// AnchorTypeText mirrors scene.Anchor.
const AnchorTypeText = `{h?: "left" | "right" | "center" | "stretch",
	v?: "top" | "bottom" | "center" | "stretch"}`

// StyleTypeText mirrors scene.Style.
const StyleTypeText = `{fg?: string, bg?: string, textSize?: float,
	bold?: bool, italic?: bool}`

// EventTypeText is the closed union of events a page host dispatches. The
// tag is "kind"; the host fills it (found, not written — decision D47).
// Component-specific payloads stay in the variant fields. Pointer events
// carry the tap/hover position; item events carry the component's media item
// (tie components use item=content hash, value=display name). Every field a
// variant declares is always present in the converted event, matching the v2
// kernel's every-key-present payload.
const EventTypeText = `{kind: "tapped", node: string, x?: float, y?: float,
		item?: string, value?: string} |
	{kind: "doubleTapped", node: string, x?: float, y?: float,
		item?: string, value?: string} |
	{kind: "secondaryTapped", node: string, x?: float, y?: float,
		item?: string, value?: string} |
	{kind: "hoverIn", node: string, x?: float, y?: float} |
	{kind: "hoverOut", node: string, x?: float, y?: float} |
	{kind: "changed", node: string, value: any} |
	{kind: "selected", node: string, index?: int, item?: any} |
	{kind: "itemTapped", node: string, item?: string, value?: string} |
	{kind: "itemSelected", node: string, item?: string, value?: string} |
	{kind: "submitted", node: string, value?: any} |
	{kind: "cancelled", node: string} |
	{kind: "clicked", node: string} |
	{kind: "cellTapped", node: string, row?: int, col?: int,
		column?: string, cell?: string, dataRow?: int} |
	{kind: "needRows", node: string, offset: int, limit: int, page: int} |
	{kind: "shortcut", key: string} |
	{kind: "timer", name: string} |
	{kind: "page"}`

// ActionTypeText mirrors the scene declarative verbs (scene.Verbs) so the
// applier and Engine.runAction agree. "call" is absent on purpose: v3 entry
// points call each other inside one run (design 17 4.1); the host never
// bounces through a second dispatch. "status" maps to the page status line.
// Two verbs are v3-only (no scene/render Engine counterpart, so they never
// appear in a document's on-wiring, only in a handler's outcome): "append"
// streams lines into appending components, "rows" feeds a table's row set.
const ActionTypeText = `{do: "navigate", to: string} |
	{do: "back"} |
	{do: "show", node: string} |
	{do: "hide", node: string} |
	{do: "toggle", node: string} |
	{do: "set", node: string, prop: string, value: any} |
	{do: "append", node: string, text: string} |
	{do: "rows", node: string, rows: string[][], offset?: int, total?: int} |
	{do: "open", ref?: string, to?: string} |
	{do: "play", ref?: string, to?: string} |
	{do: "pause"} |
	{do: "select", node: string} |
	{do: "status", text: string}`

// outcomeText builds the uniform handler result from the page's state type
// text: every entry point returns the next state and the actions to apply.
func outcomeText(stateText string) string {
	return "{state: " + stateText + ", actions: Action[]}"
}
