// Package core3 is a headless runtime for Risor v3 programs.
//
// Risor v3 is a small typed expression language: a program is a list of
// const bindings followed by one final expression, and everything with a side
// effect is a host function the embedder declares. core3 wraps the v3 Go API
// for command-line style hosts that have no window: it builds an environment,
// adds a few standard host functions (print, strings, filepath, os), compiles a
// source text, runs it under a context, and renders diagnostics with the
// source line and a caret.
//
//	rt, _ := core3.New(core3.WithDecls(myDecls...))
//	prog, err := rt.Compile(src, "run.script")
//	if err != nil { fmt.Fprint(os.Stderr, core3.Pretty(err)); return }
//	out, err := prog.Run(ctx, risor.Map{"app": myHandle})
//
// A host function runs when its const binding is evaluated, in source order,
// so a program performs side effects with lines such as
//
//	const _ = print("hello");
//
// core3 sets no run deadline: host calls may block for minutes. The context
// passed to Run cancels a host function that takes a context.Context first.
package core3
