package knight

import "testing"

func TestBuiltins(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`(+)`, "0"},
		{`(+ 1 2 3)`, "6"},
		{`(*)`, "1"},
		{`(* 2 3 4)`, "24"},
		{`(- 5)`, "-5"},
		{`(- 10 1 2)`, "7"},
		{`(/ 2)`, "0.5"},
		{`(/ 12 2 3)`, "2"},
		{`(= 1 1 1)`, "#t"},
		{`(= 1 1 2)`, "#f"},
		{`(< 1 2 3)`, "#t"},
		{`(< 1 3 2)`, "#f"},
		{`(> 3 2 1)`, "#t"},
		{`(<= 1 1 2)`, "#t"},
		{`(>= 2 2 3)`, "#f"},
		{`(quotient 7 2)`, "3"},
		{`(quotient -7 2)`, "-3"},
		{`(remainder 7 2)`, "1"},
		{`(remainder -7 2)`, "-1"},
		{`(remainder -6 3)`, "0"},
		{`(quotient -1 2)`, "0"},
		{`(- 0)`, "0"},
		{`(abs -3)`, "3"},
		{`(min 3 1 2)`, "1"},
		{`(max 3 1 2)`, "3"},

		{`(car '(1 2))`, "1"},
		{`(car '(1 . 2))`, "1"},
		{`(cdr '(1 2 3))`, "(2 3)"},
		{`(cdr '(1))`, "()"},
		{`(cdr '(1 . 2))`, "2"},
		{`(cdr '(1 2 . 3))`, "(2 . 3)"},
		{`(cons 1 '())`, "(1)"},
		{`(cons 1 '(2 3))`, "(1 2 3)"},
		{`(cons 1 2)`, "(1 . 2)"},
		{`(cons 1 (cons 2 3))`, "(1 2 . 3)"},
		{`(list)`, "()"},
		{`(list 1 2)`, "(1 2)"},
		{`(length '())`, "0"},
		{`(length '(1 2 3))`, "3"},
		{`(append)`, "()"},
		{`(append '(1) '() '(2 3))`, "(1 2 3)"},
		{`(append '(1) 2)`, "(1 . 2)"},
		{`(append '() 2)`, "2"},
		{`(reverse '(1 2 3))`, "(3 2 1)"},
		{`(define l '(1 2 3)) (reverse l) l`, "(1 2 3)"},
		{`(null? '())`, "#t"},
		{`(null? '(1))`, "#f"},
		{`(pair? '(1))`, "#t"},
		{`(pair? '(1 . 2))`, "#t"},
		{`(pair? '())`, "#f"},
		{`(list? '())`, "#t"},
		{`(list? '(1 2))`, "#t"},
		{`(list? '(1 . 2))`, "#f"},

		{`(not #f)`, "#t"},
		{`(not 0)`, "#f"},
		{`(not '())`, "#f"},
		{`(number? 1)`, "#t"},
		{`(symbol? 'a)`, "#t"},
		{`(string? "a")`, "#t"},
		{`(boolean? #f)`, "#t"},
		{`(boolean? '())`, "#f"},
		{`(procedure? car)`, "#t"},
		{`(procedure? (lambda () 1))`, "#t"},
		{`(procedure? 'car)`, "#f"},
		{`(eq? 'a 'a)`, "#t"},
		{`(eq? 'a 'b)`, "#f"},
		{`(eq? '() '())`, "#t"},
		{`(eq? 1 1)`, "#t"},
		{`(eq? '(1) '(1))`, "#f"},
		{`(define l '(1 2)) (eq? l l)`, "#t"},
		{`(define l '(1 2 3)) (eq? (cdr l) (cdr l))`, "#t"},
		{`(eq? car car)`, "#t"},
		{`(eq? car cdr)`, "#f"},
		{`(eq? < >)`, "#f"},
		{`(eq? min max)`, "#f"},
		{`(eq? assoc assq)`, "#f"},
		{`car`, "#<procedure car>"},
		{`string->number`, "#<procedure string->number>"},
		{`(* 1e300 1e8)`, "1e+308"},
		{`(define (f) 1) (eq? f f)`, "#t"},
		{`(eq? (lambda () 1) (lambda () 1))`, "#f"},
		{`(eq? '(1 . 2) '(1 . 2))`, "#t"},
		{`(eq? '((1) . 2) '((1) . 2))`, "#f"},
		{`(equal? '(1 (2 "x") (3 . 4)) '(1 (2 "x") (3 . 4)))`, "#t"},
		{`(equal? '(1 2) '(1 3))`, "#f"},
		{`(equal? '(1 2) '(1 2 3))`, "#f"},
		{`(equal? "a" "a")`, "#t"},

		{`(map car '((1 2) (3 4)))`, "(1 3)"},
		{`(map + '(1 2 3) '(10 20))`, "(11 22)"},
		{`(map (lambda (x) (* x x)) '())`, "()"},
		{`(filter (lambda (x) (< x 3)) '(1 5 2 4))`, "(1 2)"},
		{`(filter (lambda (x) #f) '(1 2))`, "()"},
		{`(define n 0) (for-each (lambda (x) (set! n (+ n x))) '(1 2 3)) n`, "6"},
		{`(for-each car '())`, "()"},
		{`(fold-left - 0 '(1 2 3))`, "-6"},
		{`(fold-left cons '() '(1 2))`, "((() . 1) . 2)"},
		{`(fold-left (lambda (acc a b) (+ acc (* a b))) 0 '(1 2) '(3 4))`, "11"},
		{`(reduce + 0 '(1 2 3))`, "6"},
		{`(reduce + 0 '())`, "0"},
		{`(reduce - 0 '(1 2 3 4))`, "2"},
		{`(list-ref '(a b c) 0)`, "a"},
		{`(list-ref '(a b c) 2)`, "c"},
		{`(list-tail '(a b c) 1)`, "(b c)"},
		{`(list-tail '(a b c) 3)`, "()"},
		{`(last '(1 2 3))`, "3"},
		{`(assoc "b" '(("a" . 1) ("b" . 2)))`, `("b" . 2)`},
		{`(assoc '(1) '(((1) x)))`, "((1) x)"},
		{`(assoc 'z '((a 1)))`, "#f"},
		{`(assq 'b '((a 1) (b 2)))`, "(b 2)"},
		{`(assq '(1) '(((1) x)))`, "#f"},
		{`(member '(2) '(1 (2) 3))`, "((2) 3)"},
		{`(member 9 '(1 2))`, "#f"},
		{`(memq 'c '(a b c d))`, "(c d)"},

		{`(string-length "")`, "0"},
		{`(string-length "héllo")`, "5"},
		{`(string-append)`, `""`},
		{`(string-append "ab" "" "c")`, `"abc"`},
		{`(substring "héllo" 1 3)`, `"él"`},
		{`(substring "hello" 2)`, `"llo"`},
		{`(substring "hello" 5 5)`, `""`},
		{`(string=? "a" "a" "a")`, "#t"},
		{`(string=? "a" "b")`, "#f"},
		{`(string<? "a" "b" "c")`, "#t"},
		{`(string>? "b" "a")`, "#t"},
		{`(string<=? "a" "a")`, "#t"},
		{`(string>=? "a" "b")`, "#f"},
		{`(number->string 42)`, `"42"`},
		{`(number->string -1.5)`, `"-1.5"`},
		{`(string->number "42")`, "42"},
		{`(string->number "-.5")`, "-0.5"},
		{`(string->number "abc")`, "#f"},
		{`(string->number "")`, "#f"},
		{`(string->number " 1")`, "#f"},
		{`(string->number "1 2")`, "#f"},
		{`(string->number "#t")`, "#f"},
		{`(string->number "inf")`, "#f"},
		{`(symbol->string 'abc)`, `"abc"`},
		{`(string->symbol "abc")`, "abc"},
		{`(eq? (string->symbol "abc") 'abc)`, "#t"},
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

