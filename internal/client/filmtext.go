package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A small typeface of the trailer's own: capitals and figures drawn as strokes
// of one width with round ends, wide and geometric. Units are capitals'
// heights, y down from the top of a capital.

type strokeGlyph struct {
	w     float64
	lines [][]float64 // x, y, x, y, ...
}

// arc is part of an ellipse from a0 to a1 degrees, clockwise from the right.
func arc(cx, cy, rx, ry, a0, a1 float64) []float64 {
	n := int(math.Ceil(math.Abs(a1-a0) / 6))
	var out []float64
	for i := 0; i <= n; i++ {
		s, c := math.Sincos((a0 + (a1-a0)*float64(i)/float64(n)) * math.Pi / 180)
		out = append(out, cx+rx*c, cy+ry*s)
	}
	return out
}

func join(parts ...[]float64) []float64 {
	var out []float64
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func strokeGlyphs() map[rune]strokeGlyph {
	l := func(p ...float64) []float64 { return p }
	g := map[rune]strokeGlyph{
		'A': {0.92, [][]float64{l(0, 1, 0.46, 0, 0.92, 1), l(0.17, 0.66, 0.75, 0.66)}},
		'B': {0.68, [][]float64{l(0, 0, 0, 1), join(l(0, 0), arc(0.4, 0.24, 0.24, 0.24, -90, 90), l(0, 0.48)), join(l(0, 0.48), arc(0.42, 0.74, 0.26, 0.26, -90, 90), l(0, 1))}},
		'C': {0.86, [][]float64{arc(0.5, 0.5, 0.5, 0.5, -46, -314)}},
		'D': {0.84, [][]float64{join(l(0, 0), arc(0.34, 0.5, 0.5, 0.5, -90, 90), l(0, 1, 0, 0))}},
		'E': {0.62, [][]float64{l(0.62, 0, 0, 0, 0, 1, 0.62, 1), l(0, 0.48, 0.54, 0.48)}},
		'F': {0.6, [][]float64{l(0.6, 0, 0, 0, 0, 1), l(0, 0.48, 0.52, 0.48)}},
		'G': {0.94, [][]float64{join(arc(0.5, 0.5, 0.5, 0.5, -46, -360), l(0.6, 0.5))}},
		'H': {0.76, [][]float64{l(0, 0, 0, 1), l(0.76, 0, 0.76, 1), l(0, 0.48, 0.76, 0.48)}},
		'I': {0, [][]float64{l(0, 0, 0, 1)}},
		'J': {0.5, [][]float64{join(l(0.5, 0), arc(0.25, 0.75, 0.25, 0.25, 0, 165))}},
		'K': {0.72, [][]float64{l(0, 0, 0, 1), l(0.68, 0, 0, 0.62), l(0.24, 0.4, 0.72, 1)}},
		'L': {0.56, [][]float64{l(0, 0, 0, 1, 0.56, 1)}},
		'M': {0.96, [][]float64{l(0, 1, 0, 0, 0.48, 0.66, 0.96, 0, 0.96, 1)}},
		'N': {0.78, [][]float64{l(0, 1, 0, 0, 0.78, 1, 0.78, 0)}},
		'O': {1.0, [][]float64{arc(0.5, 0.5, 0.5, 0.5, 0, 360)}},
		'P': {0.64, [][]float64{join(l(0, 1, 0, 0), arc(0.37, 0.27, 0.27, 0.27, -90, 90), l(0, 0.54))}},
		'Q': {1.0, [][]float64{arc(0.5, 0.5, 0.5, 0.5, 0, 360), l(0.62, 0.68, 0.96, 1.02)}},
		'R': {0.68, [][]float64{join(l(0, 1, 0, 0), arc(0.38, 0.27, 0.27, 0.27, -90, 90), l(0, 0.54)), l(0.36, 0.54, 0.68, 1)}},
		'S': {0.64, [][]float64{join(arc(0.32, 0.25, 0.29, 0.25, -28, -270), arc(0.32, 0.75, 0.31, 0.25, -90, 156))}},
		'T': {0.78, [][]float64{l(0, 0, 0.78, 0), l(0.39, 0, 0.39, 1)}},
		'U': {0.74, [][]float64{join(l(0, 0), arc(0.37, 0.63, 0.37, 0.37, 180, 0), l(0.74, 0))}},
		'V': {0.88, [][]float64{l(0, 0, 0.44, 1, 0.88, 0)}},
		'W': {1.24, [][]float64{l(0, 0, 0.31, 1, 0.62, 0.1, 0.93, 1, 1.24, 0)}},
		'X': {0.78, [][]float64{l(0, 0, 0.78, 1), l(0.78, 0, 0, 1)}},
		'Y': {0.82, [][]float64{l(0, 0, 0.41, 0.52, 0.82, 0), l(0.41, 0.52, 0.41, 1)}},
		'Z': {0.7, [][]float64{l(0, 0, 0.7, 0, 0, 1, 0.7, 1)}},
		'0': {0.72, [][]float64{arc(0.36, 0.5, 0.36, 0.5, 0, 360)}},
		'1': {0.22, [][]float64{l(0, 0.2, 0.22, 0, 0.22, 1)}},
		'2': {0.62, [][]float64{join(arc(0.31, 0.29, 0.29, 0.29, -165, 35), l(0, 1, 0.62, 1))}},
		'3': {0.6, [][]float64{join(arc(0.3, 0.25, 0.26, 0.25, -150, 90), arc(0.3, 0.75, 0.3, 0.25, -90, 150))}},
		'4': {0.74, [][]float64{l(0.54, 1, 0.54, 0, 0, 0.7, 0.74, 0.7)}},
		'5': {0.6, [][]float64{join(l(0.54, 0, 0.1, 0, 0.05, 0.45), arc(0.29, 0.68, 0.31, 0.32, -130, 145))}},
		'6': {0.64, [][]float64{arc(0.32, 0.69, 0.32, 0.31, 0, 360), l(0.05, 0.54, 0.4, 0)}},
		'7': {0.62, [][]float64{l(0, 0, 0.62, 0, 0.2, 1)}},
		'8': {0.62, [][]float64{arc(0.31, 0.24, 0.25, 0.24, 90, 450), arc(0.31, 0.74, 0.31, 0.26, -90, 270)}},
		'9': {0.64, [][]float64{arc(0.32, 0.31, 0.32, 0.31, 0, 360), l(0.59, 0.46, 0.24, 1)}},
		'.': {0, [][]float64{l(0, 0.98, 0, 1)}},
		',': {0.05, [][]float64{l(0.05, 0.97, 0, 1.14)}},
		'-': {0.34, [][]float64{l(0, 0.52, 0.34, 0.52)}},
		'/': {0.4, [][]float64{l(0, 1.06, 0.4, -0.06)}},
		'·': {0, [][]float64{l(0, 0.5, 0, 0.51)}},
	}
	for r, x := range g { // the last O closes; nudge flat spots nowhere
		g[r] = x
	}
	return g
}

// strokeText draws s with capitals size pixels high, on a clear ground.
func strokeText(s string, size, space, weight float64) *rl.Image {
	if weight == 0 {
		weight = 0.1
	}
	glyphs := strokeGlyphs()
	gap := 0.2 + weight + space
	half := weight * size / 2
	pad := half + 3
	type seg struct{ x0, y0, x1, y1 float64 }
	type cell struct {
		lo, hi float64
		segs   []seg
	}
	var cells []cell
	x := 0.0
	for i, r := range s {
		if r == ' ' {
			x += 0.42 + space
			continue
		}
		g, ok := glyphs[r]
		if !ok {
			continue
		}
		c := cell{lo: pad + x*size - pad, hi: pad + (x+g.w)*size + pad}
		for _, l := range g.lines {
			for k := 0; k+3 < len(l); k += 2 {
				c.segs = append(c.segs, seg{pad + (x+l[k])*size, pad + l[k+1]*size, pad + (x+l[k+2])*size, pad + l[k+3]*size})
			}
		}
		cells = append(cells, c)
		x += g.w
		if i < len(s)-1 {
			x += gap
		}
	}
	w, h := int(math.Ceil(x*size+2*pad)), int(math.Ceil(size*1.16+2*pad))
	pix := make([]byte, w*h*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2] = 255, 255, 255
	}
	for _, c := range cells {
		for py := range h {
			for px := max(0, int(c.lo)); px < min(w, int(c.hi)+1); px++ {
				fx, fy := float64(px)+0.5, float64(py)+0.5
				d := math.Inf(1)
				for _, s := range c.segs {
					dx, dy := s.x1-s.x0, s.y1-s.y0
					u := 0.0
					if l := dx*dx + dy*dy; l > 0 {
						u = math.Max(0, math.Min(1, ((fx-s.x0)*dx+(fy-s.y0)*dy)/l))
					}
					d = math.Min(d, math.Hypot(fx-s.x0-u*dx, fy-s.y0-u*dy))
				}
				v := byteOf(255 * math.Max(0, math.Min(1, half-d+0.5)))
				if p := &pix[(py*w+px)*4+3]; v > *p {
					*p = v
				}
			}
		}
	}
	filmTextKeep = append(filmTextKeep, pix)
	return rl.NewImage(pix, int32(w), int32(h), 1, rl.UncompressedR8g8b8a8)
}

