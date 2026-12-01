package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/reeflective/readline"

	"github.com/TheDevtop/theta-go/internal/bishop"
)

type (
	kind int

	token struct {
		kind  kind
		text  string
		depth int // nesting depth of a paren; matched pairs share it
	}
)

const (
	space kind = iota
	open
	close
	stray // a ')' with nothing to close
	quote
	str
	comment
	atom
)

const reset = "\x1b[0m"

var (
	// Red is left out of the rainbow so that it only ever means error.
	rainbow = []string{"\x1b[94m", "\x1b[95m", "\x1b[96m", "\x1b[93m"}

	colors = map[kind]string{
		stray:   "\x1b[1;31m",
		quote:   "\x1b[35m",
		str:     "\x1b[32m",
		comment: "\x1b[90m",
	}

	number  = "\x1b[33m"
	keyword = "\x1b[1;35m"
)

// repl reads, evaluates and prints lines from the terminal until EOF.
// Errors are printed and do not end the session; ^C drops the line.
func repl() error {
	env := newenv()
	rl := readline.NewShell()
	rl.Prompt.Primary(func() string { return "θ> " })
	rl.Prompt.Secondary(func() string { return ".. " })
	rl.AcceptMultiline = func(line []rune) bool { return complete(string(line)) }
	rl.SyntaxHighlighter = func(line []rune) string { return highlight(string(line)) }
	for {
		line, err := rl.Readline()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if errors.Is(err, readline.ErrInterrupt) {
			continue
		}
		if err != nil {
			return err
		}
		if err := eval(line, env); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

// eval prints the value of every expression in line, stopping at the
// first error.
func eval(line string, env *bishop.Env) error {
	exprs, err := bishop.Unmarshal(line)
	if err != nil {
		return err
	}
	for _, x := range exprs {
		v, err := bishop.Eval(x, env)
		if err != nil {
			return err
		}
		if err := show(v); err != nil {
			return err
		}
	}
	return nil
}

// complete reports whether s can be handed to the reader. An excess ')'
// counts as complete so that the reader reports it.
func complete(s string) bool {
	depth, instr := lex(s, func(token) {})
	return depth == 0 && !instr
}

// highlight returns s with ANSI colors added. It runs on every
// keystroke, so tokens are written out as lexed rather than collected.
func highlight(s string) string {
	var b strings.Builder
	b.Grow(2 * len(s))
	lex(s, func(t token) {
		c := color(t)
		if c == "" {
			b.WriteString(t.text)
			return
		}
		b.WriteString(c)
		b.WriteString(t.text)
		b.WriteString(reset)
	})
	return b.String()
}

// color returns the escape sequence that starts t, or "" to leave t
// plain.
func color(t token) string {
	switch t.kind {
	case open, close:
		return rainbow[t.depth%len(rainbow)]
	case atom:
		if bishop.IsNum(t.text) {
			return number
		}
		if bishop.IsSpecial(bishop.Symbol(t.text)) {
			return keyword
		}
		return ""
	}
	return colors[t.kind]
}

// lex splits s into tokens by the same delimiter rules as bishop's
// reader and passes each to emit in order. It returns the paren depth
// left open at the end, and whether the last string is unterminated.
func lex(s string, emit func(token)) (depth int, instr bool) {
	for i := 0; i < len(s); {
		c := s[i]
		j := i + 1
		t := token{depth: depth}
		switch {
		case c == '(':
			t.kind = open
			depth++
		case c == ')' && depth == 0:
			t.kind = stray
		case c == ')':
			t.kind = close
			depth--
			t.depth = depth
		case c == '\'':
			t.kind = quote
		case c == ';':
			t.kind = comment
			for j < len(s) && s[j] != '\n' {
				j++
			}
		case c == '"':
			t.kind = str
			instr = true
			for j < len(s) && instr {
				switch s[j] {
				case '\\':
					j++
				case '"':
					instr = false
				}
				j++
			}
			j = min(j, len(s))
		case bishop.IsSpace(c):
			t.kind = space
			for j < len(s) && bishop.IsSpace(s[j]) {
				j++
			}
		default:
			t.kind = atom
			for j < len(s) && !bishop.IsDelim(s[j]) {
				j++
			}
		}
		t.text = s[i:j]
		emit(t)
		i = j
	}
	return depth, instr
}
