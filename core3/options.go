package core3

import (
	"io"
	"os"
	"time"

	risor "github.com/deepnoodle-ai/risor/go/v3"
)

type config struct {
	decls    []risor.Decl
	groups   []string
	limits   risor.Limits
	stdout   io.Writer
	stderr   io.Writer
	noMods   map[string]bool
	userVars map[string]any
}

// Option configures New.
type Option func(*config)

func defaultConfig() *config {
	return &config{
		groups: []string{"json", "time", "math", "base64"},
		limits: DefaultLimits(),
		stdout: os.Stdout,
		stderr: os.Stderr,
		noMods: map[string]bool{},
	}
}

// DefaultLimits are the limits of a headless run: generous step and
// allocation budgets and no deadline, because host calls (uploads, jobs) may
// block for a long time. Cancel a run through its context instead.
func DefaultLimits() risor.Limits {
	return risor.Limits{
		Steps:         50_000_000,
		Allocation:    50_000_000,
		Deadline:      0,
		CheckDeadline: 5 * time.Second,
	}
}

// WithDecls adds the host's own declarations: variables, functions and opaque
// types (risor.Var, risor.Func, risor.Methods ...).
func WithDecls(d ...risor.Decl) Option {
	return func(c *config) { c.decls = append(c.decls, d...) }
}

// WithGroups replaces the library groups that are switched on (default:
// json, time, math, base64).
func WithGroups(names ...string) Option {
	return func(c *config) { c.groups = append([]string(nil), names...) }
}

// WithLimits replaces DefaultLimits.
func WithLimits(l risor.Limits) Option { return func(c *config) { c.limits = l } }

// WithStdout sets where print writes (default os.Stdout).
func WithStdout(w io.Writer) Option { return func(c *config) { c.stdout = w } }

// WithStderr sets where eprint writes (default os.Stderr).
func WithStderr(w io.Writer) Option { return func(c *config) { c.stderr = w } }

// WithoutModules turns off standard modules by name: "strings", "filepath",
// "os".
func WithoutModules(names ...string) Option {
	return func(c *config) {
		for _, n := range names {
			c.noMods[n] = true
		}
	}
}
