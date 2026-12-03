# Orbitfall Architecture

Written from the code as of the end of Phase 0 (including the cell-lookup follow-up). CLAUDE.md has the rules; this
file describes what actually exists.

## Packages and dependencies

```
cmd/game ───────► internal/client ──► internal/protocol ──► internal/sim/mathx
    │                   │                    ▲                     ▲
    │                   └──► internal/geo ───┼─────────────────────┤
    │                              ▲         │                     │
    └──────────► internal/sim ─────┼─────────┘                     │
                     └──► internal/sim/planet ─────────────────────┘
cmd/simbench ──► internal/sim
```

| Package | Role | Imports |
|---|---|---|
| `internal/sim/mathx` | float64 `Vec3` math. Leaf package. | stdlib |
| `internal/protocol` | The contract: IDs, `Layer`, `Command`, `Snapshot`, `TerrainData`. Plain data only. | mathx |
| `internal/geo` | Spatial queries on icosphere cells, shared by sim and client: nearest cell, containing triangle, interpolation, ray–sphere and ray–terrain picking. | mathx |
| `internal/sim/planet` | Icosphere, seeded noise, sea level, metal spots; `CellAt`/`HeightAt`/`WaterAt` via geo. | mathx, geo |
| `internal/sim` | `World`, `Body`, `Step`, `Snapshot`, `Terrain`, `Hash`. | protocol, mathx, planet |
| `internal/sim/defs` | Placeholder for the unit/structure table (Phase 1). | — |
| `internal/client` | raylib window, orbit camera, planet mesh, frame loop. **Never imports sim.** | protocol, mathx, raylib |
| `cmd/game` | Builds a `sim.World`, extracts terrain, hands both to `client.App`. | sim, client, protocol |
| `cmd/simbench` | Runs the sim headless and prints stats and the state hash. | sim |

raylib (`github.com/gen2brain/raylib-go/raylib`) is imported only by
`internal/client`, and the client package itself is imported only by `cmd/game`.

## Data flow

```
          once at startup                          every tick (20 Hz)
sim.World ──Terrain(id)──► []protocol.TerrainData ──► client builds GPU meshes

client ──[]protocol.Command──► World.Step(cmds) ──► World.Snapshot() ──► client
                                                     (prev, curr kept for interpolation)
```

- `client.Sim` is a two-method interface (`Step`, `Snapshot`). `*sim.World`
  satisfies it today. A network proxy can satisfy it later without changing the client.
- `Snapshot()` and `Terrain()` return deep copies, so the client can never alias sim memory.
- Static terrain is sent once as `TerrainData` instead of in every snapshot.

## Simulation (`internal/sim`)

- **World:** config, tick counter, a seeded `math/rand/v2` PCG (`World.Rand()`, the only
  randomness allowed), `nextID` for monotonically increasing `EntityID`s, `Bodies []*Body`
  (sorted by ID), and `Players []Player`.
- **Body:** `ID`, `Pos`/`Vel` in system coordinates, `Radius`, and `Terrain *planet.Planet`.
  There is no global planet. Code looks bodies up with `World.Body(id)`.
- **Step(cmds):** applies commands in order (a no-op until units exist), integrates body
  velocities by `TickDT = 1/20 s`, then increments the tick.
- **Hash():** FNV-1a over the tick, nextID, serialized RNG state, bodies, terrain summary and
  players. Used by the determinism tests and printed by simbench, and usable later for desync detection.

## Planet (`internal/sim/planet`)

- **Icosphere:** level `n` has `10·4ⁿ+2` vertices. Every vertex is a **cell**: 12 pentagons,
  the rest hexagons. `Neighbors[i]` (sorted) is the adjacency graph that A* will use.
  Triangles wind counter-clockwise seen from outside (this is tested). Edge midpoints are deduplicated
  with a map that is only used for lookups, never iterated, so the output order is deterministic.
- **Heights:** two seeded Perlin fBm fields (low-frequency continents ×0.75, detail ×0.25),
  normalized to `Radius·(1 ± Relief)` with a default relief of 6%. Heights are absolute radii.
