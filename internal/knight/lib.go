package knight

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/TheDevtop/theta-go/pkg/sexp"
)

var builtins = map[sexp.Symbol]Proc{
	"+":         add,
	"-":         sub,
	"*":         mul,
	"/":         div,
	"=":         compare("=", func(a, b float64) bool { return a == b }),
	"<":         compare("<", func(a, b float64) bool { return a < b }),
	">":         compare(">", func(a, b float64) bool { return a > b }),
	"<=":        compare("<=", func(a, b float64) bool { return a <= b }),
	">=":        compare(">=", func(a, b float64) bool { return a >= b }),
	"quotient":  quotient,
	"remainder": remainder,
	"abs":       abs,
	"min":       extreme("min", math.Min),
	"max":       extreme("max", math.Max),

	"car":     car,
	"cdr":     cdr,
	"cons":    cons,
	"list":    list,
	"length":  length,
	"append":  appendp,
	"reverse": reverse,

	"map":       mapp,
	"filter":    filter,
	"for-each":  foreach,
	"fold-left": foldleft,
	"reduce":    reduce,
	"list-ref":  listref,
	"list-tail": listtail,
	"last":      last,
	"assoc":     find("assoc", equal),
	"assq":      find("assq", eq),
	"member":    member("member", equal),
	"memq":      member("memq", eq),

	"string-length":  strlen,
	"string-append":  strappend,
	"substring":      substring,
	"string=?":       strcmp("string=?", func(a, b string) bool { return a == b }),
	"string<?":       strcmp("string<?", func(a, b string) bool { return a < b }),
	"string>?":       strcmp("string>?", func(a, b string) bool { return a > b }),
	"string<=?":      strcmp("string<=?", func(a, b string) bool { return a <= b }),
	"string>=?":      strcmp("string>=?", func(a, b string) bool { return a >= b }),
	"number->string": numtostr,
	"string->number": strtonum,
	"symbol->string": symtostr,
	"string->symbol": strtosym,

	"null?":      is("null?", func(v any) bool { return v == nil }),
	"pair?":      is("pair?", ispair),
	"list?":      is("list?", islist),
	"number?":    is("number?", func(v any) bool { _, ok := v.(float64); return ok }),
	"symbol?":    is("symbol?", func(v any) bool { _, ok := v.(sexp.Symbol); return ok }),
	"string?":    is("string?", func(v any) bool { _, ok := v.(string); return ok }),
	"boolean?":   is("boolean?", func(v any) bool { _, ok := v.(bool); return ok }),
	"procedure?": is("procedure?", isproc),
	"not":        is("not", func(v any) bool { b, ok := v.(bool); return ok && !b }),
	"eq?":        is2("eq?", eq),
	"equal?":     is2("equal?", equal),
}

func add(args []any) (any, error) {
	n, err := nums("+", args)
	if err != nil {
		return nil, err
	}
	sum := 0.0
	for _, f := range n {
		sum += f
	}
	return finite("+", sum)
}

func mul(args []any) (any, error) {
	n, err := nums("*", args)
	if err != nil {
		return nil, err
	}
	prod := 1.0
	for _, f := range n {
		prod *= f
	}
	return finite("*", prod)
}

func sub(args []any) (any, error) {
	n, err := nums("-", args)
	if err != nil {
		return nil, err
	}
	if len(n) == 0 {
		return nil, errors.New("-: want at least 1 argument")
	}
	if len(n) == 1 {
		return -n[0], nil
	}
	r := n[0]
	for _, f := range n[1:] {
		r -= f
	}
	return finite("-", r)
}

func div(args []any) (any, error) {
	n, err := nums("/", args)
	if err != nil {
		return nil, err
	}
	if len(n) == 0 {
		return nil, errors.New("/: want at least 1 argument")
	}
	if len(n) == 1 {
		n = []float64{1, n[0]}
	}
	r := n[0]
	for _, f := range n[1:] {
		if f == 0 {
			return nil, errors.New("/: division by zero")
		}
		r /= f
	}
	return finite("/", r)
}

// compare chains ok over adjacent arguments, as in (< 1 2 3).
func compare(name string, ok func(a, b float64) bool) Proc {
	return func(args []any) (any, error) {
		n, err := nums(name, args)
		if err != nil {
			return nil, err
		}
		if len(n) == 0 {
			return nil, fmt.Errorf("%s: want at least 1 argument", name)
		}
		for i := 1; i < len(n); i++ {
			if !ok(n[i-1], n[i]) {
				return false, nil
			}
		}
		return true, nil
	}
}

func quotient(args []any) (any, error) {
	n, err := ints("quotient", args)
	if err != nil {
		return nil, err
	}
	return math.Trunc(n[0] / n[1]), nil
}

