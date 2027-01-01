package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The rocks stay inside the belt, in the sector that they are drawn with, and two computers
// that watch the same match see the same ones.
func TestBeltRocks(t *testing.T) {
	ring := beltRing{orbit: 21000, seed: 7}
	rocks, from := beltRocks(ring, 2000)
	again, _ := beltRocks(ring, 2000)
	other, _ := beltRocks(beltRing{orbit: 21000, seed: 8}, 2000)
	if len(rocks) != 2000 || from[beltSectors] != 2000 {
		t.Fatalf("%d rocks, %d in sectors, want 2000", len(rocks), from[beltSectors])
	}
	same := 0
	for s := range beltSectors {
		if n := from[s+1] - from[s]; n < 30 {
			t.Errorf("sector %d has only %d rocks", s, n)
		}
		for i := from[s]; i < from[s+1]; i++ {
			r := rocks[i]
			if r != again[i] {
				t.Fatal("the same belt came out differently")
			}
			if r == other[i] {
				same++
			}
			if off := math.Hypot(r.at.X, r.at.Z) - ring.orbit; math.Abs(off) > beltHalf+1e-6 || math.Abs(r.at.Y) > beltThick {
				t.Errorf("rock %d is outside of the belt: %v", i, r.at)
			}
			if a := math.Mod(math.Atan2(r.at.Z, r.at.X)+2*math.Pi, 2*math.Pi) / (2 * math.Pi) * beltSectors; int(a) != s {
				t.Errorf("rock %d of sector %d lies in %v", i, s, a)
			}
			if r.size < 5 || r.size > 130 {
				t.Errorf("rock %d is %v large", i, r.size)
			}
		}
	}
	if same > 0 {
		t.Errorf("another seed has %d of the same rocks", same)
	}
}

// On the small map a belt is one orbit: its asteroids are on it, the planets inside stay
// inside, those outside stay outside, and none touches the band, in small and in full systems.
func TestBeltOnTheMap(t *testing.T) {
	at := func(r, deg float64) mathx.Vec3 {
		s, c := math.Sincos(deg * math.Pi / 180)
		return mathx.V3(r*c, 0, r*s)
	}
	for _, more := range []int{0, 5} {
		s := protocol.Snapshot{Bodies: []protocol.BodyState{
			{ID: 1, Pos: at(12000, 10), Radius: 500},
			{ID: 2, Parent: 1, Pos: at(12000, 10).Add(at(2000, 80)), Radius: 250},
			{ID: 3, Pos: at(30000, 200), Radius: 900},
			{ID: 4, Pos: at(21000, 60), Radius: 150},
			{ID: 5, Pos: at(21000, 180), Radius: 150},
			{ID: 6, Pos: at(21000, 300), Radius: 150},
		}}
		for i := range more {
			s.Bodies = append(s.Bodies, protocol.BodyState{ID: protocol.BodyID(7 + i), Pos: at(34000+4000*float64(i), float64(70*i)), Radius: 400})
		}
		bs := mapLayout(&s, mathx.Vec3{}, true, beltRing{orbit: 21000, seed: 1})
		var out float64
		for _, b := range bs {
			if b.belt != nil {
				out = b.r
			}
		}
		if out == 0 {
			t.Fatal("the belt isn't on the map")
		}
		in := out - 2*mapBelt
		for _, b := range s.Bodies {
			m, ok := findMiniBody(bs, b.ID)
			if !ok {
				t.Fatalf("body %d isn't on the map", b.ID)
			}
			switch far := m.at.Len(); {
			case b.Radius == 150:
				if math.Abs(far-(in+mapBelt)) > 1e-9 {
					t.Errorf("%d more: asteroid %d is %v out, the belt %v", more, b.ID, far, in+mapBelt)
				}
			case b.ID < 3:
				if far+m.r > in {
					t.Errorf("%d more: body %d reaches %v, into the belt at %v", more, b.ID, far+m.r, in)
				}
			default:
				if far-m.r < out {
					t.Errorf("%d more: body %d begins at %v, inside the belt's edge %v", more, b.ID, far-m.r, out)
				}
			}
		}
	}
}
