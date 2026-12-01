package bishop

import (
	"errors"
	"runtime/debug"
	"strings"
	"testing"
)

// testenv adds the few builtins the tests need; the real library comes later.
func testenv() *Env {
	e := Global()
	e.Set("+", Builtin(func(a []any) (any, error) {
		n := 0
		for _, v := range a {
			i, ok := v.(int)
			if !ok {
				return nil, errors.New("+: not a number")
			}
			n += i
		}
		return n, nil
	}))
	e.Set("-", Builtin(func(a []any) (any, error) {
		return a[0].(int) - a[1].(int), nil
	}))
	e.Set("=", Builtin(func(a []any) (any, error) {
		if a[0] == a[1] {
			return 1, nil
		}
		return 0, nil
	}))
	return e
}

func run(t *testing.T, src string) (string, error) {
	t.Helper()
	exprs, err := Unmarshal(src)
	if err != nil {
		t.Fatalf("Unmarshal(%q): %v", src, err)
	}
	env := testenv()
	var v any
	for _, x := range exprs {
		if v, err = Eval(x, env); err != nil {
			return "", err
		}
	}
	return Marshal(v)
}

func TestEval(t *testing.T) {
	tests := []struct{ in, want string }{
		{"42", "42"},
		{`"hi"`, `"hi"`},
		{"()", "()"},
		{"nil", "0"},
		{"'nil", "nil"},
		{"(= nil 0x0000)", "1"},
		{"(= 'nil 0)", "0"},
		{`(= 'hello "hello")`, "0"},
		{"'(a 1 ())", "(a 1 ())"},
		{"(+ 1 2 3)", "6"},
		{"(if 1 'y 'n)", "y"},
		{"(if 0 'y 'n)", "n"},
		{"(if nil 'y)", "0"},
		{"(if () 'y 'n)", "y"},
		{`(if "" 'y 'n)`, "y"},
		{"(define x 5) x", "5"},
		{"(define x 5)", "x"},
		{"(def ++ (fn (n) n))", "++"},
		{"(define f (lambda (x) (+ x 1))) (f 41)", "42"},
		{"(lambda (x) x)", "#<procedure>"},
		{"+", "#<procedure>"},
		{"((lambda () 7))", "7"},
		// Variadic lambdas.
		{"((lambda r r))", "()"},
		{"((lambda r r) 1 2 3)", "(1 2 3)"},
		{"((lambda r 7) 1 2)", "7"},
		// . is an ordinary symbol, also in a parameter list.
		{"((lambda (a . r) r) 1 2 3)", "3"},
		{"(define . 5) ((lambda (a) a) .)", "5"},
		// A define in a body binds in that call only.
		{"(define g (lambda (a) (begin (define b 1) (define a (+ a b)) a))) (g 1) (g 10)", "11"},
		{"(define g (lambda (a) (begin (define b a) b))) (g 1) (g 2)", "2"},
		{"(define g (lambda r (begin (define r 0) r))) (g 1 2)", "0"},
		{"(begin 1 2 3)", "3"},
		{"(begin)", "0"},
		{"(let ((a 1) (b 2)) (+ a b))", "3"},
		{"(define a 10) (let ((a 1) (b a)) b)", "10"},
		{"(cond (0 'a) ((= 1 1) 'b) (else 'c))", "b"},
		{"(cond (0 'a) (else 'c))", "c"},
		{"(cond (0 'a))", "0"},
		{"(and)", "1"},
		{"(and 1 2 3)", "3"},
		{"(and 1 0 undefined)", "0"},
		{"(or)", "0"},
		{"(or 0 0)", "0"},
		{"(or 0 7 undefined)", "7"},
		// Closures capture their defining scope.
		{"(define mk (lambda (n) (lambda (x) (+ x n)))) ((mk 3) 4)", "7"},
		// Redefining a special form name does not shadow the form.
		{"(define if 1) (if 0 'y 'n)", "n"},
		{"(eval '(+ 1 2))", "3"},
		{"(eval ''a)", "a"},
		// eval sees the scope it is called from.
		{"(define f (lambda (x) (eval 'x))) (f 7)", "7"},
		{"(let ((a 1)) (eval '(begin (define b 2) (+ a b))))", "3"},
	}
	for _, tt := range tests {
		got, err := run(t, tt.in)
		if err != nil {
			t.Errorf("%s: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("%s = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct{ in, want string }{
		{"undefined", "unbound symbol undefined"},
		{"(1 2)", "1 is not a procedure"},
		{"((lambda (x) x))", "wants 1 arguments, got 0"},
		{"(quote)", "quote wants 1 argument"},
		{"(if 1)", "if wants 2 or 3"},
		{"(define 1 2)", "not a symbol"},
		{"(lambda 1 x)", "not a parameter list"},
		{"((lambda (a . r) r) 1 2)", "wants 3 arguments, got 2"},
		{"(lambda (1) x)", "not a symbol"},
		{"(let (a) a)", "bad binding"},
		{"(cond 1)", "bad clause"},
		{"(eval)", "eval wants 1 argument"},
		{"(eval 'undefined)", "unbound symbol"},
		// define inside eval binds in the calling scope.
		{"(let ((a 1)) (eval '(define b 2))) b", "unbound symbol b"},
		{"(+ 1 undefined)", "unbound symbol"},
	}
	for _, tt := range tests {
		_, err := run(t, tt.in)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got error %v, want %q", tt.in, err, tt.want)
		}
	}
}

// TestOwnership checks that a define in a lambda body never writes
// through to an argument slice the caller still holds.
func TestOwnership(t *testing.T) {
	env := testenv()
	kept := []any{1}
	env.Set("tail", Builtin(func(a []any) (any, error) {
		return Tail{F: a[0], Args: kept}, nil
	}))
	exprs, err := Unmarshal("(define f (lambda (x) (begin (define x 2) x))) (tail f)")
	if err != nil {
		t.Fatal(err)
	}
	var v any
	for _, x := range exprs {
		if v, err = Eval(x, env); err != nil {
			t.Fatal(err)
		}
	}
	if v != 2 || kept[0] != 1 {
		t.Errorf("tail call: got %v, kept %v", v, kept)
	}
	f, err := env.Get("f")
	if err != nil {
		t.Fatal(err)
	}
	args := []any{1}
	if v, err = Apply(f, args); err != nil || v != 2 || args[0] != 1 {
		t.Errorf("Apply: got %v, %v, args %v", v, err, args)
	}
}

// TestTailCall checks that tail calls in if, cond, let, begin, and, or and eval
// do not grow the Go stack: each loop recurses a million times under a
// stack cap that plain recursion would blow through.
func TestTailCall(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(1 << 20))
	for _, body := range []string{
		"(if (= n 0) 'done (loop (- n 1)))",
		"(cond ((= n 0) 'done) (else (loop (- n 1))))",
		"(let ((m (- n 1))) (if (= n 0) 'done (loop m)))",
		"(begin 1 (if (= n 0) 'done (loop (- n 1))))",
		"(or (if (= n 0) 'done 0) (loop (- n 1)))",
		"(and 1 (if (= n 0) 'done (loop (- n 1))))",
		"(eval '(if (= n 0) 'done (loop (- n 1))))",
	} {
		got, err := run(t, "(define loop (lambda (n) "+body+")) (loop 1000000)")
		if err != nil {
			t.Errorf("%s: %v", body, err)
			continue
		}
		if got != "done" {
			t.Errorf("%s = %s, want done", body, got)
		}
	}
}
