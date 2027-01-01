package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Clime is the climate at a point, each value 0..1. Biomes are not a list of
// regions: the ground, the water, the grass and what grows all follow from
// these, so one biome runs into the next the way it would outdoors.
type Clime struct {
	Temp float64 // ice cap .. tropics
	Wet  float64 // desert .. rainforest
	Ash  float64 // volcanic ground
	Wood float64 // how thick the trees stand
}

// Biome names what grows at a climate.
type Biome int

const (
	Ice Biome = iota
	Tundra
	Taiga
	Meadow
	Forest
	Savanna
	Desert
	Jungle
	Volcanic
	NumBiomes
)

func (b Biome) String() string {
	return [...]string{"ice", "tundra", "taiga", "meadow", "forest", "savanna", "desert", "jungle", "volcanic"}[b]
}

// Biome is the biome c lies in the middle or at the edge of. The numbers
// match the soft steps in cover and in the ground shader.
func (c Clime) Biome() Biome {
	switch {
	case c.Ash > 0.5:
		return Volcanic
	case c.Temp < 0.24:
		return Ice
	case c.Temp < 0.36:
		return Tundra
	case c.Temp < 0.48:
		return Taiga
	case c.Temp < 0.64 && c.Wet < 0.53:
		return Meadow
	case c.Temp < 0.64:
		return Forest
	case c.Wet < 0.40:
		return Desert
	case c.Wet < 0.60:
		return Savanna
	}
	return Jungle
}

func (c Clime) hot() float64    { return sstep(0.59, 0.70, c.Temp) }
func (c Clime) desert() float64 { return c.hot() * (1 - sstep(0.35, 0.45, c.Wet)) * (1 - c.Ash) }

// grassHeight is how tall grass grows, 1 = a meadow.
func (c Clime) grassHeight() float64 {
	h := 0.55 + 0.45*sstep(0.30, 0.50, c.Temp)
	return h * (1 + 0.55*c.hot()*sstep(0.38, 0.5, c.Wet)) * (1 - 0.35*c.Wood)
}

// climate works out the climate along d, where the ground is at radius h.
func (s *Surface) climate(d mathx.Vec3, h, inland float64) Clime {
	if s.pits != nil { // the ground shader knows it by this
		return Clime{Temp: 0.5, Wet: 0.3, Wood: 1}
	}
	if s.kind == protocol.KindMoon || s.kind == protocol.KindMetal {
		return Clime{Temp: 0.5, Wet: 0.3}
	}
	high := math.Max(0, (h-s.td.SeaLevel)/math.Max(s.top-s.td.SeaLevel, 1e-9))
	k := s.td.Radius / 500 // the same size of region on every planet
	q := d.Scale(k).Add(s.off)
	var c Clime
	c.Temp = 0.94 + s.warm - 0.92*math.Pow(math.Abs(d.Y), 1.55) + 0.17*Fbm(q.Scale(3.1), 4) - 0.24*high*high
	wet := Fbm(q.Scale(2.6).Add(V(17, -4, 9)), 4)
	c.Wet = 0.5 + 0.85*wet
	if inland < 1 && inland > 0 { // greener by the water
		c.Wet += 0.05 * (1 - inland)
	}
	c.Ash = sstep(0.40, 0.52, Fbm(q.Scale(2.9).Add(V(-23, 8, 31)), 3)+0.10*high) * sstep(0.1, 0.8, inland)
	s.ofKind(&c, Fbm(q.Scale(2.9).Add(V(-23, 8, 31)), 3), inland)
	c.Temp, c.Wet = mathx.Clamp(c.Temp, 0, 1), mathx.Clamp(c.Wet, 0, 1)

	wood := 0.92 * c.hot() * sstep(0.56, 0.68, c.Wet)                                                            // jungle
	wood = math.Max(wood, 0.85*sstep(0.44, 0.52, c.Temp)*(1-c.hot())*sstep(0.47, 0.60, c.Wet))                   // broadleaf forest
	wood = math.Max(wood, 0.90*sstep(0.30, 0.40, c.Temp)*(1-sstep(0.50, 0.58, c.Temp))*sstep(0.30, 0.48, c.Wet)) // taiga
	glade := Fbm(q.Scale(15), 3)
	c.Wood = wood * sstep(-0.32, 0.10, glade) * (1 - c.Ash) * (1 - sstep(0.60, 0.78, high)) * sstep(0.25, 1, inland)
	return c
}

// ofKind turns the climate of the usual planet, where every one has its place,
// into that of s's kind of planet, which is mostly one (PD-4). spots is slow
// noise for where volcanic ground burns.
func (s *Surface) ofKind(c *Clime, spots, inland float64) {
	t, w := mathx.Clamp(c.Temp, 0, 1)-0.5, mathx.Clamp(c.Wet, 0, 1)-0.5
	switch s.kind {
	case protocol.KindLush: // jungle around the middle, forests to the poles
		c.Temp, c.Wet, c.Ash = 0.66+0.30*t, 0.72+0.30*w, 0
	case protocol.KindDesert:
		c.Temp, c.Wet, c.Ash = 0.80+0.16*t, 0.26+0.36*w, 0
	case protocol.KindIce:
		c.Temp, c.Wet, c.Ash = 0.15+0.26*t, 0.5+w, 0
	case protocol.KindVolcano:
		c.Temp, c.Wet, c.Ash = 0.62, 0.30, 0.74+0.75*spots
		if inland < 1 {
			c.Ash = math.Max(c.Ash, 0.62)
		}
		c.Ash = mathx.Clamp(c.Ash, 0.56, 1)
	}
	c.Temp += 0.45 * s.td.Look.Heat
	c.Wet += 0.45 * s.td.Look.Wet
}

