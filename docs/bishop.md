# (Θ) Bishop Programming Manual

Bishop is a small Lisp in the Scheme tradition. This manual describes
the language: its syntax, its values, how programs are evaluated, and
the procedures every program can use.

Bishop is deliberately small. It has lexical scope, first-class
procedures, proper tail calls, immutable lists, and a single numeric
type: the 64-bit integer. There are no booleans, no pairs, no floating
point, no mutation, no macros, no continuations, and, for now, no input
or output procedures.

---

## 1. A first taste

```scheme
; Sum the squares of a list.
(def square (fn (x) (* x x)))

(def sum-squares
  (fn (l) (fold + 0 (map square l))))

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

The characters `( ) " ' ;` and whitespace end a token. Everything else
may appear inside a symbol, so `string->number`, `a.b`, `*x*`, `/%` and
`...` are all ordinary symbols. Because `'` is a delimiter, `a'b` reads
as two expressions: `a` and `'b`.

### Numbers

A token is read as a number when it starts with a digit, or with `+` or
`-` followed by a digit. Decimal and hexadecimal are accepted:

```scheme
42   -7   +3   0x1F   0X1f   -0x10
```

Every number is a signed 64-bit integer. A token that looks like a
number but does not parse is an error, not a symbol: `1.5`, `0x`,
`12abc`, `0xZZ` and `9223372036854775808` are all rejected. There is no
octal (`017` is decimal 17), no binary, and no `_` digit separator.

A lone `+` or `-` is a symbol, which is why `(- 5)` works. So is `-x`.

### Strings

Strings are written between double quotes. Three escapes exist:

| Escape | Meaning      |
|--------|--------------|
| `\n`   | newline      |
| `\"`   | double quote |
| `\\`   | backslash    |

Any other escape (`\t`, `\x41`) is an error. A literal newline inside
the quotes is kept as is. Strings are byte strings: `len` and
`substring` count bytes, not characters.

### Symbols

Any other token is a symbol. Symbols are case sensitive: `Foo` and
`foo` differ.

### Lists

```scheme
()              ; the empty list
(a b c)         ; a list
(a (b 1) ())    ; lists nest
```

There is no dotted pair syntax: `.` is an ordinary symbol.

### Quote

`'x` is shorthand for `(quote x)`. The reader gives `'` no other
meaning; in particular it knows nothing about `nil`, which it reads as
a plain symbol.

---

## 3. Data types

| Type      | Written as     | Predicate    |
|-----------|----------------|--------------|
| number    | `42`, `0x1F`   | `number?`    |
| string    | `"hello"`      | `string?`    |
| symbol    | `foo`          | `symbol?`    |
| list      | `(1 2 3)`, `()`| `list?`      |
| procedure | `#<procedure>` | `procedure?` |

The empty list `()` is an ordinary list, tested with `null?`. It is
not `0`, not `nil`, and not false.

### Truth

There is no boolean type. The number `0` is false; every other value is
true, including `()`, `""`, and every symbol. Predicates and
comparisons return `1` for true and `0` for false.

```scheme
(if 0  'y 'n)     ; => n
(if () 'y 'n)     ; => y
(if "" 'y 'n)     ; => y
```

### nil

`nil` is not a literal. It is a global variable bound to `0`, so it
reads as a symbol and evaluates to zero:

```scheme
nil               ; => 0
'nil              ; => nil   (the symbol)
(= nil 0x0000)    ; => 1
(= 'nil 0)        ; => 0
```

Like any global, `nil` can be redefined.

### Strings and symbols

A string and a symbol with the same spelling are different values:

```scheme
(= 'hello "hello")                    ; => 0
(= 'hello (string->symbol "hello"))   ; => 1
```

### Printed form

Values print as they are read: numbers in decimal, strings quoted with
the same three escapes, symbols bare, lists in parentheses. Every
procedure prints as `#<procedure>`, which cannot be read back.

```scheme
(list 1 'a "s\n" ())    ; => (1 a "s\n" ())
car                     ; => #<procedure>
```

---

