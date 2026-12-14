package hostkit

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// This file holds the conversions an embedding host repeats whenever it turns
// decoded JSON into page state or event payloads. They live in the library so
// every host hands a page the same shapes: whole numbers are int64 (the shape
// the v3 kernel canonicalises for int fields), fractional numbers are float64,
// objects are map[string]any and lists are []any.
//
// Decoding straight with encoding/json leaves whole numbers as float64, which
// a state type that declares int does not accept; the conversions below are
// what keeps meta.initial and a connection bridge's answers type-checkable.

// JSONValue decodes JSON into the canonical host shapes.
func JSONValue(text string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return HostValue(v), nil
}

// HostValue re-shapes a value that encoding/json already decoded (json.Number,
// float64, map[string]any, []any) into the canonical host shapes. Values that
// are already canonical pass through unchanged.
//
// A whole JSON number cannot say whether the page wants int or float, so it is
// read as int64: the shape an int state field needs, and what a host that means
// float can write as 42.0. Numbers that already arrived as a Go float64 (a
// host struct's own field) are left alone.
func HostValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, e := range t {
			t[k] = HostValue(e)
		}
		return t
	case []any:
		for i, e := range t {
			t[i] = HostValue(e)
		}
		return t
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i
		}
		f, err := t.Float64()
		if err != nil {
			return t.String()
		}
		return f
	case int:
		return int64(t)
	default:
		return v
	}
}

// Text renders a decoded value as the script string form: numbers without an
// exponent, other values as compact JSON.
func Text(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case json.Number:
		return t.String()
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// Int reads a decoded value as an int64; anything unparseable is 0.
func Int(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case float64:
		return int64(t)
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i
		}
		f, err := t.Float64()
		if err != nil {
			return 0
		}
		return int64(f)
	case string:
		i, err := strconv.ParseInt(t, 10, 64)
		if err != nil {
			return 0
		}
		return i
	}
	return 0
}

// Bool reads a decoded value as a bool; "true" and "1" count as true.
func Bool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		b, err := strconv.ParseBool(t)
		return err == nil && b
	case int64:
		return t != 0
	case float64:
		return t != 0
	}
	return false
}

// Strings reads a decoded list (or a single value) as a []string.
func Strings(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			out = append(out, Text(e))
		}
		return out
	case nil:
		return nil
	default:
		return []string{Text(v)}
	}
}

// First returns the first of keys that is present and non-nil, or nil. Service
// answers name the same fact differently from endpoint to endpoint; hosts pick
// the first spelling rather than hand-writing the loop.
func First(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v
		}
	}
	return nil
}

// FieldText reads First(m, keys...) as script text.
func FieldText(m map[string]any, keys ...string) string { return Text(First(m, keys...)) }

// FieldInt reads First(m, keys...) as an int64.
func FieldInt(m map[string]any, keys ...string) int64 { return Int(First(m, keys...)) }
