# (Θ) Theta Lisp

Theta is a small Lisp in the Scheme tradition, written in Go.
Its engine is called **Bishop**, because there once was a Knight engine.
The language is described in [the manual](docs/thenual.md).

## Usage

Build with:

	make

Theta runs in one of three forms:

	theta file.th ...     # evaluate the files, print the last value
	theta < prog.th       # evaluate standard input, print the last value
	theta                 # interactive REPL when stdin is a terminal

For example:

	$ echo "(fold + 0 '(1 2 3 4))" | ./theta
	10
