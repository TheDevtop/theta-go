package knight

// The reader and printer convert between s-expression text and native Go values.
//
// Native types:
//
//	numbers		float64
//	booleans	bool		#t #f
//	strings		string		"a\n\"b\"\\"
//	symbols		Symbol
//	lists		[]any		(a b c)
//	pairs		Pair		(a . b) (a b . c)
//	nil		nil		()
//	procedures	func		#<procedure> (marshal only)
//	other		Marshaler	(marshal only)
//
// Every value has one canonical form: a proper list is always []any and
// a Pair only appears when the final cdr is not a list, so (a . (b c))
// reads as (a b c) and (a b . c) as Pair{a, Pair{b, c}}.
//
// The reader also accepts ; line comments and 'x as shorthand for (quote x).

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type (
	Symbol string
	Pair   [2]any // car, cdr

	// Marshaler is implemented by values that write their own form,
	// such as procedure types defined outside this package.
	Marshaler interface {
		MarshalSexp() string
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

// Chain returns items followed by tail in canonical form: a proper list
// stays []any, anything else ends in a Pair chain. The result never
// shares a backing array with items.
func Chain(items []any, tail any) any {
	switch t := tail.(type) {
	case nil:
		if len(items) == 0 {
			return nil
		}
		return slices.Clone(items)
	case []any:
		return slices.Concat(items, t)
	}
	v := tail
	for i := len(items) - 1; i >= 0; i-- {
		v = Pair{items[i], v}
	}
	return v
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
		case isspace(c):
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
	var l []any
	for {
		p.skip()
		if p.eof() {
			return nil, errors.New("unterminated list")
		}
		if p.src[p.pos] == ')' {
			p.pos++
			break
		}
		if p.dot() {
			return p.pair(l)
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		l = append(l, v)
	}
	// A nil []any stored in an interface is not == nil; () must be.
	if len(l) == 0 {
		return nil, nil
	}
	return l, nil
}

// dot reports whether the next token is a lone '.'.
func (p *parser) dot() bool {
	if p.src[p.pos] != '.' {
		return false
	}
	return p.pos+1 == len(p.src) || isdelim(p.src[p.pos+1])
}

// pair reads the cdr after the dot in (x ... . cdr) and folds the items
// in l onto it in canonical form.
func (p *parser) pair(l []any) (any, error) {
	if len(l) == 0 {
		return nil, fmt.Errorf("dotted pair needs a car at offset %d", p.pos)
	}
	p.pos++
	p.skip()
	if p.eof() || p.src[p.pos] == ')' {
		return nil, fmt.Errorf("dotted pair needs a cdr at offset %d", p.pos)
	}
	cdr, err := p.expr()
	if err != nil {
		return nil, err
	}
	p.skip()
	if p.eof() || p.src[p.pos] != ')' {
		return nil, fmt.Errorf("expected ')' after cdr at offset %d", p.pos)
	}
	p.pos++
	return Chain(l, cdr), nil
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
	for !p.eof() && !isdelim(p.src[p.pos]) {
		p.pos++
	}
	tok := p.src[start:p.pos]
	switch {
	case tok == "#t":
		return true, nil
	case tok == "#f":
		return false, nil
	case tok == ".":
		return nil, fmt.Errorf("unexpected '.' at offset %d", start)
	case tok[0] == '#':
		return nil, fmt.Errorf("bad token %q", tok)
	case isnum(tok):
		f, err := strconv.ParseFloat(tok, 64)
		if err != nil {
			return nil, fmt.Errorf("bad number %q", tok)
		}
		return f, nil
	}
	return Symbol(tok), nil
}

func marshal(b *strings.Builder, v any) error {
	switch v := v.(type) {
	case nil:
		b.WriteString("()")
	case float64:
		// -0 compares equal to 0, so it prints as 0 too.
		if v == 0 {
			v = 0
		}
		// Plain notation for everyday magnitudes, exponents only at the extremes.
		f := byte('g')
		if a := math.Abs(v); a == 0 || (a >= 1e-6 && a < 1e21) {
			f = 'f'
		}
		b.WriteString(strconv.FormatFloat(v, f, -1, 64))
	case bool:
		if v {
			b.WriteString("#t")
		} else {
			b.WriteString("#f")
		}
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
	case Pair:
		b.WriteByte('(')
		for {
			if err := marshal(b, v[0]); err != nil {
				return err
			}
			next, ok := v[1].(Pair)
			if !ok {
				break
			}
			b.WriteByte(' ')
			v = next
		}
		b.WriteString(" . ")
		if err := marshal(b, v[1]); err != nil {
			return err
		}
		b.WriteByte(')')
	case Marshaler:
		b.WriteString(v.MarshalSexp())
	default:
		if reflect.TypeOf(v).Kind() != reflect.Func {
			return fmt.Errorf("cannot marshal %T", v)
		}
		b.WriteString("#<procedure>")
	}
	return nil
}

func isspace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func isdelim(c byte) bool {
	return isspace(c) || c == '(' || c == ')' || c == '"' || c == '\'' || c == ';'
}

func isdigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// isnum reports whether tok looks like a number. ParseFloat alone would
// also accept names such as inf and nan, which must stay symbols.
func isnum(tok string) bool {
	if isdigit(tok[0]) {
		return true
	}
	if tok[0] == '.' {
		return len(tok) > 1 && isdigit(tok[1])
	}
	if tok[0] != '+' && tok[0] != '-' {
		return false
	}
	return len(tok) > 1 && isnum(tok[1:])
}
