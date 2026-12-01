package libscheme

import (
	"errors"
	"fmt"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

// Arithmetic wraps on overflow, as Go's int does.

func add(a []any) (any, error) {
	n, err := ints("+", a)
	if err != nil {
		return nil, err
	}
	sum := 0
	for _, v := range n {
		sum += v
	}
	return sum, nil
}

func mul(a []any) (any, error) {
	n, err := ints("*", a)
	if err != nil {
		return nil, err
	}
	prod := 1
	for _, v := range n {
		prod *= v
	}
	return prod, nil
}

// (- x) negates; (- x y...) subtracts left to right.
func sub(a []any) (any, error) {
	n, err := ints("-", a)
	if err != nil {
		return nil, err
	}
	if len(n) == 0 {
		return nil, errors.New("- wants at least 1 argument")
	}
	if len(n) == 1 {
		return -n[0], nil
	}
	diff := n[0]
	for _, v := range n[1:] {
		diff -= v
	}
	return diff, nil
}

// divide truncates toward zero, as Go does.
func divide(name string, op func(x, y int) any) bishop.Builtin {
	return binary(name, func(x, y int) (any, error) {
		if y == 0 {
			return nil, fmt.Errorf("%s: division by zero", name)
		}
		return op(x, y), nil
	})
}

func extreme(name string, pick func([]int) int) bishop.Builtin {
	return func(a []any) (any, error) {
		if len(a) == 0 {
			return nil, fmt.Errorf("%s wants at least 1 argument", name)
		}
		n, err := ints(name, a)
		if err != nil {
			return nil, err
		}
		return pick(n), nil
	}
}
