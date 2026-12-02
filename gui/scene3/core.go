package scene3

import (
	"strings"

	risor3 "github.com/deepnoodle-ai/risor/go/v3"
)

// core.go — the small pure helpers every v3 page gets. The go/v3
// environment is exactly what the host declares: a Risor v3 script has no
// built-in functions at all. Page scripts keep needing the same string
// work (path normalization — backslashes, padding — recurs across
// production pages), so the kernel declares this closed set itself; hosts
// stay responsible for everything with failure or state. Config.Decls
// names must keep clear of these (collision = env builder error at page
// open).
func coreFunctions() []risor3.Function {
	str1 := func(fn func(string) string) func(*risor3.Call, []any) (any, error) {
		return func(_ *risor3.Call, a []any) (any, error) {
			s, _ := a[0].(string)
			return fn(s), nil
		}
	}
	str2 := func(fn func(string, string) string) func(*risor3.Call, []any) (any, error) {
		return func(_ *risor3.Call, a []any) (any, error) {
			s, _ := a[0].(string)
			o, _ := a[1].(string)
			return fn(s, o), nil
		}
	}
	bool2 := func(fn func(string, string) bool) func(*risor3.Call, []any) (any, error) {
		return func(_ *risor3.Call, a []any) (any, error) {
			s, _ := a[0].(string)
			o, _ := a[1].(string)
			return fn(s, o), nil
		}
	}
	m := func(name, t string, impl func(*risor3.Call, []any) (any, error)) risor3.Function {
		return risor3.Function{Name: name, Type: t, Impl: impl}
	}
	return []risor3.Function{
		m("trim", "(s: string) => string", str1(strings.TrimSpace)),
		m("trimPrefix", "(s: string, prefix: string) => string", str2(strings.TrimPrefix)),
		m("trimSuffix", "(s: string, suffix: string) => string", str2(strings.TrimSuffix)),
		m("replaceAll", "(s: string, old: string, new: string) => string",
			func(_ *risor3.Call, a []any) (any, error) {
				s, _ := a[0].(string)
				o, _ := a[1].(string)
				n, _ := a[2].(string)
				return strings.ReplaceAll(s, o, n), nil
			}),
		m("upper", "(s: string) => string", str1(strings.ToUpper)),
		m("lower", "(s: string) => string", str1(strings.ToLower)),
		m("contains", "(s: string, sub: string) => bool", bool2(strings.Contains)),
		m("hasPrefix", "(s: string, sub: string) => bool", bool2(strings.HasPrefix)),
		m("hasSuffix", "(s: string, sub: string) => bool", bool2(strings.HasSuffix)),
		m("split", "(s: string, sep: string) => string[]",
			func(_ *risor3.Call, a []any) (any, error) {
				s, _ := a[0].(string)
				sep, _ := a[1].(string)
				parts := strings.Split(s, sep)
				out := make([]any, len(parts))
				for i, p := range parts {
					out[i] = p
				}
				return out, nil
			}),
		m("join", "(parts: string[], sep: string) => string",
			func(_ *risor3.Call, a []any) (any, error) {
				sep, _ := a[1].(string)
				return strings.Join(toStringSlice(a[0]), sep), nil
			}),
	}
}

// toStringSlice accepts either native shape for a string[] run value.
func toStringSlice(v any) []string {
	switch l := v.(type) {
	case []string:
		return l
	case []any:
		out := make([]string, 0, len(l))
		for _, e := range l {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
