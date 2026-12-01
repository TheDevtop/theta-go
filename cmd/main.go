package main

/*
	Theta has three forms
	Args form: Read and eval the files named in args
	Stream form: Read and eval lisp code from stdin
	REPL form: Read and eval lines from the terminal

	Args and stream form print the value of the last expression.
	Theta uses the Bishop engine.
*/

import (
	"fmt"
	"io"
	"os"

	"github.com/TheDevtop/theta-go/internal/bishop"
	"github.com/TheDevtop/theta-go/internal/libscheme"
)

// main picks a form from the arguments and stdin, and exits 1 with a
// diagnostic on stderr if it fails.
func main() {
	var err error
	switch {
	case len(os.Args) > 1:
		err = files(os.Args[1:])
	case isterm(os.Stdin):
		err = repl()
	default:
		err = stream(os.Stdin)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "theta: %v\n", err)
		os.Exit(1)
	}
}

// newenv returns a global environment with the scheme library loaded.
func newenv() *bishop.Env {
	env := bishop.Global()
	libscheme.Load(env)
	return env
}

// run evaluates every expression in src and returns the last value, or
// nil when src holds none.
func run(src string, env *bishop.Env) (any, error) {
	exprs, err := bishop.Unmarshal(src)
	if err != nil {
		return nil, err
	}
	var v any
	for _, x := range exprs {
		if v, err = bishop.Eval(x, env); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// files evaluates each file in turn in one environment, so later files
// see the definitions of earlier ones.
func files(names []string) error {
	env := newenv()
	var last any
	for _, name := range names {
		buf, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		v, err := run(string(buf), env)
		if err != nil {
			return fmt.Errorf("%s: %v", name, err)
		}
		if v != nil {
			last = v
		}
	}
	return show(last)
}

// stream evaluates all of r in a fresh environment and prints the
// last value.
func stream(r io.Reader) error {
	buf, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	v, err := run(string(buf), newenv())
	if err != nil {
		return err
	}
	return show(v)
}

// show prints v on stdout; nil means there was nothing to evaluate.
func show(v any) error {
	if v == nil {
		return nil
	}
	s, err := bishop.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Println(s)
	return nil
}

// isterm reports whether f is a terminal rather than a file or pipe.
func isterm(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
