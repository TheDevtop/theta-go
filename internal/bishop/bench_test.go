package bishop

import (
	"strings"
	"testing"
)

func bench(b *testing.B, src, call string) {
	env := testenv()
	defs, err := Unmarshal(src)
	if err != nil {
		b.Fatal(err)
	}
	for _, x := range defs {
		if _, err := Eval(x, env); err != nil {
			b.Fatal(err)
		}
	}
	x, err := Unmarshal(call)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Eval(x[0], env); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFib(b *testing.B) {
	bench(b, "(define fib (lambda (n) (if (= n 0) 0 (if (= n 1) 1 (+ (fib (- n 1)) (fib (- n 2)))))))", "(fib 20)")
}

func BenchmarkLoop(b *testing.B) {
	bench(b, "(define loop (lambda (n) (if (= n 0) 'done (loop (- n 1)))))", "(loop 100000)")
}

func BenchmarkLet(b *testing.B) {
	bench(b, "(define loop (lambda (n) (let ((m (- n 1)) (k 2)) (cond ((= n 0) 'done) (else (loop m))))))", "(loop 100000)")
}

var src = strings.Repeat(`(define f (lambda (x y) (if (= x 0) "zero\n" (+ x y 0x1F -7)))) ; c
'(a b (c d) "e")
`, 1000)

func BenchmarkUnmarshal(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(src)))
	for b.Loop() {
		if _, err := Unmarshal(src); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshal(b *testing.B) {
	v, err := Unmarshal(src)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Marshal(v); err != nil {
			b.Fatal(err)
		}
	}
}