## 4. Evaluation

- A number, string or procedure evaluates to itself.
- A symbol evaluates to its binding, searching the current scope and
  then each enclosing scope out to the global one. An unbound symbol is
  an error.
- The empty list `()` evaluates to itself.
- A non-empty list is either a special form (section 5) or a procedure
  call.

### Procedure calls

In `(f a b ...)`, the head `f` and then each argument are evaluated left
to right, and the procedure is applied to the argument values. The head
may be any expression that yields a procedure:

```scheme
((if 1 + -) 3 2)        ; => 5
((fn (x) (* x 2)) 21)   ; => 42
```

Calling a value that is not a procedure is an error
(`1 is not a procedure`). A lambda must get exactly as many arguments
as it has parameters.

### Special form names are reserved

A list whose head is one of the symbols `quote`, `if`, `define`, `def`,
`lambda`, `fn`, `begin`, `let`, `cond`, `and`, `or` or `eval` is always
that special form. The check happens before any lookup, so binding one of
these names has no effect on the form:

```scheme
(define if 1)
(if 0 'y 'n)            ; => n
```

These names are not values: `(map and l)` fails with an unbound symbol.

### Tail calls

A call in tail position does not grow the stack, so loops written as
recursion run in constant space. The tail positions are:

- the body of a lambda;
- the `then` and `else` branches of `if`;
- the last expression of `begin`;
- the body of `let`;
- the chosen expression of a `cond` clause;
- the last expression of `and` and `or`;
- the value computed by `eval`;
- the call made by `apply`, and the last call made by `fold`.

```scheme
(def count (fn (n) (if (= n 0) 'done (count (- n 1)))))
(count 1000000)         ; => done
```

The other calls made by `map`, `filter` and `fold` are not tail calls:
each result is still needed afterwards. Recursion that is not in tail
position uses stack space for every level, and recursing too deeply
aborts the program outright instead of raising an error that Bishop
code could report.

---

## 5. Special forms

### quote

```scheme
(quote x)   'x
```

Yields `x` unevaluated. `'(a 1 ())` is the list `(a 1 ())`.

### if

```scheme
(if test then)
(if test then else)
```

Evaluates `test`; if it is true, evaluates `then`, otherwise `else`.
Without an `else`, a false test yields `0`.

### define, def

```scheme
(define name expr)
(def name expr)
```

Evaluates `expr` and binds it to `name` in the current scope. The
result is the symbol `name`, not the value:

```scheme
(def x 5)       ; => x
x               ; => 5
```

Defining an existing name in the same scope replaces it. A `define`
inside a procedure body binds in that call's scope and is gone when the
call returns. There is no `(define (f x) ...)` shorthand: write
`(define f (lambda (x) ...))`.

Since a procedure captures its scope by reference, a procedure can call
itself, or a procedure defined after it, by name.

### lambda, fn

```scheme
(lambda (param...) body)
(fn (param...) body)
```

Creates a procedure. The parameters must be symbols, and the body is a
single expression; use `begin` for more than one. The procedure
captures the scope it was created in:

```scheme
(def adder (fn (n) (fn (x) (+ x n))))
((adder 3) 4)           ; => 7
```

There are no variadic or optional parameters.

### begin

```scheme
(begin expr...)
```

Evaluates each expression in order and yields the last. `(begin)`
yields `0`. `begin` does not open a new scope.

### let

```scheme
(let ((name expr)...) body)
```

Evaluates every `expr` in the enclosing scope, then evaluates `body` in
a new scope with each `name` bound. The initialisers cannot see each
other:

```scheme
(def a 10)
(let ((a 1) (b a)) b)   ; => 10
```

The body is a single expression. There is no `let*` or `letrec`; nest
`let`s, or `define` inside a `begin`.

### cond

```scheme
(cond (test expr)... (else expr))
```

Evaluates each `test` in order and yields the `expr` of the first that
is true. A clause whose test is the symbol `else` always matches. If no
clause matches, the result is `0`. Each clause holds exactly one test
and one expression.

### and, or

