package libscheme

import "github.com/TheDevtop/theta-go/internal/bishop"

func box(a []any) (any, error) {
	if err := arity("box", a, 1); err != nil {
		return nil, err
	}
	return &bishop.Box{Val: a[0]}, nil
}

func unbox(a []any) (any, error) {
	if err := arity("unbox", a, 1); err != nil {
		return nil, err
	}
	b, err := arg[*bishop.Box]("unbox", a, 0)
	if err != nil {
		return nil, err
	}
	return b.Val, nil
}

// (set-box! b v) stores v in b and yields v.
func setbox(a []any) (any, error) {
	if err := arity("set-box!", a, 2); err != nil {
		return nil, err
	}
	b, err := arg[*bishop.Box]("set-box!", a, 0)
	if err != nil {
		return nil, err
	}
	b.Val = a[1]
	return a[1], nil
}
