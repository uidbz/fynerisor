package core3

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	risor "github.com/deepnoodle-ai/risor/go/v3"
)

type module struct {
	name  string
	decls []risor.Decl
	value any
}

// standardModules lists the host-function namespaces core3 offers. Each is
// one opaque handle bound to a global of its own name, so a program writes
// strings.trim(s). (v3 has no user modules; a handle's methods are the
// namespace.)
func standardModules() []module {
	return []module{
		{"strings", []risor.Decl{risor.Methods[*stringsMod]("Strings"), risor.Var("strings", "Strings")}, &stringsMod{}},
		{"filepath", []risor.Decl{risor.Methods[*filepathMod]("Filepath"), risor.Var("filepath", "Filepath")}, &filepathMod{}},
		{"os", []risor.Decl{risor.Methods[*osMod]("OS"), risor.Var("os", "OS")}, &osMod{}},
	}
}

// nowFunc is the plain function now(): the current time, RFC 3339 in UTC.
func nowFunc() risor.Decl {
	return risor.Func("now", func() string { return time.Now().UTC().Format(time.RFC3339) })
}

type stringsMod struct{}

func (*stringsMod) OpaqueType() string                     { return "Strings" }
func (*stringsMod) Trim(s string) string                   { return strings.TrimSpace(s) }
func (*stringsMod) TrimPrefix(s, p string) string          { return strings.TrimPrefix(s, p) }
func (*stringsMod) TrimSuffix(s, p string) string          { return strings.TrimSuffix(s, p) }
func (*stringsMod) Split(s, sep string) []string           { return strings.Split(s, sep) }
func (*stringsMod) Fields(s string) []string               { return strings.Fields(s) }
func (*stringsMod) Join(parts []string, sep string) string { return strings.Join(parts, sep) }
func (*stringsMod) Replace(s, old, repl string) string     { return strings.ReplaceAll(s, old, repl) }
func (*stringsMod) Contains(s, sub string) bool            { return strings.Contains(s, sub) }
func (*stringsMod) HasPrefix(s, p string) bool             { return strings.HasPrefix(s, p) }
func (*stringsMod) HasSuffix(s, p string) bool             { return strings.HasSuffix(s, p) }
func (*stringsMod) Upper(s string) string                  { return strings.ToUpper(s) }
func (*stringsMod) Lower(s string) string                  { return strings.ToLower(s) }
func (*stringsMod) Repeat(s string, n int64) string {
	if n < 0 || n > 1<<20 {
		return ""
	}
	return strings.Repeat(s, int(n))
}

type filepathMod struct{}

func (*filepathMod) OpaqueType() string           { return "Filepath" }
func (*filepathMod) Join(parts ...string) string  { return filepath.Join(parts...) }
func (*filepathMod) Base(p string) string         { return filepath.Base(p) }
func (*filepathMod) Dir(p string) string          { return filepath.Dir(p) }
func (*filepathMod) Ext(p string) string          { return filepath.Ext(p) }
func (*filepathMod) Abs(p string) (string, error) { return filepath.Abs(p) }
func (*filepathMod) Glob(pat string) ([]string, error) {
	m, err := filepath.Glob(pat)
	if m == nil {
		m = []string{}
	}
	return m, err
}

type osMod struct{}

func (*osMod) OpaqueType() string { return "OS" }

// Env is the value of an environment variable, "" when it is unset.
func (*osMod) Env(name string) string { return os.Getenv(name) }
func (*osMod) Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
func (*osMod) ReadFile(p string) (string, error) {
	b, err := os.ReadFile(p)
	return string(b), err
}
func (*osMod) ListDir(p string) ([]string, error) {
	es, err := os.ReadDir(p)
	names := make([]string, 0, len(es))
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names, err
}
func (*osMod) Cwd() (string, error) { return os.Getwd() }
