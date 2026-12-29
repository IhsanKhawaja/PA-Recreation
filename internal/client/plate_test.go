package client

import "testing"

// Inside an outline the distance is negative, outside positive, and the normal
// points out.
func TestEdgeDist(t *testing.T) {
	for s := shapeCut; s <= shapeKey; s++ {
		o := s.outline(100, 60, 12)
		if d, _, _ := edgeDist(o, pt2{50, 30}); d >= 0 || d < -50 {
			t.Errorf("shape %d: the middle is at %v", s, d)
		}
		if d, _, _ := edgeDist(o, pt2{50, 80}); d < 19.9 || d > 20.1 {
			t.Errorf("shape %d: 20 below it is at %v", s, d)
		}
		if _, n, _ := edgeDist(o, pt2{50, 1}); n.y > -0.9 {
			t.Errorf("shape %d: the top edge's normal is %v", s, n)
		}
	}
	if d, _, _ := roundDist(100, 60, 10, pt2{0, 0}); d < 4 || d > 4.3 {
		t.Errorf("a round corner is %v from the box's corner", d)
	}
}

// A plate is solid inside, and clear at its picture's corners.
func TestPlatePicture(t *testing.T) {
	for _, k := range []plateKind{plateMetal, plateWell, plateLight} {
		s := plateSpec{kind: k, shape: shapeCut, w: 80, h: 40, cut: 8, bevel: 3, drop: 10, wear: 1,
			top: [3]uint8{90, 100, 110}, mid: [3]uint8{70, 80, 90}, lo: [3]uint8{40, 45, 50}, fill: 180, edge: 255}
		m := s.picture()
		if b := m.Bounds(); b.Dx() != 100 || b.Dy() != 60 {
			t.Fatalf("kind %d: the picture is %v", k, b)
		}
		if a := m.RGBAAt(50, 30).A; a < 150 {
			t.Errorf("kind %d: the middle's alpha is %d", k, a)
		}
		if a := m.RGBAAt(0, 0).A; a > 8 {
			t.Errorf("kind %d: the corner's alpha is %d", k, a)
		}
	}
}
