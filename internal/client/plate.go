package client

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Plates: the pieces of painted metal, dark wells and lit frames that panels are
// made of. Each is worked out once per size, from the distance of every pixel to
// the outline, and is then one textured rectangle a frame. Pure (no raylib
// calls) but for the drawing at the end.

// plateShape is an outline. Cut is how much is taken off its corners.
type plateShape uint8

const (
	shapeCut   plateShape = iota // every corner cut
	shapeRight                   // the top right corner cut: stands at the left edge of the screen
	shapeLeft                    // the top left corner cut: stands at the right edge
	shapeTray                    // both top corners slope: between the two
	shapeHang                    // both bottom corners cut: hangs from the top
	shapeTab                     // narrower at the top
	shapeKey                     // a button: top right and, less, bottom left cut
	shapeRound                   // round corners
)

type pt2 struct{ x, y float64 }

// outline is the corners of shape in a w × h box, clockwise from the top left.
func (s plateShape) outline(w, h, c float64) []pt2 {
	switch s {
	case shapeRight:
		return []pt2{{0, 0}, {w - c, 0}, {w, c}, {w, h}, {0, h}}
	case shapeLeft:
		return []pt2{{c, 0}, {w, 0}, {w, h}, {0, h}, {0, c}}
	case shapeTray:
		return []pt2{{0, c * 0.55}, {c, 0}, {w - c, 0}, {w, c * 0.55}, {w, h}, {0, h}}
	case shapeHang:
		return []pt2{{0, 0}, {w, 0}, {w, h - c}, {w - c, h}, {c, h}, {0, h - c}}
	case shapeTab:
		return []pt2{{c, 0}, {w - c, 0}, {w, h}, {0, h}}
	case shapeKey:
		d := c * 0.55
		return []pt2{{0, 0}, {w - c, 0}, {w, c}, {w, h}, {d, h}, {0, h - d}}
	}
	return []pt2{{c, 0}, {w - c, 0}, {w, c}, {w, h - c}, {w - c, h}, {c, h}, {0, h - c}, {0, c}}
}

// edgeDist is the distance of p to a closed outline, negative inside, with the
// nearest edge's outward normal and where along the outline that is.
func edgeDist(o []pt2, p pt2) (d float64, n pt2, along float64) {
	best := math.Inf(1)
	inside, run := false, 0.0
	for i := range o {
		a, b := o[i], o[(i+1)%len(o)]
		ex, ey := b.x-a.x, b.y-a.y
		l := math.Hypot(ex, ey)
		if l == 0 {
			continue
		}
		t := math.Max(0, math.Min(1, ((p.x-a.x)*ex+(p.y-a.y)*ey)/(l*l)))
		if q := math.Hypot(p.x-a.x-t*ex, p.y-a.y-t*ey); q < best {
			best, n, along = q, pt2{ey / l, -ex / l}, run+t*l
		}
		if (a.y > p.y) != (b.y > p.y) && p.x < a.x+(p.y-a.y)/ey*ex {
			inside = !inside
		}
		run += l
	}
	if inside {
		best = -best
	}
	return best, n, along
}

// roundDist is the same for a box with round corners.
func roundDist(w, h, r float64, p pt2) (float64, pt2, float64) {
	qx, qy := math.Abs(p.x-w/2)-w/2+r, math.Abs(p.y-h/2)-h/2+r
	d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
	n := pt2{0, math.Copysign(1, p.y-h/2)}
	if qx > qy {
		n = pt2{math.Copysign(1, p.x-w/2), 0}
	}
	return d, n, p.x + p.y
}

// plateKind is what a plate is made of.
type plateKind uint8

const (
	plateMetal  plateKind = iota // brushed and painted, its edges lit from above and worn
	plateWell                    // a dark opening, in shadow at the top
	plateLight                   // clear, with a lit edge (projection.go)
	plateHazard                  // yellow and black stripes
)

// plateSpec is everything a plate's picture depends on.
type plateSpec struct {
	kind         plateKind
	shape        plateShape
	w, h         int32
	cut          float32
	bevel        float32 // width of the lit and shaded edge
	drop         int32   // room around it, for its shadow or light
	wear         float32 // how worn the edges are, 0 = not
	top, mid, lo [3]uint8
	fill, edge   uint8 // plateLight: how strong the inside and the line are
}

// hash1 is a repeatable number in 0..1 for a pair.
func hash1(x, y int32) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64(h^h>>16) / math.MaxUint32
}

// smooth1 is hash1 along x, without steps.
func smooth1(x float64, y int32) float64 {
	i := math.Floor(x)
	t := x - i
	t = t * t * (3 - 2*t)
	return hash1(int32(i), y)*(1-t) + hash1(int32(i)+1, y)*t
}

