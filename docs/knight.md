# (Θ) Knight Programming Manual

Theta is a small Lisp in the Scheme tradition. Its evaluator is called
Knight (`internal/knight`), which also holds its reader and printer.
This manual describes the language as that package implements it.

Theta is deliberately small: lexical scope, first-class procedures,
proper tail calls, immutable lists, and one numeric type. There are no
macros, no continuations, no mutation of list structure, and, for now,
no input or output procedures.

---

## 1. A first taste

```scheme
; Sum the squares of a list.
(define (square x) (* x x))

(define (sum-squares l)
  (fold-left + 0 (map square l)))

(sum-squares '(1 2 3 4))        ; => 30
```

A program is a sequence of expressions. Each is evaluated in turn in
the same global environment; the value of the program is the value of
the last expression.

---

## 2. Lexical syntax

### Comments and whitespace

A `;` starts a comment that runs to the end of the line. Space, tab,
newline, carriage return, form feed and vertical tab separate tokens.

### Delimiters

The characters `( ) " ' ;` and whitespace end a token. Everything
else may appear inside a symbol, so `list->string`, `a.b`, `*x*` and
`...` are all ordinary symbols.

### Numbers

A token is read as a number when it starts with a digit, with `.`
followed by a digit, or with `+` or `-` followed by one of those:

```scheme
42   -7   +5   3.14   .5   -.5   1.   1e3   2.5e-4
```

Every number is a 64-bit float. A token that looks like a number but
does not parse is an error (`1e400`, `0x10`, `1.5e`), not a symbol.
The names `inf` and `nan` stay symbols; there is no way to write
infinity or NaN, and arithmetic refuses to produce them (see 6.1).

A lone `+` or `-` is a symbol, which is why `(- 5)` works.

### Booleans

`#t` is true, `#f` is false. Any other token starting with `#` is an
error.

### Strings

Strings are written between double quotes. Three escapes exist:

| Escape | Meaning     |
|--------|-------------|
| `\n`   | newline     |
| `\"`   | double quote|
| `\\`   | backslash   |

Any other escape (`\t`, `\x41`) is an error. A literal newline inside
the quotes is kept as is.

### Symbols

Any other token is a symbol. Symbols are case sensitive: `Foo` and
`foo` differ.

### Lists and pairs

```scheme
()              ; the empty list
(a b c)         ; a proper list
(a . b)         ; a pair
(a b . c)       ; a chain of pairs ending in c
```

A lone `.` inside parentheses marks the final cdr. It needs at least one
item before it, exactly one expression after it, and then a `)`.

### Quote

`'x` is shorthand for `(quote x)`.

---

## 3. Data types

| Type       | Written as          | Predicate    |
|------------|---------------------|--------------|
| number     | `42`, `3.14`        | `number?`    |
| boolean    | `#t`, `#f`          | `boolean?`   |
| string     | `"hello"`           | `string?`    |
| symbol     | `foo`               | `symbol?`    |
| empty list | `()`                | `null?`      |
| list       | `(1 2 3)`           | `list?`      |
| pair       | `(1 . 2)`           | `pair?`      |
| procedure  | `#<procedure name>` | `procedure?` |

### Lists and pairs

Every value has exactly one form. A proper list is always a list; a pair
only appears when the chain does not end in `()`. So:

```scheme
'(a . (b c))    ; => (a b c)
(cons 1 '(2 3)) ; => (1 2 3)
(cons 1 2)      ; => (1 . 2)
(cons 1 '())    ; => (1)
```

`pair?` is true for any non-empty list and for any pair. `list?` is
true for `()` and proper lists, false for pairs.

Lists are immutable. There is no `set-car!` or `set-cdr!`, so sharing
structure between lists is always safe.

### Truth

Only `#f` is false. Everything else, including `0`, `""` and `()`, is
true.

```scheme
(if '() 'yes 'no)   ; => yes
(not '())           ; => #f
```

### Printed form

Values print the way they are read, with three notes:

- Numbers print in plain notation between 1e-6 and 1e21 and with an
  exponent outside it: `1000`, `0.25`, `1e+21`, `1e-07`.
- Quote is printed in full: `'(a 'b)` prints as `(a (quote b))`.
- Procedures print as `#<procedure name>`, or `#<procedure>` when
  anonymous. They cannot be read back.

---

## 4. Evaluation

- Numbers, booleans, strings and `()` evaluate to themselves.
- A symbol evaluates to the value it is bound to, or is an error if
  unbound.
- A list `(op arg ...)` is a special form if `op` is one of the
  keywords in section 5; otherwise it is a procedure call.
- A dotted pair cannot be evaluated; quote it.

### Procedure calls

