package scene3

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"

	scenedoc "github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/render"
)

// Property bindings: a document prop containing ${...} is re-evaluated
// against the page's host-owned state after every run. This is the v3
// analogue of the v2 kernel's page.BindValues templates: the values namespace
// is the State record, so ${count} reads state.count and state.count also
// works explicitly. No script closure is involved; expressions compile
// against the page environment and are cached until the state key set changes.
//
// The template parser mirrors gui/scene/binding.go so existing scene documents
// keep their expression syntax (nested braces, braces inside strings, several
// placeholders in one prop).

type bindingSegment struct {
	text string
	expr bool
}

type bindingProp struct {
	node string
	prop string
	segs []bindingSegment
	kind scenedoc.PropKind
}

// parseBindingTemplate splits a property string into literal text and ${...}
// expressions. An unterminated or empty ${ stays literal text.
func parseBindingTemplate(s string) []bindingSegment {
	var out []bindingSegment
	lit := 0
	for i := 0; i+1 < len(s); i++ {
		if s[i] != '$' || s[i+1] != '{' {
			continue
		}
		end := bindingBraceEnd(s, i+2)
		if end < 0 {
			break
		}
		if expr := s[i+2 : end]; strings.TrimSpace(expr) != "" {
			if i > lit {
				out = append(out, bindingSegment{text: s[lit:i]})
			}
			out = append(out, bindingSegment{text: expr, expr: true})
			lit = end + 1
		}
		i = end
	}
	if lit < len(s) {
		out = append(out, bindingSegment{text: s[lit:]})
	}
	return out
}

