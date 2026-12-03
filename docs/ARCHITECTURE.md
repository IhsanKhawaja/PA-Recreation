# Orbitfall Architecture

Written from the code as of the end of Phase 1 plus the Phase 2 AI (main at PR #26, 2026-12-03).
CLAUDE.md has the rules; this file describes what actually exists. For where work stands and what's
next, see the handoff summary at the top of `docs/TASKS.md`.

## Packages and dependencies

```
cmd/game ──┬─► internal/client ──► internal/protocol ──► internal/sim/mathx
           │        └──► internal/geo
           ├─► internal/ai ──► protocol, geo, sim/defs (read-only table), mathx
           └─► internal/sim ──► protocol, mathx, geo (via planet)
                   ├─► internal/sim/planet ──► geo
                   ├─► internal/sim/nav    ──► planet, geo
                   ├─► internal/sim/defs   ──► protocol
                   └─► internal/sim/econ   ──► protocol
cmd/simbench ──► internal/sim, internal/sim/defs, internal/ai
```
The client never imports `internal/sim` (it sees only protocol data). Nothing under `internal/sim`
imports raylib, the client or the AI.

| Package | Role | Imports |
|---|---|---|
| `internal/sim/mathx` | float64 `Vec3` math. Leaf package. | stdlib |
| `internal/protocol` | The contract: IDs, `Layer`, `Command`, `Snapshot` (`UnitState` incl. `Queue`, `Orders`; `PlayerState` with metal/energy `Resource`), `TerrainData`, `DefInfo` catalog. Plain data only. | mathx |
| `internal/geo` | Spatial queries on icosphere cells, shared by sim and client: nearest cell, containing triangle, interpolation, ray–sphere and ray–terrain picking. | mathx |
| `internal/sim/planet` | Icosphere, seeded noise, sea level, metal spots; `CellAt`/`HeightAt`/`WaterAt` via geo. | mathx, geo |
| `internal/sim` | `World`, `Body`, `Unit`, orders, `Step` phases, movement + avoidance, economy, construction (`CanPlace`), `Snapshot`, `Terrain`, `DefCatalog`, `Hash`. | protocol, mathx, planet, defs, econ, nav |
| `internal/sim/nav` | Per-layer passability, connected components, A* over cells, path smoothing (exact line of sight). | protocol, mathx, geo, planet |
| `internal/sim/defs` | Data-driven unit/structure table: `Def`, `All`, `Get`, `Catalog`, `Validate`. 7 structures and 13 units, with a balance-intent comment block. | protocol |
| `internal/sim/econ` | Pure flow-economy math: `Account`, `Request`, `RequestFor`, `Step` (efficiency, throttling, storage). No World types. | protocol |
| `internal/client` | raylib window, orbit camera, planet mesh, frame loop. **Never imports sim.** | protocol, mathx, raylib |
| `internal/ai` | Computer opponent. Plays like a client: reads `Snapshot`, sends `Command`s; never touches sim state. `Driver` wraps a sim and adds AI commands to each `Step`. | protocol, geo, mathx, defs |
| `cmd/game` | Builds a `sim.World`, extracts terrain, hands both to `client.App` (through `ai.Driver`, so player 2 is the AI; `-ai=false` turns it off). | sim, client, ai, protocol |
| `cmd/simbench` | Runs the sim headless and prints stats and the state hash. `-scenario build` scripts an opening and prints the economy every 10 s. `-ai 1,2` lets AIs play. | sim, defs, ai |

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
  enemy. Build must be in the unit's `Builds` and pass `CanPlace` (the order stores the snapped site). Queue/Cancel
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
- **Economy** (`economy.go` + `econ`, Lane B): each tick, Income and Capacity are summed from finished
  units' `Production`/`Storage`. Players start with full storage. `econ.Step` runs per player in ID order
  over that player's `BuildJob`s (sorted by builder). Efficiency per resource is `min(1, (stored + income·dt) /
  (demand·dt))`, so storage drains before throttling. A build progresses at the minimum efficiency of the
  resources it requests and consumes both at that rate. Surplus above capacity is wasted.
- **Construction** (`build.go`, Lane B): `collectBuilds` (called from the economy phase, read-only) lists
  builders working on a placed structure within `BuildRange + radius`, plus finished factories with a queue.
  `updateConstruction` applies the granted progress (`Req.Progress × Factor × dt`; health rises with
  progress), then in unit-ID order: places a structure at `Built = 0` when its builder is in range, joins
  an unfinished structure of the same def at the same spot (group build orders), inserts an `OrderMove`
  in front of the build to walk into range (dropped once in range; the build order is dropped if the
  site turns out unreachable), and spawns factory output on the first passable cell for its layer
  around the factory. Placement (`CanPlace`): structure on the right surface (naval layer = water),
  extractors on a metal spot (snapped to its center), no overlap with other structures.
  Bookkeeping is in the unexported `Unit.build`, which is hashed.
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

## AI opponent (`internal/ai`)

- **Same interface as a human.** `Player.Think(snapshot) []Command`, called every `ThinkEvery` (20) ticks
  by `Driver`. `Driver` implements the client's `Sim` interface (`Step` + `Snapshot`), so `cmd/game`
  passes it to the client instead of the world. The client didn't change. Player commands pass through
  untouched; the AI's are appended. The AI reads the static `TerrainData` and the `sim/defs` table
  (read-only data). Unlike the client, it may import defs, because it needs stats the catalog doesn't
  carry (production, weapons).
- **Behavior:** idle builders (`UnitState.Orders == 0`) take the first entry of a priority list that has a
  valid site: nearby extractors (within 150 of the builder), an energy plant, a bot factory, energy when
  short, farther extractors (within 600 of the base), a vehicle factory, 2 turrets. Non-extractor sites
  are the nearest valid cells to the base with a 6-unit gap, never covering a metal spot. Sites are
  reserved for 60 s, so builders don't pick the same one. Factories queue one item at a time: a fabricator
  first, then alternating light/heavy combat units (a second fabricator after 4). Idle combat units
  attack-move at the enemy commander in waves of 6, growing by 2 up to 12.
- **Placement mirrors the sim.** `canPlace` re-implements `World.CanPlace` from snapshot data, and
  `TestPlacementMirrorsSim` checks they agree on every metal spot and every 7th cell for 4 defs.
- **Measured:** across 8 seeds, after 4 minutes: 5–8 extractors, a factory and 9–15 combat units.
  AI vs AI costs ~10 µs/tick averaged over 6000 ticks.

## Client (`internal/client`)

- **Loop (`App.Run`):** opens the window (MSAA, vsync, 60 FPS target) and sets clip planes
  to 1..20000, because raylib's default far plane is 1000. Each frame it adds the frame time
  to an accumulator, takes fixed `1/TickRate` steps (at most 5 per frame), and interpolates
  body positions with `alpha = acc/dt`.
- **Lighting (`shader.go`):** one lighting model for everything: a fixed sun (`sunDir`), Lambert
  diffuse plus an ambient floor. A plain vertex shader for `DrawMesh` (planets) and an instanced
  one for `DrawMeshInstanced` (units, structures, metal spots) feed the same fragment shader.
- **Planet mesh (`planetmesh.go`):** one raylib `Mesh` per body with terrain. Vertex colors are unlit
  albedo: water is flattened to sea level and shaded by depth, and land uses a height ramp (beach,
  green, forest, brown, rock, snow). Metal spots are instanced pads along the surface normal, drawn
  through the unit renderer. Vertex buffers are Go slices kept alive on `planetMesh`.
- **Hover:** each frame, the mouse ray is picked against every body's visible surface with
  `geo.RaySurface`. The overlay shows the cell, land/water/metal and height vs sea level, or the
  hovered unit.
- **Units (`units.go`, `chassis.go`, `unitdraw.go`, #8):** `interpolateUnits` merge-joins `prev`/`curr`
  snapshot units by ID (new units are drawn where they are). `chassis.go` is pure: the chassis
  shapes (bot = sphere, vehicle = box, air = cone, naval = flat box, structures = cylinder/block) and
  the instance transform, which rests on the ground, faces along `Forward`, and scales with
  `buildScale(Built)` (30% → 100% while under construction). `unitRenderer` makes one
  `DrawMeshInstanced` call per (chassis, team color, finished/ghost) bucket. Measured: 5000 units
  at the 59 FPS vsync cap.
- **Selection and commands (`selection.go`, `input.go`, #9):** pure logic with a fake projection
  for tests. Click picks the nearest own unit on screen; left-drag is a box select (shift adds).
  Right-click on terrain sends `CmdMove` (shift appends), and on an enemy unit sends `CmdAttack`.
  `localPlayer` is fixed at 1 (no lobby yet).
- **HUD (`hud.go` pure, `hudraw.go` draws, #10):**
  - Hotkeys go through a context stack (placing → build menu → factory → units), most specific first.
    Units: S stop, A attack-move, B build menu. Menu entries use each def's `Hotkey`.
  - Build menu (bottom-left) for selected builders. Factory panel (bottom-right) shows each def with
    its queued count from `UnitState.Queue`. Click queues 1 (shift 5); right-click cancels.
  - The placement ghost follows `placeEnv.place`, which mirrors the sim's placement rules for feedback
    (snaps extractors to a metal spot within reach, land/water, overlap, assist) and shows the reason
    when invalid. The sim stays authoritative.
  - Resource bar (top): stored/capacity, +income and −demand for metal and energy.
- **Stress test:** `-fakeunits N` appends client-only fake units of every chassis to each snapshot
  (IDs ≥ 2^30, never sent to the sim).
- **cgo gotcha:** pass raylib a pointer to a standalone `rl.Mesh`, never `&someStruct.mesh`.
  cgo checks the whole allocation behind the pointer, and a struct that also holds other Go
  pointers panics with "Go pointer to unpinned Go pointer".
- **OrbitCamera:** yaw, pitch and distance around the focused body. Middle-drag or the arrow keys
  orbit and scroll zooms. **Letter keys are never camera controls**: they are reserved for
  structure/unit hotkeys. Orbit and zoom speed scale with altitude. Pitch is clamped to ±83°, so the
  camera never flips at the poles.
- **Flags on `cmd/game`:** `-seed`; camera `-yaw`, `-pitch`, `-dist` (simbench prints the yaw/pitch that
  center each commander); `-screenshot path` with `-frames N` (renders N frames, saves a PNG and exits,
  so agents can check visuals themselves); `-demo-place DEF` and `-demo-target metal|water|land` (stage a
  placement ghost for a screenshot); `-fakeunits N`; `-ai` (default true: player 2 is the computer).

## Determinism guarantees (tested)

- Same seed and same commands give the same `Hash()` after 1000 ticks; different seeds give different hashes.
- Same RNG state gives a `planet.Generate` result that `reflect.DeepEqual`s the first.
- Same seed and same commands give the same hash with units, orders and spawns present.
- `go test -race ./internal/sim/...` is clean.
- Construction: the same scripted build/queue run gives the same hash, and `simbench -scenario build` prints the same hash on repeat runs.
- AI: two AIs playing each other give the same hash (`TestAIDeterminism`, and `simbench -ai 1,2` on repeat runs).
- **Same binary only.** A `-race` build gives a different hash than a normal build once units move:
  the compiler may fuse `x*y + z` into FMA differently (the Go spec allows it), and instrumentation
  changes codegen. Movement alone shows it, so it isn't construction-specific. This matters for
  replays and multiplayer across builds and architectures (see TASKS.md).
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

- The crowd constants (#3) now get real groups from the AI's attack waves (`simbench -ai 1,2`), but
  haven't been tuned in play.
- The snapshot carries factory queues (`UnitState.Queue`) but not the progress of the item in production.
- No combat yet: AI waves walk to the enemy commander and stop there. Weapons in `defs` are placeholders,
  and `Health` never drops. Commander death and game over aren't implemented.
- The sun is fixed (`sunDir` in `shader.go`). A moving sun would only need that uniform updated per frame.
