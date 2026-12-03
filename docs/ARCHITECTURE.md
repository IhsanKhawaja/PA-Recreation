# Orbitfall Architecture

Written from the code as of the Phase 1 kickoff (#1: shared unit core). CLAUDE.md has the rules; this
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
| `internal/sim` | `World`, `Body`, `Unit`, orders, `Step` phases, movement, `Snapshot`, `Terrain`, `DefCatalog`, `Hash`. | protocol, mathx, planet, defs, nav |
| `internal/sim/nav` | Per-layer passability, connected components, A* over cells, path smoothing (exact line of sight). | protocol, mathx, geo, planet |
| `internal/sim/defs` | Data-driven unit/structure table: `Def`, `All`, `Get`, `Catalog`, `Validate`. Only the commander until Lane B (#5). | protocol |
| `internal/client` | raylib window, orbit camera, planet mesh, frame loop. **Never imports sim.** | protocol, mathx, raylib |
| `cmd/game` | Builds a `sim.World`, extracts terrain, hands both to `client.App`. | sim, client, protocol |
| `cmd/simbench` | Runs the sim headless and prints stats and the state hash. | sim |

raylib (`github.com/gen2brain/raylib-go/raylib`) is imported only by
`internal/client`, and the client package itself is imported only by `cmd/game`.

## Data flow

```
          once at startup                          every tick (20 Hz)
sim.World ──Terrain(id)──► []protocol.TerrainData ──► client builds GPU meshes
sim.World ──DefCatalog()─► []protocol.DefInfo     ──► client: names, chassis, radius, builds, hotkeys

client ──[]protocol.Command──► World.Step(cmds) ──► World.Snapshot() ──► client
                                                     (prev, curr kept for interpolation)
```

- `client.Sim` is a two-method interface (`Step`, `Snapshot`). `*sim.World`
  satisfies it today. A network proxy can satisfy it later without changing the client.
- `Snapshot()` and `Terrain()` return deep copies, so the client can never alias sim memory.
- Static data (terrain as `TerrainData`, definitions as `DefInfo`) is sent once rather than in
  every snapshot. The client never imports `sim/defs`.

## Simulation (`internal/sim`)

- **World:** config, tick counter, a seeded `math/rand/v2` PCG (`World.Rand()`, the only
  randomness allowed), `nextID` for monotonically increasing `EntityID`s, `Bodies []*Body`
  (sorted by ID), `Players []Player` (each with its `Commander` ID), and `Units []*Unit`
  (sorted by ID; IDs only grow, so appending keeps the order).
- **Body:** `ID`, `Pos`/`Vel` in system coordinates, `Radius`, `Terrain *planet.Planet`, and
  `Nav *nav.Mesh` (built from the terrain at load). There is no global planet. Code looks bodies up with `World.Body(id)`.
- **Unit** (`unit.go`): one type for mobile units and structures. Fields: `ID`, `Def *defs.Def`,
  `Owner`, `Body`, `Layer`, planet-local `Pos`/`Forward`, `Health`, `Built` (0..1), `Cell`
  (nearest cell, also the geo hint), `Orders []Order` (front = current), and a factory `Queue []DefID`.
  `SpawnUnit` snaps to the surface for the unit's layer through `surfaceRadius`: land = ground
  height, naval = sea level, air = max(ground, sea) + `AirAltitude`. `Unit(id)` is a binary search.
  **Lanes may add fields to `Unit`, `Order` or `Def`, never rename or remove them.**
- **Commands → orders** (`applyCommands`, shared): a command is ignored unless the player is alive
  and owns the unit. Move/AttackMove go to mobile units on the same body. Attack must target an
  enemy. Build must be in the unit's `Builds`; placement rules are checked by Lane B. Queue/Cancel
  apply to structures that build the def. `Append` queues the order, otherwise it replaces the list. Stop clears
  orders but not a factory queue.
- **Step(cmds):** fixed phases, each in its own file owned by one lane:
  `applyCommands` (unit.go) → `updateMovement` (movement.go, Lane A) → `updateEconomy`
  (economy.go, Lane B) → `updateConstruction` (build.go, Lane B) → integrate bodies → tick++.
- **Movement** (`movement.go`, Lane A): on the first tick of a Move/AttackMove order, land and
  naval units plan **one** A* path (`Body.Nav.FindPath`); air goes straight. If the target is
  unreachable, the path ends at the closest reachable cell. Units follow the waypoints by pure pursuit
  (aiming `Lookahead` ahead on the planned segment, so they stay on the line the planner proved
  passable). Heading turns at `TurnRate`, and speed scales with cos(heading error). Each step is an exact
  rotation on the sphere, and units are snapped to their layer's surface every tick. Land never enters a water
  cell and naval never a land cell. A blocked unit slides along the boundary (sliding counts as blocked).
  After 0.5 s blocked it replans from where it is (at most 3 times per order), and after 2 s it gives up.
  Bookkeeping is in the unexported `Unit.move`, which `Hash()` includes (`moveState.hashInto`).
- **Separation** (`avoidance.go`, Lane A, runs at the end of `updateMovement`): units on the same body
  and layer push apart by def `Radius` (air only meets air). The neighbor search is a uniform 3D grid
  with cell size = 2 × the largest radius. Each entry has a packed `uint64` key (body|layer|x|y|z) and
  entries are sorted by (key, ID), so a unit checks 9 key ranges (z-neighbors are contiguous) by binary
  search. No maps, and not all-pairs. All pushes are computed from the same positions, then applied, so the
  result is order-independent. Structures never move. Two mobile units split an overlap. Pushes are capped at
  the unit's speed per tick, never enter impassable terrain, and ignore overlaps under 2% (no jitter).
- **Crowds:** `Order.Group` is how many units got the order. A unit inside
  `Radius · 1.3 · √Group` of its final target stops when it touches a settled unit, or when it hasn't
  made progress for 0.5 s (stall). The same stall rule moves units on past a waypoint crowded by
  their own group. Measured: 50 tanks to one point settle in 88 ticks; 500 moving units take 0.40 ms/tick.
- **Start:** each player gets a commander on an inland land cell (all neighbors land, not a metal
  spot). Player 1's cell is chosen by the RNG. Later players take the candidate farthest from those already placed,
  which is about antipodal for 2 players.
- **Hash():** FNV-1a over the tick, nextID, serialized RNG state, bodies, terrain summary,
  players, and every unit (including its orders and queue). Used by the determinism tests and printed by simbench, and usable later for desync detection.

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
- **Units (placeholder, `units.go`):** `interpolateUnits` merge-joins `prev`/`curr` snapshot
  units by ID (new units don't lerp from the origin) and looks up `DefInfo` from the catalog.
  `drawUnits` draws team-colored spheres resting on the surface. `pickUnit` ray-tests them, and
  the overlay names the hovered unit. Lane C (#8) replaces `drawUnits` with instanced chassis.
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
- Same seed and same commands give the same hash with units, orders and spawns present.
- `go test -race ./internal/sim/...` is clean.
- Protocol types round-trip through `encoding/gob`, which proves they are plain data.

## Pathfinding (`internal/sim/nav`)

- `nav.Mesh` is built once per body from plain slices (cells, neighbors, water), ~0.1 ms at level 5.
  It holds per-layer passability (land = `!Water`, naval = `Water`) and BFS component labels, so
  `Reachable` is O(1) and unreachable orders never search.
- `FindPath(layer, from, to)`: A* with great-circle edge cost and heuristic. The open heap is ordered by
  (f, cell index), so ties always break the same way. Scratch buffers are generation-stamped and
  reused, so a Mesh is **not** safe for concurrent searches. An impassable start steps to the nearest
  passable cell first. An unreachable goal is replaced by the closest cell in the start's component.
- Smoothing: string-pulling with an **exact** line-of-sight test that walks the spherical Voronoi
  cells the arc crosses (conservative at corners). Segments are at most 90° long.
- Worst case at level 5 (a 176° land path): ~0.45 ms.

## Known gaps / next steps

- Construction is still a stub (Lane B #7), so real groups only exist in tests so far. The crowd
  constants are untested in play.
- Baked lighting means a fixed sun. Units will need a lit shader or will be drawn unlit.
