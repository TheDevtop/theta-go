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
