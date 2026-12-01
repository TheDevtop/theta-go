# (Θ) Programming Manual

Theta is a small Lisp in the Scheme tradition. This manual describes
the language: its syntax, its values, how programs are evaluated, and
the procedures every program can use.

Theta is deliberately small. It has lexical scope, first-class
procedures, proper tail calls, immutable lists, and a single numeric
type: the 64-bit integer. The only mutable value is the box. There are
no booleans, no pairs, no floating point, no assignment, no macros, no
continuations, and, for now, no input or output procedures.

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

Strings are written between double quotes. Four escapes exist:

| Escape | Meaning      |
|--------|--------------|
| `\n`   | newline      |
| `\"`   | double quote |
| `\'`   | single quote |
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
| box       | `#<box>`       | `box?`       |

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
the escapes `\n`, `\"` and `\\`, symbols bare, lists in parentheses. Every
procedure prints as `#<procedure>` and every box as `#<box>`; neither
can be read back.

```scheme
(list 1 'a "s\n" ())    ; => (1 a "s\n" ())
car                     ; => #<procedure>
```

---

## 4. Evaluation

- A number, string, procedure or box evaluates to itself.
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
- the call made by `apply`, the last call made by `fold` and `|>`, and
  the call made by a procedure that `partial` returns.

```scheme
(def count (fn (n) (if (= n 0) 'done (count (- n 1)))))
(count 1000000)         ; => done
```

The other calls made by `map`, `filter`, `fold` and `|>` are not tail
calls:
each result is still needed afterwards. Recursion that is not in tail
position uses stack space for every level, and recursing too deeply
aborts the program outright instead of raising an error that Theta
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

A procedure can take any number of arguments. Write a single symbol in
place of the parameter list, and it receives all the arguments as a
list:

```scheme
(lambda args body)
```

```scheme
((fn args args) 1 2 3)          ; => (1 2 3)
((fn args args))                ; => ()
```

To name some leading arguments, take them from the list:

```scheme
(def tagged
  (fn args
    (let ((tag (car args)) (items (cdr args)))
      (cons tag items))))
(tagged 'nums 1 2)              ; => (nums 1 2)
```

Unlike a parameter list, this checks no argument count: `(tagged)`
fails only when `car` meets the empty list. There are no optional
parameters.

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
the same length and equal elements. Boxes and procedures made with
`lambda` are equal only to themselves. Built-in procedures are never equal, not even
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
| `(partial f x...)`   | `f` with its first arguments fixed to `x...`   |
| `(\|> x f...)`       | `x` passed through each `f`, left to right     |

`map` and `filter` take one list only. `f` may be any procedure. The
call `apply` makes, the last call `fold` and `|>` make, and the call
made by a procedure from `partial` are tail calls (section 4), so a
procedure can loop through them in constant space.

`partial` returns a procedure that calls `f` with the fixed arguments
followed by its own. `(|> x f g h)` computes `(h (g (f x)))`; with no
procedures it yields `x`. Together they make pipelines, as in the
last example:

```scheme
(map (fn (x) (* x x)) '(1 2 3))               ; => (1 4 9)
(fold (fn (acc x) (cons x acc)) () '(1 2 3))  ; => (3 2 1)
(apply + '(1 2 3))                            ; => 6
((partial + 1 2) 3 4)                         ; => 10
(map (partial * 2) '(1 2 3))                  ; => (2 4 6)

(|> '(1 2 3 4)
    (partial map (fn (x) (* x x)))
    (partial filter (fn (x) (> x 4)))
    (partial fold + 0))                       ; => 25
```

`partial` fixes arguments from the left only. To fix a later one,
write the procedure out, as in `(fn (x) (- x 1))`. Too many arguments
are only reported when the returned procedure is called. A procedure
made by `partial` is a built-in procedure, so like every built-in it is
not equal to anything, not even itself (section 6.3).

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

### 6.7 Boxes

A box is a mutable cell holding one value. It is the only value in
Theta that can change.

| Procedure          | Result                                    |
|--------------------|-------------------------------------------|
| `(box x)`          | a new box holding `x`                     |
| `(unbox b)`        | the value in `b`                          |
| `(set-box! b x)`   | stores `x` in `b`, and yields `x`         |

Two boxes are equal only if they are the same box. A box shared between
procedures lets them share state:

