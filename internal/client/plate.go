package client

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Plates: the clear panels with a lit edge that the menus before a match are made
// of (projection.go). Each is worked out once per size, from the distance of every
// pixel to the outline, and is then one textured rectangle a frame. Pure (no raylib
// calls) but for the drawing at the end.

type pt2 struct{ x, y float64 }

// roundDist is the distance of p to the outline of a w × h box with round corners,
// negative inside, with the nearest edge's outward normal and where along the outline
// that is.
func roundDist(w, h, r float64, p pt2) (float64, pt2, float64) {
	qx, qy := math.Abs(p.x-w/2)-w/2+r, math.Abs(p.y-h/2)-h/2+r
	d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
	n := pt2{0, math.Copysign(1, p.y-h/2)}
	if qx > qy {
		n = pt2{math.Copysign(1, p.x-w/2), 0}
	}
	return d, n, p.x + p.y
}

// plateSpec is everything a plate's picture depends on.
type plateSpec struct {
	w, h       int32
	cut        float32 // how round its corners are
	drop       int32   // room around it, for its light
	top, lo    [3]uint8
	fill, edge uint8 // how strong the inside and the line are
}

// hash1 is a repeatable number in 0..1 for a pair.
func hash1(x, y int32) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64(h^h>>16) / math.MaxUint32
}

func mix3(a, b [3]float64, t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t))
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

func floats(c [3]uint8) [3]float64 { return [3]float64{float64(c[0]), float64(c[1]), float64(c[2])} }

// picture works out the plate, with drop pixels around it.
func (s plateSpec) picture() *image.RGBA {
	w, h, pad := int(s.w), int(s.h), int(s.drop)
	img := image.NewRGBA(image.Rect(0, 0, w+2*pad, h+2*pad))
	for y := range h + 2*pad {
		for x := range w + 2*pad {
			p := pt2{float64(x-pad) + 0.5, float64(y-pad) + 0.5}
			d, _, _ := roundDist(float64(w), float64(h), float64(s.cut), p)
			c, a := s.pixel(p, d)
			if cover := 0.5 - d; cover < 1 { // the edge and the light around it
				cover = math.Max(cover, 0)
				q := math.Max(0, 1-math.Max(d, 0)/math.Max(float64(pad), 1))
				ra := 0.34 * float64(s.edge) / 255 * q * q * q
				at := a*cover + ra*(1-cover)
				if at > 0 {
					c = mix3(floats(s.top), c, a*cover/at)
				}
				a = at
			}
			i := img.PixOffset(x, y)
			for k := range 3 {
				img.Pix[i+k] = uint8(math.Max(0, math.Min(255, c[k])))
			}
			img.Pix[i+3] = uint8(math.Max(0, math.Min(1, a))*255 + 0.5)
		}
	}
	return img
}

// pixel is the color and alpha of the plate at p, d inside its edge (d < 0).
func (s plateSpec) pixel(p pt2, d float64) ([3]float64, float64) {
	in, t := -d, p.y/float64(s.h)
	line := math.Max(0, 1-math.Abs(in-1)/1.1) * float64(s.edge) / 255
	glow := math.Max(0, 1-in/14) * 0.16 * float64(s.edge) / 255
	scan := 0.94 + 0.06*math.Sin(p.y*1.6)
	a := float64(s.fill) / 255 * scan
	k := math.Min(1, line+glow+(1-t)*0.05)
	return mix3(floats(s.lo), floats(s.top), k/math.Max(k+a*(1-k), 1e-6)), k + a*(1-k)
}

func pickF(b bool, x, y float64) float64 {
	if b {
		return x
	}
	return y
}

// ---------------------------------------------------------------- drawing

// drawPlate draws the plate with its top left at (x, y).
func drawPlate(s plateSpec, x, y float32, tint rl.Color) {
	if !ui.on || s.w < 1 || s.h < 1 {
		return
	}
	if zoom != 1 { // zoom.go
		up := func(v int32) int32 { return int32(math.Round(float64(v) * zoom)) }
		s.w, s.h, s.drop, s.cut = up(s.w), up(s.h), up(s.drop), s.cut*float32(zoom)
	}
	t, k := cachedTexture(s, s.picture), float32(zoom)
	rl.DrawTextureEx(t, rl.NewVector2(onPixel(float64(x))-float32(s.drop)/k, onPixel(float64(y))-float32(s.drop)/k), 0, 1/k, tint)
}