In `(f a b c)`, every element, including `f`, is evaluated from left
to right. The value of `f` must be a procedure; it is then applied to
the values of the arguments.

### Keywords are reserved

Special forms are recognised by name before any lookup. Defining a
variable called `if`, `let` or `quote` does not shadow the keyword;
the special form still wins wherever the name appears in operator
position.

### Tail calls

The tail positions are: the branches of `if`, the last expression of a
body (`lambda`, `let`, `begin`, `when`, `unless`, `cond` clause), the
last operand of `and` and `or`, and the expression produced by `eval`
and `apply`. A call in tail position does not grow the stack, so loops
written as recursion run in constant space:

```scheme
(define (count n)
  (if (= n 0) 'done (count (- n 1))))
(count 1000000)                         ; => done
```

Calls not in tail position, and calls made from inside built-ins such
as `map`, nest normally.

---

## 5. Special forms

### quote

```scheme
(quote x)   'x
```

Returns `x` unevaluated.

### if

```scheme
(if test then)
(if test then else)
```

Evaluates `test`; if true, evaluates `then`, otherwise `else`. Without
an `else`, a false test yields `()`.

### define

```scheme
(define name expr)
(define (name param ...) body ...)
(define (name param ... . rest) body ...)
(define (name . rest) body ...)
```

Binds `name` in the current environment and returns the symbol `name`.
The second form is shorthand for `(define name (lambda (param ...) body ...))`.
Either way the procedure takes the name, which shows when it is
printed and in arity errors.

A `define` inside a body creates a local binding in that body's
environment:

```scheme
(define (f)
  (define y 2)
  (* y y))
```

Redefining a name in the same environment replaces the old binding.

### set!

```scheme
(set! name expr)
```

Assigns to the nearest existing binding of `name`. It is an error if
`name` is unbound. Returns `()`.

### lambda

```scheme
(lambda (a b) body ...)       ; exactly two arguments
(lambda (a . rest) body ...)  ; one or more; rest is a list
(lambda args body ...)        ; any number; args is a list
(lambda () body ...)          ; none
```

Makes a procedure that closes over the current environment. The body
must have at least one expression; its last expression is the result.
Parameters must be symbols. A rest parameter with no extra arguments is
`()`.

### begin

```scheme
(begin expr ...)
```

Evaluates each expression in order and returns the last. `(begin)` is
`()`.

### let

```scheme
(let ((name expr) ...) body ...)
(let loop ((name expr) ...) body ...)
```

Evaluates every `expr` in the outer environment, then evaluates the body
with the names bound. The bindings cannot see each other; there is no
`let*` or `letrec`, so nest `let` or use internal `define` instead.

Named `let` also binds `loop` to a procedure over the names, visible
inside the body. Calling it in tail position iterates:

```scheme
(let loop ((i 0) (acc '()))
  (if (= i 3)
      acc
      (loop (+ i 1) (cons i acc))))     ; => (2 1 0)
```

### cond

```scheme
(cond (test body ...) ... (else body ...))
```

Tries each clause in order. The first one whose test is true has its
body evaluated, and the value of the last body expression is the
result. A clause with only a test returns the test's value. `else`
always matches. If no clause matches the result is `()`. There is no
`=>` form.

```scheme
(cond ((assq 'b '((a 1) (b 2))))  ; => (b 2)
      (else #f))
```

### and, or

```scheme
(and expr ...)
(or expr ...)
```

`and` returns the first false value, or the last value if all are
true; `(and)` is `#t`. `or` returns the first true value, or the last
value; `(or)` is `#f`. Both stop evaluating as soon as the answer is
known.

### when, unless

```scheme
(when test body ...)
(unless test body ...)
```

`when` evaluates the body if `test` is true, `unless` if it is false.
Otherwise the result is `()`.

### eval

```scheme
(eval expr)
```

Evaluates `expr`, then evaluates the result as code. The second
evaluation happens in the current environment, so local names are
visible:

```scheme
(eval '(+ 1 2))                 ; => 3
(let ((x 1)) (eval 'x))         ; => 1
```

### apply

```scheme
(apply f arg ... list)
```

Calls `f` with the `arg`s followed by the items of `list`:

```scheme
(apply + 1 2 '(3 4))            ; => 10
```

`eval` and `apply` are special forms, not procedures. They cannot be
passed as values; `(map apply ...)` fails with `unbound symbol: apply`.
Wrap them in a lambda when needed.

---

## 6. Built-in procedures

Arguments are named by type: `n` number, `k` whole number, `s` string,
`sym` symbol, `l` proper list, `f` procedure, `x` any value. `...`
means any number of the preceding argument.

### 6.1 Numbers

