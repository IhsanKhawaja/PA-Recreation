package client

import (
	"math"
	"testing"
	"unsafe"
)

// overlayBatch.draw tells the graphics card where in an overlayUnit to look.
func TestOverlayUnitLiesAsDrawn(t *testing.T) {
	var u overlayUnit
	for _, c := range []struct {
		name      string
		got, want uintptr
	}{
		{"icon", unsafe.Offsetof(u.X), 0},
		{"cell", unsafe.Offsetof(u.Cell), 12},
		{"ring", unsafe.Offsetof(u.Ring), 16},
		{"bar", unsafe.Offsetof(u.Bar), 20},
		{"bar height", unsafe.Offsetof(u.Bar) + unsafe.Offsetof(u.Bar.H), 32},
		{"tint", unsafe.Offsetof(u.Tint), 40},
		{"frame", unsafe.Offsetof(u.Frame), 44},
		{"fill", unsafe.Offsetof(u.Fill), 48},
		{"all", unsafe.Sizeof(u), 52},
		{"corner", unsafe.Sizeof(overlayCorner{}), 16},
		{"decal corner", unsafe.Sizeof(decalVert{}), stripVert},
	} {
		if c.got != c.want {
			t.Errorf("%s is at %d, want %d", c.name, c.got, c.want)
		}
	}
}

// The pieces come in the order they lie on each other, and the circle closes.
func TestOverlayMesh(t *testing.T) {
	corners, index := overlayMesh()
	if want := 6 * (4 + overlaySegments); len(index) != want {
		t.Errorf("%d indices, want %d", len(index), want)
	}
	last := float32(0)
	for i := 0; i < len(index); i += 3 {
		p := corners[index[i]].Piece
		if p < last || corners[index[i+1]].Piece != p || corners[index[i+2]].Piece != p {
			t.Fatalf("triangle %d of piece %v after piece %v", i/3, p, last)
		}
		last = p
	}
	if last != overlayFill {
		t.Errorf("the last piece is %v", last)
	}
	var ring []overlayCorner
	for _, c := range corners {
		if c.Piece == overlayRing {
			ring = append(ring, c)
			if l := math.Hypot(float64(c.X), float64(c.Y)); math.Abs(l-1) > 1e-6 {
				t.Errorf("%v is %v from the middle", c, l)
			}
		}
	}
	a, b := ring[0], ring[len(ring)-2]
	if math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)) > 1e-6 {
		t.Errorf("the circle starts at %v and ends at %v", a, b)
	}
}
