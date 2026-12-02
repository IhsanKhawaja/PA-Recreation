# Orbitfall Architecture

Written from the code as of the end of Phase 0. CLAUDE.md has the rules; this
file describes what actually exists.

## Packages and dependencies

```
cmd/game ───────► internal/client ──► internal/protocol ──► internal/sim/mathx
    │                                        ▲                     ▲
    └──────────► internal/sim ───────────────┘                     │
                     └──► internal/sim/planet ─────────────────────┘
cmd/simbench ──► internal/sim
```

| Package | Role | Imports |
|---|---|---|
| `internal/sim/mathx` | float64 `Vec3` math. Leaf package. | stdlib |
| `internal/protocol` | The contract: IDs, `Layer`, `Command`, `Snapshot`, `TerrainData`. Plain data only. | mathx |
| `internal/sim/planet` | Icosphere, seeded noise, sea level, metal spots. | mathx |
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
- **OrbitCamera:** yaw, pitch and distance around the focused body. Middle-drag, WASD or the arrow keys
  orbit and scroll zooms. Orbit and zoom speed scale with altitude. Pitch is clamped to ±83°, so the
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
- WASD orbit conflicts with the planned S/A hotkeys (see TASKS.md follow-ups).
- Baked lighting means a fixed sun. Units will need a lit shader or will be drawn unlit.
- `planet` has no "cell at direction" lookup yet. Lane A will need one for snapping
  and pathfinding (brute force works at 10k cells, but a spatial bucket would be better).
