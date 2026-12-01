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

func tosymbol(a []any) (any, error) {
	if err := arity("string->symbol", a, 1); err != nil {
		return nil, err
	}
	s, err := arg[string]("string->symbol", a, 0)
	if err != nil {
		return nil, err
	}
	return Symbol(s), nil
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
