package cmdutil

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/alecthomas/kong"
)

type exitPanic int

// Execute parses args against root, runs the selected command and returns the exit code. It is the single
// execution path shared by cli.Main and testutil.Run. root must contain a Globals field (usually embedded).
// Errors are written to stderr as one JSON object.
func Execute(root any, args []string, io IO, opts ...kong.Option) (code int) {
	if io.Ctx == nil {
		io.Ctx = context.Background()
	}
	env := &Env{IO: io, Ctx: io.Ctx}
	env.Globals = findGlobals(root)
	if env.Globals == nil {
		panic("cmdutil.Execute: root has no cmdutil.Globals field")
	}

	defer func() {
		if r := recover(); r != nil {
			if c, ok := r.(exitPanic); ok {
				code = int(c)
				return
			}
			panic(r)
		}
	}()

	base := []kong.Option{
		kong.Name("mealie"),
		kong.Description("Command line client for the Mealie recipe manager API."),
		kong.Writers(io.Stdout, io.Stderr),
		kong.Exit(func(c int) { panic(exitPanic(c)) }),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true, NoExpandSubcommands: true}),
		kong.Bind(env),
	}
	parser, err := kong.New(root, append(base, opts...)...)
	if err != nil {
		return env.fail(Internalf("building command line: %v", err))
	}
	kctx, err := parser.Parse(args)
	if err != nil {
		var ce *Error
		if errors.As(err, &ce) {
			return env.fail(ce)
		}
		var pe *kong.ParseError
		msg := err.Error()
		if errors.As(err, &pe) {
			msg = pe.Error()
		}
		return env.fail(Usagef("%s (see 'mealie --help')", msg))
	}
	if node := kctx.Selected(); node != nil && node.Target.IsValid() && node.Target.CanAddr() {
		target := node.Target.Addr().Interface()
		if op, ok := target.(Operation); ok {
			if ids := op.OperationIDs(); len(ids) == 1 {
				env.Operation = ids[0]
			}
		}
		if t, ok := target.(Tabular); ok {
			env.columns = t.Columns()
		}
		if o, ok := target.(outputter); ok {
			env.outPath = o.OutPath()
		}
	}
	if err := kctx.Run(env); err != nil {
		return env.fail(err)
	}
	return 0
}

func (e *Env) fail(err error) int {
	ce := AsError(err)
	if ce.Operation == "" {
		ce.Operation = e.Operation
	}
	b, _ := json.Marshal(map[string]any{"error": ce})
	fmt.Fprintln(e.Stderr, string(b))
	return ce.ExitCode()
}

func findGlobals(root any) *Globals {
	v := reflect.ValueOf(root)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return nil
	}
	v = v.Elem()
	gt := reflect.TypeOf(Globals{})
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).Type == gt {
			return v.Field(i).Addr().Interface().(*Globals)
		}
	}
	return nil
}
