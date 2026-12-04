package client

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestSkyShaderConstants(t *testing.T) {
	fs := skyFS()
	for _, want := range []string{fmt.Sprintf("SEED = %du", skySeed), fmt.Sprintf("STRENGTH = %g", skyStrength)} {
		if !strings.Contains(fs, want) {
			t.Fatalf("shader missing %q", want)
		}
	}
	if skyStrength > 0.2 {
		t.Fatalf("skyStrength %v above the 20%% ceiling", skyStrength)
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
