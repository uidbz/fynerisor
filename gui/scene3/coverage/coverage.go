// Package coverage records how every classic script-visible type is reachable
// from a v3 page. It is the manifest behind the "all widgets available in v3"
// gate: a type may be a first-class component, a widget-bridge handle, a host
// function, or replaced by page state. New classic types must be classified
// here, and the test in this package fails when they are not.
package coverage

// Status is the v3 availability of one classic type.
type Status string

const (
	// Component is a first-class scene component (designer-visible).
	Component Status = "component"
	// Bridge is reachable through the v3 widget bridge (runtime-only).
	Bridge Status = "bridge"
	// Host is a host function or declaration (dialogs, menus, window, …).
	Host Status = "host"
	// State is replaced by v3 page state and property bindings.
	State Status = "state"
	// Exempt is a factory namespace or helper type with no standalone widget.
	Exempt Status = "exempt"
)

// manifest maps every classic type name to its v3 availability. The keys are
// the names in objattrs.All(); the test enforces completeness.
var manifest = map[string]Status{
	"app":            Host,
	"binding":        Exempt,
	"binding.Bool":   State,
	"binding.Float":  State,
	"binding.Int":    State,
	"binding.String": State,

	"canvas":           Exempt,
	"canvas.Image":     Component,
	"canvas.Object":    Exempt,
	"canvas.image":     Component,
	"canvas.line":      Component,
	"canvas.rectangle": Component,
	"canvas.text":      Component,

	"chart":              Exempt,
	"chart.barchart":     Bridge,
	"chart.boxplot":      Bridge,
	"chart.histogram":    Bridge,
	"chart.linechart":    Bridge,
	"chart.scatterchart": Bridge,

	"clipboard": Host,
	"constants": Host,

	"container":                 Exempt,
	"container.AppTabs":         Component,
	"container.Split":           Component,
	"container.TabItem":         Component,
	"container.border":          Component,
	"container.center":          Component,
	"container.gridwithcolumns": Component,
	"container.gridwithrows":    Component,
	"container.hbox":            Component,
	"container.max":             Component,
	"container.padded":          Component,
	"container.scroll":          Component,
	"container.stack":           Component,
	"container.vbox":            Component,

	"dialog":                   Exempt,
	"dialog.ColorPickerDialog": Host,
	"dialog.ConfirmDialog":     Host,
	"dialog.CustomDialog":      Host,
	"dialog.FileDialog":        Host,
	"dialog.FormDialog":        Host,

	"fyne":          Exempt,
	"fyne.MainMenu": Host,
	"fyne.Menu":     Host,
	"fyne.MenuItem": Host,

	"shortcut": Host,
	"window":   Host,

	"widget":                     Exempt,
	"widget.Accordion":           Component,
	"widget.AccordionItem":       Component,
	"widget.Activity":            Component,
	"widget.Button":              Component,
	"widget.Calendar":            Bridge,
	"widget.Card":                Component,
	"widget.Check":               Component,
	"widget.CheckGroup":          Bridge,
	"widget.DateEntry":           Bridge,
	"widget.Entry":               Component,
	"widget.FileIcon":            Bridge,
	"widget.Form":                Component,
	"widget.FormItem":            Component,
	"widget.GridWrap":            Bridge,
	"widget.Hyperlink":           Component,
	"widget.Icon":                Component,
	"widget.Label":               Component,
	"widget.List":                Bridge,
	"widget.Log":                 Component,
	"widget.Markdown":            Component,
	"widget.PopUp":               Host,
	"widget.PopUpMenu":           Host,
	"widget.ProgressBar":         Component,
	"widget.ProgressBarInfinite": Bridge,
	"widget.RadioGroup":          Component,
	"widget.RichText":            Bridge,
	"widget.Select":              Component,
	"widget.SelectEntry":         Bridge,
	"widget.Separator":           Component,
	"widget.Slider":              Component,
	"widget.Table":               Component,
	"widget.TextGrid":            Bridge,
	"widget.TextStyle":           Component,
	"widget.Toolbar":             Bridge,
	"widget.ToolbarAction":       Bridge,
	"widget.ToolbarSeparator":    Bridge,
	"widget.ToolbarSpacer":       Bridge,
	"widget.Tree":                Bridge,
}

// StatusOf returns the recorded v3 status for a classic type.
func StatusOf(typeName string) (Status, bool) {
	s, ok := manifest[typeName]
	return s, ok
}

// All returns a copy of the manifest.
func All() map[string]Status {
	out := make(map[string]Status, len(manifest))
	for k, v := range manifest {
		out[k] = v
	}
	return out
}
