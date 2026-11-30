package knight

import (
	"errors"
	"fmt"
	"slices"

	"github.com/TheDevtop/theta-go/pkg/sexp"
)

type (
	Proc func(args []any) (any, error)

	// Builtin is a named Go procedure. Procedures are pointers so that
	// eq? can compare them; Go cannot compare funcs.
	Builtin struct {
		name string
		fn   Proc
	}

	Lambda struct {
		name   string // set by define and named let; "" if anonymous
		params []sexp.Symbol
		rest   sexp.Symbol // binds remaining args as a list; "" if none
		body   []any
		env    *Env
	}

	Env struct {
		vars  map[sexp.Symbol]any
		outer *Env
	}
)

// NewEnv returns a global environment holding the built-in procedures.
func NewEnv() *Env {
	env := newEnv(nil)
	for name, f := range builtins {
		env.vars[name] = &Builtin{name: string(name), fn: f}
	}
	return env
}

// Define binds s to v in e itself, shadowing any outer binding.
func (e *Env) Define(s sexp.Symbol, v any) {
	e.vars[s] = v
}

// Eval evaluates x in env. Tail positions (if branches, the last
// expression of a body, cond clause, and, or, eval, apply) loop instead of
// recursing, so tail-recursive Scheme procedures run in constant Go stack.
func Eval(x any, env *Env) (any, error) {
	for {
		var l []any
		switch v := x.(type) {
		case sexp.Symbol:
			return env.lookup(v)
		case sexp.Pair:
			return nil, errors.New("cannot evaluate dotted pair")
		case []any:
			l = v
		default:
			return x, nil
		}
		if len(l) == 0 {
			return nil, errors.New("cannot evaluate empty application")
		}

		var (
			err    error
			spread bool // apply: the last argument holds the rest
		)
		switch l[0] {
		case sexp.Symbol("quote"):
			if len(l) != 2 {
				return nil, errors.New("quote: want (quote x)")
			}
			return l[1], nil

		case sexp.Symbol("if"):
			if len(l) != 3 && len(l) != 4 {
				return nil, errors.New("if: want (if test then [else])")
			}
			c, err := Eval(l[1], env)
			if err != nil {
				return nil, err
			}
			if truthy(c) {
				x = l[2]
				continue
			}
			if len(l) == 3 {
				return nil, nil
			}
			x = l[3]
			continue

		case sexp.Symbol("define"):
			return define(l, env)

		case sexp.Symbol("set!"):
			if len(l) != 3 {
				return nil, errors.New("set!: want (set! name expr)")
			}
			name, ok := l[1].(sexp.Symbol)
			if !ok {
				return nil, errors.New("set!: name must be a symbol")
			}
			v, err := Eval(l[2], env)
			if err != nil {
				return nil, err
			}
			return nil, env.set(name, v)

		case sexp.Symbol("lambda"):
			if len(l) < 3 {
				return nil, errors.New("lambda: want (lambda formals body...)")
			}
			return lambda(l[1], l[2:], env)

		case sexp.Symbol("begin"):
			if len(l) == 1 {
				return nil, nil
			}
			if x, err = seq(l[1:], env); err != nil {
				return nil, err
			}
			continue

		case sexp.Symbol("let"):
			var body []any
			if env, body, err = let(l, env); err != nil {
				return nil, err
			}
			if x, err = seq(body, env); err != nil {
				return nil, err
			}
			continue

		case sexp.Symbol("cond"):
			var ok bool
			if x, ok, err = cond(l[1:], env); err != nil {
				return nil, err
			}
			if !ok {
				return x, nil
			}
			continue

		case sexp.Symbol("and"):
			if len(l) == 1 {
				return true, nil
			}
			for _, e := range l[1 : len(l)-1] {
				v, err := Eval(e, env)
				if err != nil {
					return nil, err
				}
				if !truthy(v) {
					return v, nil
				}
			}
			x = l[len(l)-1]
			continue

		case sexp.Symbol("or"):
			if len(l) == 1 {
				return false, nil
			}
			for _, e := range l[1 : len(l)-1] {
				v, err := Eval(e, env)
				if err != nil {
					return nil, err
				}
				if truthy(v) {
					return v, nil
				}
			}
			x = l[len(l)-1]
			continue

		case sexp.Symbol("when"), sexp.Symbol("unless"):
			if len(l) < 3 {
				return nil, fmt.Errorf("%s: want (%s test body...)", l[0], l[0])
			}
			c, err := Eval(l[1], env)
			if err != nil {
				return nil, err
			}
			want := l[0] == sexp.Symbol("when")
			if truthy(c) != want {
				return nil, nil
			}
			if x, err = seq(l[2:], env); err != nil {
				return nil, err
			}
			continue

		case sexp.Symbol("eval"):
			if len(l) != 2 {
				return nil, errors.New("eval: want (eval expr)")
			}
			if x, err = Eval(l[1], env); err != nil {
				return nil, err
			}
			continue

		case sexp.Symbol("apply"):
			if len(l) < 3 {
				return nil, errors.New("apply: want (apply f arg... list)")
			}
			l, spread = l[1:], true
		}

		f, args, err := operands(l, env)
		if err != nil {
			return nil, err
		}
		if spread {
			if args, err = unpack(args); err != nil {
				return nil, err
			}
		}
		switch f := f.(type) {
		case *Builtin:
			return f.fn(args)
		case *Lambda:
			if env, err = f.bind(args); err != nil {
				return nil, err
			}
			if x, err = seq(f.body, env); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("not a procedure: %s", show(f))
		}
	}
}