```scheme
(and expr...)
(or expr...)
```

`and` evaluates left to right and stops at the first false value,
yielding `0`; otherwise it yields the last value. `(and)` is `1`.

`or` evaluates left to right and stops at the first true value,
yielding it; otherwise it yields the last value. `(or)` is `0`.

```scheme
(and 1 2 3)             ; => 3
(or 0 7 undefined)      ; => 7, undefined is never evaluated
```

### eval

```scheme
(eval expr)
```

Evaluates `expr`, then evaluates its value as an expression in the
current scope. The second evaluation is in tail position, and it sees
the local bindings of the caller:

```scheme
(def f (fn (x) (eval '(* x x))))
(f 7)                   ; => 49
```

A `define` passed to `eval` binds in the current scope, as if it had
been written in place of the `eval`:

```scheme
(eval '(def z 9))
z                       ; => 9
(let ((a 1)) (eval '(def b 2)))
b                       ; error: unbound symbol b
```

Since `eval` is a special form, it is not a value and cannot be passed
to `map` or `apply`.

---

## 6. Built-in procedures

The built-in procedures are bound in the global environment of every
program. They are ordinary values: they can be passed as arguments,
stored in lists, and rebound with `define`. Each checks its argument
count and types and fails with a message naming itself, as in
`+: a is not a number`.

### 6.1 Arithmetic

| Procedure       | Result                                         |
|-----------------|------------------------------------------------|
| `(+ n...)`      | sum; `(+)` is `0`                              |
| `(* n...)`      | product; `(*)` is `1`                          |
| `(- n)`         | negation                                       |
| `(- n m...)`    | `n` minus each `m`, left to right              |
| `(/ n m)`       | quotient, truncated toward zero                |
| `(% n m)`       | remainder, with the sign of `n`                |
| `(/% n m)`      | the list `(quotient remainder)`                |
| `(min n...)`    | smallest of one or more numbers                |
| `(max n...)`    | largest of one or more numbers                 |

Arithmetic wraps on overflow:

```scheme
(+ 9223372036854775807 1)   ; => -9223372036854775808
(/ -7 2)                    ; => -3
(/% -7 2)                   ; => (-3 -1)
```

Division or remainder by zero is an error.

### 6.2 Bitwise

| Procedure    | Result                                       |
|--------------|----------------------------------------------|
| `(& n m)`    | and                                          |
| `(\| n m)`   | or                                           |
| `(^ n m)`    | exclusive or                                 |
| `(~ n)`      | complement                                   |
| `(<< n k)`   | shift left by `k`                            |
| `(>> n k)`   | arithmetic shift right by `k`                |

A negative shift count is an error. Shifting by 64 or more yields `0`,
or `-1` for `>>` of a negative number.

### 6.3 Comparison and logic

| Procedure       | Result                                       |
|-----------------|----------------------------------------------|
| `(= x y)`       | `1` if `x` and `y` are equal                 |
| `(eq? x y)`     | the same as `=`                              |
| `(< x y)`       | less than                                    |
| `(> x y)`       | greater than                                 |
| `(<= x y)`      | less than or equal                           |
| `(>= x y)`      | greater than or equal                        |
| `(not x)`       | `1` if `x` is `0`, else `0`                  |

`=` compares any two values. Numbers, strings and symbols are equal
when they have the same type and value. Lists are equal when they have
the same length and equal elements. Procedures made with `lambda` are
equal only to themselves. Built-in procedures are never equal, not even
to themselves:

```scheme
(= '(1 (a)) (list 1 '(a)))  ; => 1
(= () 0)                    ; => 0
(def f (fn (x) x))
(eq? f f)                   ; => 1
(eq? + +)                   ; => 0
```

The ordering procedures take two numbers or two strings. Strings
compare byte by byte. Mixing the two, or passing anything else, is an
error.

### 6.4 Lists

Lists are never modified; every procedure here returns a new list or
shares structure with its arguments.

