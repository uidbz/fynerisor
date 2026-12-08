// Command scene3-docs produces the Risor v3 F18 evidence package from the v2
// kernel's own introspection (gui/objattrs.All, issue #47). F18 (host opaque
// interfaces, design 19-12) asks whether fynerisor's ~84 widget/canvas types
// fit one interface or several. This tool answers that with data:
//
//   - which method names are present on EVERY canvas-object type (the safe
//     core of a CanvasObject interface);
//   - whether each such method has an identical printed signature across all
//     of them (F18 method lookup, design 19-12: "every name in the set has a
//     method of that name with the same printed signature");
//   - which verbs are shared only by the container types (a Container
//     interface);
//   - the divergences that would break a single interface.
//
// Output is Markdown on stdout: the report that goes into the F18 track and
// issue #641. Read-only; no page runs.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/deepnoodle-ai/risor/v2/pkg/object"

	// Blank import runs every wrapper package's init(), which populates the
	// objattrs catalog with the whole script-visible surface.
	_ "github.com/uidbz/fynerisor/gui"
	"github.com/uidbz/fynerisor/gui/objattrs"
)

// canvasTrio is the set objattrs.Add registers on every canvas object; a type
// that has all three is a canvas-object wrapper (widgets, containers, canvas
// objects). Types like scene handles or db rows are excluded.
var canvasTrio = []string{"Show", "Hide", "Refresh"}

