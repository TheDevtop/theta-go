package bishop

import (
	"reflect"
	"testing"
)

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		in   string
		want []any
	}{
		{"", nil},
		{"42", []any{42}},
		{"-7 +3 0x1F -0x10 0X0000", []any{-7, 3, 31, -16, 0}},
		{"9223372036854775807 -9223372036854775808", []any{9223372036854775807, -9223372036854775808}},
		{`"a\n\"b\"\\"`, []any{"a\n\"b\"\\"}},
		{`"it\'s" "it's"`, []any{"it's", "it's"}},
		{`"plain" "x\ny" ""`, []any{"plain", "x\ny", ""}},
		{"foo + - nil", []any{Symbol("foo"), Symbol("+"), Symbol("-"), Symbol("nil")}},
		{"()", []any{[]any{}}},
		{"(a (b 1) ())", []any{[]any{Symbol("a"), []any{Symbol("b"), 1}, []any{}}}},
		{"'x", []any{[]any{Symbol("quote"), Symbol("x")}}},
		{"'nil", []any{[]any{Symbol("quote"), Symbol("nil")}}},
		{"'(1 2)", []any{[]any{Symbol("quote"), []any{1, 2}}}},
		{"; comment\n(a ; inner\n b)", []any{[]any{Symbol("a"), Symbol("b")}}},
		{"1 2", []any{1, 2}},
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
		"(", ")", "(a", `"abc`, `"a\`, `"\q"`, "'",
		"1.5", "0x", "12abc", "0xZZ", "017x", "9223372036854775808", "0x8000000000000000",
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
		{42, "42"},
		{-7, "-7"},
		{"a\n\"b\"\\", `"a\n\"b\"\\"`},
		{Symbol("foo"), "foo"},
		{[]any{}, "()"},
		{[]any{Symbol("a"), []any{1, "s"}, []any{}}, `(a (1 "s") ())`},
		{&Box{Val: 1}, "#<box>"},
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
}

func TestMarshalErrors(t *testing.T) {
	for _, in := range []any{nil, 1.5, int32(42), true, []any{1.5}} {
		if _, err := Marshal(in); err == nil {
			t.Errorf("Marshal(%#v): expected error", in)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, in := range []string{
		"42", "-7", `"x\ny"`, "foo", "()", `(define (f x) (+ x 1) "doc" ())`, "(quote nil)",
	} {
		v, err := Unmarshal(in)
		if err != nil {
			t.Fatalf("Unmarshal(%q): %v", in, err)
		}
		out, err := Marshal(v[0])
		if err != nil {
			t.Fatalf("Marshal(%#v): %v", v[0], err)
		}
		if out != in {
			t.Errorf("round trip %q -> %q", in, out)
		}
	}
}