| Procedure            | Result                                         |
|----------------------|------------------------------------------------|
| `(list x...)`        | a list of the arguments                        |
| `(cons x l)`         | `l` with `x` in front; `l` must be a list      |
| `(car l)`            | first element of a non-empty list              |
| `(cdr l)`            | all but the first element of a non-empty list  |
| `(null? x)`          | `1` if `x` is `()`                             |
| `(len x)`            | length of a list, or bytes in a string         |
| `(append l...)`      | the lists joined end to end                    |
| `(reverse l)`        | `l` in reverse order                           |
| `(nth l i)`          | element `i`, counting from `0`                 |

`car` or `cdr` of `()` is an error, as is an `nth` index outside the
list.

### 6.5 Higher-order procedures

| Procedure            | Result                                         |
|----------------------|------------------------------------------------|
| `(map f l)`          | `(f x)` for each element `x`                   |
| `(filter f l)`       | the elements for which `(f x)` is true         |
| `(fold f init l)`    | left fold: `(f (f (f init x1) x2) x3)`; `init` if `l` is `()` |
| `(apply f l)`        | `f` called with the elements of `l` as arguments |

`map` and `filter` take one list only. `f` may be any procedure. The
call `apply` makes, and the last call `fold` makes, are
tail calls (section 4), so a procedure can loop through them in
constant space.

```scheme
(map (fn (x) (* x x)) '(1 2 3))               ; => (1 4 9)
(fold (fn (acc x) (cons x acc)) () '(1 2 3))  ; => (3 2 1)
(apply + '(1 2 3))                            ; => 6
```

### 6.6 Strings and symbols

| Procedure                  | Result                                   |
|----------------------------|------------------------------------------|
| `(concat s...)`            | the strings joined; `(concat)` is `""`   |
| `(substring s start end)`  | bytes `start` up to but not including `end` |
| `(string->symbol s)`       | the symbol spelled `s`                   |
| `(symbol->string sym)`     | the spelling of `sym`                    |
| `(number->string n)`       | `n` in decimal                           |
| `(string->number s)`       | the number `s` spells                    |

`string->number` accepts exactly what the reader accepts as a number
literal, so `"-0x10"` gives `-16`, while `"1.5"`, `"abc"` and `"1 2"`
are errors. `number->string` always writes decimal.

### 6.7 Type predicates

| Procedure          | True for                   |
|--------------------|----------------------------|
| `(number? x)`      | numbers                    |
| `(string? x)`      | strings                    |
| `(symbol? x)`      | symbols                    |
| `(list? x)`        | lists, including `()`      |
| `(procedure? x)`   | all procedures             |

### 6.8 Raising errors

| Procedure      | Result                                              |
|----------------|-----------------------------------------------------|
| `(error msg)`  | stops evaluation with the string `msg`              |

---

## 7. Errors

Every error stops evaluation of the whole program; there is no way to
catch one from Bishop code. An error is reported as a single line of
text, for example:

```
unbound symbol undefined
1 is not a procedure
procedure wants 1 arguments, got 0
if wants 2 or 3 arguments
let: bad binding (a)
car of empty list
/: division by zero
nth: index 1 out of range for length 1
```

Reader errors (`unterminated list`, `unexpected ')' at offset 0`,
`bad number "1.5"`, `bad escape \q in string`) are reported before any
expression runs.

A program raises its own errors with `error` (section 6.8):

```scheme
(def safe-div
  (fn (n m) (if (= m 0) (error "safe-div: zero divisor") (/ n m))))
(safe-div 1 0)          ; error: safe-div: zero divisor
```

---

## 8. Missing pieces

Bishop leaves out a good deal of Scheme on purpose:

- **No booleans.** `0` is false; `#t` and `#f` are ordinary symbols.
- **No pairs.** Lists are flat sequences; `cons` needs a list as its
  second argument and there is no dotted syntax.
- **No mutation.** There is no `set!`; a binding can only be replaced
  by a new `define` in the same scope.
- **No floating point.** Numbers are 64-bit integers that wrap.
- **No multi-expression bodies.** `lambda` and `let` take exactly one
  body expression; use `begin`.
