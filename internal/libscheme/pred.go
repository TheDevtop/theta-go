package libscheme

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

// order compares two numbers, or two strings byte by byte.
func order(name string, ok func(c int) bool) bishop.Builtin {
	return func(a []any) (any, error) {
		if err := arity(name, a, 2); err != nil {
			return nil, err
		}
		var c int
		switch x := a[0].(type) {
		case int:
			y, err := arg[int](name, a, 1)
			if err != nil {
				return nil, err
			}
			c = cmp.Compare(x, y)
		case string:
			y, err := arg[string](name, a, 1)
			if err != nil {
				return nil, err
			}
			c = strings.Compare(x, y)
		default:
			return nil, fmt.Errorf("%s: %s is not a number or string", name, show(a[0]))
		}
		return bool2int(ok(c)), nil
	}
}

func eq(a []any) (any, error) {
	if err := arity("eq?", a, 2); err != nil {
		return nil, err
	}
	return bool2int(equal(a[0], a[1])), nil
}

// equal compares lists element by element. Builtins are Go funcs, which
// cannot be compared, so they are never equal; lambdas compare by identity.
func equal(x, y any) bool {
	switch x := x.(type) {
	case []any:
		l, ok := y.([]any)
		if !ok || len(x) != len(l) {
			return false
		}
		for i := range x {
			if !equal(x[i], l[i]) {
				return false
			}
		}
		return true
	case bishop.Builtin:
		return false
	}
	if _, ok := y.(bishop.Builtin); ok {
		return false
	}
	return x == y
}

func not(a []any) (any, error) {
	if err := arity("not", a, 1); err != nil {
		return nil, err
	}
	return bool2int(!bishop.Truthy(a[0])), nil
}

func null(a []any) (any, error) {
	if err := arity("null?", a, 1); err != nil {
		return nil, err
	}
	l, ok := a[0].([]any)
	return bool2int(ok && len(l) == 0), nil
}

func empty(a []any) (any, error) {
	if err := arity("empty?", a, 1); err != nil {
		return nil, err
	}
	switch v := a[0].(type) {
	case []any:
		return bool2int(len(v) == 0), nil
	case string:
		return bool2int(len(v) == 0), nil
	}
	return nil, fmt.Errorf("empty?: %s is not a list or string", show(a[0]))
}

func is[T any](name string) bishop.Builtin {
	return func(a []any) (any, error) {
		if err := arity(name, a, 1); err != nil {
			return nil, err
		}
		_, ok := a[0].(T)
		return bool2int(ok), nil
	}
}

func procedure(a []any) (any, error) {
	if err := arity("procedure?", a, 1); err != nil {
		return nil, err
	}
	switch a[0].(type) {
	case bishop.Builtin, *bishop.Lambda:
		return 1, nil
	}
	return 0, nil
}
