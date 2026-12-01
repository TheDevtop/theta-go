package bishop

import (
	"errors"
	"fmt"
)

type (
	Builtin func(args []any) (any, error)

	Lambda struct {
		params []Symbol
		body   any
		env    *Env
	}

	// form runs a special form on its unevaluated arguments. A non-nil
	// returned Env means the result is an expression still to be
	// evaluated in that Env, which lets Eval loop on tail positions
	// instead of recursing.
	form func(args []any, env *Env) (any, *Env, error)
)

// Eval evaluates x in env.
func Eval(x any, env *Env) (any, error) {
	for {
		var l []any
		switch v := x.(type) {
		case Symbol:
			return env.Get(v)
		case []any:
			l = v
		default:
			return x, nil
		}
		if len(l) == 0 {
			return l, nil
		}

		if s, ok := l[0].(Symbol); ok {
			if f := special(s); f != nil {
				v, next, err := f(l[1:], env)
				if err != nil {
					return nil, err
				}
				if next == nil {
					return v, nil
				}
				x, env = v, next
				continue
			}
		}

		f, err := Eval(l[0], env)
		if err != nil {
			return nil, err
		}
		args := make([]any, len(l)-1)
		for i, a := range l[1:] {
			if args[i], err = Eval(a, env); err != nil {
				return nil, err
			}
		}
		fn, ok := f.(*Lambda)
		if !ok {
			return Apply(f, args)
		}
		if env, err = fn.bind(args); err != nil {
			return nil, err
		}
		x = fn.body
	}
}

// Apply calls procedure f with already evaluated args.
func Apply(f any, args []any) (any, error) {
	switch f := f.(type) {
	case Builtin:
		return f(args)
	case *Lambda:
		env, err := f.bind(args)
		if err != nil {
			return nil, err
		}
		return Eval(f.body, env)
	}
	return nil, fmt.Errorf("%s is not a procedure", show(f))
}

// bind returns a scope for one call of l with its params bound to args.
func (l *Lambda) bind(args []any) (*Env, error) {
	if len(args) != len(l.params) {
		return nil, fmt.Errorf("procedure wants %d arguments, got %d", len(l.params), len(args))
	}
	env := NewEnv(l.env)
	for i, p := range l.params {
		env.Set(p, args[i])
	}
	return env, nil
}

// Truthy reports whether v counts as true: only 0 is false.
func Truthy(v any) bool {
	n, ok := v.(int)
	return !ok || n != 0
}

func special(s Symbol) form {
	switch s {
	case "quote":
		return quote
	case "if":
		return iff
	case "define", "def":
		return define
	case "lambda", "fn":
		return lambda
	case "begin":
		return begin
	case "let":
		return let
	case "cond":
		return cond
	case "and":
		return and
	case "or":
		return or
	}
	return nil
}

// (quote x)
func quote(args []any, env *Env) (any, *Env, error) {
	if len(args) != 1 {
		return nil, nil, errors.New("quote wants 1 argument")
	}
	return args[0], nil, nil
}

// (if test then [else])
func iff(args []any, env *Env) (any, *Env, error) {
	if len(args) != 2 && len(args) != 3 {
		return nil, nil, errors.New("if wants 2 or 3 arguments")
	}
	t, err := Eval(args[0], env)
	if err != nil {
		return nil, nil, err
	}
	if Truthy(t) {
		return args[1], env, nil
	}
	if len(args) == 3 {
		return args[2], env, nil
	}
	return 0, nil, nil
}

// (define sym expr) yields sym.
func define(args []any, env *Env) (any, *Env, error) {
	if len(args) != 2 {
		return nil, nil, errors.New("define wants 2 arguments")
	}
	s, ok := args[0].(Symbol)
	if !ok {
		return nil, nil, fmt.Errorf("define: %s is not a symbol", show(args[0]))
	}
	v, err := Eval(args[1], env)
	if err != nil {
		return nil, nil, err
	}
	env.Set(s, v)
	return s, nil, nil
}

// (lambda (params...) body)
func lambda(args []any, env *Env) (any, *Env, error) {
	if len(args) != 2 {
		return nil, nil, errors.New("lambda wants 2 arguments")
	}
	l, ok := args[0].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("lambda: %s is not a parameter list", show(args[0]))
	}
	params := make([]Symbol, len(l))
	for i, p := range l {
		if params[i], ok = p.(Symbol); !ok {
			return nil, nil, fmt.Errorf("lambda: %s is not a symbol", show(p))
		}
	}
	return &Lambda{params: params, body: args[1], env: env}, nil, nil
}

// (begin expr...)
func begin(args []any, env *Env) (any, *Env, error) {
	if len(args) == 0 {
		return 0, nil, nil
	}
	for _, a := range args[:len(args)-1] {
		if _, err := Eval(a, env); err != nil {
			return nil, nil, err
		}
	}
	return args[len(args)-1], env, nil
}

// (let ((sym expr)...) body)
func let(args []any, env *Env) (any, *Env, error) {
	if len(args) != 2 {
		return nil, nil, errors.New("let wants 2 arguments")
	}
	binds, ok := args[0].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("let: %s is not a binding list", show(args[0]))
	}
	scope := NewEnv(env)
	for _, b := range binds {
		p, ok := b.([]any)
		if !ok || len(p) != 2 {
			return nil, nil, fmt.Errorf("let: bad binding %s", show(b))
		}
		s, ok := p[0].(Symbol)
		if !ok {
			return nil, nil, fmt.Errorf("let: %s is not a symbol", show(p[0]))
		}
		// Inits see the outer env, not each other.
		v, err := Eval(p[1], env)
		if err != nil {
			return nil, nil, err
		}
		scope.Set(s, v)
	}
	return args[1], scope, nil
}

// (cond (test expr)... [(else expr)])
func cond(args []any, env *Env) (any, *Env, error) {
	for _, c := range args {
		p, ok := c.([]any)
		if !ok || len(p) != 2 {
			return nil, nil, fmt.Errorf("cond: bad clause %s", show(c))
		}
		if p[0] == Symbol("else") {
			return p[1], env, nil
		}
		t, err := Eval(p[0], env)
		if err != nil {
			return nil, nil, err
		}
		if Truthy(t) {
			return p[1], env, nil
		}
	}
	return 0, nil, nil
}

// (and expr...) yields 0 at the first false value, else the last value.
func and(args []any, env *Env) (any, *Env, error) {
	if len(args) == 0 {
		return 1, nil, nil
	}
	for _, a := range args[:len(args)-1] {
		v, err := Eval(a, env)
		if err != nil {
			return nil, nil, err
		}
		if !Truthy(v) {
			return v, nil, nil
		}
	}
	return args[len(args)-1], env, nil
}

// (or expr...) yields the first true value, else the last value.
func or(args []any, env *Env) (any, *Env, error) {
	if len(args) == 0 {
		return 0, nil, nil
	}
	for _, a := range args[:len(args)-1] {
		v, err := Eval(a, env)
		if err != nil {
			return nil, nil, err
		}
		if Truthy(v) {
			return v, nil, nil
		}
	}
	return args[len(args)-1], env, nil
}

// show formats v for error messages.
func show(v any) string {
	s, err := Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return s
}
