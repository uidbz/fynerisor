package handlers_test

import (
	"strings"
	"testing"

	"github.com/uidbz/fynerisor/scene"
	"github.com/uidbz/fynerisor/scene/handlers"
)

func TestV3IsSidecar(t *testing.T) {
	cases := []struct {
		src  string
		want bool
	}{
		{"", true},
		{"// scratch\n", true},
		{"export const init = (): int => 1;\n", true},
		{"page.Bind({x: fn})\n", false},
		{"page.Node(\"t\").SetText(\"x\")\n", false},
		{"require([\"v0.17\"])\n", false},
	}
	for _, c := range cases {
		if got := handlers.V3IsSidecar(c.src); got != c.want {
			t.Errorf("V3IsSidecar(%q) = %v, want %v", c.src, got, c.want)
		}
	}
}

func TestV3HasExportBoundary(t *testing.T) {
	src := "export const onTap = 1;\nexport function onTap_extra() {}\n"
	if !handlers.V3HasExport(src, "onTap") {
		t.Error("onTap not found")
	}
	if handlers.V3HasExport(src, "on") {
		t.Error("on matched a longer name")
	}
}

func TestV3EnsureStubs(t *testing.T) {
	out, changed := handlers.V3EnsureStubs("export const init = (): int => 1;\n",
		[]string{"init", "on_go_tapped"})
	if !changed {
		t.Fatal("changed = false, want a new stub")
	}
	if !strings.Contains(out, "export const on_go_tapped = (doc: Doc, state: State, ev: Event): Outcome") {
		t.Errorf("stub missing:\n%s", out)
	}
	if _, changed := handlers.V3EnsureStubs(out, []string{"init", "on_go_tapped"}); changed {
		t.Error("second EnsureStubs changed an already complete script")
	}
}

func TestV3FillHandlersNamesCollisions(t *testing.T) {
	doc := &scene.Document{
		Format: scene.Format,
		Root: &scene.Node{ID: "root", Type: "vbox", Children: []*scene.Node{
			{ID: "table-cell", Type: "button", On: map[string][]scene.Action{
				"tapped": {{Do: "call"}},
			}},
			{ID: "table", Type: "button", On: map[string][]scene.Action{
				"cellTapped": {{Do: "call"}},
			}},
		}},
	}
	names, changed := handlers.V3FillHandlers(doc)
	if !changed || len(names) != 2 {
		t.Fatalf("names = %v changed = %v", names, changed)
	}
	if names[0] == names[1] {
		t.Fatalf("handler collision: %v", names)
	}
	for _, n := range names {
		if !handlers.IsIdent(n) {
			t.Errorf("handler %q is not an identifier", n)
		}
	}
}
