package core3

import (
	"context"
	"fmt"

	risor "github.com/deepnoodle-ai/risor/go/v3"
)

// Runtime is a configured Risor v3 environment. It is safe for concurrent
// use: Compile and Run do not change it.
type Runtime struct {
	env  *risor.Env
	vars map[string]any // standard module handles, merged into every run
}

// Program is a compiled source, ready to run any number of times.
type Program struct {
	rt   *Runtime
	prog *risor.Program
	name string
	src  string
}

// New builds a Runtime with print, eprint, the standard modules and the
// library groups, plus the host's own declarations.
func New(opts ...Option) (*Runtime, error) {
	c := defaultConfig()
	for _, o := range opts {
		o(c)
	}
	decls := []risor.Decl{
		c.limits,
		risor.Groups(c.groups...),
		printFunc("print", c.stdout),
		printFunc("eprint", c.stderr),
	}
	vars := map[string]any{}
	for _, m := range standardModules() {
		if c.noMods[m.name] {
			continue
		}
		decls = append(decls, m.decls...)
		vars[m.name] = m.value
	}
	decls = append(decls, nowFunc())
	decls = append(decls, c.decls...)
	env, err := risor.NewEnv(decls...)
	if err != nil {
		return nil, fmt.Errorf("core3: %w", err)
	}
	return &Runtime{env: env, vars: vars}, nil
}

// Compile parses and checks src. name appears in diagnostics. Every
// mistake the checker can find (unknown names, wrong argument types, a
// missing method) is reported here, before any host function has run.
func (r *Runtime) Compile(src, name string) (*Program, error) {
	expr, err := risor.Parse(src)
	if err != nil {
		return nil, &Error{Name: name, Src: src, Err: err}
	}
	prog, err := r.env.Compile(expr)
	if err != nil {
		return nil, &Error{Name: name, Src: src, Err: err}
	}
	return &Program{rt: r, prog: prog, name: name, src: src}, nil
}

// Run compiles and runs src once.
func (r *Runtime) Run(ctx context.Context, src, name string, vars map[string]any) (any, error) {
	p, err := r.Compile(src, name)
	if err != nil {
		return nil, err
	}
	return p.Run(ctx, vars)
}

// Run executes the program. vars supplies the values of the host's declared
// variables; the standard module handles are added. A run error is an *Error.
func (p *Program) Run(ctx context.Context, vars map[string]any) (any, error) {
	all := make(risor.Map, len(vars)+len(p.rt.vars))
	for k, v := range p.rt.vars {
		all[k] = v
	}
	for k, v := range vars {
		all[k] = v
	}
	out, err := p.prog.Run(ctx, all)
	if err != nil {
		return nil, &Error{Name: p.name, Src: p.src, Err: err}
	}
	return out, nil
}