- **Sea level:** the `WaterFraction` percentile of the heights, so every seed has the requested
  share of water (tested to ±1%). `Water[i] = Heights[i] < SeaLevel`.
- **Metal spots:** a seeded shuffle of land cells, picked greedily with a minimum great-circle
  spacing that shrinks only if `n` spots don't fit.
- The default config is radius 500, level 5 (10,242 cells), 35% water, 24 metal spots. It generates in ~5 ms.

## Spatial queries (`internal/geo`)

`geo.Locator` is built from plain `(cells, neighbors, triangles)` slices, so the sim
(`planet.Planet.Locator()`) and the client (from `protocol.TerrainData`) run identical code
without the client importing the sim.

- `Nearest(dir)`: greedy walk on the neighbor graph from the best of the 12 icosahedron
  vertices. It is tested against brute force on random directions at levels 0–6, and ~130 ns cold at level 5.
  `NearestFrom(dir, hint)` starts from a hint (e.g. a unit's last cell) and takes ~6 ns for small moves.
  Any hint gives the same answer.
- `Triangle(dir)`: the triangle the ray from the center passes through, plus barycentric weights.
  `Interpolate(dir, values)` uses it for smooth per-cell fields such as terrain height.
- `RaySurface(origin, dir, center, surface)`: ray vs terrain. It marches the relief shell in 64 steps
  and then bisects to 1e-5 world units (~6 µs). The client passes `max(height, sea)` to pick what is
  drawn; the sim would pass ground heights.
- `planet.Planet` wraps these as `CellAt`, `CellAtFrom`, `HeightAt`, `HeightAtFrom` and `WaterAt`.
  Passability is per cell (`Water[cell]`), so point queries agree with the nav graph.

## Client (`internal/client`)

- **Loop (`App.Run`):** opens the window (MSAA, vsync, 60 FPS target) and sets clip planes
  to 1..20000, because raylib's default far plane is 1000. Each frame it adds the frame time
  to an accumulator, takes fixed `1/TickRate` steps (at most 5 per frame), and interpolates
  body positions with `alpha = acc/dt`.
- **Planet mesh:** one raylib `Mesh` per body with terrain. Water vertices are flattened to sea level
  and shaded by depth. Land is colored from a height ramp (beach, green, forest, brown, rock, snow).
  Lambert lighting from a fixed sun is baked into the vertex colors, so the default shader is
  enough. Vertex buffers are Go slices kept alive on `planetMesh`.
- **Metal spots:** gold cylinders along the surface normal.
- **Hover:** each frame, the mouse ray is picked against every body's visible surface with
  `geo.RaySurface`. A marker is drawn at the hit, and the overlay shows the cell, land/water/metal and the height
  relative to sea level. Lane C builds click/build placement on this.
- **cgo gotcha:** pass raylib a pointer to a standalone `rl.Mesh`, never `&someStruct.mesh`.
  cgo checks the whole allocation behind the pointer, and a struct that also holds other Go
  pointers panics with "Go pointer to unpinned Go pointer".
- **OrbitCamera:** yaw, pitch and distance around the focused body. Middle-drag or the arrow keys
  orbit and scroll zooms. **Letter keys are never camera controls**: they are reserved for
  structure/unit hotkeys. Orbit and zoom speed scale with altitude. Pitch is clamped to ±83°, so the
  camera never flips at the poles.
- **Debug flags on `cmd/game`:** `-seed`, `-yaw`, `-pitch`, and `-screenshot path`
  (renders 30 frames, saves a PNG and exits). The screenshot flag lets agents check visuals themselves.

## Determinism guarantees (tested)

- Same seed and same commands give the same `Hash()` after 1000 ticks; different seeds give different hashes.
- Same RNG state gives a `planet.Generate` result that `reflect.DeepEqual`s the first.
- `go test -race ./internal/sim/...` is clean.
- Protocol types round-trip through `encoding/gob`, which proves they are plain data.

## Known gaps / next steps

- No units yet: `Command`s are accepted and ignored, and `Snapshot.Units` is empty.
- Baked lighting means a fixed sun. Units will need a lit shader or will be drawn unlit.
