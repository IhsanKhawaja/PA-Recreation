package client

import (
	"fmt"
	"image"
	"testing"
)

// The pictures of panels and buttons are worked out from their edges, with the middle
// copied. They have to be what working out every pixel gives.
func TestPicturesSkipOnlyWhatIsTheSame(t *testing.T) {
	plain := func(at func(w, h int32) *image.RGBA, w, h int32) error {
		skipAll = false
		fast := at(w, h)
		skipAll = true
		slow := at(w, h)
		skipAll = false
		for i := range fast.Pix {
			if d := int(fast.Pix[i]) - int(slow.Pix[i]); d < -1 || d > 1 {
				return fmt.Errorf("%d x %d: pixel %d, %d is %d, not %d", w, h, i%fast.Stride/4, i/fast.Stride, fast.Pix[i], slow.Pix[i])
			}
		}
		return nil
	}
	sizes := [][2]int32{{700, 740}, {460, 520}, {200, 32}, {96, 34}, {30, 200}, {3, 3}, {61, 60}}
	glasses := []glass{
		{soft: 16, inset: 6, fill: 236, tint: glassInk, lines: lineCorners, light: visorIce, thick: 2.4, arm: 30},
		{soft: 56, inset: 14, fill: 206, tint: glassInk},
		{soft: 3, inset: 2, fill: 96, tint: [3]uint8{16, 48, 62}, lines: lineUnder, light: visorIce, thick: 1.6, arm: 12},
		{soft: 2, inset: 1, fill: 90, tint: glassInk, lines: lineUnder | lineOver | lineCorners | lineSide, light: visorWarm, thick: 3.6, arm: 16},
	}
	for _, s := range sizes {
		for i, g := range glasses {
			if err := plain(func(w, h int32) *image.RGBA { g.w, g.h = w, h; return g.picture() }, s[0], s[1]); err != nil {
				t.Errorf("glass %d, %v", i, err)
			}
		}
		for _, cut := range []float32{7, 14, 30} {
			p := plateSpec{cut: cut, drop: 12, top: [3]uint8{166, 245, 228}, lo: [3]uint8{3, 19, 24}, fill: 214, edge: 120}
			if err := plain(func(w, h int32) *image.RGBA { p.w, p.h = w, h; return p.picture() }, s[0], s[1]); err != nil {
				t.Errorf("plate cut %v, %v", cut, err)
			}
		}
	}
}

func BenchmarkSettingsPanel(b *testing.B) {
	g := glass{w: 875, h: 925, soft: 16, inset: 6, fill: 236, tint: glassInk, lines: lineCorners, light: visorIce, thick: 2, arm: 20}
	p := plateSpec{w: 875, h: 925, cut: 17.5, drop: 15, top: [3]uint8{166, 245, 228}, lo: [3]uint8{3, 19, 24}, fill: 214, edge: 120}
	b.Run("glass", func(b *testing.B) {
		for b.Loop() {
			g.picture()
		}
	})
	b.Run("plate", func(b *testing.B) {
		for b.Loop() {
			p.picture()
		}
	})
}

// When there are too many textures, those on the screen stay.
func TestStaleTexturesLeaveTheScreenAlone(t *testing.T) {
	tex := map[any]*uiTexture{}
	const now = 5000
	for i := range maxUITextures {
		tex[i] = &uiTexture{used: now - 100*(i/60)} // 60 now, 60 a hundred frames ago, ...
	}
	gone := staleTextures(tex, now)
	if len(gone) != maxUITextures-60 {
		t.Errorf("%d go, want %d", len(gone), maxUITextures-60)
	}
	for _, k := range gone {
		if tex[k].used == now {
			t.Fatalf("%v is on the screen", k)
		}
	}
	for _, u := range tex {
		u.used = now
	}
	if gone = staleTextures(tex, now); len(gone) != maxUITextures {
		t.Errorf("all are on the screen and %d go: there has to be room", len(gone))
	}
}
