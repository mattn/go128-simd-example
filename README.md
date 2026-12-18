# go128-simd-example

An example of the **portable `simd` package**, which is available by default in
Go 1.28 (golang/go#83009). No `GOEXPERIMENT` is needed anymore.

`simd` provides vector-size-agnostic types such as `Float32s`. The vector
width is selected at run time from the CPU features (e.g. AVX2 or AVX-512 on
amd64, Neon on arm64), and it falls back to pure Go emulation elsewhere.
Architecture-specific types (`Float32x4` etc.) live in `simd/archsimd`.

This example computes a dot product with `LoadFloat32s`, `MulAdd` and
`ReduceSum`, and handles the tail with scalar code.

```sh
go run .
# => vector bits: 256 emulated: false
# => simd:   6001
# => scalar: 6001
```

## Benchmark

```sh
go test -bench .
```

On AMD Ryzen 7 7735HS (AVX2, go1.28-devel), 4096 elements:

```
BenchmarkScalar-16    5350 ns/op
BenchmarkSIMD-16      1185 ns/op
```

`GOEXPERIMENT=nosimdstable` disables the packages; additional experimental API
(such as arm64 SVE) is still behind `GOEXPERIMENT=simd`.
