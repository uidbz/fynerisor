package core3

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func evalStr(t *testing.T, src string) any {
	t.Helper()
	rt, _, _ := newRT(t)
	v, err := rt.Run(context.Background(), src, "t", nil)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return v
}

func TestStringsModule(t *testing.T) {
	cases := map[string]any{
		`strings.trim("  a b ")`:                    "a b",
		`strings.split("a,b,c", ",")[1]`:            "b",
		`strings.join(["x", "y"], "-")`:             "x-y",
		`strings.replace("aXbX", "X", "_")`:         "a_b_",
		`strings.hasPrefix("app-1", "app")`:       true,
		`strings.upper("ab") + strings.lower("CD")`: "ABcd",
		`strings.trimSuffix("a.risor", ".risor")`:   "a",
		`strings.repeat("ab", 3)`:                   "ababab",
		`len(strings.fields(" a  b c "))`:           int64(3),
	}
	for src, want := range cases {
		if got := evalStr(t, src); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s = %#v, want %#v", src, got, want)
		}
	}
}

func TestFilepathAndOS(t *testing.T) {
	if got := evalStr(t, `filepath.join("a", "b", "c.txt")`); got != filepath.Join("a", "b", "c.txt") {
		t.Errorf("join = %v", got)
	}
	if got := evalStr(t, `filepath.ext("x/y.tar")`); got != ".tar" {
		t.Errorf("ext = %v", got)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "f.txt"), []byte("hi"), 0o644)
	t.Setenv("CORE3_T", "v")
	if got := evalStr(t, `os.env("CORE3_T")`); got != "v" {
		t.Errorf("env = %v", got)
	}
	if got := evalStr(t, `os.readFile("`+filepath.ToSlash(filepath.Join(dir, "f.txt"))+`")`); got != "hi" {
		t.Errorf("readFile = %v", got)
	}
	if got := evalStr(t, `os.exists("`+filepath.ToSlash(dir)+`/nope")`); got != false {
		t.Errorf("exists = %v", got)
	}
	rt, _, _ := newRT(t)
	_, err := rt.Run(context.Background(), `os.readFile("/nonexistent/zzz")`, "t", nil)
	if err == nil || !strings.Contains(err.Error(), "function-error") {
		t.Errorf("err = %v", err)
	}
}

func TestNowAndGroups(t *testing.T) {
	if s, _ := evalStr(t, `now()`).(string); !strings.HasSuffix(s, "Z") {
		t.Errorf("now = %q", s)
	}
	if got := evalStr(t, `json.stringify({a: 1})`); got != `{"a":1}` {
		t.Errorf("json = %v", got)
	}
}

func TestWithoutModules(t *testing.T) {
	rt, _, _ := newRT(t, WithoutModules("os"))
	if _, err := rt.Compile(`os.cwd()`, "t"); err == nil {
		t.Error("os must be absent")
	}
}