var filmTextKeep [][]byte

// softened is an image from strokeText with its letters spread into a soft
// shade, r pixels to each side at a time.
func softened(img *rl.Image, r int) *rl.Image {
	r = max(1, r)
	w0, h0, m := int(img.Width), int(img.Height), 3*r
	src := rl.LoadImageColors(img)
	w, h := w0+2*m, h0+2*m
	a, b := make([]float32, w*h), make([]float32, w*h)
	for y := range h0 {
		for x := range w0 {
			a[(y+m)*w+x+m] = float32(src[y*w0+x].A)
		}
	}
	line := func(n, step, at int) {
		sum := float32(0)
		for i := -r; i < n; i++ {
			if i+r < n {
				sum += a[at+(i+r)*step]
			}
			if i-r-1 >= 0 {
				sum -= a[at+(i-r-1)*step]
			}
			if i >= 0 {
				b[at+i*step] = sum / float32(2*r+1)
			}
		}
	}
	for range 3 {
		for y := range h {
			line(w, 1, y*w)
		}
		a, b = b, a
		for x := range w {
			line(h, w, x)
		}
		a, b = b, a
	}
	pix := make([]byte, w*h*4)
	for i, v := range a {
		pix[i*4], pix[i*4+1], pix[i*4+2], pix[i*4+3] = 255, 255, 255, byte(max(0, min(255, v)))
	}
	filmTextKeep = append(filmTextKeep, pix)
	return rl.NewImage(pix, int32(w), int32(h), 1, rl.UncompressedR8g8b8a8)
}
