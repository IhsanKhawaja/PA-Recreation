package client

import "testing"

func TestBakeSrcRectFlipsY(t *testing.T) {
	r := bakeSrcRect(128, 128)
	if r.Width != 128 || r.Height != -128 {
		t.Errorf("got %vx%v, want 128x-128", r.Width, r.Height)
	}
}
