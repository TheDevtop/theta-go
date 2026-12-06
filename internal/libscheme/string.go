package libscheme

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

func concat(a []any) (any, error) {
	var b strings.Builder
	for i := range a {
		s, err := arg[string]("concat", a, i)
		if err != nil {
			return nil, err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// (fmt format args...) supports %d, %s, %v and %%; %v prints any value as the reader would read it.
func format(a []any) (any, error) {
	if len(a) == 0 {
		return nil, fmt.Errorf("fmt wants at least 1 argument, got 0")
	}
	f, err := arg[string]("fmt", a, 0)
	if err != nil {
		return nil, err
	}
	args := a[1:]
	out := make([]any, 0, len(args))
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		i++
		if i == len(f) {
			return nil, fmt.Errorf("fmt: trailing %% in %q", f)
		}
		if f[i] == '%' {
			continue
		}
		n := len(out)
		if n == len(args) {
			return nil, fmt.Errorf("fmt: missing argument for %%%c", f[i])
		}
		switch f[i] {
		case 'd':
			v, err := arg[int]("fmt", args, n)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		case 's':
			v, err := arg[string]("fmt", args, n)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		case 'v':
			out = append(out, show(args[n]))
		default:
			return nil, fmt.Errorf("fmt: unknown verb %%%c", f[i])
		}
	}
	if len(out) != len(args) {
		return nil, fmt.Errorf("fmt: %d arguments for %d verbs", len(args), len(out))
	}
	return fmt.Sprintf(f, out...), nil
}

// (substring s start end) takes bytes [start, end).
func substring(a []any) (any, error) {
	if err := arity("substring", a, 3); err != nil {
		return nil, err
	}
	s, err := arg[string]("substring", a, 0)
	if err != nil {
		return nil, err
	}
	n, err := ints("substring", a[1:])
	if err != nil {
		return nil, err
	}
	start, end := n[0], n[1]
	if start < 0 || start > end || end > len(s) {
		return nil, fmt.Errorf("substring: range [%d, %d) out of bounds for length %d", start, end, len(s))
	}
	return s[start:end], nil
}

func tostring(a []any) (any, error) {
	if err := arity("symbol->string", a, 1); err != nil {
		return nil, err
	}
	s, err := arg[Symbol]("symbol->string", a, 0)
	if err != nil {
		return nil, err
	}
	return string(s), nil
}

func itoa(a []any) (any, error) {
	if err := arity("number->string", a, 1); err != nil {
		return nil, err
	}
	n, err := arg[int]("number->string", a, 0)
	if err != nil {
		return nil, err
	}
	return strconv.Itoa(n), nil
}

// atoi accepts exactly what the reader accepts as a number literal.
func atoi(a []any) (any, error) {
	if err := arity("string->number", a, 1); err != nil {
		return nil, err
	}
	s, err := arg[string]("string->number", a, 0)
	if err != nil {
		return nil, err
	}
	v, err := bishop.Unmarshal(s)
	if err != nil || len(v) != 1 {
		return nil, fmt.Errorf("string->number: bad number %q", s)
	}
	n, ok := v[0].(int)
	if !ok {
		return nil, fmt.Errorf("string->number: bad number %q", s)
	}
	return n, nil
}
