package mathx

// Deterministic trigonometry.
//
// The standard library's math.Sin, Cos, Atan2 and Acos are pure Go on arm64 and
// amd64, but the compiler fuses their polynomial steps into FMA instructions on
// arm64 and not on amd64, so the two architectures disagree in the last bit for
// many inputs. These are the same algorithms (ported from Go's math package,
// which is from the Cephes library) with every product rounded explicitly, so
// they give bit-identical results on every architecture and build mode. They
// match math.* exactly on amd64. The sim must use these instead of math.Sin etc.
//
// Copyright notice for the ported code: Copyright 2009 The Go Authors. All
// rights reserved. Use of this source code is governed by a BSD-style license
// (https://go.dev/LICENSE).

import "math"

// reduceThreshold: above this, the simple Pi/4 reduction loses precision and
// math.Sin uses Payne-Hanek. The sim never gets near it (angles are radians of
// a few turns at most), so Sin/Cos fall back to math.* there.
const reduceThreshold = 1 << 29

var sinCoef = [...]float64{
	1.58962301576546568060e-10,
	-2.50507477628578072866e-8,
	2.75573136213857245213e-6,
	-1.98412698295895385996e-4,
	8.33333333332211858878e-3,
	-1.66666666666666307295e-1,
}

var cosCoef = [...]float64{
	-1.13585365213876817300e-11,
	2.08757008419747316778e-9,
	-2.75573141792967388112e-7,
	2.48015872888517045348e-5,
	-1.38888888888730564116e-3,
	4.16666666666665929218e-2,
}

// Pi/4 split into three parts for extended-precision argument reduction.
const (
	pi4A = 7.85398125648498535156e-1
	pi4B = 3.77489470793079817668e-8
	pi4C = 2.69515142907905952645e-15
)

// reduce maps x >= 0 to an octant j (0..7) and a remainder z in [-Pi/4, Pi/4].
func reduce(x float64) (j uint64, z float64) {
	j = uint64(float64(x * (4 / math.Pi)))
	y := float64(j)
	if j&1 == 1 { // map zeros to origin
		j++
		y++
	}
	j &= 7
	z = ((x - float64(y*pi4A)) - float64(y*pi4B)) - float64(y*pi4C)
	return j, z
}

// madd returns a*b + c with the product rounded first (never fused).
func madd(a, b, c float64) float64 { return float64(a*b) + c }

func sinPoly(z, zz float64) float64 {
	p := madd(madd(madd(madd(madd(sinCoef[0], zz, sinCoef[1]), zz, sinCoef[2]), zz, sinCoef[3]), zz, sinCoef[4]), zz, sinCoef[5])
	return madd(float64(z*zz), p, z)
}

func cosPoly(zz float64) float64 {
	p := madd(madd(madd(madd(madd(cosCoef[0], zz, cosCoef[1]), zz, cosCoef[2]), zz, cosCoef[3]), zz, cosCoef[4]), zz, cosCoef[5])
	return madd(float64(zz*zz), p, 1.0-float64(0.5*zz))
}

// Sin returns the sine of x (radians), bit-identical on every platform.
func Sin(x float64) float64 {
	switch {
	case x == 0 || math.IsNaN(x):
		return x
	case math.IsInf(x, 0):
		return math.NaN()
	}
	sign := false
	if x < 0 {
		x = -x
		sign = true
	}
	if x >= reduceThreshold {
		if sign {
			return -math.Sin(x)
		}
		return math.Sin(x)
	}
	j, z := reduce(x)
	if j > 3 { // reflect in x axis
		sign = !sign
		j -= 4
	}
	zz := float64(z * z)
	var y float64
	if j == 1 || j == 2 {
		y = cosPoly(zz)
	} else {
		y = sinPoly(z, zz)
	}
	if sign {
		y = -y
	}
	return y
}

