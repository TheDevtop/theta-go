package libscheme

// The tests in this file cover the whole package: every builtin is
// exercised by evaluating bishop source against an env set up by Load.

import (
	"runtime/debug"
	"strings"
	"testing"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

func run(t *testing.T, src string) (string, error) {
	t.Helper()
	exprs, err := bishop.Unmarshal(src)
	if err != nil {
		t.Fatalf("Unmarshal(%q): %v", src, err)
	}
	env := bishop.Global()
	Load(env)
	var v any
	for _, x := range exprs {
		if v, err = bishop.Eval(x, env); err != nil {
			return "", err
		}
	}
	return bishop.Marshal(v)
}

func TestLib(t *testing.T) {
	tests := []struct{ in, want string }{
		{"(+)", "0"},
		{"(+ 1 2 3)", "6"},
		{"(*)", "1"},
		{"(* 2 3 4)", "24"},
		{"(- 5)", "-5"},
		{"(- 10 3 2)", "5"},
		{"(/ 7 2)", "3"},
		{"(/ -7 2)", "-3"},
		{"(% 7 3)", "1"},
		{"(/% 7 2)", "(3 1)"},
		{"(/% -7 2)", "(-3 -1)"},
		{"(/% 6 3)", "(2 0)"},
		{"(min 3)", "3"},
		{"(min 3 -1 2)", "-1"},
		{"(max 3 -1 2)", "3"},

		{"(& 0xF0 0x3C)", "48"},
		{"(| 0xF0 0x0F)", "255"},
		{"(^ 0xFF 0x0F)", "240"},
		{"(~ 0)", "-1"},
		{"(~ 0x0F)", "-16"},
		{"(<< 1 4)", "16"},
		{"(>> 256 4)", "16"},
		{"(>> -8 1)", "-4"},
		{"(<< 1 64)", "0"},

		{`(< "abc" "abd")`, "1"},
		{`(> "b" "abc")`, "1"},
		{`(<= "a" "a")`, "1"},
		{`(>= "" "a")`, "0"},
		{`(= "a" "a")`, "1"},
		{"(+ 9223372036854775807 1)", "-9223372036854775808"},

		{"(= 1 1)", "1"},
		{"(= nil 0x0000)", "1"},
		{"(= 'nil 0)", "0"},
		{`(= 'hello "hello")`, "0"},
		{"(= 'hello (string->symbol \"hello\"))", "1"},
		{"(= '(1 (a)) (list 1 '(a)))", "1"},
		{"(= '(1 2) '(1))", "0"},
		{"(= () ())", "1"},
		{"(= () 0)", "0"},
		{"(eq? + +)", "0"},
		{"(def f (fn (x) x)) (eq? f f)", "1"},
		{"(< 1 2)", "1"},
		{"(> 1 2)", "0"},
		{"(<= 2 2)", "1"},
		{"(>= 1 2)", "0"},
		{"(not 0)", "1"},
		{"(not nil)", "1"},
		{"(not 5)", "0"},
		{"(not ())", "0"},

		{"(list)", "()"},
		{"(list 1 'a \"s\")", `(1 a "s")`},
		{"(cons 1 '(2 3))", "(1 2 3)"},
		{"(cons 1 ())", "(1)"},
		{"(car '(1 2))", "1"},
		{"(cdr '(1 2))", "(2)"},
		{"(cdr '(1))", "()"},
		{"(null? ())", "1"},
		{"(null? '(1))", "0"},
		{"(null? 0)", "0"},
		{"(len '(1 2 3))", "3"},
		{"(len ())", "0"},
		{`(len "hello")`, "5"},
		{`(len "")`, "0"},
		{"(append)", "()"},
		{"(append '(1) () '(2 3))", "(1 2 3)"},
		{"(def l '(1 2)) (append l '(3)) l", "(1 2)"},
		{"(reverse '(1 2 3))", "(3 2 1)"},
		{"(reverse ())", "()"},
		{"(def l '(1 2)) (reverse l) l", "(1 2)"},
		{"(nth '(a b c) 0)", "a"},
		{"(nth '(a b c) 2)", "c"},
		{"(map (fn (x) (* x x)) '(1 2 3))", "(1 4 9)"},
		{"(map car ())", "()"},
		{"(filter (fn (x) (> x 1)) '(1 2 3))", "(2 3)"},
		{"(filter (fn (x) 0) '(1 2))", "()"},
		{"(fold + 0 '(1 2 3))", "6"},
		{"(fold (fn (acc x) (cons x acc)) () '(1 2 3))", "(3 2 1)"},
		{"(fold + 7 ())", "7"},

		{"(number? 1)", "1"},
		{"(number? 'a)", "0"},
		{`(string? "a")`, "1"},
		{"(symbol? 'a)", "1"},
		{`(symbol? "a")`, "0"},
		{"(list? ())", "1"},
		{"(list? 0)", "0"},
		{"(procedure? car)", "1"},
		{"(procedure? (fn () 1))", "1"},
		{"(procedure? 'car)", "0"},

		{"(concat)", `""`},
		{`(concat "a" "b" "c")`, `"abc"`},
		{`(string->symbol "x")`, "x"},
		{"(symbol->string 'x)", `"x"`},
		{`(substring "hello" 1 3)`, `"el"`},
		{`(substring "hello" 0 5)`, `"hello"`},
		{`(substring "hello" 2 2)`, `""`},
		{"(number->string -42)", `"-42"`},
		{`(string->number "42")`, "42"},
		{`(string->number "-0x10")`, "-16"},
		{`(string->number (number->string 123))`, "123"},

		{"(eval '(+ 1 2))", "3"},
		{"(def f (fn (x) (eval 'x))) (f 1)", "1"},
		{"(map (fn (x) (eval '(* x x))) '(1 2 3))", "(1 4 9)"},
		{"(def x 5) (eval 'x)", "5"},
		{"(apply + '(1 2 3))", "6"},
		{"(apply (fn (a b) (- a b)) '(5 2))", "3"},
		{"(apply list ())", "()"},
		{"(apply apply (list + '(1 2)))", "3"},
		{"(fold apply + '((1 2)))", "3"},
		{"(fold 1 0 ())", "0"},
		{"(fold - 10 '(1))", "9"},

		{"(def fact (fn (n) (if (= n 0) 1 (* n (fact (- n 1)))))) (fact 10)", "3628800"},
		{"(def map (fn (f l) (if (null? l) () (cons (f (car l)) (map f (cdr l)))))) (map (fn (x) (* x x)) '(1 2 3))", "(1 4 9)"},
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

func TestLibErrors(t *testing.T) {
	tests := []struct{ in, want string }{
		{"(+ 1 'a)", "+: a is not a number"},
		{"(-)", "at least 1"},
		{"(/ 1 0)", "division by zero"},
		{"(% 1 0)", "division by zero"},
		{"(/ 1)", "wants 2 arguments, got 1"},
		{"(/% 1 0)", "/%: division by zero"},
		{"(/% 1 2 3)", "wants 2 arguments, got 3"},
		{`(< 1 "a")`, `"a" is not a number`},
		{"(= 1)", "wants 2 arguments"},
		{"(car ())", "car of empty list"},
		{"(cdr ())", "cdr of empty list"},
		{"(car 1)", "1 is not a list"},
		{"(cons 1 2)", "2 is not a list"},
		{"(len 1)", "1 is not a list or string"},
		{"(min)", "at least 1"},
		{"(max 1 'a)", "a is not a number"},
		{"(<< 1 -1)", "negative shift count"},
		{"(& 1)", "wants 2 arguments"},
		{"(~ 1 2)", "wants 1 arguments"},
		{`(< "a" 1)`, "1 is not a string"},
		{"(< 'a 'b)", "a is not a number or string"},
		{"(append '(1) 2)", "2 is not a list"},
		{"(nth '(a) 1)", "out of range"},
		{"(nth '(a) -1)", "out of range"},
		{"(map 1 '(1))", "1 is not a procedure"},
		{"(filter car '(1))", "1 is not a list"},
		{"(fold + 0 '(a))", "a is not a number"},
		{`(substring "abc" 2 1)`, "out of bounds"},
		{`(substring "abc" 0 4)`, "out of bounds"},
		{`(string->number "abc")`, `bad number "abc"`},
		{`(string->number "1 2")`, "bad number"},
		{`(string->number "")`, "bad number"},
		{"(number->string 'a)", "is not a number"},
		{`(error "boom")`, "boom"},
		{"(error 'boom)", "is not a string"},
		{`(def f (fn (x) (if (< x 0) (error "negative") x))) (f -1)`, "negative"},
		{"(concat \"a\" 1)", "1 is not a string"},
		{"(symbol->string \"x\")", "is not a symbol"},
		{"(apply 1 ())", "1 is not a procedure"},
		{"(apply + 1)", "1 is not a list"},
		{"(eval 'undefined)", "unbound symbol"},
		{"(fold 1 0 '(a))", "1 is not a procedure"},
		{"(def f (fn (x) (eval 'x))) (f 1) x", "unbound symbol x"},
	}
	for _, tt := range tests {
		_, err := run(t, tt.in)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got error %v, want %q", tt.in, err, tt.want)
		}
	}
}

// TestTailCall checks that apply and the last call of fold do not grow
// the Go stack, under a stack cap that plain recursion would blow through.
func TestTailCall(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(1 << 20))
	for _, body := range []string{
		"(apply loop (list (- n 1)))",
		"(apply apply (list loop (list (- n 1))))",
		"(fold (fn (acc x) (loop x)) 0 (list (- n 1)))",
		"(fold (fn (acc x) (if (= x 2) (loop acc) acc)) (- n 1) '(1 2))",
	} {
		got, err := run(t, "(def loop (fn (n) (if (= n 0) 'done "+body+"))) (loop 1000000)")
		if err != nil {
			t.Errorf("%s: %v", body, err)
			continue
		}
		if got != "done" {
			t.Errorf("%s = %s, want done", body, got)
		}
	}
}
