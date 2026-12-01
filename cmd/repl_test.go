package main

import "testing"

func TestComplete(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"(+ 1 2)", true},
		{"(def f (fn (x)", false},
		{"(def f (fn (x)\n(+ x 1)))", true},
		{`"a)b"`, true},
		{`("a)b"`, false},
		{`"abc`, false},
		{`"a\"`, false},
		{`"a\""`, true},
		{"(f ; )\n", false},
		{")", true},
		{"'(1 2", false},
	}
	for _, tt := range tests {
		if got := complete(tt.in); got != tt.want {
			t.Errorf("complete(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

// tokens collects what lex emits for s.
func tokens(s string) []token {
	var toks []token
	lex(s, func(t token) { toks = append(toks, t) })
	return toks
}

func TestLex(t *testing.T) {
	toks := tokens(`(if (= x 0x1F) "s" 'a) ; c`)
	want := []struct {
		kind  kind
		text  string
		depth int
	}{
		{open, "(", 0}, {atom, "if", 1}, {space, " ", 1},
		{open, "(", 1}, {atom, "=", 2}, {space, " ", 2}, {atom, "x", 2},
		{space, " ", 2}, {atom, "0x1F", 2}, {close, ")", 1},
		{space, " ", 1}, {str, `"s"`, 1}, {space, " ", 1},
		{quote, "'", 1}, {atom, "a", 1}, {close, ")", 0},
		{space, " ", 0}, {comment, "; c", 0},
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %v", len(toks), len(want), toks)
	}
	for i, w := range want {
		g := toks[i]
		if g.kind != w.kind || g.text != w.text || g.depth != w.depth {
			t.Errorf("token %d = %+v, want %+v", i, g, w)
		}
	}
	if toks := tokens(")"); toks[0].kind != stray {
		t.Errorf("lone ) is %v, want stray", toks[0].kind)
	}
}
