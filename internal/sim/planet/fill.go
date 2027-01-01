package planet

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// FillMetal adds clusters of size metal spots to a finished planet until it has
// want of them on its largest landmass or no more fit. Each goes where the
// others are farthest away, so the gaps fill first. The metal there was stays
// where it is, and what stamps say has no metal stays without.
func (pl *Planet) FillMetal(rng *rand.Rand, want, size int, stamps []planetspec.Stamp) {
	comp := pl.LandComponents()
	big := largestComponent(comp)
	have := 0
	for _, mc := range pl.MetalClusters {
		if comp[mc.Center] == big {
			have++
		}
	}
	if big < 0 || have >= want {
		return
	}
	barred := make([]bool, len(pl.Cells))
	if pl.Ground != nil { // platforms and their ramps
		for i, h := range pl.Heights {
			barred[i] = h != pl.Ground[i]
		}
	}
	for _, s := range stamps {
		if s.Tool != planetspec.NoMetal {
			continue
		}
		reach := mathx.Cos(min((s.Size+ClusterRadius)/pl.Radius, math.Pi))
		for i, c := range pl.Cells {
			barred[i] = barred[i] || s.At.Dot(c) >= reach
		}
	}
	var land []int32
	for i := range pl.Cells {
		if comp[i] == big && !barred[i] {
			land = append(land, int32(i))
		}
	}
	if len(land) == 0 {
		return
	}
	near := make([]float64, len(land)) // cosine of the angle to the closest cluster
	for i := range near {
		near[i] = -1
	}
	add := func(center int32) {
		for i, c := range land {
			near[i] = max(near[i], pl.Cells[c].Dot(pl.Cells[center]))
		}
	}
	centers, groups := make([]int32, 0, want), make([][]int32, 0, want)
	for _, mc := range pl.MetalClusters {
		centers, groups = append(centers, mc.Center), append(groups, pl.SpotCells(mc))
		add(mc.Center)
	}
	if len(centers) == 0 { // the first goes anywhere
		add(land[rng.IntN(len(land))])
	}
	apart := mathx.Cos((2*ClusterRadius + clusterSpotGap) / pl.Radius)
	for total := len(pl.MetalSpots); have < want && total+size <= max(depositMost, want*size); {
		best := slices.Index(near, slices.Min(near))
		if near[best] > apart {
			break
		}
		var g []int32
		if pl.roomAround(land[best]) {
			g = clusterAt(rng, pl, land[best], size)
		}
		if g == nil || slices.ContainsFunc(g, func(c int32) bool { return barred[c] }) {
			near[best] = 1
			continue
		}
		from := len(centers)
		if pl.parts != nil { // the same in every part, where what was placed by hand leaves it room
			if !pl.clear(land[best], nil, apart) {
				near[best] = 1
				continue
			}
			all, each := pl.addEven(land[best], g, nil, nil)
			for i, c := range all {
				if slices.ContainsFunc(append([]int32{c}, each[i]...), func(c int32) bool { return barred[c] || comp[c] < 0 }) {
					continue
				}
				centers, groups = append(centers, c), append(groups, each[i])
			}
		} else {
			centers, groups = append(centers, land[best]), append(groups, g)
		}
		for _, c := range centers[from:] {
			add(c)
			if comp[c] == big {
				have++
			}
			total += size
		}
	}
	pl.MetalSpots, pl.MetalClusters = grouped(centers, groups)
}

// roomAround reports whether there is ground for a base around c: at least half
// of what is within fillRoom of it is open.
func (pl *Planet) roomAround(c int32) bool {
	all, open := 0, 0
	near := mathx.Cos(fillRoom / pl.Radius)
	for i, d := range pl.Cells {
		if d.Dot(pl.Cells[c]) >= near {
			all++
			if pl.Walkable(int32(i)) && !slices.ContainsFunc(pl.Neighbors[i], func(n int32) bool { return !pl.Walkable(n) }) {
				open++
			}
		}
	}
	return 2*open >= all
}

// fillRoom is how far around itself added metal needs open ground, as somebody may start there.
const fillRoom = 100.0

// grouped is the spots in groups, ascending, and a cluster around each of centers
// with the group of the same place.
func grouped(centers []int32, groups [][]int32) ([]int32, []MetalCluster) {
	spots := slices.Concat(groups...)
	slices.Sort(spots)
	clusters := make([]MetalCluster, len(centers))
	for i, c := range centers {
		idx := make([]int32, len(groups[i]))
		for j, s := range groups[i] {
			p, _ := slices.BinarySearch(spots, s)
			idx[j] = int32(p)
		}
		slices.Sort(idx)
		clusters[i] = MetalCluster{Center: c, Spots: idx}
	}
	slices.SortFunc(clusters, func(a, b MetalCluster) int { return int(a.Center) - int(b.Center) })
	return spots, clusters
}
