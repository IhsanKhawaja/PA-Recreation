package client

import (
	"math"
	"testing"
)

func TestSkyDeterministic(t *testing.T) {
	for _, p := range [][2]int{{0, 0}, {100, 200}, {1023, 511}, {512, 256}} {
		r1, g1, b1 := skyPixel(p[0], p[1], skyTexW, skyTexH, skySeed)
		r2, g2, b2 := skyPixel(p[0], p[1], skyTexW, skyTexH, skySeed)
		if r1 != r2 || g1 != g2 || b1 != b2 {
			t.Fatalf("pixel %v not deterministic", p)
		}
	}
	// A different seed must change the sky somewhere.
	diff := false
	for x := 0; x < 256 && !diff; x++ {
		r1, g1, b1 := skyPixel(x*4, 200, skyTexW, skyTexH, skySeed)
		r2, g2, b2 := skyPixel(x*4, 200, skyTexW, skyTexH, skySeed+1)
		diff = r1 != r2 || g1 != g2 || b1 != b2
	}
	if !diff {
		t.Fatal("seed has no effect")
	}
}

func TestSkyBrightnessCapped(t *testing.T) {
	capF := skyStrength * 255
	limit := uint8(math.Round(capF))
	var maxv uint8
	lit := 0
	for y := 0; y < skyTexH; y += 2 {
		for x := 0; x < skyTexW; x += 2 {
			r, g, b := skyPixel(x, y, skyTexW, skyTexH, skySeed)
			for _, c := range [3]uint8{r, g, b} {
				if c > limit {
					t.Fatalf("pixel (%d,%d) channel %d exceeds cap %d", x, y, c, limit)
				}
				maxv = max(maxv, c)
			}
			if r+g+b > 0 {
				lit++
			}
		}
	}
	if maxv < limit/2 || lit == 0 {
		t.Fatalf("sky is empty (max %d, lit %d)", maxv, lit)
	}
}

func TestSkyStars(t *testing.T) {
	a, b := skyStars(skyStarCount, skySeed), skyStars(skyStarCount, skySeed)
	for i, s := range a {
		if s != b[i] {
			t.Fatal("stars not deterministic")
		}
		if s.alpha < skyStarAlphaMin || s.alpha > skyStarAlphaMax {
			t.Fatalf("star %d alpha %v outside [%v,%v]", i, s.alpha, skyStarAlphaMin, skyStarAlphaMax)
		}
		if l := s.dir[0]*s.dir[0] + s.dir[1]*s.dir[1] + s.dir[2]*s.dir[2]; math.Abs(l-1) > 1e-9 {
			t.Fatalf("star %d not unit length", i)
		}
	}
}