```scheme
(def counter
  (fn () (let ((n (box 0)))
           (fn () (set-box! n (+ (unbox n) 1))))))
(def c (counter))
(c)                     ; => 1
(c)                     ; => 2
```

### 6.8 Type predicates

| Procedure          | True for                   |
|--------------------|----------------------------|
| `(number? x)`      | numbers                    |
| `(string? x)`      | strings                    |
| `(symbol? x)`      | symbols                    |
| `(list? x)`        | lists, including `()`      |
| `(procedure? x)`   | all procedures             |
| `(box? x)`         | boxes                      |

### 6.9 Raising errors

| Procedure      | Result                                              |
|----------------|-----------------------------------------------------|
| `(error msg)`  | stops evaluation with the string `msg`              |

### 6.10 Loading files

| Procedure        | Result                                          |
|------------------|-------------------------------------------------|
| `(load name)`    | evaluates the file `name`, yields its last value |

The expressions in the file are evaluated in the global environment,
wherever `load` is called from, so its definitions are seen by the
whole program. A loaded file may itself call `load`. A relative `name`
is found from the directory Theta was started in. An empty file yields
`0`.

```scheme
(load "lib.th")
```

---

## 7. Errors

Every error stops evaluation of the whole program; there is no way to
catch one from Theta code. An error is reported as a single line of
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

A program raises its own errors with `error` (section 6.9):

```scheme
(def safe-div
  (fn (n m) (if (= m 0) (error "safe-div: zero divisor") (/ n m))))
(safe-div 1 0)          ; error: safe-div: zero divisor
```

---

## 8. Missing pieces

Theta leaves out a good deal of Scheme on purpose:

- **No booleans.** `0` is false; `#t` and `#f` are ordinary symbols.
- **No pairs.** Lists are flat sequences; `cons` needs a list as its
  second argument.
- **No assignment.** There is no `set!`; a binding can only be replaced
  by a new `define` in the same scope. Lists, strings and symbols never
  change. State that must change lives in a box.
- **No floating point.** Numbers are 64-bit integers that wrap.
- **No multi-expression bodies.** `lambda` and `let` take exactly one
  body expression; use `begin`.
- **No optional parameters, `let*`, `letrec`, `when`, `unless`,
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

### Counting faster with bitmasks

The program above builds every partial board as a list, which is
convenient for drawing but slow for counting. When only the number of
solutions matters, the board fits in a few integers. Bit `i` stands
for column `i`, and three numbers record which squares of the current
row are attacked:

- `cols` has a bit for every column that already holds a queen;
- `left` and `right` have a bit for every square attacked along a
  diagonal. A diagonal moves one column per row, so on the way to the
  next row `left` shifts one bit left and `right` one bit right.

The free squares of a row are the bits of `full` that none of the
three has set. `(& free (- free))` isolates the lowest of them, since
in two's complement `(- free)` flips every bit above the lowest set
one.

```scheme
; Count the ways to fill the remaining rows of a board whose columns are
; the bits of full. cols, left and right have a bit set for each square
; of the current row attacked by a queen above it: straight down, or
; along a diagonal running down and to the left or to the right.
(def place
  (fn (full cols left right)
    (if (= cols full)
        1
        (try full cols left right
             (& full (~ (| cols (| left right))))))))

; Put a queen on each free square in turn, lowest bit first, and add up
; the counts. The diagonals shift one column on their way down.
(def try
  (fn (full cols left right free)
    (if (= free 0)
        0
        (let ((bit (& free (- free))))
          (+ (place full (| cols bit) (<< (| left bit) 1) (>> (| right bit) 1))
             (try full cols left right (- free bit)))))))

(def solutions
  (fn (n) (place (- (<< 1 n) 1) 0 0 0)))
```

The board is full when every column holds a queen, that is when
`cols` equals `full`. Each call to `place` fills one row, so the
recursion is only as deep as the board is wide.

```scheme
(solutions 8)           ; => 92
(map solutions '(1 2 3 4 5 6 7 8 9 10 11 12))
; => (1 0 0 2 10 4 40 92 352 724 2680 14200)
```

On an eight by eight board this version is about ten times faster than
the list version, and on a ten by ten board about thirty times, because
it never builds a list.

---

## Appendix B: a metacircular evaluator

A metacircular evaluator is an interpreter for a Lisp written in that
same Lisp. The idea goes back to McCarthy's original description of
Lisp, and Abelson and Sussman made it the centrepiece of *Structure and
Interpretation of Computer Programs*. This appendix builds one for a
large subset of Theta, written in Theta.

