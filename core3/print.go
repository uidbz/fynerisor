package core3

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	risor "github.com/deepnoodle-ai/risor/go/v3"
)

// format renders one value for print: strings as they are, everything else
// as compact JSON (opaque handles by their Go %v form).
func format(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	}
	if b, err := json.Marshal(v); err == nil {
		return string(b)
	}
	return fmt.Sprint(v)
}

// Format joins values the way print does, separated by single spaces.
func Format(vs ...any) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = format(v)
	}
	return strings.Join(parts, " ")
}

func printFunc(name string, w io.Writer) risor.Function {
	return risor.Function{
		Name: name,
		Type: "(...xs: any[]) => null",
		Impl: func(_ *risor.Call, args []any) (any, error) {
			var vs []any
			if len(args) > 0 {
				if rest, ok := args[len(args)-1].([]any); ok {
					vs = rest
				} else {
					vs = args
				}
			}
			fmt.Fprintln(w, Format(vs...))
			return nil, nil
		},
	}
}