// bindingBraceEnd returns the index of the '}' closing an expression that
// starts at from (just after "${"), or -1. Braces nest; quoted braces do not
// count.
func bindingBraceEnd(s string, from int) int {
	depth := 1
	var quote byte
	for j := from; j < len(s); j++ {
		c := s[j]
		if quote != 0 {
			switch {
			case c == '\\' && quote != '`':
				j++
			case c == quote:
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'', '`':
			quote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

func hasBindingExpr(segs []bindingSegment) bool {
	for _, s := range segs {
		if s.expr {
			return true
		}
	}
	return false
}

// scanBindings finds every ${...} prop in the document and records the prop
// kind so an exact expression keeps its raw number/bool value.
func scanBindings(doc *scenedoc.Document, reg *render.Registry) []bindingProp {
	if doc == nil || doc.Root == nil || reg == nil {
		return nil
	}
	var out []bindingProp
	doc.Walk(func(n *scenedoc.Node) bool {
		spec, ok := reg.Spec(n.Type)
		if !ok {
			return true
		}
		kinds := make(map[string]scenedoc.PropKind, len(spec.Props))
		for _, ps := range spec.Props {
			kinds[ps.Name] = ps.Kind
		}
		props := make([]string, 0, len(n.Props))
		for prop := range n.Props {
			props = append(props, prop)
		}
		sort.Strings(props)
		for _, prop := range props {
			str, ok := n.Props[prop].(string)
			if !ok || !strings.Contains(str, "${") {
				continue
			}
			segs := parseBindingTemplate(str)
			if !hasBindingExpr(segs) {
				continue
			}
			out = append(out, bindingProp{node: n.ID, prop: prop, segs: segs, kind: kinds[prop]})
		}
		return true
	})
	return out
}

func uniqueBindingExprs(bindings []bindingProp) []string {
	seen := map[string]bool{}
	var out []string
	for _, b := range bindings {
		for _, s := range b.segs {
			if s.expr && !seen[s.text] {
				seen[s.text] = true
				out = append(out, s.text)
			}
		}
	}
	return out
}

// refreshBindings evaluates every binding and applies the resolved props on
// the GUI thread. Callers hold p.mu (Dispatch/Init), so state and the program
// cache are stable.
func (p *Page) refreshBindings(ctx context.Context) {
	if len(p.bindings) == 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if p.dctx.Err() != nil {
		return
	}
	keys := bindingStateKeys(p.state)
	sig := strings.Join(keys, "\x00")
	if sig != p.bindSig {
		p.bindSig = sig
		p.bindProgs = nil
		p.bindErrs = nil
	}
	evalCtx := ctx
	if p.deadline > 0 {
		var cancel context.CancelFunc
		evalCtx, cancel = context.WithTimeout(ctx, p.deadline)
		defer cancel()
	}
	vals := make(map[string]any, len(p.bindings))
	for _, expr := range uniqueBindingExprs(p.bindings) {
		if _, failed := p.bindErrs[expr]; failed {
			continue // already reported for this key set
		}
		prog := p.bindProgs[expr]
		if prog == nil {
			ast, err := risor3.Parse(bindingProgramText(expr, keys))
			if err != nil {
				p.bindErrs[expr] = err
				p.bindingError(expr, err)
				continue
			}
			prog, err = p.env.Compile(ast)
			if err != nil {
				p.bindErrs[expr] = err
				p.bindingError(expr, err)
				continue
			}
			if p.bindProgs == nil {
				p.bindProgs = map[string]*risor3.Program{}
			}
			p.bindProgs[expr] = prog
		}
		// The binding entry has one record parameter, so CallRecord expects
		// the state value itself (F16 12.5's single-record row), not a
		// {"state": ...} wrapper.
		out, err := prog.CallRecord(evalCtx, "__bind", p.state, nil)
		if err != nil {
			p.bindingError(expr, err)
			continue
		}
		vals[expr] = out
	}
	if len(vals) == 0 {
		return
	}
	updates := map[string]map[string]any{}
	var order []string
	for _, b := range p.bindings {
		v, ok := resolveBinding(b, vals)
		if !ok {
			continue
		}
		if updates[b.node] == nil {
			updates[b.node] = map[string]any{}
			order = append(order, b.node)
		}
		updates[b.node][b.prop] = v
	}
	if len(order) == 0 {
		return
	}
	_ = guiWait(p.dctx, func() {
		for _, id := range order {
			p.view.RuntimeSetProps(id, updates[id])
		}
	})
}

func (p *Page) bindingError(expr string, err error) {
	if p.cfg.Status != nil {
		p.cfg.Status(fmt.Sprintf("binding %q: %v", expr, err))
	}
}

// bindingProgramText wraps one expression in a v3 entry point that declares
// every current state key as a local, so ${count} reads state.count. A key
// that is not an identifier stays available as state["..."]. An expression
// can also use state explicitly.
func bindingProgramText(expr string, keys []string) string {
	var b strings.Builder
	b.WriteString("export const __bind = (state: State): any => {\n")
	declared := 0
	for _, k := range keys {
		if k == "state" || k == "__bind" || k == "__bind_state" || !bindingIdent(k) {
			continue
		}
		fmt.Fprintf(&b, "  const %s = state[%q];\n", k, k)
		declared++
	}
	if declared == 0 {
		// The block grammar needs at least one const line before the
		// expression; this one is deliberately unused.
		b.WriteString("  const __bind_state = state;\n")
	}
	b.WriteString("  (\n")
	b.WriteString(expr)
	b.WriteString("\n  )\n};\n")
	return b.String()
}

func resolveBinding(b bindingProp, vals map[string]any) (any, bool) {
	if len(b.segs) == 1 && b.segs[0].expr {
		v, ok := vals[b.segs[0].text]
		if !ok {
			return nil, false
		}
		switch b.kind {
		case scenedoc.PropNumber, scenedoc.PropInt, scenedoc.PropBool:
			return v, true
		default:
			if v == nil {
				return "", true
			}
			return fmt.Sprint(v), true
		}
	}
	var bld strings.Builder
	for _, s := range b.segs {
		if !s.expr {
			bld.WriteString(s.text)
			continue
		}
		v, ok := vals[s.text]
		if !ok {
			return nil, false
		}
		if v != nil {
			bld.WriteString(fmt.Sprint(v))
		}
	}
	return bld.String(), true
}

// bindingStateKeys returns the sorted keys of a state record. The state type
// is map<any>; the runtime hands records back as map[string]any.
func bindingStateKeys(state any) []string {
	var keys []string
	switch m := state.(type) {
	case map[string]any:
		keys = make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
	case map[any]any:
		keys = make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, fmt.Sprint(k))
		}
	}
	sort.Strings(keys)
	return keys
}

var bindingIdentRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// bindingReserved mirrors the v3 lexer's reserved words (a const with one of
// these names would not parse). Keys that are reserved stay reachable via
// state["..."].
var bindingReserved = map[string]bool{
	"true": true, "false": true, "null": true, "const": true, "if": true,
	"else": true, "in": true, "not": true, "try": true, "catch": true,
	"match": true, "as": true, "is": true, "nil": true, "let": true,
	"var": true, "for": true, "while": true, "do": true, "break": true,
	"continue": true, "return": true, "function": true, "throw": true,
	"finally": true, "import": true, "export": true,
}

func bindingIdent(s string) bool {
	return s != "_" && !bindingReserved[s] && bindingIdentRE.MatchString(s)
}