// operands evaluates every element of l and splits off the procedure.
func operands(l []any, env *Env) (any, []any, error) {
	vals := make([]any, len(l))
	for i, e := range l {
		v, err := Eval(e, env)
		if err != nil {
			return nil, nil, err
		}
		vals[i] = v
	}
	return vals[0], vals[1:], nil
}

// unpack replaces the last argument, which must be a list, by its items.
func unpack(args []any) ([]any, error) {
	n := len(args) - 1
	switch v := args[n].(type) {
	case nil:
		return args[:n], nil
	case []any:
		return slices.Concat(args[:n], v), nil
	}
	return nil, fmt.Errorf("apply: not a list: %s", show(args[n]))
}

// call applies f to args outside Eval's tail loop, for built-ins such as map.
func call(f any, args []any) (any, error) {
	switch f := f.(type) {
	case *Builtin:
		return f.fn(args)
	case *Lambda:
		env, err := f.bind(args)
		if err != nil {
			return nil, err
		}
		var v any
		for _, x := range f.body {
			if v, err = Eval(x, env); err != nil {
				return nil, err
			}
		}
		return v, nil
	}
	return nil, fmt.Errorf("not a procedure: %s", show(f))
}

func (f *Builtin) MarshalSexp() string {
	return "#<procedure " + f.name + ">"
}

func (f *Lambda) MarshalSexp() string {
	if f.name == "" {
		return "#<procedure>"
	}
	return "#<procedure " + f.name + ">"
}

func newEnv(outer *Env) *Env {
	return &Env{vars: map[sexp.Symbol]any{}, outer: outer}
}

func (e *Env) lookup(s sexp.Symbol) (any, error) {
	for ; e != nil; e = e.outer {
		if v, ok := e.vars[s]; ok {
			return v, nil
		}
	}
	return nil, fmt.Errorf("unbound symbol: %s", s)
}

func (e *Env) set(s sexp.Symbol, v any) error {
	for ; e != nil; e = e.outer {
		if _, ok := e.vars[s]; ok {
			e.vars[s] = v
			return nil
		}
	}
	return fmt.Errorf("set!: unbound symbol: %s", s)
}

func (f *Lambda) bind(args []any) (*Env, error) {
	n := len(f.params)
	if len(args) < n || (f.rest == "" && len(args) > n) {
		name := f.name
		if name == "" {
			name = "lambda"
		}
		least := ""
		if f.rest != "" {
			least = "at least "
		}
		return nil, fmt.Errorf("%s: want %s%d argument(s), got %d", name, least, n, len(args))
	}
	env := newEnv(f.env)
	for i, p := range f.params {
		env.vars[p] = args[i]
	}
	if f.rest == "" {
		return env, nil
	}
	if len(args) == n {
		env.vars[f.rest] = nil
	} else {
		env.vars[f.rest] = args[n:]
	}
	return env, nil
}

// define handles (define name expr) and (define (name . formals) body...).
func define(l []any, env *Env) (any, error) {
	if len(l) < 3 {
		return nil, errors.New("define: want (define name expr) or (define (name . formals) body...)")
	}
	if name, ok := l[1].(sexp.Symbol); ok {
		if len(l) != 3 {
			return nil, errors.New("define: want (define name expr)")
		}
		v, err := Eval(l[2], env)
		if err != nil {
			return nil, err
		}
		// (define f (lambda ...)) names the lambda, as the short form does.
		if f, ok := v.(*Lambda); ok && f.name == "" {
			f.name = string(name)
		}
		env.Define(name, v)
		return name, nil
	}

	var head, formals any
	switch h := l[1].(type) {
	case []any:
		if len(h) == 0 {
			return nil, errors.New("define: bad name")
		}
		head, formals = h[0], h[1:]
	case sexp.Pair:
		head, formals = h[0], h[1]
	default:
		return nil, errors.New("define: bad name")
	}
	name, ok := head.(sexp.Symbol)
	if !ok {
		return nil, errors.New("define: procedure name must be a symbol")
	}
	f, err := lambda(formals, l[2:], env)
	if err != nil {
		return nil, err
	}
	f.name = string(name)
	env.Define(name, f)
	return name, nil
}