### Design

The interpreted language has numbers, strings, symbols and lists, the
special forms `quote`, `if`, `fn`, `def`, `begin`, `cond`, `let` and
`eval`, and procedure calls. Programs are ordinary Theta lists, so no
reader is needed: quoting a program is enough.

- **Environments are lists of frames.** The innermost frame comes
  first. A frame is a box holding a list of `(name value)` bindings.
  `def` adds a binding to the innermost frame with `set-box!`, so every
  procedure that shares the frame sees it, including procedures defined
  earlier. That is all recursion and mutual recursion need.
- **Procedures are Theta procedures.** `fn` makes a variadic Theta
  procedure that collects its arguments, binds them in a new frame and
  evaluates the body there. Calling one is just `apply`, and it can be
  passed to Theta's `map`, `filter` and `fold` like any other
  procedure.
- **Primitives are borrowed from Theta.** The outermost frame binds a
  list of names to their Theta values, found with `eval`.

### The program

The evaluator is kept as a quoted list, `evaluator`, and installed by
evaluating it as one `begin`. Keeping the source as data lets the
evaluator run itself later on.

```scheme
(def evaluator '(

  ; Evaluate expression x in environment env.
  (def m-eval
    (fn (x env)
      (cond ((symbol? x) (lookup x env))
            ((not (list? x)) x)
            ((null? x) x)
            ((= (car x) 'quote) (nth x 1))
            ((= (car x) 'if)
             (if (m-eval (nth x 1) env)
                 (m-eval (nth x 2) env)
                 (if (= (len x) 4) (m-eval (nth x 3) env) 0)))
            ((= (car x) 'fn) (m-fn (nth x 1) (nth x 2) env))
            ((= (car x) 'def)
             (m-define (nth x 1) (m-eval (nth x 2) env) env))
            ((= (car x) 'begin) (m-seq (cdr x) env))
            ((= (car x) 'cond) (m-cond (cdr x) env))
            ((= (car x) 'let)
             (m-eval (cons (list 'fn (map car (nth x 1)) (nth x 2))
                           (map (fn (b) (nth b 1)) (nth x 1)))
                     env))
            ((= (car x) 'eval) (m-eval (m-eval (nth x 1) env) env))
            (else (apply (m-eval (car x) env)
                         (map (fn (a) (m-eval a env)) (cdr x)))))))

  ; A procedure made by fn is a Theta procedure.
  (def m-fn
    (fn (params body env)
      (fn args (m-eval body (cons (box (bind params args)) env)))))

  (def m-seq
    (fn (body env)
      (cond ((null? body) 0)
            ((null? (cdr body)) (m-eval (car body) env))
            (else (begin (m-eval (car body) env)
                         (m-seq (cdr body) env))))))

  (def m-cond
    (fn (clauses env)
      (cond ((null? clauses) 0)
            ((= (car (car clauses)) 'else)
             (m-eval (nth (car clauses) 1) env))
            ((m-eval (car (car clauses)) env)
             (m-eval (nth (car clauses) 1) env))
            (else (m-cond (cdr clauses) env)))))

  ; An environment is a list of frames, innermost first. A frame is a
  ; box holding a list of (name value) bindings.
  (def lookup
    (fn (s env)
      (if (null? env)
          (error (concat "unbound symbol " (symbol->string s)))
          (scan s (unbox (car env)) (cdr env)))))

  (def scan
    (fn (s bindings env)
      (cond ((null? bindings) (lookup s env))
            ((= s (car (car bindings))) (nth (car bindings) 1))
            (else (scan s (cdr bindings) env)))))

  (def m-define
    (fn (name val env)
      (begin
        (set-box! (car env) (cons (list name val) (unbox (car env))))
        name)))

  ; Pair parameters with arguments. A lone symbol takes them all.
  (def bind
    (fn (params args)
      (cond ((symbol? params) (list (list params args)))
            ((null? params)
             (if (null? args) () (error "too many arguments")))
            ((null? args) (error "too few arguments"))
            (else (cons (list (car params) (car args))
                        (bind (cdr params) (cdr args)))))))

  ; The primitives are borrowed from Theta.
  (def global
    (list (box (cons (list 'nil 0)
                     (map (fn (s) (list s (eval s)))
                          '(+ - * / % = < > not car cdr cons list append
                            null? nth len map apply symbol? list?
                            procedure? concat symbol->string error
                            box unbox set-box!))))))

  ; Run a program, a list of expressions, in a fresh top-level frame.
  (def run (fn (program) (m-seq program (cons (box ()) global))))
))

(eval (cons 'begin evaluator))
```