// Cos returns the cosine of x (radians), bit-identical on every platform.
func Cos(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return math.NaN()
	}
	x = math.Abs(x)
	if x >= reduceThreshold {
		return math.Cos(x)
	}
	j, z := reduce(x)
	sign := false
	if j > 3 {
		j -= 4
		sign = !sign
	}
	if j > 1 {
		sign = !sign
	}
	zz := float64(z * z)
	var y float64
	if j == 1 || j == 2 {
		y = sinPoly(z, zz)
	} else {
		y = cosPoly(zz)
	}
	if sign {
		y = -y
	}
	return y
}

// xatan evaluates a series valid in the range [0, 0.66].
func xatan(x float64) float64 {
	const (
		P0 = -8.750608600031904122785e-01
		P1 = -1.615753718733365076637e+01
		P2 = -7.500855792314704667340e+01
		P3 = -1.228866684490136173410e+02
		P4 = -6.485021904942025371773e+01
		Q0 = +2.485846490142306297962e+01
		Q1 = +1.650270098316988542046e+02
		Q2 = +4.328810604912902668951e+02
		Q3 = +4.853903996359136964868e+02
		Q4 = +1.945506571482613964425e+02
	)
	z := float64(x * x)
	num := madd(madd(madd(madd(P0, z, P1), z, P2), z, P3), z, P4)
	den := madd(madd(madd(madd(z+Q0, z, Q1), z, Q2), z, Q3), z, Q4)
	z = float64(z*num) / den
	return float64(x*z) + x
}

// satan reduces its argument (known to be positive) to the range [0, 0.66]
// and calls xatan.
func satan(x float64) float64 {
	const (
		morebits = 6.123233995736765886130e-17 // pi/2 = PIO2 + morebits
		tan3pio8 = 2.41421356237309504880      // tan(3*pi/8)
	)
	if x <= 0.66 {
		return xatan(x)
	}
	if x > tan3pio8 {
		return math.Pi/2 - xatan(1/x) + morebits
	}
	return math.Pi/4 + xatan((x-1)/(x+1)) + 0.5*morebits
}

// Atan returns the arctangent of x in radians, bit-identical on every platform.
func Atan(x float64) float64 {
	if x == 0 {
		return x
	}
	if x > 0 {
		return satan(x)
	}
	return -satan(-x)
}

// Asin returns the arcsine of x in radians, bit-identical on every platform.
func Asin(x float64) float64 {
	if x == 0 {
		return x
	}
	sign := false
	if x < 0 {
		x = -x
		sign = true
	}
	if x > 1 {
		return math.NaN()
	}
	temp := math.Sqrt(1 - float64(x*x))
	if x > 0.7 {
		temp = math.Pi/2 - satan(temp/x)
	} else {
		temp = satan(x / temp)
	}
	if sign {
		temp = -temp
	}
	return temp
}

// Acos returns the arccosine of x in radians, bit-identical on every platform.
func Acos(x float64) float64 { return math.Pi/2 - Asin(x) }

// Atan2 returns the arctangent of y/x, using the signs of both to pick the
// quadrant, bit-identical on every platform.
func Atan2(y, x float64) float64 {
	switch {
	case math.IsNaN(y) || math.IsNaN(x):
		return math.NaN()
	case y == 0:
		if x >= 0 && !math.Signbit(x) {
			return math.Copysign(0, y)
		}
		return math.Copysign(math.Pi, y)
	case x == 0:
		return math.Copysign(math.Pi/2, y)
	case math.IsInf(x, 0):
		if math.IsInf(x, 1) {
			if math.IsInf(y, 0) {
				return math.Copysign(math.Pi/4, y)
			}
			return math.Copysign(0, y)
		}
		if math.IsInf(y, 0) {
			return math.Copysign(3*math.Pi/4, y)
		}
		return math.Copysign(math.Pi, y)
	case math.IsInf(y, 0):
		return math.Copysign(math.Pi/2, y)
	}
	q := Atan(y / x)
	if x < 0 {
		if q <= 0 {
			return q + math.Pi
		}
		return q - math.Pi
	}
	return q
}
