package handlers

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/uidbz/fynerisor/scene"
)

// V3 sidecar helpers. The naming convention is shared with the classic kernel,
// but a v3 handler is an exported constant entry point and there is no
// page.Bind section. The browser hosts and the designer use these helpers so
// they cannot drift on stub shape or handler naming.

// V3DataOnlyProgram is the smallest valid v3 program. A scene without a sidecar,
// or with one that cannot compile, still gets a render view and page lifecycle.
const V3DataOnlyProgram = "export const _noop = (): int => 1;\n"

// V3HandlerStub returns a standalone v3 entry point for a node event. The
// document's call action reaches it by name.
func V3HandlerStub(name string) string {
	return "export const " + name + ` = (doc: Doc, state: State, ev: Event): Outcome => ({
    state: state,
    actions: []
});
`
}

var v3ExportRE = regexp.MustCompile(`(?m)^[ \t]*export[ \t]+(?:const|let|var|function)[ \t]+`)

// V3HasExport reports whether source exports name as an entry point.
func V3HasExport(source, name string) bool {
	if name == "" {
		return false
	}
	for _, loc := range v3ExportRE.FindAllStringIndex(source, -1) {
		rest := source[loc[1]:]
		if !strings.HasPrefix(rest, name) {
			continue
		}
		if len(rest) == len(name) || !isV3IdentRune(rune(rest[len(name)])) {
			return true
		}
	}
	return false
}

func isV3IdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// V3IsSidecar recognizes a v3 page program. A script carrying v2 page API
// calls (page.Bind/page.Node/require) is legacy and is left alone rather than
// mixed with v3 stubs; an empty or comment-only scratch file counts as v3 so
// the first handler can be added.
func V3IsSidecar(source string) bool {
	s := strings.TrimSpace(source)
	if s == "" {
		return true
	}
	for _, v2 := range []string{"page.Bind(", "page.Node(", "require([", "page.Values("} {
		if strings.Contains(s, v2) {
			return false
		}
	}
	if !hasV3SidecarCode(s) {
		return true // comments and blank lines only: a scratch file
	}
	return strings.Contains(s, "export ")
}

func hasV3SidecarCode(source string) bool {
	for _, line := range strings.Split(source, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		return true
	}
	return false
}

// V3MissingHandlers returns the handlers the program does not export yet, in
// order, without duplicates.
func V3MissingHandlers(source string, handlers []string) []string {
	var missing []string
	seen := map[string]bool{}
	for _, h := range handlers {
		if h == "" || seen[h] || V3HasExport(source, h) {
			continue
		}
		seen[h] = true
		missing = append(missing, h)
	}
	return missing
}

// V3EnsureStubs appends a stub for every handler the program does not export
// yet. It returns the new source and whether anything was added.
func V3EnsureStubs(source string, handlers []string) (string, bool) {
	missing := V3MissingHandlers(source, handlers)
	if len(missing) == 0 {
		return source, false
	}
	out := strings.TrimRight(source, "\n")
	if out != "" {
		out += "\n\n"
	}
	for i, h := range missing {
		if i > 0 {
			out += "\n"
		}
		out += V3HandlerStub(h)
	}
	return out, true
}

// V3FillHandlers gives every unnamed call action a conventional
// on_<node>_<event> handler name (collision-free) and returns every call
// handler in document order. changed reports whether names were assigned.
func V3FillHandlers(doc *scene.Document) (names []string, changed bool) {
	if doc == nil {
		return nil, false
	}
	taken := map[string]bool{}
	doc.Walk(func(n *scene.Node) bool {
		for _, actions := range n.On {
			for _, a := range actions {
				if a.Do == "call" && a.Handler != "" {
					taken[a.Handler] = true
				}
			}
		}
		return true
	})

	seen := map[string]bool{}
	doc.Walk(func(n *scene.Node) bool {
		events := make([]string, 0, len(n.On))
		for ev := range n.On {
			events = append(events, ev)
		}
		sort.Strings(events)
		for _, ev := range events {
			actions := n.On[ev]
			for i := range actions {
				if actions[i].Do != "call" {
					continue
				}
				if actions[i].Handler == "" {
					name := HandlerName(n.ID, ev)
					for suffix := 2; taken[name]; suffix++ {
						name = HandlerName(n.ID, ev) + "_" + strconv.Itoa(suffix)
					}
					actions[i].Handler = name
					taken[name] = true
					changed = true
				}
				name := actions[i].Handler
				if name != "" && !seen[name] {
					seen[name] = true
					names = append(names, name)
				}
			}
			n.On[ev] = actions
		}
		return true
	})
	return names, changed
}
