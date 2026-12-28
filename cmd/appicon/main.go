// Command appicon draws Orbitfall's Mac icon (a planet with its ring of orbit
// and a moon, on a dark tile) and writes it as an .icns file, or as one PNG.
//
//	go run ./cmd/appicon Orbitfall.icns
//	go run ./cmd/appicon icon.png
//
// scripts/macapp.sh runs it, so no picture has to live in the repository.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"sync"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: appicon out.icns|out.png")
		os.Exit(2)
	}
	out := os.Args[1]
	data, err := encode(icnsTypes, strings.HasSuffix(out, ".png"))
	if err == nil {
		err = os.WriteFile(out, data, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "appicon:", err)
		os.Exit(1)
	}
}

// slot is one picture in an .icns file.
type slot struct {
	code string
	size int
}

// icnsTypes are an app icon's slots with their sizes. ic04 and ic05 hold packed
// channels and the others PNG: macOS garbles small PNGs in an app's icon.
var icnsTypes = []slot{{"ic04", 16}, {"ic05", 32}, {"ic11", 32}, {"ic12", 64}, {"ic07", 128}, {"ic13", 256}, {"ic08", 256}, {"ic14", 512}, {"ic09", 512}, {"ic10", 1024}}

// encode is the icon as a 1024 PNG, or as an .icns with every size.
func encode(slots []slot, asPNG bool) ([]byte, error) {
	if asPNG {
		var b bytes.Buffer
		err := png.Encode(&b, draw(1024))
		return b.Bytes(), err
	}
	pics := map[int]*image.NRGBA{}
	var body bytes.Buffer
	for _, t := range slots {
		if pics[t.size] == nil {
			pics[t.size] = draw(t.size)
		}
		var b bytes.Buffer
		if t.code == "ic04" || t.code == "ic05" {
			b.Write(packARGB(pics[t.size]))
		} else if err := png.Encode(&b, pics[t.size]); err != nil {
			return nil, err
		}
		body.WriteString(t.code)
		_ = binary.Write(&body, binary.BigEndian, uint32(8+b.Len()))
		body.Write(b.Bytes())
	}
	var f bytes.Buffer
	f.WriteString("icns")
	_ = binary.Write(&f, binary.BigEndian, uint32(8+body.Len()))
	f.Write(body.Bytes())
	return f.Bytes(), nil
}

// packARGB is img as .icns wants its small pictures: "ARGB", then the alpha,
// red, green and blue bytes one after the other, each channel packed. A byte n
// below 128 is followed by n+1 plain bytes, any other by one byte that repeats
// n-125 times.
func packARGB(img *image.NRGBA) []byte {
	out := []byte("ARGB")
	for _, ch := range [4]int{3, 0, 1, 2} {
		var v []byte
		for i := ch; i < len(img.Pix); i += 4 {
			v = append(v, img.Pix[i])
		}
		run := func(i int) int {
			n := 1
			for i+n < len(v) && v[i+n] == v[i] && n < 130 {
				n++
			}
			return n
		}
		for i := 0; i < len(v); {
			if n := run(i); n >= 3 {
				out = append(out, byte(n+125), v[i])
				i += n
				continue
			}
			from := i
			for i < len(v) && i-from < 128 && run(i) < 3 {
				i++
			}
			out = append(append(out, byte(i-from-1)), v[from:i]...)
		}
	}
	return out
}

type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec            { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) scale(k float64) vec      { return vec{a.x * k, a.y * k, a.z * k} }
func (a vec) dot(b vec) float64        { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) norm() vec                { return a.scale(1 / math.Sqrt(a.dot(a))) }
func (a vec) mix(b vec, k float64) vec { return a.scale(1 - k).add(b.scale(k)) }

// draw renders the icon at size x size, with more samples a pixel the smaller
// it is.
func draw(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	n := min(max(1024*3/size, 3), 12)
	var wg sync.WaitGroup
	for y := range size {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for x := range size {
				var c vec
				a := 0.0
				for s := range n * n {
					px := (float64(x) + (float64(s%n)+0.5)/float64(n)) / float64(size)
					py := (float64(y) + (float64(s/n)+0.5)/float64(n)) / float64(size)
					sc, sa := sample(px*2-1, 1-py*2)
					c, a = c.add(sc.scale(sa)), a+sa
				}
				if a > 0 {
					c = c.scale(1 / a)
				}
				b := func(v float64) uint8 { return uint8(255*math.Pow(min(max(v, 0), 1), 1/2.2) + 0.5) }
				img.SetNRGBA(x, y, color.NRGBA{b(c.x), b(c.y), b(c.z), uint8(255*a/float64(n*n) + 0.5)})
			}
		}()
	}
	wg.Wait()
	return img
}

// The scene, in a square from -1 to 1. Colors are linear light.
const (
	tile   = 0.805 // half the tile's side: macOS icons leave a margin
	corner = 0.37
	planet = 0.47 // radius
	ring   = 0.66 // radius of the orbit
	tilt   = 0.30 // how flat the orbit looks
	turn   = -0.42
)

var (
	sun  = vec{-0.55, 0.55, 0.63}.norm()
	blue = vec{0.05, 0.27, 1} // player 1
)

