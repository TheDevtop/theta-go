package libscheme

import (
	"fmt"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

func bit(name string, op func(x, y int) int) bishop.Builtin {
	return binary(name, func(x, y int) (any, error) {
		return op(x, y), nil
	})
}

// shift rejects negative counts, on which Go panics. >> is arithmetic.
func shift(name string, op func(x, y int) int) bishop.Builtin {
	return binary(name, func(x, y int) (any, error) {
		if y < 0 {
			return nil, fmt.Errorf("%s: negative shift count %d", name, y)
		}
		return op(x, y), nil
	})
}

func complement(a []any) (any, error) {
	if err := arity("~", a, 1); err != nil {
		return nil, err
	}
	n, err := arg[int]("~", a, 0)
	if err != nil {
		return nil, err
	}
	return ^n, nil
}
