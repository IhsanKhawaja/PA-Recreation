package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// A match on a designed system has the design's bodies, whatever number of planets a
// new system was to have; a saved one keeps the number it was played with.
func TestDesignSetsPlanets(t *testing.T) {
	s := planetspec.Default().System()
	if s.Bodies() != 1 {
		t.Fatalf("the design has %d bodies, want one without moons", s.Bodies())
	}
	st := defaultSetup()
	st.Planets, st.Design = 7, &s
	if n := st.chosen().Planets; n != 7 {
		t.Errorf("a new system has %d planets, want the 7 chosen", n)
	}
	st.Designed = true
	if n := st.chosen().Planets; n != 1 || st.Planets != 7 {
		t.Errorf("%d planets, want the design's one, and %d to go back to, want 7", n, st.Planets)
	}
	b, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	if old, err := decodeMatch(b); err != nil || old.Planets != 7 {
		t.Errorf("an older match has %d planets, want its own 7: %v", old.Planets, err)
	}
}
