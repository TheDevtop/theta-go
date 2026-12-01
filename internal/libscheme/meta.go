package libscheme

import (
	"errors"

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

// (apply f list)
func apply(a []any) (any, error) {
	if err := arity("apply", a, 2); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("apply", a, 1)
	if err != nil {
		return nil, err
	}
	return bishop.Apply(a[0], l)
}

// evaluator returns eval bound to env: (eval x) evaluates x there.
func evaluator(env *bishop.Env) bishop.Builtin {
	return func(a []any) (any, error) {
		if err := arity("eval", a, 1); err != nil {
			return nil, err
		}
		return bishop.Eval(a[0], env)
	}
}