// remainder takes the sign of the dividend, which is what math.Mod does.
func remainder(args []any) (any, error) {
	n, err := ints("remainder", args)
	if err != nil {
		return nil, err
	}
	return math.Mod(n[0], n[1]), nil
}

func abs(args []any) (any, error) {
	if err := arity("abs", args, 1); err != nil {
		return nil, err
	}
	n, err := nums("abs", args)
	if err != nil {
		return nil, err
	}
	return math.Abs(n[0]), nil
}

func extreme(name string, pick func(a, b float64) float64) Proc {
	return func(args []any) (any, error) {
		n, err := nums(name, args)
		if err != nil {
			return nil, err
		}
		if len(n) == 0 {
			return nil, fmt.Errorf("%s: want at least 1 argument", name)
		}
		r := n[0]
		for _, f := range n[1:] {
			r = pick(r, f)
		}
		return r, nil
	}
}

func car(args []any) (any, error) {
	if err := arity("car", args, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case []any:
		return v[0], nil
	case sexp.Pair:
		return v[0], nil
	}
	return nil, fmt.Errorf("car: not a pair: %s", show(args[0]))
}

func cdr(args []any) (any, error) {
	if err := arity("cdr", args, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case []any:
		if len(v) == 1 {
			return nil, nil
		}
		return v[1:], nil
	case sexp.Pair:
		return v[1], nil
	}
	return nil, fmt.Errorf("cdr: not a pair: %s", show(args[0]))
}

// cons copies its list argument, so building a list of n items by
// repeated cons costs O(n²). That is the price of slice-backed lists.
func cons(args []any) (any, error) {
	if err := arity("cons", args, 2); err != nil {
		return nil, err
	}
	return sexp.Chain(args[:1], args[1]), nil
}

func list(args []any) (any, error) {
	return sexp.Chain(args, nil), nil
}

func length(args []any) (any, error) {
	if err := arity("length", args, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case nil:
		return 0.0, nil
	case []any:
		return float64(len(v)), nil
	}
	return nil, fmt.Errorf("length: not a list: %s", show(args[0]))
}

// appendp joins lists; the last argument may be any value, as in Scheme,
// so (append '(1) 2) is (1 . 2).
func appendp(args []any) (any, error) {
	if len(args) == 0 {
		return nil, nil
	}
	var items []any
	for _, a := range args[:len(args)-1] {
		switch v := a.(type) {
		case nil:
		case []any:
			items = append(items, v...)
		default:
			return nil, fmt.Errorf("append: not a list: %s", show(a))
		}
	}
	return sexp.Chain(items, args[len(args)-1]), nil
}

func reverse(args []any) (any, error) {
	if err := arity("reverse", args, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case nil:
		return nil, nil
	case []any:
		r := slices.Clone(v)
		slices.Reverse(r)
		return r, nil
	}
	return nil, fmt.Errorf("reverse: not a list: %s", show(args[0]))
}

// map, for-each and fold-left take several lists and stop at the shortest.
func mapp(args []any) (any, error) {
	if len(args) < 2 {
		return nil, errors.New("map: want (map f list...)")
	}
	rs, err := rows("map", args[1:])
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rs))
	for i, r := range rs {
		if out[i], err = call(args[0], r); err != nil {
			return nil, err
		}
	}
	return sexp.Chain(out, nil), nil
}

