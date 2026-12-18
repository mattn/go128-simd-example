package main

import (
	"fmt"
	"simd"
)

// dot computes the dot product of a and b with the portable simd package.
// The vector width is chosen at run time (128/256/512 bits depending on the
// CPU), so the same code uses AVX-512 on machines that have it.
func dot(a, b []float32) float32 {
	var acc simd.Float32s
	i := 0
	for ; i+acc.Len() <= len(a); i += acc.Len() {
		va := simd.LoadFloat32s(a[i:])
		vb := simd.LoadFloat32s(b[i:])
		acc = va.MulAdd(vb, acc) // acc = va*vb + acc
	}
	sum := acc.ReduceSum()
	// Tail
	for ; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum
}

func dotScalar(a, b []float32) float32 {
	var sum float32
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func main() {
	// No GOEXPERIMENT is needed anymore in Go 1.28.
	fmt.Println("vector bits:", simd.VectorBits(), "emulated:", simd.Emulated())

	a := make([]float32, 1003)
	b := make([]float32, 1003)
	for i := range a {
		a[i] = float32(i % 7)
		b[i] = float32(i % 5)
	}
	fmt.Println("simd:  ", dot(a, b))
	fmt.Println("scalar:", dotScalar(a, b))
}
