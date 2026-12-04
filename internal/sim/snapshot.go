package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Snapshot returns the current dynamic state as plain protocol data.
// It shares no memory with the World.
func (w *World) Snapshot() protocol.Snapshot {
	s := protocol.Snapshot{
		Tick:     w.tick,
		GameOver: w.gameOver,
		Winner:   w.winner,
		Bodies:   make([]protocol.BodyState, 0, len(w.Bodies)),
		Players:  make([]protocol.PlayerState, 0, len(w.Players)),
	}
	for _, b := range w.Bodies {
		s.Bodies = append(s.Bodies, protocol.BodyState{ID: b.ID, Pos: b.Pos, Vel: b.Vel, Radius: b.Radius})
	}
	for _, p := range w.Players {
		s.Players = append(s.Players, protocol.PlayerState{
			ID: p.ID, Alive: p.Alive, Kills: p.Kills,
			Metal:  protocol.Resource(p.Metal),
			Energy: protocol.Resource(p.Energy),
		})
	}
	s.Units = make([]protocol.UnitState, 0, len(w.Units))
	for _, u := range w.Units {
		s.Units = append(s.Units, protocol.UnitState{
			ID: u.ID, Def: u.Def.ID, Owner: u.Owner, Layer: u.Layer, Body: u.Body,
			Pos: u.Pos, Forward: u.Forward,
			Health: u.Health, MaxHealth: u.Def.MaxHealth, Built: u.Built,
			Queue:  slices.Clone(u.Queue), // a copy: snapshots share no memory with the World
			Orders: len(u.Orders),

			QueueProgress: u.queueProgress(),
			Rally:         u.Rally,
		})
	}
	s.Projectiles = make([]protocol.ProjectileState, 0, len(w.Projectiles))
	for _, p := range w.Projectiles {
		s.Projectiles = append(s.Projectiles, protocol.ProjectileState{
			ID: p.ID, Owner: p.Owner, Body: p.Body, Pos: p.Pos, Target: p.Target,
		})
	}
	return s
}

// DefCatalog returns the client-facing unit/structure definitions, in table
// order. Like TerrainData it is static: send it once at startup.
func (w *World) DefCatalog() []protocol.DefInfo { return defs.Catalog() }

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
		u64(uint64(p.Commander))
		u64(uint64(p.Lost))
		u64(uint64(p.Kills))
		for _, a := range []econ.Account{p.Metal, p.Energy} {
			f64(a.Stored)
			f64(a.Capacity)
			f64(a.Income)
			f64(a.Demand)
		}
	}
	vec := func(v mathx.Vec3) { f64(v.X); f64(v.Y); f64(v.Z) }
	str := func(s string) { u64(uint64(len(s))); h.Write([]byte(s)) }
	for _, u := range w.Units {
		u64(uint64(u.ID))
		str(string(u.Def.ID))
		u64(uint64(u.Owner)<<32 | uint64(u.Body)<<8 | uint64(u.Layer))
		vec(u.Pos)
		vec(u.Forward)
		f64(u.Health)
		f64(u.Built)
		u64(uint64(int64(u.Cell)))
		f64(u.Alt) // G4 air altitude
		u64(uint64(len(u.Orders)))
		for _, o := range u.Orders {
			u64(uint64(o.Kind)<<16 | uint64(o.Body))
			vec(o.Pos)
			u64(uint64(o.Target))
			str(string(o.Def))
			u64(uint64(o.Group))
		}
		u.move.hashInto(u64, f64, vec) // Lane A movement bookkeeping (movement.go)
		u64(uint64(len(u.Queue)))
		for _, d := range u.Queue {
			str(string(d))
		}
		str(string(u.build.def))
		f64(u.build.progress)
		if u.build.approached {
			a := u.build.approach
			u64(uint64(a.Kind)<<16 | uint64(a.Body))
			vec(a.Pos)
			str(string(a.Def))
			f64(u.build.from)
			u64(uint64(u.build.tries))
		}
		if u.build.worked { // T17 hold range
			a := u.build.working
			u64(uint64(a.Kind)<<16 | uint64(a.Body) | 1<<40)
			vec(a.Pos)
			str(string(a.Def))
		}
		vec(u.Rally)                 // T10 factory rally point
		u.combat.hashInto(u64, vec)  // Phase 2 weapon bookkeeping (combat.go)
		u.transit.hashInto(u64, vec) // Phase 3 transfer bookkeeping (transfer.go)
	}
	if w.gameOver {
		u64(1)
	} else {
		u64(0)
	}
	u64(uint64(w.winner))
	u64(w.gameOverTick)
	u64(uint64(w.nextProjID))
	u64(uint64(len(w.Projectiles)))
	for _, p := range w.Projectiles {
		u64(uint64(p.ID)<<32 | uint64(p.Owner)<<16 | uint64(p.Body))
		u64(uint64(p.Shooter)<<32 | uint64(p.Target))
		vec(p.Pos)
		vec(p.Aim)
		f64(p.Speed)
		f64(p.Damage)
		u64(uint64(p.Age))
	}
	return h.Sum64()
}
