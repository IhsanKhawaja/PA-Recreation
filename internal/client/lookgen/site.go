package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Site finds dry, level ground without cliffs in the named biome ("" = any),
// for filming, and the way to look from there toward high ground. nth picks
// the nth best place, each well away from those before.
func (s *Surface) Site(name string, reach float64, nth int) (at, toward mathx.Vec3) {
	step := max(1, len(s.pts)/40000)
	type spot struct {
		p  mathx.Vec3
		h  float64
		ok bool
	}
	var all []spot
	for i := 0; i < len(s.pts); i += step {
		all = append(all, spot{s.pts[i].Norm(), s.pts[i].Len(), (name == "" || s.clim[i].Biome().String() == name) && s.pts[i].Len() > s.td.SeaLevel+1})
	}
	near := math.Cos(reach / s.td.Radius)
	far := math.Cos(2.6 * reach / s.td.Radius)
	var taken []mathx.Vec3
	for n := 0; ; n++ {
		best := math.Inf(-1)
		for i := 0; i < len(all); i += 23 {
			o := all[i]
			if !o.ok {
				continue
			}
			used := false
			for _, t := range taken {
				used = used || t.Dot(o.p) > near
			}
			if used {
				continue
			}
			in, good, rough := 0.0, 0.0, 0.0
			var away mathx.Vec3
			for j := i % 5; j < len(all); j += 5 {
				x := &all[j]
				c := x.p.Dot(o.p)
				if c < far {
					continue
				}
				if c > near {
					in++
					if x.ok {
						good++
					}
					rough += math.Abs(x.h - o.h)
					if x.h < s.td.SeaLevel {
						rough += 14
					}
				} else if x.h > o.h+7 {
					away = away.Add(x.p.Sub(o.p).Norm())
				}
			}
			if in == 0 {
				continue
			}
			if v := good/in - 0.16*rough/in; v > best {
				best, at, toward = v, o.p, away
			}
		}
		if n >= nth || at == (mathx.Vec3{}) {
			return at, toward
		}
		taken = append(taken, at)
	}
}
