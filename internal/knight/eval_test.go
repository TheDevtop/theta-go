package knight

import (
	"testing"

	"github.com/TheDevtop/theta-go/pkg/sexp"
)

func run(src string) (string, error) {
	exprs, err := sexp.Unmarshal(src)
	if err != nil {
		return "", err
	}
	env := NewEnv()
	var v any
	for _, x := range exprs {
		if v, err = Eval(x, env); err != nil {
			return "", err
		}
	}
	return sexp.Marshal(v)
}

func TestEval(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`42`, "42"},
		{`"s"`, `"s"`},
		{`#f`, "#f"},
		{`'x`, "x"},
		{`'(1 . 2)`, "(1 . 2)"},
		{`(+ 1 2 3)`, "6"},
		{`(if #t 1 2)`, "1"},
		{`(if #f 1 2)`, "2"},
		{`(if 0 1 2)`, "1"},
		{`(if '() 1 2)`, "1"},
		{`(if #f 1)`, "()"},
		{`(define x 5) x`, "5"},
		{`((lambda (a b) (+ a b)) 1 2)`, "3"},
		{`((lambda args args) 1 2 3)`, "(1 2 3)"},
		{`((lambda args args))`, "()"},
		{`((lambda (a . r) r) 1 2 3)`, "(2 3)"},
		{`((lambda (a . r) r) 1)`, "()"},
		{`(define (f a . r) (list a r)) (f 1 2)`, "(1 (2))"},
		{`(define (g . r) r) (g 1 2)`, "(1 2)"},
		{`(define (h) 7) (h)`, "7"},
		{`(define (fact n) (if (< n 2) 1 (+ n (fact (- n 1))))) (fact 4)`, "10"},
		{`(let ((x 1) (y 2)) (+ x y))`, "3"},
		{`(define x 10) (let ((x 1) (y x)) y)`, "10"},
		{`(let () 1 2)`, "2"},
		{`(define (mk n) (lambda (x) (+ x n))) ((mk 3) 4)`, "7"},
		{`(define (f) (define y 2) y) (f)`, "2"},
		{`(cond (#f 1) ((< 1 2) 2) (else 3))`, "2"},
		{`(cond (#f 1) (else 3))`, "3"},
		{`(cond (#f 1))`, "()"},
		{`(cond (5))`, "5"},
		{`(cond (#t 1 2))`, "2"},
		{`(and)`, "#t"},
		{`(and 1 2)`, "2"},
		{`(and 1 #f undefined)`, "#f"},
		{`(or)`, "#f"},
		{`(or #f 2)`, "2"},
		{`(or 1 undefined)`, "1"},
		{`(lambda (x) x)`, "#<procedure>"},
		{`(define x 1) (set! x 2) x`, "2"},
		{`(define x 1) ((lambda () (set! x 3))) x`, "3"},
		{`(define x 1) (let ((x 5)) (set! x 6)) x`, "1"},
		{`(begin)`, "()"},
		{`(begin 1 2 3)`, "3"},
		{`(define n 0) (begin (set! n (+ n 1)) (set! n (+ n 1)) n)`, "2"},
		{`(let loop ((i 0) (acc '())) (if (= i 3) acc (loop (+ i 1) (cons i acc))))`, "(2 1 0)"},
		{`(let f () 9)`, "9"},
		{`(define loop 'outer) (let loop ((i 0)) i) loop`, "outer"},
		{`(when #t 1 2)`, "2"},
		{`(when #f undefined)`, "()"},
		{`(unless #f 1 2)`, "2"},
		{`(unless #t undefined)`, "()"},
		{`(define n 0) (when (= n 0) (set! n 5) n)`, "5"},
		{`(eval 1)`, "1"},
		{`(eval ''x)`, "x"},
		{`(eval '(+ 1 2))`, "3"},
		{`(define x 1) (eval '(+ x 1))`, "2"},
		{`(define x 1) (let ((x 10)) (eval 'x))`, "10"},
		{`(eval (list '+ 1 2))`, "3"},
		{`(apply + '(1 2 3))`, "6"},
		{`(apply + 1 2 '(3))`, "6"},
		{`(apply + 1 '())`, "1"},
		{`(apply list '())`, "()"},
		{`(apply (lambda (a . r) r) 1 '(2 3))`, "(2 3)"},
		{`(apply car '((1 2)))`, "1"},
		{`(define x 1)`, "x"},
		{`(define (f a) a)`, "f"},
		{`(define (f . r) r)`, "f"},
		{`(define (f) (define y 1))`, "f"},
		{`(define (f) (define y 1)) (f)`, "y"},
		{`(define (f) 1) f`, "#<procedure f>"},
		{`(define g (lambda () 1)) g`, "#<procedure g>"},
		{`(define (f) 1) (define h f) h`, "#<procedure f>"},
		{`(let loop ((i 0)) loop)`, "#<procedure loop>"},
		{`(define (f) 1) (eq? f f)`, "#t"},
	}
	for _, tt := range tests {
		got, err := run(tt.in)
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
	for _, in := range []string{
		`undefined`,
		`(1 2)`,
		`(quote)`,
		`(if)`,
		`(define)`,
		`(define 1 2)`,
		`(define (1) 2)`,
		`(lambda (x))`,
		`(lambda (1) 1)`,
		`((lambda (x) x))`,
		`((lambda (x) x) 1 2)`,
		`(let ((x)) x)`,
		`(let (x) x)`,
		`(cond 1)`,
		`(+ 1 "a")`,
		`(set! nope 1)`,
		`(set! 1 1)`,
		`(set! x)`,
		`(let loop)`,
		`(let loop ((i 0)))`,
		`(let loop ((i 0)) (loop))`,
		`(when #t)`,
		`(unless)`,
		`(eval)`,
		`(eval 1 2)`,
		`(eval 'undefined)`,
		`(apply +)`,
		`(apply + 1)`,
		`(apply 1 '())`,
		`(apply + '(1 . 2))`,
	} {
		if _, err := run(in); err == nil {
			t.Errorf("%s: expected error", in)
		}
	}
}

func TestArityMessage(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`(define (f a b) a) (f 1)`, "f: want 2 argument(s), got 1"},
		{`(define (f a . r) a) (f)`, "f: want at least 1 argument(s), got 0"},
		{`((lambda (x) x))`, "lambda: want 1 argument(s), got 0"},
		{`(car)`, "car: want 1 argument(s), got 0"},
	}
	for _, tt := range tests {
		_, err := run(tt.in)
		if err == nil || err.Error() != tt.want {
			t.Errorf("%s: got error %v, want %q", tt.in, err, tt.want)
		}
	}
}

// A tail-recursive loop must not grow the Go stack.
func TestTailCall(t *testing.T) {
	src := `
	(define (loop n acc)
	  (cond ((< n 1) acc)
	        (else (let ((m (- n 1))) (and #t (or #f (if #t (loop m (+ acc 1)))))))))
	(loop 1000000 0)`
	got, err := run(src)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1000000" {
		t.Errorf("got %s", got)
	}

	src = `
	(define (via-apply n) (if (= n 0) 'apply (apply via-apply (list (- n 1)))))
	(define (via-eval n) (if (= n 0) 'eval (eval (list 'via-eval (- n 1)))))
	(define (via-when n) (when #t (unless #f (if (= n 0) 'when (via-when (- n 1))))))
	(list (via-apply 1000000) (via-eval 1000000) (via-when 1000000))`
	if got, err = run(src); err != nil {
		t.Fatal(err)
	}
	if got != "(apply eval when)" {
		t.Errorf("got %s", got)
	}
}