// lambda builds a procedure from formals: (a b), (a b . rest), rest or ().
func lambda(formals any, body []any, env *Env) (*Lambda, error) {
	f := &Lambda{body: body, env: env}
	for {
		switch v := formals.(type) {
		case nil:
			return f, nil
		case sexp.Symbol:
			f.rest = v
			return f, nil
		case []any:
			for _, p := range v {
				s, ok := p.(sexp.Symbol)
				if !ok {
					return nil, errors.New("lambda: parameters must be symbols")
				}
				f.params = append(f.params, s)
			}
			return f, nil
		case sexp.Pair:
			s, ok := v[0].(sexp.Symbol)
			if !ok {
				return nil, errors.New("lambda: parameters must be symbols")
			}
			f.params = append(f.params, s)
			formals = v[1]
		default:
			return nil, errors.New("lambda: bad formals")
		}
	}
}

// let handles (let ((name expr) ...) body...) and the named form
// (let loop ((name expr) ...) body...), where loop is bound to a procedure
// over the names. It returns the environment and body to evaluate.
func let(l []any, env *Env) (*Env, []any, error) {
	var loop sexp.Symbol
	if len(l) > 1 {
		if s, ok := l[1].(sexp.Symbol); ok {
			loop, l = s, l[1:]
		}
	}
	if len(l) < 3 {
		return nil, nil, errors.New("let: want (let [name] ((name expr) ...) body...)")
	}
	var binds []any
	switch b := l[1].(type) {
	case nil:
	case []any:
		binds = b
	default:
		return nil, nil, errors.New("let: bad bindings")
	}
	names := make([]sexp.Symbol, len(binds))
	vals := make([]any, len(binds))
	for i, b := range binds {
		kv, ok := b.([]any)
		if !ok || len(kv) != 2 {
			return nil, nil, errors.New("let: binding must be (name expr)")
		}
		if names[i], ok = kv[0].(sexp.Symbol); !ok {
			return nil, nil, errors.New("let: binding name must be a symbol")
		}
		v, err := Eval(kv[1], env)
		if err != nil {
			return nil, nil, err
		}
		vals[i] = v
	}
	body := l[2:]

	if loop == "" {
		inner := newEnv(env)
		for i, n := range names {
			inner.vars[n] = vals[i]
		}
		return inner, body, nil
	}
	outer := newEnv(env)
	f := &Lambda{name: string(loop), params: names, body: body, env: outer}
	outer.vars[loop] = f
	inner, err := f.bind(vals)
	if err != nil {
		return nil, nil, err
	}
	return inner, body, nil
}

// cond finds the first clause whose test holds. If the clause has a body,
// it returns the body's last expression with ok set, for the caller to
// evaluate in tail position. Otherwise it returns the final value.
func cond(clauses []any, env *Env) (x any, ok bool, err error) {
	for _, c := range clauses {
		cl, isl := c.([]any)
		if !isl || len(cl) == 0 {
			return nil, false, errors.New("cond: clause must be (test body...)")
		}
		var v any = true
		if cl[0] != sexp.Symbol("else") {
			if v, err = Eval(cl[0], env); err != nil {
				return nil, false, err
			}
		}
		if !truthy(v) {
			continue
		}
		if len(cl) == 1 {
			return v, false, nil
		}
		if x, err = seq(cl[1:], env); err != nil {
			return nil, false, err
		}
		return x, true, nil
	}
	return nil, false, nil
}

// seq evaluates all but the last expression of a non-empty body and
// returns the last one unevaluated, for evaluation in tail position.
func seq(body []any, env *Env) (any, error) {
	for _, x := range body[:len(body)-1] {
		if _, err := Eval(x, env); err != nil {
			return nil, err
		}
	}
	return body[len(body)-1], nil
}

func truthy(v any) bool {
	b, ok := v.(bool)
	return !ok || b
}

// show renders v for error messages.
func show(v any) string {
	s, err := sexp.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%T", v)
	}
	return s
}
