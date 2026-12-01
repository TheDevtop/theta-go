package libscheme

import (
	"fmt"
	"slices"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

// Lists are never mutated, so results may share backing arrays.

func list(a []any) (any, error) {
	if a == nil {
		return []any{}, nil
	}
	return a, nil
}

func cons(a []any) (any, error) {
	if err := arity("cons", a, 2); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("cons", a, 1)
	if err != nil {
		return nil, err
	}
	return append([]any{a[0]}, l...), nil
}

func car(a []any) (any, error) {
	l, err := nonempty("car", a)
	if err != nil {
		return nil, err
	}
	return l[0], nil
}

func cdr(a []any) (any, error) {
	l, err := nonempty("cdr", a)
	if err != nil {
		return nil, err
	}
	return l[1:], nil
}

func nonempty(name string, a []any) ([]any, error) {
	if err := arity(name, a, 1); err != nil {
		return nil, err
	}
	l, err := arg[[]any](name, a, 0)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, fmt.Errorf("%s of empty list", name)
	}
	return l, nil
}

// len counts list elements, or string bytes.
func length(a []any) (any, error) {
	if err := arity("len", a, 1); err != nil {
		return nil, err
	}
	switch v := a[0].(type) {
	case []any:
		return len(v), nil
	case string:
		return len(v), nil
	}
	return nil, fmt.Errorf("len: %s is not a list or string", show(a[0]))
}

func appendl(a []any) (any, error) {
	out := []any{}
	for i := range a {
		l, err := arg[[]any]("append", a, i)
		if err != nil {
			return nil, err
		}
		out = append(out, l...)
	}
	return out, nil
}

func reverse(a []any) (any, error) {
	if err := arity("reverse", a, 1); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("reverse", a, 0)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(l)
	slices.Reverse(out)
	return out, nil
}

// (nth list i), zero-based.
func nth(a []any) (any, error) {
	if err := arity("nth", a, 2); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("nth", a, 0)
	if err != nil {
		return nil, err
	}
	i, err := arg[int]("nth", a, 1)
	if err != nil {
		return nil, err
	}
	if i < 0 || i >= len(l) {
		return nil, fmt.Errorf("nth: index %d out of range for length %d", i, len(l))
	}
	return l[i], nil
}

// (map f list)
func mapl(a []any) (any, error) {
	if err := arity("map", a, 2); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("map", a, 1)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(l))
	for i, v := range l {
		if out[i], err = bishop.Apply(a[0], []any{v}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// (filter f list) keeps the elements for which f is true.
func filter(a []any) (any, error) {
	if err := arity("filter", a, 2); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("filter", a, 1)
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, v := range l {
		t, err := bishop.Apply(a[0], []any{v})
		if err != nil {
			return nil, err
		}
		if bishop.Truthy(t) {
			out = append(out, v)
		}
	}
	return out, nil
}

// (fold f init list) is a left fold calling (f acc x). The last call is
// in tail position.
func fold(a []any) (any, error) {
	if err := arity("fold", a, 3); err != nil {
		return nil, err
	}
	l, err := arg[[]any]("fold", a, 2)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return a[1], nil
	}
	acc := a[1]
	for _, v := range l[:len(l)-1] {
		if acc, err = bishop.Apply(a[0], []any{acc, v}); err != nil {
			return nil, err
		}
	}
	return bishop.Tail{F: a[0], Args: []any{acc, l[len(l)-1]}}, nil
}