// smooth2 is a soft pattern in both directions.
func smooth2(x, y float64) float64 {
	j := math.Floor(y)
	t := y - j
	t = t * t * (3 - 2*t)
	return smooth1(x, int32(j))*(1-t) + smooth1(x, int32(j)+1)*t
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
	fw, fh := float64(w), float64(h)
	o := s.shape.outline(fw, fh, float64(s.cut))
	dist := func(p pt2) (float64, pt2, float64) {
		if s.shape == shapeRound {
			return roundDist(fw, fh, float64(s.cut), p)
		}
		return edgeDist(o, p)
	}
	for y := range h + 2*pad {
		for x := range w + 2*pad {
			p := pt2{float64(x-pad) + 0.5, float64(y-pad) + 0.5}
			d, n, along := dist(p)
			c, a := s.pixel(p, d, n, along)
			if cover := 0.5 - d; cover < 1 { // the edge and what is around it
				cover = math.Max(cover, 0)
				var rc [3]float64
				ra := 0.0
				if s.kind == plateLight {
					rc = floats(s.top)
					q := math.Max(0, 1-math.Max(d, 0)/math.Max(float64(pad), 1))
					ra = 0.34 * float64(s.edge) / 255 * q * q * q
				} else if pad > 0 { // a shadow, a little lower
					sd, _, _ := dist(pt2{p.x, p.y - float64(pad)/3})
					q := math.Max(0, math.Min(1, 1-sd/(float64(pad)*0.67)))
					ra = 0.6 * q * q
				}
				at := a*cover + ra*(1-cover)
				if at > 0 {
					c = mix3(rc, c, a*cover/at)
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

// pixel is the color and alpha of the plate at p, d inside its edge (d < 0)
// whose normal is n.
func (s plateSpec) pixel(p pt2, d float64, n pt2, along float64) ([3]float64, float64) {
	white, black := [3]float64{255, 255, 255}, [3]float64{4, 6, 9}
	in := -d
	t := p.y / float64(s.h)
	switch s.kind {
	case plateHazard:
		c := [3]float64{232, 176, 48}
		if q := math.Mod(p.x+p.y+4096, float64(s.cut)*2); q < float64(s.cut) {
			c = [3]float64{27, 29, 32}
		}
		return mix3(c, black, 0.12*smooth2(p.x/30, p.y/6)), 1
	case plateLight:
		c := floats(s.top)
		line := math.Max(0, 1-math.Abs(in-1)/1.1) * float64(s.edge) / 255
		glow := math.Max(0, 1-in/14) * 0.16 * float64(s.edge) / 255
		scan := 0.94 + 0.06*math.Sin(p.y*1.6)
		inside := floats(s.lo)
		a := float64(s.fill) / 255 * scan
		k := math.Min(1, line+glow+(1-t)*0.05)
		return mix3(inside, c, k/math.Max(k+a*(1-k), 1e-6)), k + a*(1-k)
	case plateWell:
		c := mix3(floats(s.top), floats(s.lo), t)
		c = mix3(c, black, 0.75*math.Max(0, 1-in/7)*pickF(n.y < -0.3, 1, 0.45))
		if in < 1.2 {
			c = mix3(c, white, pickF(n.y > 0.3, 0.22, 0.05))
		}
		return c, 1
	}
	c := mix3(floats(s.top), floats(s.mid), t/0.35)
	if t > 0.35 {
		c = mix3(floats(s.mid), floats(s.lo), (t-0.35)/0.65)
	}
	// Brushed along x, with stains.
	row := int32(p.y)
	c = mix3(c, white, 0.055*smooth1(p.x/70+40*hash1(row, 7), row))
	c = mix3(c, black, 0.09*smooth1(p.x/110+60*hash1(row, 3), row+4000))
	c = mix3(c, black, 0.16*math.Max(0, smooth2(p.x/64, p.y/40)-0.45))
	b := float64(s.bevel)
	if in < b {
		f := 1 - 0.35*in/b
		switch {
		case n.y < -0.2:
			c = mix3(c, white, 0.36*f)
		case n.y > 0.2:
			c = mix3(c, black, 0.55*f)
		default:
			c = mix3(c, white, 0.12*f)
		}
	}
	if s.wear > 0 && in < b+1.5 && n.y < 0.2 { // paint gone from the edges, in places
		v := smooth1(along/7, 91)*0.6 + smooth1(along/2.3, 17)*0.4
		if deep := (v - (1 - 0.34*float64(s.wear))) * 14; in < deep {
			c = mix3(c, [3]float64{198, 206, 214}, 0.62)
		}
	}
	if in < 1.1 {
		c = mix3(c, black, 0.8)
	}
	return c, 1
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
		s.w, s.h, s.drop, s.cut, s.bevel = up(s.w), up(s.h), up(s.drop), s.cut*float32(zoom), s.bevel*float32(zoom)
	}
	t, k := cachedTexture(s, s.picture), float32(zoom)
	rl.DrawTextureEx(t, rl.NewVector2(onPixel(float64(x))-float32(s.drop)/k, onPixel(float64(y))-float32(s.drop)/k), 0, 1/k, tint)
}