- **No variadic procedures, `let*`, `letrec`, `when`, `unless`,
  `case`, `do` or named `let`.**
- **No macros, quasiquote or continuations.**
- **No input or output.**

---

## Appendix A: the eight queens

Place eight queens on a chess board so that no two attack each other:
no two may share a row, a column, or a diagonal. The puzzle dates from
1848, and Gauss was among the first to study it. This appendix solves it
for any board size.

### Representing a board

Since every row holds exactly one queen, a partial solution is a list
of column numbers, one per filled row. The most recently placed queen
comes first, so adding a queen is a single `cons`. The list `(1 3)`
means a queen in column 3 of the first row and column 1 of the second.

### The program

```scheme
; The list (lo lo+1 ... hi-1).
(def range
  (fn (lo hi)
    (if (>= lo hi) () (cons lo (range (+ lo 1) hi)))))

(def abs (fn (n) (if (< n 0) (- n) n)))

; Can a queen go in column col, given the columns of the queens
; already placed, nearest row first? dist is how many rows up the
; first of them is.
(def safe?
  (fn (col dist placed)
    (cond ((null? placed) 1)
          ((= col (car placed)) 0)
          ((= dist (abs (- col (car placed)))) 0)
          (else (safe? col (+ dist 1) (cdr placed))))))

; Every way to place k non-attacking queens in the first k rows of an
; n by n board.
(def queens
  (fn (n k)
    (if (= k 0)
        (list ())
        (fold append ()
          (map (fn (placed)
                 (map (fn (col) (cons col placed))
                      (filter (fn (col) (safe? col 1 placed))
                              (range 0 n))))
               (queens n (- k 1)))))))

; Draw one solution as a list of rows.
(def draw
  (fn (n solution)
    (map (fn (q)
           (fold concat ""
             (map (fn (c) (if (= c q) "Q" ".")) (range 0 n))))
         (reverse solution))))
```

`safe?` walks up the board from the new queen. The queen `dist` rows up
attacks the new square if it is in the same column, or if its column
differs by exactly `dist`, which puts it on a diagonal. Each step is a
tail call in a `cond` clause, so the walk runs in constant space.

`queens` builds the solutions row by row. It takes every way of filling
the first `k - 1` rows, extends each with every safe column, and joins
the resulting lists with `fold append ()`. With no rows to fill, there
is exactly one solution, the empty board, hence `(list ())` rather than
`()`.

`draw` turns a solution into one string per row. The solution is
reversed first, so the first row is drawn first.

### Results

```scheme
(len (queens 8 8))                ; => 92
(car (queens 8 8))                ; => (3 1 6 2 5 7 4 0)
(draw 8 (car (queens 8 8)))
; => ("Q......." "....Q..." ".......Q" ".....Q.."
;     "..Q....." "......Q." ".Q......" "...Q....")
(map (fn (n) (len (queens n n))) (range 1 9))
; => (1 0 0 2 10 4 40 92)
```

The last line counts the solutions for boards of size one to eight.
Boards of size two and three have none.

---

## Appendix B: running Bishop from Go

The language is implemented by two Go packages: `internal/bishop` holds
the reader, evaluator and printer, and `internal/libscheme` holds the
built-in procedures. A host program reads, evaluates and prints like
this:

```go
exprs, err := bishop.Unmarshal(src)
if err != nil {
	return err
}
env := bishop.Global()
libscheme.Load(env)
var v any
for _, x := range exprs {
	if v, err = bishop.Eval(x, env); err != nil {
		return err
	}
}
out, err := bishop.Marshal(v)
```

Bishop values are plain Go values: a number is an `int`, a string a
`string`, a symbol a `bishop.Symbol`, a list an `[]any` (`()` is
`[]any{}`), and a procedure a `bishop.Builtin` or `*bishop.Lambda`.

A host passes data or new procedures in with `env.Set(name, value)`
before evaluation. A `bishop.Builtin` must not modify the lists it is
given, since lists share storage, and can return `bishop.Tail{F, Args}`
to have its call to `F` made in tail position, as `apply` and `fold`
do.