func TestBuiltinErrors(t *testing.T) {
	for _, in := range []string{
		`(+ 1 'a)`,
		`(-)`,
		`(/)`,
		`(/ 1 0)`,
		`(* 1e308 10)`,
		`(+ 1e308 1e308)`,
		`(- -1e308 1e308)`,
		`(/ 1e308 1e-308)`,
		`(<)`,
		`(quotient 1.5 1)`,
		`(quotient 1 0)`,
		`(remainder 1 0)`,
		`(abs)`,
		`(min)`,
		`(car '())`,
		`(car 1)`,
		`(cdr '())`,
		`(cons 1)`,
		`(length '(1 . 2))`,
		`(append 1 '(2))`,
		`(reverse '(1 . 2))`,
		`(null?)`,
		`(eq? 1)`,

		`(map car)`,
		`(map car 1)`,
		`(map car '(1))`,
		`(filter car)`,
		`(fold-left + 0)`,
		`(reduce + 0)`,
		`(list-ref '(1) 1)`,
		`(list-ref '(1) -1)`,
		`(list-ref '(1) 0.5)`,
		`(list-tail '(1) 2)`,
		`(last '())`,
		`(assoc 1 '(1 2))`,
		`(member 1 2)`,

		`(string-length 1)`,
		`(string-append "a" 'b)`,
		`(substring "abc")`,
		`(substring "abc" 2 1)`,
		`(substring "abc" 0 4)`,
		`(string=?)`,
		`(string<? "a" 1)`,
		`(number->string "1")`,
		`(string->number 1)`,
		`(symbol->string "a")`,
		`(string->symbol 'a)`,
	} {
		if _, err := run(in); err == nil {
			t.Errorf("%s: expected error", in)
		}
	}
}

// Results must not alias their inputs, since a later append could
// otherwise overwrite a list the program still holds.
func TestNoAliasing(t *testing.T) {
	got, err := run(`
	(define a (cdr '(0 1 2 3)))
	(define b (cons 9 a))
	(define c (append a '(7)))
	(list a b c)`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "((1 2 3) (9 1 2 3) (1 2 3 7))"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