func foreach(args []any) (any, error) {
	if len(args) < 2 {
		return nil, errors.New("for-each: want (for-each f list...)")
	}
	rs, err := rows("for-each", args[1:])
	if err != nil {
		return nil, err
	}
	for _, r := range rs {
		if _, err = call(args[0], r); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// foldleft calls (f acc x...) from left to right.
func foldleft(args []any) (any, error) {
	if len(args) < 3 {
		return nil, errors.New("fold-left: want (fold-left f init list...)")
	}
	rs, err := rows("fold-left", args[2:])
	if err != nil {
		return nil, err
	}
	acc := args[1]
	for _, r := range rs {
		if acc, err = call(args[0], slices.Concat([]any{acc}, r)); err != nil {
			return nil, err
		}
	}
	return acc, nil
}

// reduce follows SRFI 1: (reduce f id list) calls (f x acc), starting with
// the first item as acc, and returns id for an empty list.
func reduce(args []any) (any, error) {
	if err := arity("reduce", args, 3); err != nil {
		return nil, err
	}
	l, err := items("reduce", args[2])
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return args[1], nil
	}
	acc := l[0]
	for _, v := range l[1:] {
		if acc, err = call(args[0], []any{v, acc}); err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func filter(args []any) (any, error) {
	if err := arity("filter", args, 2); err != nil {
		return nil, err
	}
	l, err := items("filter", args[1])
	if err != nil {
		return nil, err
	}
	var out []any
	for _, v := range l {
		ok, err := call(args[0], []any{v})
		if err != nil {
			return nil, err
		}
		if truthy(ok) {
			out = append(out, v)
		}
	}
	return sexp.Chain(out, nil), nil
}

func listref(args []any) (any, error) {
	if err := arity("list-ref", args, 2); err != nil {
		return nil, err
	}
	l, err := items("list-ref", args[0])
	if err != nil {
		return nil, err
	}
	k, err := index("list-ref", args[1], len(l)-1)
	if err != nil {
		return nil, err
	}
	return l[k], nil
}

func listtail(args []any) (any, error) {
	if err := arity("list-tail", args, 2); err != nil {
		return nil, err
	}
	l, err := items("list-tail", args[0])
	if err != nil {
		return nil, err
	}
	k, err := index("list-tail", args[1], len(l))
	if err != nil {
		return nil, err
	}
	if k == len(l) {
		return nil, nil
	}
	return l[k:], nil
}

func last(args []any) (any, error) {
	if err := arity("last", args, 1); err != nil {
		return nil, err
	}
	l, err := items("last", args[0])
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, errors.New("last: empty list")
	}
	return l[len(l)-1], nil
}

// find returns the first entry of an association list whose car
// matches the key, or #f.
func find(name string, match func(a, b any) bool) Proc {
	return func(args []any) (any, error) {
		if err := arity(name, args, 2); err != nil {
			return nil, err
		}
		l, err := items(name, args[1])
		if err != nil {
			return nil, err
		}
		for _, e := range l {
			var k any
			switch p := e.(type) {
			case []any:
				k = p[0]
			case sexp.Pair:
				k = p[0]
			default:
				return nil, fmt.Errorf("%s: entry is not a pair: %s", name, show(e))
			}
			if match(args[0], k) {
				return e, nil
			}
		}
		return false, nil
	}
}

// member returns the tail of the list starting at the first match, or #f.
func member(name string, match func(a, b any) bool) Proc {
	return func(args []any) (any, error) {
		if err := arity(name, args, 2); err != nil {
			return nil, err
		}
		l, err := items(name, args[1])
		if err != nil {
			return nil, err
		}
		for i, v := range l {
			if match(args[0], v) {
				return l[i:], nil
			}
		}
		return false, nil
	}
}

// Strings are indexed and measured in runes, not bytes.
func strlen(args []any) (any, error) {
	if err := arity("string-length", args, 1); err != nil {
		return nil, err
	}
	s, err := strs("string-length", args)
	if err != nil {
		return nil, err
	}
	return float64(utf8.RuneCountInString(s[0])), nil
}

func strappend(args []any) (any, error) {
	s, err := strs("string-append", args)
	if err != nil {
		return nil, err
	}
	return strings.Join(s, ""), nil
}

// substring takes (substring s start [end]).
func substring(args []any) (any, error) {
	if len(args) != 2 && len(args) != 3 {
		return nil, errors.New("substring: want (substring s start [end])")
	}
	s, err := strs("substring", args[:1])
	if err != nil {
		return nil, err
	}
	r := []rune(s[0])
	start, err := index("substring", args[1], len(r))
	if err != nil {
		return nil, err
	}
	end := len(r)
	if len(args) == 3 {
		if end, err = index("substring", args[2], len(r)); err != nil {
			return nil, err
		}
	}
	if start > end {
		return nil, errors.New("substring: start after end")
	}
	return string(r[start:end]), nil
}

func strcmp(name string, ok func(a, b string) bool) Proc {
	return func(args []any) (any, error) {
		s, err := strs(name, args)
		if err != nil {
			return nil, err
		}
		if len(s) == 0 {
			return nil, fmt.Errorf("%s: want at least 1 argument", name)
		}
		for i := 1; i < len(s); i++ {
			if !ok(s[i-1], s[i]) {
				return false, nil
			}
		}
		return true, nil
	}
}

func numtostr(args []any) (any, error) {
	if err := arity("number->string", args, 1); err != nil {
		return nil, err
	}
	n, err := nums("number->string", args)
	if err != nil {
		return nil, err
	}
	return sexp.Marshal(n[0])
}

// strtonum reads s with the s-expression reader so it accepts exactly the
// number syntax of source code; anything else yields #f.
func strtonum(args []any) (any, error) {
	if err := arity("string->number", args, 1); err != nil {
		return nil, err
	}
	s, err := strs("string->number", args)
	if err != nil {
		return nil, err
	}
	if s[0] == "" || strings.ContainsAny(s[0], " \t\n\r\f\v()\"';") {
		return false, nil
	}
	v, err := sexp.Unmarshal(s[0])
	if err != nil || len(v) != 1 {
		return false, nil
	}
	f, ok := v[0].(float64)
	if !ok {
		return false, nil
	}
	return f, nil
}

func symtostr(args []any) (any, error) {
	if err := arity("symbol->string", args, 1); err != nil {
		return nil, err
	}
	s, ok := args[0].(sexp.Symbol)
	if !ok {
		return nil, fmt.Errorf("symbol->string: not a symbol: %s", show(args[0]))
	}
	return string(s), nil
}

func strtosym(args []any) (any, error) {
	if err := arity("string->symbol", args, 1); err != nil {
		return nil, err
	}
	s, err := strs("string->symbol", args)
	if err != nil {
		return nil, err
	}
	return sexp.Symbol(s[0]), nil
}

func is(name string, ok func(any) bool) Proc {
	return func(args []any) (any, error) {
		if err := arity(name, args, 1); err != nil {
			return nil, err
		}
		return ok(args[0]), nil
	}
}

func is2(name string, ok func(a, b any) bool) Proc {
	return func(args []any) (any, error) {
		if err := arity(name, args, 2); err != nil {
			return nil, err
		}
		return ok(args[0], args[1]), nil
	}
}

// ispair is true for non-empty lists too, since in Scheme they are pairs.
func ispair(v any) bool {
	switch v.(type) {
	case []any, sexp.Pair:
		return true
	}
	return false
}

func islist(v any) bool {
	switch v.(type) {
	case nil, []any:
		return true
	}
	return false
}

func isproc(v any) bool {
	switch v.(type) {
	case *Builtin, *Lambda:
		return true
	}
	return false
}

// eq compares lists and procedures by identity and everything else by
// value. Pairs are values, not references, so they compare by their parts.
func eq(a, b any) bool {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		return ok && len(x) == len(y) && len(x) > 0 && &x[0] == &y[0]
	case sexp.Pair:
		y, ok := b.(sexp.Pair)
		return ok && eq(x[0], y[0]) && eq(x[1], y[1])
	case nil, float64, bool, string, sexp.Symbol, *Builtin, *Lambda:
		return a == b
	}
	return false
}

func equal(a, b any) bool {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !equal(x[i], y[i]) {
				return false
			}
		}
		return true
	case sexp.Pair:
		y, ok := b.(sexp.Pair)
		return ok && equal(x[0], y[0]) && equal(x[1], y[1])
	}
	return eq(a, b)
}

