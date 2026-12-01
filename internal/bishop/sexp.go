package bishop

/*
	Native types:
	Numbers (int)		42 -7 0x1F
	String (string)		"a\n\"b\"\\"
	Symbol (Symbol)		foo nil
	List ([]any)		(a b c) ()
	Procedure		#<procedure> (marshal only)
	Box (*Box)		#<box> (marshal only)

	Rules:
	List{} != nil
	nil == 0 == 0x0000
	'nil != 0
	"hello" != Symbol("hello")
	'hello == Symbol("hello")
	'hello != "hello"

	The reader knows nothing of nil or quote semantics: nil reads as a
	plain symbol and 'x as (quote x); eval and env give them meaning.
	The reader also accepts ; line comments.
*/

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type (
	Symbol string

	// Box is a mutable cell, the only mutable value. Boxes compare by
	// identity.
	Box struct {
		Val any
	}
)

// parser reads s-expressions from src, starting at pos. stack holds the
// elements of the lists still open, so that each finished list is
// allocated once at its final length.
type parser struct {
	src   string
	pos   int
	stack []any
}

// Unmarshal parses every top-level expression in s.
func Unmarshal(s string) ([]any, error) {
	p := parser{src: s}
	var out []any
	for {
		p.skip()
		if p.eof() {
			return out, nil
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
}

// Marshal writes v as an s-expression.
func Marshal(v any) (string, error) {
	var b strings.Builder
	if err := marshal(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

// eof reports whether all of src has been read.
func (p *parser) eof() bool {
	return p.pos >= len(p.src)
}

// skip moves past white space and comments.
func (p *parser) skip() {
	for !p.eof() {
		c := p.src[p.pos]
		switch {
		case c == ';':
			for !p.eof() && p.src[p.pos] != '\n' {
				p.pos++
			}
		case IsSpace(c):
			p.pos++
		default:
			return
		}
	}
}

// expr reads one expression.
func (p *parser) expr() (any, error) {
	p.skip()
	if p.eof() {
		return nil, errors.New("unexpected end of input")
	}
	switch p.src[p.pos] {
	case '(':
		p.pos++
		return p.list()
	case ')':
		return nil, fmt.Errorf("unexpected ')' at offset %d", p.pos)
	case '\'':
		p.pos++
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		return []any{Symbol("quote"), v}, nil
	case '"':
		p.pos++
		return p.str()
	}
	return p.atom()
}

// list reads the elements of a list up to its ')'; the '(' has been
// consumed. The result is never nil, so () reads as an empty list. On
// error the stack is left as is, since the parse is abandoned.
func (p *parser) list() (any, error) {
	base := len(p.stack)
	for {
		p.skip()
		if p.eof() {
			return nil, errors.New("unterminated list")
		}
		if p.src[p.pos] == ')' {
			p.pos++
			l := append([]any{}, p.stack[base:]...)
			p.stack = p.stack[:base]
			return l, nil
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		p.stack = append(p.stack, v)
	}
}

// str reads a string literal up to its closing '"'; the opening '"'
// has been consumed. A string without escapes is sliced from src
// rather than copied.
func (p *parser) str() (any, error) {
	start := p.pos
	for !p.eof() && p.src[p.pos] != '"' && p.src[p.pos] != '\\' {
		p.pos++
	}
	if !p.eof() && p.src[p.pos] == '"' {
		p.pos++
		return p.src[start : p.pos-1], nil
	}
	var b strings.Builder
	b.WriteString(p.src[start:p.pos])
	for !p.eof() {
		c := p.src[p.pos]
		p.pos++
		if c == '"' {
			return b.String(), nil
		}
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if p.eof() {
			break
		}
		e := p.src[p.pos]
		p.pos++
		switch e {
		case 'n':
			b.WriteByte('\n')
		case '"', '\'', '\\':
			b.WriteByte(e)
		default:
			return nil, fmt.Errorf("bad escape \\%c in string", e)
		}
	}
	return nil, errors.New("unterminated string")
}

// atom reads a number or a symbol up to the next delimiter.
func (p *parser) atom() (any, error) {
	start := p.pos
	for !p.eof() && !IsDelim(p.src[p.pos]) {
		p.pos++
	}
	tok := p.src[start:p.pos]
	if !IsNum(tok) {
		return Symbol(tok), nil
	}
	n, err := number(tok)
	if err != nil {
		return nil, fmt.Errorf("bad number %q", tok)
	}
	return n, nil
}

// number parses decimal or 0x hex with an optional sign. ParseInt's base 0
// is avoided because it would also read 017 as octal and accept 0b and _.
// ParseInt takes the sign itself, so only hex, whose prefix sits between
// sign and digits, needs a new string.
func number(tok string) (int, error) {
	sign, digits := "", tok
	if tok[0] == '+' || tok[0] == '-' {
		sign, digits = tok[:1], tok[1:]
	}
	var n int64
	var err error
	if len(digits) > 2 && digits[0] == '0' && (digits[1] == 'x' || digits[1] == 'X') {
		n, err = strconv.ParseInt(sign+digits[2:], 16, 0)
	} else {
		n, err = strconv.ParseInt(tok, 10, 0)
	}
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

// marshal writes v to b; it fails on values with no printed form.
func marshal(b *strings.Builder, v any) error {
	switch v := v.(type) {
	case int:
		var buf [20]byte
		b.Write(strconv.AppendInt(buf[:0], int64(v), 10))
	case string:
		b.WriteByte('"')
		for i := 0; i < len(v); i++ {
			switch c := v[i]; c {
			case '\n':
				b.WriteString(`\n`)
			case '"', '\\':
				b.WriteByte('\\')
				b.WriteByte(c)
			default:
				b.WriteByte(c)
			}
		}
		b.WriteByte('"')
	case Symbol:
		b.WriteString(string(v))
	case []any:
		b.WriteByte('(')
		for i, e := range v {
			if i > 0 {
				b.WriteByte(' ')
			}
			if err := marshal(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(')')
	case Builtin, *Lambda:
		b.WriteString("#<procedure>")
	case *Box:
		b.WriteString("#<box>")
	default:
		return fmt.Errorf("cannot marshal %T", v)
	}
	return nil
}

// IsSpace reports whether c is white space to the reader.
func IsSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

// IsDelim reports whether c ends an atom.
func IsDelim(c byte) bool {
	return IsSpace(c) || c == '(' || c == ')' || c == '"' || c == '\'' || c == ';'
}

// isdigit reports whether c is a decimal digit.
func isdigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// IsNum reports whether tok should be read as a number rather than a
// symbol: it starts with a digit, optionally after a sign. A lone + or -
// stays a symbol.
func IsNum(tok string) bool {
	if tok[0] == '+' || tok[0] == '-' {
		tok = tok[1:]
	}
	return len(tok) > 0 && isdigit(tok[0])
}
