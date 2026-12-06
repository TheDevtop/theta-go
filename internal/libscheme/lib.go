// Package libscheme provides the builtin procedures for bishop.
package libscheme

import (
	"fmt"
	"slices"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

type Symbol = bishop.Symbol

// Load binds every builtin in env.
func Load(env *bishop.Env) {
	lib := map[Symbol]bishop.Builtin{
		"+":   add,
		"-":   sub,
		"*":   mul,
		"/":   divide("/", func(x, y int) any { return x / y }),
		"%":   divide("%", func(x, y int) any { return x % y }),
		"/%":  divide("/%", func(x, y int) any { return []any{x / y, x % y} }),
		"min": extreme("min", slices.Min[[]int]),
		"max": extreme("max", slices.Max[[]int]),

		"&":  bit("&", func(x, y int) int { return x & y }),
		"|":  bit("|", func(x, y int) int { return x | y }),
		"^":  bit("^", func(x, y int) int { return x ^ y }),
		"<<": shift("<<", func(x, y int) int { return x << y }),
		">>": shift(">>", func(x, y int) int { return x >> y }),
		"~":  complement,

		"=":   eq,
		"<":   order("<", func(c int) bool { return c < 0 }),
		">":   order(">", func(c int) bool { return c > 0 }),
		"<=":  order("<=", func(c int) bool { return c <= 0 }),
		">=":  order(">=", func(c int) bool { return c >= 0 }),
		"not": not,
		"eq?": eq,

		"list":    list,
		"cons":    cons,
		"car":     car,
		"cdr":     cdr,
		"null?":   null,
		"len":     length,
		"append":  appendl,
		"reverse": reverse,
		"nth":     nth,
		"map":     mapl,
		"filter":  filter,
		"fold":    fold,

		"number?":    is[int]("number?"),
		"string?":    is[string]("string?"),
		"symbol?":    is[Symbol]("symbol?"),
		"list?":      is[[]any]("list?"),
		"procedure?": procedure,
		"box?":       is[*bishop.Box]("box?"),
		"empty?":     empty,

		"concat":         concat,
		"fmt":            format,
		"substring":      substring,
		"symbol->string": tostring,
		"number->string": itoa,
		"string->number": atoi,

		"box":      box,
		"unbox":    unbox,
		"set-box!": setbox,

		"error":   raise,
		"apply":   apply,
		"partial": partial,
		"|>":      pipe,
		"load":    load(env),
	}
	for s, f := range lib {
		env.Set(s, f)
	}
}

func arity(name string, a []any, n int) error {
	if len(a) != n {
		return fmt.Errorf("%s wants %d arguments, got %d", name, n, len(a))
	}
	return nil
}

// arg asserts that a[i] has type T.
func arg[T any](name string, a []any, i int) (T, error) {
	v, ok := a[i].(T)
	if !ok {
		var zero T
		return zero, fmt.Errorf("%s: %s is not a %s", name, show(a[i]), typename(zero))
	}
	return v, nil
}

func show(v any) string {
	s, err := bishop.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return s
}

func typename(v any) string {
	switch v.(type) {
	case int:
		return "number"
	case string:
		return "string"
	case Symbol:
		return "symbol"
	case []any:
		return "list"
	case *bishop.Box:
		return "box"
	}
	return "value"
}

func ints(name string, a []any) ([]int, error) {
	n := make([]int, len(a))
	for i := range a {
		v, err := arg[int](name, a, i)
		if err != nil {
			return nil, err
		}
		n[i] = v
	}
	return n, nil
}

func bool2int(b bool) int {
	if b {
		return 1
	}
	return 0
}

// binary builds a builtin over exactly two ints.
func binary(name string, op func(x, y int) (any, error)) bishop.Builtin {
	return func(a []any) (any, error) {
		if err := arity(name, a, 2); err != nil {
			return nil, err
		}
		n, err := ints(name, a)
		if err != nil {
			return nil, err
		}
		return op(n[0], n[1])
	}
}
