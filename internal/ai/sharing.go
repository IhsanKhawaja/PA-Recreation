package ai

import (
	"maps"
	"sync"
	"weak"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What the computer players know of a planet's ground is the same for all of them and never
// changes, so those who got the same terrain have one copy between them. With 32 players on a
// large planet it is the difference between 16 MB and half a gigabyte.
var (
	graphs   shared[walkGraph]
	locators shared[geo.Locator]
)

// shared is what was made from terrains, for as long as somebody uses it.
type shared[T any] struct {
	mu   sync.Mutex
	made map[sharedKey]weak.Pointer[T]
}

// sharedKey is which terrain: the data that it is made of, not what is in it.
type sharedKey struct {
	cells weak.Pointer[mathx.Vec3]
	water weak.Pointer[bool]
}

// of is what make makes of td, made now if nobody has it.
func (s *shared[T]) of(td *protocol.TerrainData, make func(*protocol.TerrainData) *T) *T {
	if len(td.Cells) == 0 || len(td.Water) == 0 {
		return make(td)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := sharedKey{weak.Make(&td.Cells[0]), weak.Make(&td.Water[0])}
	if v := s.made[k].Value(); v != nil {
		return v
	}
	maps.DeleteFunc(s.made, func(_ sharedKey, v weak.Pointer[T]) bool { return v.Value() == nil })
	if s.made == nil {
		s.made = map[sharedKey]weak.Pointer[T]{}
	}
	v := make(td)
	s.made[k] = weak.Make(v)
	return v
}

func locatorOf(td *protocol.TerrainData) *geo.Locator {
	return locators.of(td, func(td *protocol.TerrainData) *geo.Locator {
		return geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)
	})
}
