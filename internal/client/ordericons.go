package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The pictures on the order buttons, drawn with smooth lines.

// orderPic is one of them.
type orderPic uint8

const (
	picMove    orderPic = iota // an arrow to a spot
	picRally                   // a flag
	picAttack                  // crosshairs
	picPatrol                  // there and back
	picReclaim                 // wreckage goes in
	picRepair                  // a wrench
	picAssist                  // a plus beside a building
	picLoad                    // up into a hold
	picUnload                  // down out of it
	picSpecial                 // a burst
	picMissile
	picRam // a small planet into a large one
	picStop
	picStand  // a shield
	picFire   // at will: shots
	picReturn // only back
	picHold   // none
	picPower
	picRepeat   // around and around
	picDetonate // a blast on the ground, with its beam
)

// drawOrderPic draws picture k in a circle of radius r around c.
func drawOrderPic(k orderPic, c rl.Vector2, r float32, col rl.Color) {
	w := max(r*0.2, 1.6)
	at := func(x, y float32) rl.Vector2 { return rl.NewVector2(c.X+x*r, c.Y+y*r) }
	line := func(w float32, pts ...rl.Vector2) {
		softLine(pts, w, col, nil)
		for _, p := range pts { // round ends and corners
			fillCircle(p, w/2, col)
		}
	}
	fill := func(pts ...rl.Vector2) { // convex
		for i := 2; i < len(pts); i++ {
			triangle(pts[0], pts[i-1], pts[i], col)
		}
		softLine(append(pts[:len(pts):len(pts)], pts[0]), 1.2, col, nil)
	}
	arc := func(x, y, rad, from, to float32) (end rl.Vector2) { // degrees, clockwise from the right
		var pts [19]rl.Vector2
		for i := range pts {
			a := float64(from+(to-from)*float32(i)/18) * math.Pi / 180
			pts[i] = at(x+rad*float32(math.Cos(a)), y+rad*float32(math.Sin(a)))
		}
		softLine(pts[:], w, col, nil)
		return pts[18]
	}
	// head is an arrow's, its tip at (x, y), pointing along a degrees.
	head := func(x, y, a, size float32) {
		s, k := math.Sincos(float64(a) * math.Pi / 180)
		p := func(f, side float32) rl.Vector2 {
			return at(x+f*float32(k)-side*float32(s), y+f*float32(s)+side*float32(k))
		}
		fill(p(0, 0), p(-size, size*0.72), p(-size, -size*0.72))
	}
	switch k {
	case picMove:
		line(w*1.2, at(-0.85, 0.85), at(0.2, -0.2))
		head(0.85, -0.85, -45, 0.95)
	case picRally:
		line(w, at(-0.6, 1), at(-0.6, -0.95))
		fill(at(-0.55, -0.95), at(0.9, -0.4), at(-0.55, 0.15))
	case picAttack:
		arc(0, 0, 0.66, 0, 360)
		for _, d := range [4][2]float32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			line(w, at(d[0]*0.5, d[1]*0.5), at(d[0]*1.05, d[1]*1.05))
		}
	case picPatrol:
		line(w, at(-0.5, -0.45), at(0.4, -0.45))
		head(1, -0.45, 0, 0.62)
		line(w, at(0.5, 0.45), at(-0.4, 0.45))
		head(-1, 0.45, 180, 0.62)
	case picReclaim:
		line(w, at(-0.9, 0.3), at(-0.9, 0.9), at(0.9, 0.9), at(0.9, 0.3))
		line(w*1.2, at(0, -1), at(0, -0.2))
		head(0, 0.5, 90, 0.75)
	case picRepair:
		line(w*1.7, at(-0.72, 0.72), at(0.2, -0.2))
		w *= 1.35
		arc(0.45, -0.45, 0.42, -10, 280)
	case picAssist:
		line(w, at(-0.95, 0.9), at(-0.95, -0.25), at(-0.35, -0.8), at(0.2, -0.25), at(0.2, 0.9), at(-0.95, 0.9))
		line(w*1.3, at(0.68, -0.95), at(0.68, -0.15))
		line(w*1.3, at(0.28, -0.55), at(1.08, -0.55))
	case picLoad, picUnload:
		line(w, at(-0.9, -0.3), at(-0.9, -0.9), at(0.9, -0.9), at(0.9, -0.3))
		if k == picLoad {
			line(w*1.2, at(0, 1), at(0, 0.2))
			head(0, -0.5, -90, 0.75)
		} else {
			line(w*1.2, at(0, -0.45), at(0, 0.3))
			head(0, 1, 90, 0.75)
		}
	case picSpecial:
		for i := range 8 {
			a, l := float64(i)*math.Pi/4, float32(1)
			if i%2 == 1 {
				l = 0.72
			}
			x, y := float32(math.Cos(a)), float32(math.Sin(a))
			line(w, at(x*0.52, y*0.52), at(x*l, y*l))
		}
		fillCircle(c, r*0.34, col)
	case picMissile:
		fill(at(0, -1.05), at(0.34, -0.45), at(0.34, 0.5), at(-0.34, 0.5), at(-0.34, -0.45))
		fill(at(-0.34, 0.05), at(-0.8, 0.75), at(-0.34, 0.5))
		fill(at(0.34, 0.05), at(0.34, 0.5), at(0.8, 0.75))
		line(w, at(0, 0.72), at(0, 1))
	case picRam:
		arc(0.42, 0.42, 0.62, 0, 360)
		fillCircle(at(-0.62, -0.62), r*0.3, col)
		line(w, at(-0.35, -0.35), at(0.02, 0.02))
		head(0.14, 0.14, 45, 0.6)
	case picDetonate:
		line(w*1.2, at(0, -1.05), at(0, 0.8))
		line(w*1.2, at(-1, 0.8), at(1, 0.8))
		for _, x := range [2]float32{-1, 1} {
			line(w, at(x*0.36, 0.36), at(x*0.8, -0.08))
		}
	case picStop:
		fill(at(-0.68, -0.68), at(0.68, -0.68), at(0.68, 0.68), at(-0.68, 0.68))
	case picStand:
		fill(at(0, 1.05), at(-0.55, 0.55), at(-0.82, -0.1), at(-0.82, -0.75), at(0, -1), at(0.82, -0.75), at(0.82, -0.1), at(0.55, 0.55))
	case picFire, picHold:
		for _, y := range [2]float32{-0.48, 0.48} {
			line(w, at(-0.95, y), at(0.2, y))
			head(1, y, 0, 0.72)
		}
		if k == picHold {
			dark := rl.NewColor(20, 25, 31, 255)
			softLine([]rl.Vector2{at(-0.95, 0.95), at(0.95, -0.95)}, w*2.9, dark, nil)
			line(w*1.1, at(-0.9, 0.9), at(0.9, -0.9))
		}
	case picReturn:
		line(w, at(0.75, 0.62), at(0, 0.62))
		arc(0, 0.02, 0.6, 90, 270)
		line(w, at(0, -0.58), at(0.25, -0.58))
		head(0.95, -0.58, 0, 0.68)
	case picPower:
		arc(0, 0.12, 0.76, -52, 232)
		line(w, at(0, -0.95), at(0, 0))
	case picRepeat:
		arc(0, 0, 0.72, -150, -20)
		head(0.86, 0.12, 80, 0.6)
		arc(0, 0, 0.72, 30, 160)
		head(-0.86, -0.12, 260, 0.6)
	}
}