func main() {
	specs := objattrs.All()

	// types whose member set includes the canvas trio.
	type entry struct {
		name    string
		members map[string]object.AttrSpec
	}
	var canvas []entry
	for _, ts := range specs {
		if !isCanvas(ts.Specs) {
			continue
		}
		m := map[string]object.AttrSpec{}
		for _, s := range ts.Specs {
			m[s.Name] = s
		}
		canvas = append(canvas, entry{ts.TypeName, m})
	}
	sort.Slice(canvas, func(i, j int) bool { return canvas[i].name < canvas[j].name })

	// Intersection of member names across all canvas types.
	inter := map[string]int{}
	for _, e := range canvas {
		seen := map[string]bool{}
		for name := range e.members {
			seen[name] = true
		}
		for name := range seen {
			inter[name]++
		}
	}
	var common []string
	for name, n := range inter {
		if n == len(canvas) {
			common = append(common, name)
		}
	}
	sort.Strings(common)

	out := os.Stdout
	fmt.Fprintf(out, "# fynerisor F18 evidence: shared canvas-object surface\n\n")
	fmt.Fprintf(out, "Canvas-object types analyzed: **%d** (types carrying the Show/Hide/Refresh trio; "+
		"other registered types such as scene handles and db rows are excluded).\n\n", len(canvas))

	// Common methods + signature agreement.
	fmt.Fprintf(out, "## Methods present on every canvas type (safe interface core)\n\n")
	fmt.Fprintf(out, "| method | identical signature across all? | distinct signatures |\n|---|---|---|\n")
	for _, name := range common {
		sigs := map[string]int{}
		for _, e := range canvas {
			sigs[printSig(e.members[name])]++
		}
		identical := "yes"
		if len(sigs) > 1 {
			identical = "**no**"
		}
		fmt.Fprintf(out, "| %s | %s | %d |\n", name, identical, len(sigs))
	}

	// Show the distinct signatures for methods that disagree.
	fmt.Fprintf(out, "\n## Signature divergences on common methods\n\n")
	diverged := false
	for _, name := range common {
		bySig := map[string][]string{}
		for _, e := range canvas {
			s := printSig(e.members[name])
			bySig[s] = append(bySig[s], e.name)
		}
		if len(bySig) <= 1 {
			continue
		}
		diverged = true
		fmt.Fprintf(out, "### %s\n\n", name)
		for sig, types := range bySig {
			sort.Strings(types)
			n := types
			if len(n) > 8 {
				fmt.Fprintf(out, "- `%s` — %d types (e.g. %s, …)\n", sig, len(n), strings.Join(n[:8], ", "))
			} else {
				fmt.Fprintf(out, "- `%s` — %s\n", sig, strings.Join(n, ", "))
			}
		}
		fmt.Fprintln(out)
	}
	if !diverged {
		fmt.Fprintln(out, "(none — every common method has one printed signature)")
	}

	// Coverage layers: candidate interface stack.
	fmt.Fprintf(out, "\n## Coverage layers (candidate interface stack)\n\n")
	fmt.Fprintf(out, "Methods ranked by how many canvas types carry them. A layer with a high, "+
		"uniform count and one printed signature is a good interface; low or mixed counts mean the "+
		"method belongs on a narrower type.\n\n")
	fmt.Fprintf(out, "| method | types / %d | distinct signatures |\n|---|---|---|\n", len(canvas))
	type cov struct {
		name string
		n    int
		sigs int
	}
	var covs []cov
	byName := map[string][]string{}
	for _, e := range canvas {
		for name, s := range e.members {
			byName[name] = append(byName[name], printSig(s))
		}
	}
	for name, sigs := range byName {
		set := map[string]bool{}
		for _, s := range sigs {
			set[s] = true
		}
		covs = append(covs, cov{name, len(sigs), len(set)})
	}
	sort.Slice(covs, func(i, j int) bool {
		if covs[i].n != covs[j].n {
			return covs[i].n > covs[j].n
		}
		return covs[i].name < covs[j].name
	})
	for _, c := range covs {
		if c.n < 2 {
			continue
		}
		flag := ""
		if c.sigs > 1 {
			flag = " ⚠"
		}
		fmt.Fprintf(out, "| %s | %d/%d%s | %d |\n", c.name, c.n, len(canvas), flag, c.sigs)
	}

	fmt.Fprintf(out, "\n## Divergent signatures among widely-shared methods\n\n")
	threshold := len(canvas) * 4 / 5
	anyDiv := false
	for _, c := range covs {
		if c.n < threshold || c.sigs <= 1 {
			continue
		}
		anyDiv = true
		fmt.Fprintf(out, "### %s — %d/%d, %d signatures\n\n", c.name, c.n, len(canvas), c.sigs)
		bySig := map[string][]string{}
		for _, e := range canvas {
			if s, ok := e.members[c.name]; ok {
				bySig[printSig(s)] = append(bySig[printSig(s)], e.name)
			}
		}
		type divSig struct {
			sig   string
			types []string
		}
		var sigs []divSig
		for sig, types := range bySig {
			sort.Strings(types)
			sigs = append(sigs, divSig{sig, types})
		}
		sort.Slice(sigs, func(i, j int) bool {
			if len(sigs[i].types) != len(sigs[j].types) {
				return len(sigs[i].types) > len(sigs[j].types)
			}
			return sigs[i].sig < sigs[j].sig
		})
		for _, s := range sigs {
			if len(s.types) > 8 {
				fmt.Fprintf(out, "- `%s` — %d types (e.g. %s, …)\n", s.sig, len(s.types), strings.Join(s.types[:8], ", "))
			} else {
				fmt.Fprintf(out, "- `%s` — %s\n", s.sig, strings.Join(s.types, ", "))
			}
		}
		fmt.Fprintln(out)
	}
	if !anyDiv {
		fmt.Fprintf(out, "For methods carried by at least %d/%d types: none diverge.\n\n", threshold, len(canvas))
	}

	fmt.Fprintf(out, "\n## Container verbs (candidate Container interface)\n\n")
	for _, verb := range []string{"Append", "Remove"} {
		n := 0
		for _, e := range canvas {
			if _, ok := e.members[verb]; ok {
				n++
			}
		}
		fmt.Fprintf(out, "- %s: %d/%d canvas types\n", verb, n, len(canvas))
	}

	// The objattrs.Add trio is guaranteed identical by construction; call it out.
	fmt.Fprintf(out, "\n## Read: is one CanvasObject interface enough?\n\n")
	fmt.Fprintf(out, "- The intersection above is the method set a single `CanvasObject` interface "+
		"could carry without any implementation diverging.\n")
	fmt.Fprintf(out, "- Common methods with >1 printed signature need a shared signature (or a rename) "+
		"before they can sit on one interface under F18's lookup rule.\n")
	fmt.Fprintf(out, "- Methods absent from some types (Append/Remove, bespoke getters) belong on a "+
		"sub-interface (e.g. Container), not the root.\n")
}

func isCanvas(specs []object.AttrSpec) bool {
	has := map[string]bool{}
	for _, s := range specs {
		has[s.Name] = true
	}
	for _, n := range canvasTrio {
		if !has[n] {
			return false
		}
	}
	return true
}

// printSig renders an AttrSpec the way the v2 docs do: (args…rest) => returns.
func printSig(s object.AttrSpec) string {
	var b strings.Builder
	b.WriteString("(")
	for i, a := range s.Args {
		if i > 0 {
			b.WriteString(", ")
		}
		if s.Variadic && i == len(s.Args)-1 {
			b.WriteString("..." + a)
		} else {
			b.WriteString(a)
		}
	}
	b.WriteString(") => ")
	r := s.Returns
	if r == "" {
		r = "any"
	}
	b.WriteString(r)
	return b.String()
}
