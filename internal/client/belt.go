package client

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The asteroid belt as it looks: a few thousand rocks on their way around the sun, each
// turning about its own axis, in a band of thin dust. They are only a picture. The asteroids
// that something can be built on are bodies like any other, and the rocks around one leave
// room for it. Pure layout here; beltdraw.go draws it.

// beltRing is where a belt is.
type beltRing struct {
	orbit float64 // from the sun's middle to the middle of the band
	seed  uint64
}

// beltHalf is how far to each side of its middle a belt's rocks are, and beltThick how far up
// and down, most of them much closer.
const (
	beltHalf    = 1300.0
	beltThick   = 420.0
	beltSectors = 48   // parts of it that are drawn, or not, on their own
	beltClose   = 7000 // rocks of a part closer than this get the finer shape
)

// beltRock is one of its rocks: where it is before the belt has turned, how large, and what
// it turns about, as long as it turns fast.
type beltRock struct {
	at, axis mathx.Vec3
	size     float64
	shade    float64 // 0 dark and grey, 1 light and brown
	face     int     // which of the shapes
}

// beltRocks is n rocks, in order of their sectors, and where in them each sector begins.
func beltRocks(b beltRing, n int) (rocks []beltRock, from [beltSectors + 1]int) {
	g := rand.New(rand.NewPCG(b.seed, 0x62656C7421)) // "belt!"
	// Loose swarms and thinner places: the chance for a rock goes up and down around the belt.
	var waves [5][2]float64
	for i := range waves {
		waves[i] = [2]float64{float64(2 + 3*i + g.IntN(3)), 2 * math.Pi * g.Float64()}
	}
	dense := func(t float64) float64 {
		d := 1.0
		for i, w := range waves {
			d += 0.5 / float64(i+2) * math.Sin(w[0]*t+w[1])
		}
		return d / 1.8
	}
	for s := range beltSectors {
		from[s] = len(rocks)
		for len(rocks) < n*(s+1)/beltSectors {
			t := 2 * math.Pi * (float64(s) + g.Float64()) / beltSectors
			if g.Float64() > dense(t) && g.Float64() < 0.7 {
				continue
			}
			bell := func(k float64) float64 { return mathx.Clamp(g.NormFloat64()*0.42, -1, 1) * k }
			r := b.orbit + bell(beltHalf)
			big := math.Pow(g.Float64(), 7)
			size := 7 + 17*g.Float64() + 85*big
			axis := mathx.V3(g.NormFloat64(), g.NormFloat64(), g.NormFloat64()).Norm().Scale((0.02 + 0.22*g.Float64()) * (1 - 0.8*big))
			rocks = append(rocks, beltRock{at: mathx.V3(r*math.Cos(t), bell(beltThick), r*math.Sin(t)), axis: axis, size: size, shade: g.Float64(), face: g.IntN(beltFaces)})
		}
	}
	from[beltSectors] = len(rocks)
	return rocks, from
}

// A body around the sun this close to a belt's middle, and no larger than this, is one of its
// asteroids.
const (
	beltCatch   = 400.0
	beltLargest = 260.0
)

// onBelt reports whether b is an asteroid that is still in its belt.
func (a *App) onBelt(b *protocol.BodyState) bool {
	if b.Parent != 0 || b.Radius > beltLargest {
		return false
	}
	far := b.Pos.Dist(sunPosition(a.curr))
	for _, r := range a.beltRings() {
		if math.Abs(far-r.orbit) < beltCatch {
			return true
		}
	}
	return false
}

// beltFaces is how many different shapes the rocks have.
const beltFaces = 4

// matrix is the rock for the shader: its place and size, in the free corners of the matrix
// what it turns about, and its shade.
func (r *beltRock) matrix() rl.Matrix {
	// Longer than wide, each in its own way.
	long := 1 + 0.5*r.shade
	return rl.Matrix{
		M0: float32(r.size), M5: float32(r.size * long), M10: float32(r.size * (1.9 - long) / 1.1),
		M12: float32(r.at.X), M13: float32(r.at.Y), M14: float32(r.at.Z),
		M3: float32(r.axis.X), M7: float32(r.axis.Y), M11: float32(r.axis.Z), M15: float32(r.shade),
	}
}

// beltRoom is a ball without rocks in it: an asteroid or a planet and what flies there.
type beltRoom struct {
	at mathx.Vec3
	r  float64
}

// fromBelt reports whether b came, or will come, out of a belt.
func fromBelt(b *protocol.BodyState) bool { return b.Comes != 0 && b.Parent == 0 }

// findBelt notes where the match's belt is: where those of its asteroids are that haven't come yet,
// and once all have, where it was. Call it once a frame.
func (a *App) findBelt() {
	for i := range a.curr.Bodies {
		b := &a.curr.Bodies[i]
		if !fromBelt(b) || a.belts.ring.orbit != 0 && a.curr.Tick >= b.Comes || b.Moving() {
			continue
		}
		o := math.Round(b.Pos.Dist(sunPosition(a.curr))/50) * 50 // as planetspec has them
		a.belts.ring = beltRing{orbit: o, seed: uint64(o)}
		if a.curr.Tick < b.Comes {
			return
		}
	}
}

// DemoBelt puts a belt at this orbit into the picture of any match (-demo-belt).
var DemoBelt float64

// beltRings are the belts of the match.
func (a *App) beltRings() []beltRing {
	if DemoBelt > 0 {
		return []beltRing{{orbit: DemoBelt, seed: 7}}
	}
	if a.belts.ring.orbit > 0 {
		return []beltRing{a.belts.ring}
	}
	return nil
}