func arity(name string, args []any, n int) error {
	if len(args) != n {
		return fmt.Errorf("%s: want %d argument(s), got %d", name, n, len(args))
	}
	return nil
}

func nums(name string, args []any) ([]float64, error) {
	n := make([]float64, len(args))
	for i, a := range args {
		f, ok := a.(float64)
		if !ok {
			return nil, fmt.Errorf("%s: not a number: %s", name, show(a))
		}
		n[i] = f
	}
	return n, nil
}

func strs(name string, args []any) ([]string, error) {
	s := make([]string, len(args))
	for i, a := range args {
		v, ok := a.(string)
		if !ok {
			return nil, fmt.Errorf("%s: not a string: %s", name, show(a))
		}
		s[i] = v
	}
	return s, nil
}

// items returns the elements of a proper list.
func items(name string, v any) ([]any, error) {
	switch l := v.(type) {
	case nil:
		return nil, nil
	case []any:
		return l, nil
	}
	return nil, fmt.Errorf("%s: not a list: %s", name, show(v))
}

// rows turns lists into argument rows, stopping at the shortest list,
// so (map f '(1 2) '(a b c)) calls (f 1 a) and (f 2 b).
func rows(name string, lists []any) ([][]any, error) {
	cols := make([][]any, len(lists))
	n := math.MaxInt
	for i, v := range lists {
		l, err := items(name, v)
		if err != nil {
			return nil, err
		}
		cols[i] = l
		n = min(n, len(l))
	}
	r := make([][]any, n)
	for i := range r {
		r[i] = make([]any, len(cols))
		for j, c := range cols {
			r[i][j] = c[i]
		}
	}
	return r, nil
}

// index wants a whole number in [0, hi].
func index(name string, v any, hi int) (int, error) {
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) || f < 0 || f > float64(hi) {
		return 0, fmt.Errorf("%s: bad index: %s", name, show(v))
	}
	return int(f), nil
}

// finite rejects infinite results, so infinity and NaN never become values.
func finite(name string, f float64) (any, error) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return nil, fmt.Errorf("%s: numeric overflow", name)
	}
	return f, nil
}

// ints wants two whole numbers with a non-zero divisor.
func ints(name string, args []any) ([]float64, error) {
	if err := arity(name, args, 2); err != nil {
		return nil, err
	}
	n, err := nums(name, args)
	if err != nil {
		return nil, err
	}
	for _, f := range n {
		if f != math.Trunc(f) || math.IsInf(f, 0) {
			return nil, fmt.Errorf("%s: not an integer: %s", name, show(f))
		}
	}
	if n[1] == 0 {
		return nil, fmt.Errorf("%s: division by zero", name)
	}
	return n, nil
}
