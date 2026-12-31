package client

import "testing"

// Inside a box with round corners the distance is negative, outside positive.
func TestRoundDist(t *testing.T) {
	for _, c := range []struct {
		p    pt2
		want float64
	}{{pt2{50, 30}, -30}, {pt2{50, 80}, 20}, {pt2{0, 0}, 4.14}} {
		if d, _, _ := roundDist(100, 60, 10, c.p); d < c.want-0.01 || d > c.want+0.01 {
			t.Errorf("%v is at %v, want %v", c.p, d, c.want)
		}
	}
}

// A plate is solid inside, and clear at its picture's corners.
func TestPlatePicture(t *testing.T) {
	s := plateSpec{w: 80, h: 40, cut: 8, drop: 10, top: [3]uint8{90, 100, 110}, lo: [3]uint8{40, 45, 50}, fill: 180, edge: 255}
	m := s.picture()
	if b := m.Bounds(); b.Dx() != 100 || b.Dy() != 60 {
		t.Fatalf("the picture is %v", b)
	}
	if a := m.RGBAAt(50, 30).A; a < 150 {
		t.Errorf("the middle's alpha is %d", a)
	}
	if a := m.RGBAAt(0, 0).A; a > 8 {
		t.Errorf("the corner's alpha is %d", a)
	}
}
