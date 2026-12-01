package bishop

import (
	"errors"
	"fmt"
	"slices"
)

type (
	Builtin func(args []any) (any, error)

	// Lambda is a procedure made by lambda. A variadic lambda has one
	// param, bound to the list of all its arguments.
	Lambda struct {
		params   []Symbol
		variadic bool
		body     any
		env      *Env
	}

	// Tail is returned by a builtin to have its caller call F with Args
	// in its place, so the call runs in tail position.
	Tail struct {
		F    any
		Args []any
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
		v, next, err := step(l, env)
		if err != nil {
			return nil, err
		}
		if next == nil {
			return v, nil
		}
		x, env = v, next
	}
}

// step evaluates the non-empty list l up to its tail position, with the
// same results as a form.
func step(l []any, env *Env) (any, *Env, error) {
	if s, ok := l[0].(Symbol); ok {
		if f := special(s); f != nil {
			return f(l[1:], env)
		}
	}
	f, err := Eval(l[0], env)
	if err != nil {
		return nil, nil, err
	}
	args := make([]any, len(l)-1)
	for i, a := range l[1:] {
		if args[i], err = Eval(a, env); err != nil {
			return nil, nil, err
		}
	}
	return call(f, args, true)
}

// call applies f to args, following any Tail a builtin returns, until it
// has a value or reaches a lambda body, with the same results as a form.
// owned reports that args is a fresh slice nobody else holds, so a
// lambda scope may keep it instead of a copy.
func call(f any, args []any, owned bool) (any, *Env, error) {
	for {
		switch fn := f.(type) {
		case *Lambda:
			env, err := fn.bind(args, owned)
			if err != nil {
				return nil, nil, err
			}
			return fn.body, env, nil
		case Builtin:
			v, err := fn(args)
			if err != nil {
				return nil, nil, err
			}
			t, ok := v.(Tail)
			if !ok {
				return v, nil, nil
			}
			// A builtin may hand back a slice it keeps or shares, such
			// as the list given to apply or the bound args of partial.
			f, args, owned = t.F, t.Args, false
		default:
			return nil, nil, fmt.Errorf("%s is not a procedure", show(f))
		}
	}
}

// Apply calls procedure f with already evaluated args. The caller keeps
// ownership of args.
func Apply(f any, args []any) (any, error) {
	v, env, err := call(f, args, false)
	if err != nil {
		return nil, err
	}
	if env == nil {
		return v, nil
	}
	return Eval(v, env)
}

// bind returns a scope for one call of l with its params bound to args.
// A define in the body writes to the scope's vals, so args is copied
// unless owned says no one else can see it.
func (l *Lambda) bind(args []any, owned bool) (*Env, error) {
	vals := args
	switch {
	case l.variadic:
		if args == nil {
			args = []any{}
		}
		vals = []any{args}
	case len(args) != len(l.params):
		return nil, fmt.Errorf("procedure wants %d arguments, got %d", len(l.params), len(args))
	case !owned:
		vals = slices.Clone(args)
	}
	// The scope shares params, which has no spare capacity, so a define
	// in the body appends to a copy, never to params itself. Owned args
	// come from step at exact length, so the same holds for vals.
	return &Env{syms: l.params, vals: vals, parent: l.env}, nil
}

// Truthy reports whether v counts as true: only 0 is false.
func Truthy(v any) bool {
	n, ok := v.(int)
	return !ok || n != 0
}

// IsSpecial reports whether s names a special form.
func IsSpecial(s Symbol) bool {
	return special(s) != nil
}

// special returns the form named s, or nil if s names none.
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
	case "eval":
		return eval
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

// (lambda (params...) body), or (lambda params body) to take any
// number of arguments as one list.
func lambda(args []any, env *Env) (any, *Env, error) {
	if len(args) != 2 {
		return nil, nil, errors.New("lambda wants 2 arguments")
	}
	if s, ok := args[0].(Symbol); ok {
		return &Lambda{params: []Symbol{s}, variadic: true, body: args[1], env: env}, nil, nil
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
	// Sized up front: the scope is built here, so its slices are its own.
	scope := &Env{
		syms:   make([]Symbol, 0, len(binds)),
		vals:   make([]any, 0, len(binds)),
		parent: env,
	}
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

// (eval expr) evaluates expr, then evaluates its value in the same scope.
func eval(args []any, env *Env) (any, *Env, error) {
	if len(args) != 1 {
		return nil, nil, errors.New("eval wants 1 argument")
	}
	v, err := Eval(args[0], env)
	if err != nil {
		return nil, nil, err
	}
	return v, env, nil
}

// show formats v for error messages.
func show(v any) string {
	s, err := Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return s
}
