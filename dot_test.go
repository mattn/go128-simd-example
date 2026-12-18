package main

import "testing"

var a, b = func() ([]float32, []float32) {
	a := make([]float32, 4096)
	b := make([]float32, 4096)
	for i := range a {
		a[i] = float32(i % 7)
		b[i] = float32(i % 5)
	}
	return a, b
}()

var sink float32

func BenchmarkScalar(t *testing.B) {
	for t.Loop() {
		sink = dotScalar(a, b)
	}
}

func BenchmarkSIMD(t *testing.B) {
	for t.Loop() {
		sink = dot(a, b)
	}
}
