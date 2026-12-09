package coverage_test

import (
	"testing"

	_ "github.com/uidbz/fynerisor/gui"
	"github.com/uidbz/fynerisor/gui/objattrs"
	"github.com/uidbz/fynerisor/gui/scene3/coverage"
)

// TestEveryClassicTypeIsClassified is the P0 "all widgets" gate. A new classic
// wrapper (or a renamed one) fails here until its v3 route is recorded.
func TestEveryClassicTypeIsClassified(t *testing.T) {
	for _, ts := range objattrs.All() {
		if _, ok := coverage.StatusOf(ts.TypeName); !ok {
			t.Errorf("%s has no v3 coverage status", ts.TypeName)
		}
	}
}
