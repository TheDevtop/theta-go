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

type parser struct {
	src string
	pos int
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

func (p *parser) eof() bool {
	return p.pos >= len(p.src)
}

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

func (p *parser) list() (any, error) {
	l := []any{}
	for {
		p.skip()
		if p.eof() {
			return nil, errors.New("unterminated list")
		}
		if p.src[p.pos] == ')' {
			p.pos++
			return l, nil
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		l = append(l, v)
	}
}

func (p *parser) str() (any, error) {
	var b strings.Builder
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
		case '"', '\\':
			b.WriteByte(e)
		default:
			return nil, fmt.Errorf("bad escape \\%c in string", e)
		}
	}
	return nil, errors.New("unterminated string")
}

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
func number(tok string) (int, error) {
	sign := ""
	if tok[0] == '+' || tok[0] == '-' {
		sign, tok = tok[:1], tok[1:]
	}
	base := 10
	if len(tok) > 2 && tok[0] == '0' && (tok[1] == 'x' || tok[1] == 'X') {
		base, tok = 16, tok[2:]
	}
	n, err := strconv.ParseInt(sign+tok, base, 0)
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func marshal(b *strings.Builder, v any) error {
	switch v := v.(type) {
	case int:
		b.WriteString(strconv.Itoa(v))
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

func IsSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func IsDelim(c byte) bool {
	return IsSpace(c) || c == '(' || c == ')' || c == '"' || c == '\'' || c == ';'
}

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
