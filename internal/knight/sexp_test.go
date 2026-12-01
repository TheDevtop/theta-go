package knight

import (
	"math"
	"reflect"
	"testing"
)

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		in   string
		want []any
	}{
		{"", nil},
		{"42", []any{42.0}},
		{"-1.5 .5 +3 1e3", []any{-1.5, 0.5, 3.0, 1000.0}},
		{"#t #f", []any{true, false}},
		{`"a\n\"b\"\\"`, []any{"a\n\"b\"\\"}},
		{"foo + - ... inf nan", []any{Symbol("foo"), Symbol("+"), Symbol("-"), Symbol("..."), Symbol("inf"), Symbol("nan")}},
		{"()", []any{nil}},
		{"(a (b 1) ())", []any{[]any{Symbol("a"), []any{Symbol("b"), 1.0}, nil}}},
		{"'x", []any{[]any{Symbol("quote"), Symbol("x")}}},
		{"'(1 2)", []any{[]any{Symbol("quote"), []any{1.0, 2.0}}}},
		{"; comment\n(a ; inner\n b)", []any{[]any{Symbol("a"), Symbol("b")}}},
		{"1 2", []any{1.0, 2.0}},
		{"(a . b)", []any{Pair{Symbol("a"), Symbol("b")}}},
		{"(a b . c)", []any{Pair{Symbol("a"), Pair{Symbol("b"), Symbol("c")}}}},
		{"(a . (b . c))", []any{Pair{Symbol("a"), Pair{Symbol("b"), Symbol("c")}}}},
		{"(1 . (2 3))", []any{[]any{1.0, 2.0, 3.0}}},
		{"(1 2 . (3))", []any{[]any{1.0, 2.0, 3.0}}},
		{"(1 . (2 . (3 . ())))", []any{[]any{1.0, 2.0, 3.0}}},
		{"(a . ())", []any{[]any{Symbol("a")}}},
		{"(.5 .a)", []any{[]any{0.5, Symbol(".a")}}},
	}
	for _, tt := range tests {
		got, err := Unmarshal(tt.in)
		if err != nil {
			t.Errorf("Unmarshal(%q): %v", tt.in, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Unmarshal(%q) = %#v, want %#v", tt.in, got, tt.want)
		}
	}
}

func TestUnmarshalErrors(t *testing.T) {
	for _, in := range []string{
		"(", ")", "(a", `"abc`, `"a\`, `"\q"`, "'", ".", "(. b)", "(a .)", "(a . b c)", "(a . b", "#x", "1.2.3", "0x10",
	} {
		if _, err := Unmarshal(in); err == nil {
			t.Errorf("Unmarshal(%q): expected error", in)
		}
	}
}

func TestMarshal(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{nil, "()"},
		{42.0, "42"},
		{-1.5, "-1.5"},
		{math.Copysign(0, -1), "0"},
		{1e6, "1000000"},
		{0.000001, "0.000001"},
		{1e21, "1e+21"},
		{1e-7, "1e-07"},
		{true, "#t"},
		{false, "#f"},
		{"a\n\"b\"\\", `"a\n\"b\"\\"`},
		{Symbol("foo"), "foo"},
		{[]any{}, "()"},
		{[]any{Symbol("a"), []any{1.0, nil}, "s"}, `(a (1 ()) "s")`},
		{func() {}, "#<procedure>"},
		{Pair{1.0, 2.0}, "(1 . 2)"},
		{Pair{Symbol("a"), Pair{Symbol("b"), Symbol("c")}}, "(a b . c)"},
		{Pair{[]any{1.0}, Pair{nil, "s"}}, `((1) () . "s")`},
	}
	for _, tt := range tests {
		got, err := Marshal(tt.in)
		if err != nil {
			t.Errorf("Marshal(%#v): %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Marshal(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
	if _, err := Marshal(1); err == nil {
		t.Error("Marshal(int): expected error")
	}
}

func TestRoundTrip(t *testing.T) {
	in := `(define (f x) (if (> x 0.5) "yes\n" '(#t ())))`
	v, err := Unmarshal(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Marshal(v[0])
	if err != nil {
		t.Fatal(err)
	}
	want := `(define (f x) (if (> x 0.5) "yes\n" (quote (#t ()))))`
	if out != want {
		t.Errorf("got %s, want %s", out, want)
	}
}

func TestRoundTripPairs(t *testing.T) {
	for _, in := range []string{"(a . b)", "(1 2 . 3)", "((a . b) (c . d))", `(x (y . z) . "w")`} {
		v, err := Unmarshal(in)
		if err != nil {
			t.Errorf("Unmarshal(%q): %v", in, err)
			continue
		}
		out, err := Marshal(v[0])
		if err != nil {
			t.Errorf("Marshal(%q): %v", in, err)
			continue
		}
		if out != in {
			t.Errorf("round trip %q = %q", in, out)
		}
	}
}
