package mathx

import (
	"math"
	"testing"
)

const eps = 1e-12

func TestBasicOps(t *testing.T) {
	a, b := V3(1, 2, 3), V3(4, -5, 6)
	tests := []struct {
		name      string
		got, want Vec3
	}{
		{"add", a.Add(b), V3(5, -3, 9)},
		{"sub", a.Sub(b), V3(-3, 7, -3)},
		{"scale", a.Scale(2), V3(2, 4, 6)},
		{"neg", a.Neg(), V3(-1, -2, -3)},
		{"cross", V3(1, 0, 0).Cross(V3(0, 1, 0)), V3(0, 0, 1)},
		{"cross-anti", b.Cross(a), a.Cross(b).Neg()},
		{"lerp0", a.Lerp(b, 0), a},
		{"lerp1", a.Lerp(b, 1), b},
		{"lerp-half", a.Lerp(b, 0.5), V3(2.5, -1.5, 4.5)},
		{"norm", V3(0, 3, 4).Norm(), V3(0, 0.6, 0.8)},
		{"norm-zero", Vec3{}.Norm(), Vec3{}},
		{"project", V3(1, 2, 3).ProjectOnPlane(V3(0, 0, 1)), V3(1, 2, 0)},
	}
	for _, tt := range tests {
		if !tt.got.ApproxEq(tt.want, eps) {
			t.Errorf("%s: got %v want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestScalars(t *testing.T) {
	a, b := V3(1, 2, 3), V3(4, -5, 6)
	tests := []struct {
		name      string
		got, want float64
	}{
		{"dot", a.Dot(b), 12},
		{"lensq", a.LenSq(), 14},
		{"len", V3(2, 3, 6).Len(), 7},
		{"dist", V3(1, 1, 1).Dist(V3(4, 5, 1)), 5},
		{"angle", V3(1, 0, 0).AngleTo(V3(0, 2, 0)), math.Pi / 2},
		{"angle-zero", Vec3{}.AngleTo(a), 0},
		{"clamp", Clamp(5, 0, 1), 1},
	}
	for _, tt := range tests {
		if math.Abs(tt.got-tt.want) > eps {
			t.Errorf("%s: got %v want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestSlerp(t *testing.T) {
	x, y := V3(1, 0, 0), V3(0, 1, 0)
	mid := x.Slerp(y, 0.5)
	want := V3(1, 1, 0).Norm()
	if !mid.ApproxEq(want, 1e-9) {
		t.Fatalf("slerp mid: got %v want %v", mid, want)
	}
	for _, tt := range []float64{0, 0.25, 0.5, 0.75, 1} {
		if l := x.Slerp(y, tt).Len(); math.Abs(l-1) > 1e-9 {
			t.Errorf("slerp(%v) length %v, want 1", tt, l)
		}
	}
	if got := x.Slerp(x, 0.3); !got.ApproxEq(x, 1e-9) {
		t.Errorf("slerp same: got %v", got)
	}
	anti := x.Slerp(x.Neg(), 0.5)
	if math.Abs(anti.Len()-1) > 1e-9 || math.Abs(anti.Dot(x)) > 1e-9 {
		t.Errorf("slerp antipodal midpoint should be a perpendicular unit vector, got %v", anti)
	}
}

func TestAnyPerp(t *testing.T) {
	for _, v := range []Vec3{V3(1, 0, 0), V3(0, 1, 0), V3(0, 0, 1), V3(3, -2, 7), V3(-1, 0.01, 0)} {
		p := v.AnyPerp()
		if math.Abs(p.Dot(v)) > 1e-9 || math.Abs(p.Len()-1) > 1e-9 {
			t.Errorf("AnyPerp(%v) = %v not a unit perpendicular", v, p)
		}
	}
}
