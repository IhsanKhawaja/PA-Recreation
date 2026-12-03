package mathx

import (
	"hash/fnv"
	"math"
	"math/rand/v2"
	"runtime"
	"testing"
)

type trigCase struct {
	name string
	ours func(float64) float64
	std  func(float64) float64
	in   func(r *rand.Rand) float64
}

var trigCases = []trigCase{
	{"Sin", Sin, math.Sin, func(r *rand.Rand) float64 { return (r.Float64() - 0.5) * 40 }},
	{"Cos", Cos, math.Cos, func(r *rand.Rand) float64 { return (r.Float64() - 0.5) * 40 }},
	{"Atan", Atan, math.Atan, func(r *rand.Rand) float64 { return (r.Float64() - 0.5) * 20 }},
	{"Asin", Asin, math.Asin, func(r *rand.Rand) float64 { return r.Float64()*2 - 1 }},
	{"Acos", Acos, math.Acos, func(r *rand.Rand) float64 { return r.Float64()*2 - 1 }},
	{"Atan2", func(y float64) float64 { return Atan2(y, 0.7) }, func(y float64) float64 { return math.Atan2(y, 0.7) },
		func(r *rand.Rand) float64 { return (r.Float64() - 0.5) * 6 }},
	{"Atan2neg", func(y float64) float64 { return Atan2(y, -1.3) }, func(y float64) float64 { return math.Atan2(y, -1.3) },
		func(r *rand.Rand) float64 { return (r.Float64() - 0.5) * 6 }},
}

// TestTrigMatchesMath: our functions are the math package's algorithms with
// the products rounded, so on amd64 (where Go never fuses FMA) they must be
// bit-identical to math.*, and elsewhere close (Asin near ±1 is ill-conditioned, so the fused arm64 math.Asin can differ by ~10 ulps there).
func TestTrigMatchesMath(t *testing.T) {
	exact := runtime.GOARCH == "amd64"
	for _, c := range trigCases {
		r := rand.New(rand.NewPCG(1, 2))
		for i := 0; i < 200000; i++ {
			x := c.in(r)
			got, want := c.ours(x), c.std(x)
			if exact && math.Float64bits(got) != math.Float64bits(want) {
				t.Fatalf("%s(%v) = %v, math gives %v (amd64 must be bit-exact)", c.name, x, got, want)
			}
			if d := math.Abs(got - want); d > 1e-13*math.Max(1, math.Abs(want)) {
				t.Fatalf("%s(%v) = %v, math gives %v (diff %g)", c.name, x, got, want, d)
			}
		}
	}
}

// TestTrigSpecialCases checks the edge inputs behave like math.*.
func TestTrigSpecialCases(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, x := range []float64{0, math.Copysign(0, -1), nan, inf, -inf, 1, -1, 2, -2, math.Pi, 1 << 30} {
		for _, c := range trigCases {
			got, want := c.ours(x), c.std(x)
			if math.IsNaN(want) != math.IsNaN(got) || (!math.IsNaN(want) && math.Abs(got-want) > 1e-13*math.Max(1, math.Abs(want))) {
				t.Errorf("%s(%v) = %v, want %v", c.name, x, got, want)
			}
		}
	}
	if !math.IsNaN(Asin(1.5)) || Atan2(0, -1) != math.Pi || Atan2(1, 0) != math.Pi/2 {
		t.Error("Asin/Atan2 special cases")
	}
}

// trigGolden is an FNV-1a of every result bit of trigCases over fixed inputs.
// The algorithms are fixed, so it must be the same on every architecture and
// build mode (normal, -race, GOARCH=amd64). It was taken from math.* on amd64,
// where Go doesn't fuse FMA.
const trigGolden = 0x26d2322ee0e7db81

func TestTrigGolden(t *testing.T) {
	h := fnv.New64a()
	var buf [8]byte
	for _, c := range trigCases {
		r := rand.New(rand.NewPCG(3, 4))
		for i := 0; i < 50000; i++ {
			b := math.Float64bits(c.ours(c.in(r)))
			for k := range buf {
				buf[k] = byte(b >> (8 * k))
			}
			h.Write(buf[:])
		}
	}
	if got := h.Sum64(); got != trigGolden {
		t.Fatalf("trig results changed: got %#x, want %#x. These must be bit-identical across "+
			"architectures; only update trigGolden if you deliberately changed trig.go, and then "+
			"check that GOARCH=amd64 go test ./internal/sim/mathx gives the same value", got, trigGolden)
	}
}