`m-eval` dispatches on the form of an expression: symbols are looked
up, other atoms evaluate to themselves, special forms are handled case
by case, and everything else is a call. A call evaluates the head and
the arguments and hands them to `apply`. `let` is rewritten into a call
of an `fn`, and `eval` evaluates its argument and then evaluates the
result.

`m-fn` is where interpreted procedures come from. `bind` pairs the
parameters with the arguments and understands both parameter forms of
Theta: a list of symbols, and a lone symbol that takes every
argument.

`lookup` and `scan` search the frames from the inside out. `m-define`
puts a new binding in front of the innermost frame, so a second `def`
of the same name shadows the first.

The evaluator only uses forms and primitives that it implements itself,
which is what lets it run its own source.

### Running programs

```scheme
(run '((def fact (fn (n) (if (= n 0) 1 (* n (fact (- n 1))))))
       (fact 10)))                              ; => 3628800

(run '((def adder (fn (n) (fn (x) (+ x n))))
       ((adder 3) 4)))                          ; => 7

(run '((map (fn (x) (* x x)) '(1 2 3))))        ; => (1 4 9)

(run '((def sum (fn xs (apply + xs)))
       (sum 1 2 3 4)))                          ; => 10

(run '((let ((a 1) (b 2)) (+ a b))))            ; => 3

(run '((def x 1) (def x (+ x 1)) x))            ; => 2

(run '((def counter
         (fn () (let ((n (box 0)))
                  (fn () (set-box! n (+ (unbox n) 1))))))
       (def c (counter))
       (c) (c) (c)))                            ; => 3

(run '(undefined))          ; error: unbound symbol undefined
(run '(((fn (x) x))))       ; error: too few arguments
```

The call at the end of `m-eval` goes through `apply`, which calls in
tail position, and the body of every interpreted procedure is evaluated
by a tail call to `m-eval`. So the interpreted language has proper tail
calls too. Two mutually recursive procedures can call each other a
hundred thousand times in constant space:

```scheme
(run '((def even? (fn (n) (if (= n 0) 1 (odd? (- n 1)))))
       (def odd?  (fn (n) (if (= n 0) 0 (even? (- n 1)))))
       (even? 100001)))                         ; => 0
```

### Running itself

Appending a program to `evaluator` gives a program that first defines
the evaluator and then uses it:

```scheme
(run (append evaluator
  '((run '((def fact (fn (n) (if (= n 0) 1 (* n (fact (- n 1))))))
           (fact 5))))))                        ; => 120
```

Here Theta runs the evaluator, which runs a second copy of the
evaluator, which computes `(fact 5)`. Going one level further only
needs the inner copy to know its own source:

```scheme
(run (append evaluator
  (list (list 'def 'evaluator (list 'quote evaluator))
        '(run (append evaluator '((run '((+ 1 2)))))))))   ; => 3
```

Each level is much slower than the one beneath it: the last example
takes about a third of a second to add two numbers.

### Differences from Theta

The interpreted language is close to Theta, but not identical:

- Only the short names `fn` and `def` exist, not `lambda` and `define`,
  and there is no `and` or `or`.
- Only the primitives listed in `global` are available.
- Errors raised by the evaluator itself, such as a wrong number of
  arguments, are worded differently.

---

## Appendix C: running Theta from Go

The language is implemented by the Bishop engine, in two Go packages:
`internal/bishop` holds the reader, evaluator and printer, and
`internal/libscheme` holds the built-in procedures. A host program
reads, evaluates and prints like this:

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

Theta values are plain Go values: a number is an `int`, a string a
`string`, a symbol a `bishop.Symbol`, a list an `[]any` (`()` is
`[]any{}`), a box a `*bishop.Box`, and a procedure a `bishop.Builtin`
or `*bishop.Lambda`.

A host passes data or new procedures in with `env.Set(name, value)`
before evaluation. A `bishop.Builtin` must not modify the lists it is
given, since lists share storage, and can return `bishop.Tail{F, Args}`
to have its call to `F` made in tail position, as `apply` and `fold`
do.