| Procedure          | Result |
|--------------------|--------|
| `(+ n ...)`        | Sum; `(+)` is 0. |
| `(* n ...)`        | Product; `(*)` is 1. |
| `(- n)`            | Negation. |
| `(- n n ...)`      | First minus the rest. |
| `(/ n)`            | Reciprocal. |
| `(/ n n ...)`      | First divided by the rest. |
| `(quotient k k)`   | Integer division, truncated toward zero. |
| `(remainder k k)`  | Remainder with the sign of the dividend. |
| `(abs n)`          | Absolute value. |
| `(min n n ...)`    | Smallest argument. |
| `(max n n ...)`    | Largest argument. |
| `(= n n ...)`      | True if all are equal. |
| `(< n n ...)`      | True if strictly increasing. |
| `(> n n ...)`      | True if strictly decreasing. |
| `(<= n n ...)`     | True if non-decreasing. |
| `(>= n n ...)`     | True if non-increasing. |

The comparisons chain over adjacent arguments: `(< 1 2 3)` is true,
`(< 1 3 2)` is false. With a single argument they return `#t`.

Division by zero is an error for `/`, `quotient` and `remainder`. The
last two also require whole numbers.

`+`, `-`, `*` and `/` report `numeric overflow` instead of returning
infinity:

```scheme
(* 1e200 1e200)                 ; error: *: numeric overflow
```

There is a single number type, so `(/ 1 3)` is `0.3333333333333333`
and `(= 2 2.0)` is true. Integers are exact up to 2^53.

### 6.2 Pairs and lists

| Procedure            | Result |
|----------------------|--------|
| `(car p)`            | First element of a list or pair. |
| `(cdr p)`            | Rest of a list, or the cdr of a pair. |
| `(cons x y)`         | A new pair; a list if `y` is a list. |
| `(list x ...)`       | A list of the arguments. |
| `(length l)`         | Number of items. |
| `(append l ... x)`   | Joins lists; the last argument may be any value. |
| `(reverse l)`        | Items in reverse order. |
| `(list-ref l k)`     | Item `k`, counting from 0. |
| `(list-tail l k)`    | `l` without its first `k` items. |
| `(last l)`           | Final item; an error for `()`. |

`car` and `cdr` of `()` are errors. `length` and the other list
procedures reject pairs that are not proper lists.

```scheme
(cdr '(1))                      ; => ()
(append '(1) '(2) 3)            ; => (1 2 . 3)
(list-tail '(1 2 3) 3)          ; => ()
```

Lists are stored as arrays. `car`, `cdr`, `length` and `list-ref` are
constant time, but `cons` onto a list copies it, so building a list of
n items with repeated `cons` costs O(n²). Prefer `list`, `map`,
`filter` and `append`, or build in reverse and `reverse` once, when
lists get long.

### 6.3 Higher-order procedures

| Procedure                  | Result |
|----------------------------|--------|
| `(map f l ...)`            | List of `(f x ...)` over the lists. |
| `(for-each f l ...)`       | Calls `(f x ...)` for effect; returns `()`. |
| `(filter f l)`             | Items for which `(f x)` is true. |
| `(fold-left f init l ...)` | Folds left, calling `(f acc x ...)`. |
| `(reduce f id l)`          | Folds as in SRFI 1, calling `(f x acc)`. |

`map`, `for-each` and `fold-left` take several lists and stop at the
shortest:

```scheme
(map + '(1 2) '(10 20 30))      ; => (11 22)
```

`fold-left` passes the accumulator first; `reduce` passes it second,
starts with the first item as the accumulator, and returns `id` only for
an empty list:

```scheme
(fold-left cons '() '(1 2 3))   ; => (((() . 1) . 2) . 3)
(reduce + 0 '(1 2 3))           ; => 6
(reduce + 0 '())                ; => 0
```

### 6.4 Searching

| Procedure       | Result |
|-----------------|--------|
| `(member x l)`  | Tail of `l` from the first item `equal?` to `x`, or `#f`. |
| `(memq x l)`    | As `member`, using `eq?`. |
| `(assoc x l)`   | First entry of an association list whose car is `equal?` to `x`, or `#f`. |
| `(assq x l)`    | As `assoc`, using `eq?`. |

The entries of an association list may be lists or pairs:

```scheme
(assoc "b" '(("a" . 1) ("b" . 2)))  ; => ("b" . 2)
(assq 'b '((a 1) (b 2)))            ; => (b 2)
```

### 6.5 Strings and symbols