// cover is what the ground is made of along d.
func (s *Surface) cover(d mathx.Vec3, h, inland float64, c Clime) weights {
	w := weights{1}
	high := (h - s.td.SeaLevel) / math.Max(s.top-s.td.SeaLevel, 1e-9)
	high += 0.05 * Fbm(d.Scale(s.td.Radius/40).Add(s.off), 3) // bands along the hills should not be level lines
	if s.kind == protocol.KindMetal {                         // the shader makes it decks
		return weights{2: 1}
	}
	if s.pits != nil {
		return s.rubbleCover(d)
	}
	if s.kind == protocol.KindMoon {
		w.to(1, sstep(0.40, 0.55, high)*0.65)
		w.to(2, sstep(0.64, 0.74, high)*0.8)
		w.to(3, 1-sstep(0.02, 0.06, high))
		return w
	}
	hot := c.hot()
	dry := hot * (1 - sstep(0.46, 0.60, c.Wet))
	w.to(1, 0.22*dry+0.45*(1-sstep(0.30, 0.42, c.Temp)))
	w.to(1, 0.50*sstep(0.44, 0.58, high))
	w.to(2, 0.80*sstep(0.64, 0.76, high))
	w.to(3, c.desert()*(1-0.55*sstep(0.45, 0.65, high)))
	w.to(1, 0.60*c.Ash)
	w.to(2, 0.55*c.Ash)
	snow := 1 - sstep(0.21, 0.29, c.Temp+0.13*Fbm(d.Scale(s.td.Radius/22), 4))
	w.to(4, math.Max(snow, sstep(0.80, 0.90, high+0.4*(0.5-c.Temp)))*(1-0.6*c.Ash))
	shore := (1 - sstep(0.35, 1.0, inland+0.35*Fbm(d.Scale(s.td.Radius/20), 2))) * (1 - 0.8*snow) * (1 - 0.7*c.Ash)
	if s.kind == protocol.KindVolcano { // no beach by the lava: bare black rock
		w.to(1, 0.75)
		w.to(2, 0.35)
		w.to(2, shore)
		if inland < 0 {
			w = weights{2: 1}
		}
		return w
	}
	w.to(3, shore)
	if inland < 0 {
		w = weights{3: 1}
	}
	return w
}

// Stretch finds the dry land with the most of the named biome within reach,
// and a direction from there along the ground toward the most varied view.
func (s *Surface) Stretch(name string, reach float64) (at, toward mathx.Vec3) {
	step := max(1, len(s.pts)/60000)
	var spots []int
	for i := 0; i < len(s.pts); i += step {
		spots = append(spots, i)
	}
	best := -1.0
	for i := 0; i < len(spots); i += 7 {
		o := spots[i]
		if s.clim[o].Biome().String() != name || s.pts[o].Len() < s.td.SeaLevel+1.5 {
			continue
		}
		score, wood := 0.0, 0.0
		var away mathx.Vec3
		for _, x := range spots {
			d := s.pts[x].Sub(s.pts[o])
			if l := d.Len(); l < 2.2*reach {
				if l < reach && s.clim[x].Biome().String() == name && s.pts[x].Len() > s.td.SeaLevel {
					score++
					wood += s.clim[x].Wood
				} else if s.pts[x].Len() < s.td.SeaLevel || s.pts[x].Len() > s.pts[o].Len()+8 {
					away = away.Add(d.Norm())
				}
			}
		}
		if v := score + 0.5*wood; v > best {
			best, at, toward = v, s.pts[o], away
		}
	}
	return at, toward
}

// MapColor is the color that the ground at weights w of sim triangle f has from far
// away, 0..255 each, for a small map: what it is made of in its climate.
func (s *Surface) MapColor(f int32, w [3]float64) mathx.Vec3 {
	_, _, m, c := s.spot(int(f), w[0], w[1], w[2])
	if s.pits != nil {
		return V(104, 94, 84).Lerp(V(62, 57, 54), m[2]).Lerp(V(128, 114, 98), m[3])
	}
	hot := c.hot()
	grass := V(96, 126, 58).Lerp(V(104, 104, 66), 1-sstep(0.30, 0.44, c.Temp))
	grass = grass.Lerp(V(168, 146, 82).Lerp(V(50, 112, 44), sstep(0.44, 0.62, c.Wet)), hot)
	grass = grass.Lerp(V(44, 86, 42), 0.75*c.Wood)
	burnt := 1 - 0.72*c.Ash
	return grass.Scale(m[0] * burnt).Add(V(122, 98, 70).Scale(m[1] * burnt)).Add(V(122, 118, 114).Scale(m[2] * burnt)).
		Add(V(214, 186, 138).Lerp(V(226, 176, 84), c.desert()).Scale(m[3])).Add(V(236, 242, 250).Scale(m[4]))
}
