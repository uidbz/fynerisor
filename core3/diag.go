package core3

import (
	"errors"
	"strings"

	risor "github.com/deepnoodle-ai/risor/go/v3"
)

// Error is a compile or run failure of a named source. It wraps the v3
// error, whose Diagnostics carry the phase, code and position.
type Error struct {
	Name string // the source name, for messages
	Src  string // the source text, for the excerpt
	Err  error
}

// Error is the one-line form: "name: error[code] L:C-L:C: message".
func (e *Error) Error() string {
	var re *risor.Error
	if errors.As(e.Err, &re) && len(re.Diagnostics) > 0 {
		return e.Name + ": " + strings.TrimRight(risor.RenderLine(re.Diagnostics), "\n")
	}
	return e.Name + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error { return e.Err }

// Pretty is the detail form: the diagnostics with the source line and carets.
func (e *Error) Pretty() string {
	var re *risor.Error
	if errors.As(e.Err, &re) && len(re.Diagnostics) > 0 {
		return e.Name + "\n" + risor.RenderDetail(re.Diagnostics, e.Src)
	}
	return e.Name + ": " + e.Err.Error() + "\n"
}

// Pretty renders any error from this package for a terminal; other errors
// print as their text with a trailing line feed.
func Pretty(err error) string {
	var ce *Error
	if errors.As(err, &ce) {
		return ce.Pretty()
	}
	return err.Error() + "\n"
}
