package libscheme

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

// (error msg) stops evaluation with msg.
func raise(a []any) (any, error) {
	if err := arity("error", a, 1); err != nil {
		return nil, err
	}
	s, err := arg[string]("error", a, 0)
	if err != nil {
		return nil, err
	}
	return nil, errors.New(s)
}

// (apply f list) calls f in tail position.
func apply(a []any) (any, error) {
	if err := arity("apply", a, 2); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("apply", a, 1)
	if err != nil {
		return nil, err
	}
	return bishop.Tail{F: a[0], Args: l}, nil
}

// (partial f x...) returns f with its first arguments fixed to x...
// The returned procedure calls f in tail position.
func partial(a []any) (any, error) {
	if len(a) == 0 {
		return nil, errors.New("partial wants at least 1 argument")
	}
	f := a[0]
	switch f.(type) {
	case bishop.Builtin, *bishop.Lambda:
	default:
		return nil, fmt.Errorf("partial: %s is not a procedure", show(f))
	}
	// Clipped, so that appending the remaining arguments copies.
	bound := slices.Clip(a[1:])
	return bishop.Builtin(func(rest []any) (any, error) {
		return bishop.Tail{F: f, Args: append(bound, rest...)}, nil
	}), nil
}

// load returns (load name), which evaluates the file name in env and
// yields its last value. Builtins see no scope, so env is fixed here:
// definitions in the file, and in files it loads, are global.
func load(env *bishop.Env) bishop.Builtin {
	return func(a []any) (any, error) {
		if err := arity("load", a, 1); err != nil {
			return nil, err
		}
		name, err := arg[string]("load", a, 0)
		if err != nil {
			return nil, err
		}
		buf, err := os.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("load: %v", err)
		}
		exprs, err := bishop.Unmarshal(string(buf))
		if err != nil {
			return nil, fmt.Errorf("%s: %v", name, err)
		}
		var v any = 0
		for _, x := range exprs {
			if v, err = bishop.Eval(x, env); err != nil {
				return nil, fmt.Errorf("%s: %v", name, err)
			}
		}
		return v, nil
	}
}

// (|> x f...) passes x through each f in turn, left to right. The last
// call is in tail position.
func pipe(a []any) (any, error) {
	if len(a) == 0 {
		return nil, errors.New("|> wants at least 1 argument")
	}
	x, fs := a[0], a[1:]
	if len(fs) == 0 {
		return x, nil
	}
	var err error
	for _, f := range fs[:len(fs)-1] {
		if x, err = bishop.Apply(f, []any{x}); err != nil {
			return nil, err
		}
	}
	return bishop.Tail{F: fs[len(fs)-1], Args: []any{x}}, nil
}