| Procedure                  | Result |
|----------------------------|--------|
| `(string-length s)`        | Length in characters. |
| `(string-append s ...)`    | Concatenation. |
| `(substring s start)`      | Characters from `start` to the end. |
| `(substring s start end)`  | Characters from `start` up to, not including, `end`. |
| `(string=? s s ...)`       | True if all are equal. |
| `(string<? s s ...)`       | True if strictly increasing. |
| `(string>? s s ...)`       | True if strictly decreasing. |
| `(string<=? s s ...)`      | True if non-decreasing. |
| `(string>=? s s ...)`      | True if non-increasing. |
| `(number->string n)`       | The printed form of `n`. |
| `(string->number s)`       | The number `s` denotes, or `#f`. |
| `(symbol->string sym)`     | The symbol's name. |
| `(string->symbol s)`       | The symbol named `s`. |

Strings are UTF-8. Lengths and indices count characters, not bytes:

```scheme
(string-length "héllo")         ; => 5
(substring "héllo" 1 3)         ; => "él"
```

String comparison orders by bytes, which for UTF-8 is code point order.

`string->number` accepts exactly the number syntax of source code and
returns `#f` for anything else, including surrounding whitespace.

`string->symbol` accepts any string, even one that would not read back
as a symbol, such as `"hello world"`.

### 6.6 Predicates and equality

| Procedure          | True when |
|--------------------|-----------|
| `(null? x)`        | `x` is `()`. |
| `(pair? x)`        | `x` is a non-empty list or a pair. |
| `(list? x)`        | `x` is `()` or a proper list. |
| `(number? x)`      | `x` is a number. |
| `(symbol? x)`      | `x` is a symbol. |
| `(string? x)`      | `x` is a string. |
| `(boolean? x)`     | `x` is `#t` or `#f`. |
| `(procedure? x)`   | `x` is a procedure. |
| `(not x)`          | `x` is `#f`. |
| `(eq? x y)`        | `x` and `y` are the same object. |
| `(equal? x y)`     | `x` and `y` have the same structure. |

`eq?` compares numbers, booleans, strings, symbols and `()` by value,
and procedures and non-empty lists by identity. Two lists are `eq?`
only if they are the same list, or the same tail of one:

```scheme
(eq? '(1) '(1))                 ; => #f
(define l '(1 2 3))
(eq? l l)                       ; => #t
(eq? (cdr l) (cdr l))           ; => #t
(eq? "a" "a")                   ; => #t
```

`equal?` descends into lists and pairs and compares their elements.

---

## 7. Errors

An error stops evaluation and is reported as a single line, prefixed by
the name of the form or procedure that raised it:

```
unbound symbol: foo
not a procedure: 1
car: not a pair: ()
+: not a number: "a"
fact: want 1 argument(s), got 2
let: binding must be (name expr)
/: division by zero
```

Reader errors report the byte offset where they occurred:

```
unexpected ')' at offset 12
dotted pair needs a cdr at offset 5
```

There is no way to catch an error from within Theta.

---

## 8. Missing pieces

Things a Scheme programmer may reach for that Theta does not have:

- input and output (`display`, `read`, ports)
- `let*`, `letrec`, `do`, `case`
- `define-syntax`, quasiquote
- characters, vectors, hash tables
- `set-car!`, `set-cdr!`
- `call/cc`, `dynamic-wind`, error handling
- `modulo`, `floor`, `sqrt` and other numeric functions
- exact integers and rationals

Most of the list and control forms can be written in Theta itself:

```scheme
(define (iota n)
  (let loop ((i (- n 1)) (acc '()))
    (if (< i 0) acc (loop (- i 1) (cons i acc)))))

(define (modulo a b)
  (let ((r (remainder a b)))
    (if (and (not (= r 0)) (not (eq? (< r 0) (< b 0))))
        (+ r b)
        r)))
```

---

## 9. Embedding in Go

Theta is run from Go. `sexp.Unmarshal` reads source text into values,
`knight.Eval` evaluates one value, and `sexp.Marshal` prints the
result:

```go
exprs, err := sexp.Unmarshal(src)
if err != nil {
	return err
}
env := knight.NewEnv()
var v any
for _, x := range exprs {
	if v, err = knight.Eval(x, env); err != nil {
		return err
	}
}
out, err := sexp.Marshal(v)
```

Values map onto Go types as follows:

| Theta      | Go                         |
|------------|----------------------------|
| number     | `float64`                  |
| boolean    | `bool`                     |
| string     | `string`                   |
| symbol     | `sexp.Symbol`              |
| `()`       | `nil`                      |
| list       | `[]any` (never empty)      |
| pair       | `sexp.Pair` (`[2]any`)     |
| procedure  | `*knight.Builtin`, `*knight.Lambda` |

`env.Define(name, value)` binds a value in an environment before
evaluation, which is how a host passes data in. Build lists with
`sexp.Chain(items, tail)` so they keep the canonical form: an empty
list must be `nil`, never `[]any{}`, and a chain ending in a list must
be flattened into that list.