// sample is the color and coverage at one point.
func sample(x, y float64) (vec, float64) {
	// The tile: a square with round corners.
	qx, qy := math.Abs(x)-tile+corner, math.Abs(y)-tile+corner
	if math.Hypot(max(qx, 0), max(qy, 0))+min(max(qx, qy), 0) > corner {
		return vec{}, 0
	}
	c := vec{0.004, 0.006, 0.016}.mix(vec{0.016, 0.028, 0.075}, (y+tile)/(2*tile))
	if h := hash(math.Floor(x*46), math.Floor(y*46)); h > 0.985 { // stars
		fx, fy := x*46-math.Floor(x*46)-0.5, y*46-math.Floor(y*46)-0.5
		c = c.add(vec{1, 1, 1}.scale(0.6 * math.Exp(-22*(fx*fx+fy*fy))))
	}
	d := math.Hypot(x, y)
	// The orbit, seen at an angle: its far half goes behind the planet.
	rx, ry := x*math.Cos(turn)+y*math.Sin(turn), (y*math.Cos(turn)-x*math.Sin(turn))/tilt
	front := ry < 0
	orbit := func(c vec) vec {
		off := (math.Hypot(rx, ry) - ring) * math.Hypot(rx, ry*tilt) / math.Hypot(rx, ry)
		return c.add(vec{0.25, 0.6, 1}.scale(1.1 * math.Exp(-off*off/0.00009))).add(blue.scale(0.35 * math.Exp(-off*off/0.0016)))
	}
	if !front {
		c = orbit(c)
	}
	// Air around the planet, brighter toward the sun.
	if d > planet {
		lit := 0.35 + 0.65*max(0, vec{x / d, y / d, 0}.dot(sun)+0.35)
		c = c.add(vec{0.10, 0.36, 1}.scale(0.95 * lit * math.Exp(-(d-planet)*17)))
	} else {
		c = ground(vec{x / planet, y / planet, math.Sqrt(1 - d*d/planet/planet)})
	}
	if front {
		c = orbit(c)
	}
	// A moon on the orbit, in front.
	mx, my := ring*math.Cos(-0.75), ring*math.Sin(-0.75)*tilt
	mx, my = mx*math.Cos(-turn)+my*math.Sin(-turn), my*math.Cos(-turn)-mx*math.Sin(-turn)
	const moon = 0.105
	if m := math.Hypot(x-mx, y-my) / moon; m < 1 {
		n := vec{(x - mx) / moon, (y - my) / moon, math.Sqrt(1 - m*m)}
		grey := 0.34 + 0.22*fbm(n.scale(2.4).add(vec{9, 3, 1}))
		c = vec{grey, grey, grey * 1.06}.scale(0.03 + 1.25*max(0, n.dot(sun)))
	}
	return c, 1
}

// ground is the planet's surface at unit normal n: sea, land, snow, lit by the
// sun.
func ground(n vec) vec {
	p := n.scale(1.7).add(vec{3.1, 7.4, 2.2})
	h := fbm(p) + 0.45*(fbm(p.scale(3.1))-0.5)
	var c vec
	shine := 0.0
	switch {
	case h < 0.50:
		c = vec{0.012, 0.075, 0.24}.mix(vec{0.03, 0.30, 0.52}, min(max((h-0.32)/0.18, 0), 1))
		shine = 0.75
	case h < 0.52:
		c = vec{0.62, 0.50, 0.27}
	case h < 0.66:
		c = vec{0.055, 0.24, 0.045}.mix(vec{0.17, 0.27, 0.06}, (h-0.52)/0.14)
	default:
		c = vec{0.23, 0.17, 0.12}.mix(vec{0.85, 0.88, 0.95}, min((h-0.66)/0.10, 1))
	}
	if math.Abs(n.y) > 0.86+0.12*(h-0.5) {
		c, shine = vec{0.86, 0.91, 1}, 0.2
	}
	light := n.dot(sun)
	day := min(max(light*1.25+0.08, 0), 1.1)
	half := sun.add(vec{0, 0, 1}).norm()
	c = c.scale(0.025 + 1.25*day).add(vec{1, 0.95, 0.85}.scale(shine * day * math.Pow(max(0, n.dot(half)), 60)))
	rim := math.Pow(1-n.z, 2.6) // air seen edge on
	return c.mix(vec{0.16, 0.46, 1}, min(rim*(0.12+0.88*day), 0.9))
}

func hash(x, y float64) float64 {
	v := math.Sin(x*127.1+y*311.7) * 43758.5453
	return v - math.Floor(v)
}

// noise3 is smooth value noise, 0 to 1.
func noise3(p vec) float64 {
	fx, fy, fz := math.Floor(p.x), math.Floor(p.y), math.Floor(p.z)
	s := func(t float64) float64 { return t * t * (3 - 2*t) }
	u, v, w := s(p.x-fx), s(p.y-fy), s(p.z-fz)
	r := 0.0
	for i := range 8 {
		dx, dy, dz := float64(i&1), float64(i>>1&1), float64(i>>2)
		k := (1 - dx + (2*dx-1)*u) * (1 - dy + (2*dy-1)*v) * (1 - dz + (2*dz-1)*w)
		r += k * hash(fx+dx+37*(fz+dz), fy+dy+17*(fz+dz))
	}
	return r
}

func fbm(p vec) float64 {
	r, k := 0.0, 0.5
	for range 5 {
		r += k * noise3(p)
		p, k = p.scale(2.03).add(vec{1.7, 9.2, 4.1}), k/2
	}
	return r / 0.97
}
