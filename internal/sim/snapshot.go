package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Snapshot returns the current dynamic state as plain protocol data.
// It shares no memory with the World.
func (w *World) Snapshot() protocol.Snapshot {
	s := protocol.Snapshot{
		Tick:    w.tick,
		Bodies:  make([]protocol.BodyState, 0, len(w.Bodies)),
		Players: make([]protocol.PlayerState, 0, len(w.Players)),
	}
	for _, b := range w.Bodies {
		s.Bodies = append(s.Bodies, protocol.BodyState{ID: b.ID, Pos: b.Pos, Vel: b.Vel, Radius: b.Radius})
	}
	for _, p := range w.Players {
		s.Players = append(s.Players, protocol.PlayerState{ID: p.ID, Alive: p.Alive})
	}
	return s
}

// Terrain returns the static terrain of body id as plain protocol data
// (a deep copy). ok is false if the body does not exist or has no terrain.
func (w *World) Terrain(id protocol.BodyID) (td protocol.TerrainData, ok bool) {
	b := w.Body(id)
	if b == nil || b.Terrain == nil {
		return td, false
	}
	t := b.Terrain
	nb := make([][]int32, len(t.Neighbors))
	for i, n := range t.Neighbors {
		nb[i] = slices.Clone(n)
	}
	return protocol.TerrainData{
		Body:       b.ID,
		Radius:     t.Radius,
		SeaLevel:   t.SeaLevel,
		Cells:      slices.Clone(t.Cells),
		Heights:    slices.Clone(t.Heights),
		Water:      slices.Clone(t.Water),
		Triangles:  slices.Clone(t.Triangles),
		Neighbors:  nb,
		MetalSpots: slices.Clone(t.MetalSpots),
	}, true
}

// Hash returns an FNV-1a hash of the full simulation state, including the RNG.
// Two worlds with the same hash are (with overwhelming probability) identical.
// Use it for determinism tests and desync detection.
func (w *World) Hash() uint64 {
	h := fnv.New64a()
	var buf [8]byte
	u64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}
	f64 := func(v float64) { u64(math.Float64bits(v)) }

	u64(w.tick)
	u64(uint64(w.nextID))
	rngState, _ := w.pcg.MarshalBinary() // cannot fail for PCG
	h.Write(rngState)
	for _, b := range w.Bodies {
		u64(uint64(b.ID))
		f64(b.Pos.X)
		f64(b.Pos.Y)
		f64(b.Pos.Z)
		f64(b.Vel.X)
		f64(b.Vel.Y)
		f64(b.Vel.Z)
		f64(b.Radius)
		if b.Terrain != nil {
			f64(b.Terrain.SeaLevel)
			u64(uint64(len(b.Terrain.Cells)))
		}
	}
	for _, p := range w.Players {
		u64(uint64(p.ID))
		if p.Alive {
			u64(1)
		} else {
			u64(0)
		}
	}
	return h.Sum64()
}
