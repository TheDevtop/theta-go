package main

import (
	"strings"
	"testing"
)

var line = strings.Repeat(`(define f (lambda (x y) (if (= x 0) "zero\n" (+ x y 0x1F -7)))) ; c
`, 50)

func BenchmarkHighlight(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		highlight(line)
	}
}

func BenchmarkComplete(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		complete(line)
	}
}
