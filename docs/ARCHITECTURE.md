# Orbitfall Architecture

Written from the code as of the end of Phase 1 plus the Phase 2 AI (main after the lane handoffs,
PRs #27/#28, 2026-12-03). CLAUDE.md has the rules; this file describes what actually exists. For where
work stands and what's next, see the handoff summary at the top of `docs/TASKS.md`.

## Packages and dependencies

```
cmd/game ──┬─► internal/client ──► internal/protocol ──► internal/sim/mathx
           │        ├──► internal/geo
           │        ├──► internal/vision ──► mathx
           │        └──► internal/placement ──► protocol, geo, mathx
           ├─► internal/ai ──► protocol, geo, placement, sim/defs (read-only table), mathx
           └─► internal/sim ──► protocol, mathx, placement, vision, geo (via planet)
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
| `internal/sim/mathx` | float64 `Vec3` math and deterministic trig (`trig.go`), every product explicitly rounded (see Determinism). Leaf package. | stdlib |
| `internal/protocol` | The contract: IDs, `Layer`, `Command`, `Snapshot` (`UnitState` incl. `Queue`, `Orders`; `PlayerState` with metal/energy `Resource`), `TerrainData`, `DefInfo` catalog. Plain data only. | mathx |
| `internal/geo` | Spatial queries on icosphere cells, shared by sim and client: nearest cell, containing triangle, interpolation, ray–sphere and ray–terrain picking. | mathx |
| `internal/placement` | The structure placement rules, shared by sim (authoritative), client (ghost) and AI (site choice): `Check(Terrain, Def, owner, dir, structures) Result` returns ok, the snapped site, the assist target and a `Reason`. Pure functions over plain data; never imports sim, client or raylib. Its float math follows the Determinism rule (it is in `fmaDirs`). | protocol, geo, mathx |
| `internal/vision` | The fog-of-war rule (G7), shared by sim (authoritative grid) and client (its own mask): `Stamper.Cap(start, dir, r)` lists the cells within vision radius `r` (straight-line distance on the body's base radius, breadth-first from the unit's cell), and `Interval` (4) is the update cadence. In `fmaDirs`. | mathx |
| `internal/planetspec` | A designed planet (PD-1) and the other bodies of its system (`System`, PD-3): types, the numbers their terrain is made from, their ranges, orbits that keep apart, a stable hash, JSON on disk, and the premade systems. | protocol |
| `internal/sim/planet` | Icosphere (`NewIcosphere`, 4× per level) and geodesic sphere (`NewGeodesic`, 10·n²+2 cells; the default since T1: n = 45, 20252 cells), seeded noise, sea level, metal spots, plateaus/ravines/cliffs with ramps (T2, `cliffs.go`, `Params.Cliffs`; `Walkable` = land and not cliff); `CellAt`/`HeightAt`/`WaterAt` via geo. | mathx, geo |
| `internal/sim` | `World`, `Body`, `Unit`, orders, `Step` phases, movement + avoidance, economy, construction (`CanPlace`, via placement), `Snapshot`, `Terrain`, `DefCatalog`, `Hash`. | protocol, mathx, placement, planet, defs, econ, nav |
| `internal/sim/nav` | Per-layer passability (land = `Planet.Walkable`, naval = water; `NewLayers`), connected components, A* over cells, path smoothing (exact line of sight). | protocol, mathx, geo, planet |
| `internal/sim/defs` | Data-driven unit/structure table: `Def`, `All`, `Get`, `Catalog`, `Validate`. 8 structures and 15 units (incl. the orbital launcher and 2 orbital units), with a balance-intent comment block. | protocol |
| `internal/sim/econ` | Pure flow-economy math: `Account`, `Request`, `RequestFor`, `Step` (efficiency, throttling, storage). No World types. | protocol |
| `internal/client` | raylib window and frame loop, lit shaders, planet mesh, instanced unit chassis, selection and orders, build menu, placement ghost, factory panel, resource bar. **Never imports sim.** | protocol, mathx, geo, placement, raylib |
| `internal/ai` | Computer opponent. Plays like a client: reads `Snapshot`, sends `Command`s; never touches sim state. `Driver` wraps a sim and adds AI commands to each `Step`. | protocol, geo, mathx, placement, defs |
| `cmd/game` | Builds a `sim.World`, extracts terrain, hands both to `client.App` (through `ai.Driver`, so player 2 is the AI; `-ai=false` turns it off). | sim, client, ai, protocol |
| `cmd/simbench` | Runs the sim headless and prints stats and the state hash. `-scenario build` scripts an opening and prints the economy every 10 s. `-ai 1,2` lets AIs play. `-players 4` sets the player count (default 2), `-metal 3000` the starting metal. `-seeds 1-200` plays AI vs AI per seed (in parallel, output in seed order): one line per game, win counts, length stats and buckets, start quality, units built, and health checks (NaN/Inf, panics, units stuck 30 s on a move order with no weapon target; `-debugstuck` prints each). `-moon` (default on, like `cmd/game`) adds the second body, `-bodies 4` all of them (MP-1). | sim, defs, ai |
| `internal/netplay` | Matches over the network: messages, the host's lobby and clock, a player's end (see Multiplayer). Knows `net.Conn` and `protocol`, not the sim. | protocol |
| `internal/netmatch` | Plays a `netplay` match with the real sim and AI, and `Check`, which tells different versions of the game apart. | netplay, sim, ai, defs |
| `internal/lessons` | The matches the tutorial is played in: a `sim.World` with something already on it and a script for the opponent. | sim, defs, protocol |
| `internal/war` | The war for one player as plain data: its seven matches (`missions.go`), the upgrades, the levels, what is won so far and its file (`progress.go`). A match follows entirely from its `Plan`. | planetspec |
| `internal/galaxy` | The galactic war as plain data: the map of stars and who holds it (`galaxy.go`), a run and its rules (`war.go`), technologies and loadouts (`techs.go`), a battle (`battle.go`) and the file `galaxy.json` (`file.go`). | planetspec |
| `internal/warmatch` | Makes a match of the war: a `sim.World` with who can build what (`Config.Tech`), what stands there at the start, and a script for holding out, marked buildings and the silo's clock. `battle.go` makes the galactic war's battles. `cmd/warbench` plays both without a window. | war, galaxy, sim, ai, defs, protocol |
| `internal/meet` | The meeting point: join codes, introductions, and passing encrypted bytes on. Standard library only, with a small WebSocket of its own. | none |
| `internal/nostr` | Short messages through public Nostr relays, several at once, with its own Schnorr signatures. `nostrtest` is a pretend relay. | meet (its WebSocket) |
| `internal/connect` | A connection between two players' games, by join code (public relays, or a meeting point) or by address, always TLS 1.3. | nostr, meet, Pion (ice, sctp) |
| `cmd/meetpoint` | The meeting point as a server. `docs/MEETING-POINT.md` puts it online. | meet |
| `cmd/netbench` | A whole match between processes without a window, with the hashes to compare. `-lag`, `-slow`, `-leave`, `-horde`. | netplay, netmatch, sim, ai, horde |
| `cmd/appicon` | Draws the Mac app's icon in plain Go (`.icns` or PNG); `scripts/macapp.sh` runs it. | none |
| `cmd/simbench` | Runs the sim headless and prints stats and the state hash. `-scenario build` scripts an opening and prints the economy every 10 s. `-ai 1,2` lets AIs play. `-players 4` sets the player count (default 2), `-metal 3000` the starting metal. `-seeds 1-200` plays AI vs AI per seed (in parallel, output in seed order): one line per game, win counts, length stats and buckets, start quality, units built, and health checks (NaN/Inf, panics, units stuck 30 s on a move order with no weapon target; `-debugstuck` prints each). `-moon` (default on, like `cmd/game`) adds the second body. | sim, defs, ai |

raylib (`github.com/gen2brain/raylib-go/raylib`) is imported only by
`internal/client`, and the client package itself is imported only by `cmd/game`.

## Data flow

```
          once at startup                          every tick (20 Hz)
sim.World ──Terrain(id)──► []protocol.TerrainData ──► client builds GPU meshes
sim.World ──DefCatalog()─► []protocol.DefInfo     ──► client: names, chassis, radius, builds, hotkeys, stats

client ──[]protocol.Command──► World.Step(cmds) ──► World.Snapshot() ──► client
                                                     (prev, curr kept for interpolation)
```

- `client.Sim` is a two-method interface (`Step`, `Snapshot`). `*sim.World`
  satisfies it, and so does a match over the network, which adds `Ready` and `Send` (`OnlineSim`, see Multiplayer).
- `Snapshot()` and `Terrain()` return deep copies, so the client can never alias sim memory.
- Static data (terrain as `TerrainData`, definitions as `DefInfo`) is sent once rather than in
  every snapshot. The client takes every stat from `DefInfo`; only the 2D icon table names IDs from `sim/defs`.
- A body's atmosphere (AT1) is render-only static data on `TerrainData.Atmosphere` (zero = airless),
  set per body in the sim (`homeAtmosphere`: 0.40 ± 0.05 R by seed hash). The sim also derives each
  body's layer altitudes from it (`AirAltitude` = 0.9 × atmosphere height, `OrbitAltitude` = 2.5 ×, reserved)
  and sends them on `TerrainData`; the client's tilt went by them until it was measured in Titans. The client draws it last in the world pass
  (`client/atmospheredraw.go`): shell back faces, depth test on, no depth writes, additive.

## Simulation (`internal/sim`)

- **World:** config, tick counter, a seeded `math/rand/v2` PCG (`World.Rand()`, the only
  randomness allowed), `nextID` for monotonically increasing `EntityID`s, `Bodies []*Body`
  (sorted by ID), `Players []Player` (each with its `Commander` ID), and `Units []*Unit`
  (sorted by ID; IDs only grow, so appending keeps the order).
- **Body:** `ID`, `Pos`/`Vel` in system coordinates, `Radius`, `Terrain *planet.Planet`,
  `Nav *nav.Mesh` (built from the terrain at load), and an optional `Orbit`. There is no global planet. Code looks bodies up with `World.Body(id)`.
- **More bodies** (`bodies.go`, MP-1): `Config.Bodies` asks for up to `UsualBodies` (4) bodies, the home planet
  included. The others come from the `satellites` table: the moon (body 2), a small dry world 8 home radii out (0.35 ×
  home, 10 metal spots) and a large one 12 out (0.6 ×, 16 spots). Each has its own RNG stream, so adding one changes
  nothing before it, and all work as the moon does below. 0 leaves the count to `Config.Moon`. The setup screen
  makes new systems instead (below), so these are for `-bodies`, tests and matches saved before.
- **New systems** (`planetspec.Generate`): 1 to `MaxBodies` (16, as in Titans) bodies from a seed, a size and the number of players, as a designed system that nobody designed. Body 2 is always a
  moon of the first planet, the others are planets with or without moons, numbered by how near they are because the AI settles them in that order. The first planet has room and at least three
  metal clusters for each player: with more than eight its radius is 700 + 18 for each, up to 1,130 (`roomFor`). `maker.lay` spreads the orbits: the innermost planet 9,000 to 11,000 from the sun, the next ones in steps of about 4,500 or more that grow by 5% each, the last one at
  37,500 or so (Titans' designer allows 13,400 to 37,500), a first moon at 3.4 radii of its planet and the next ones 1.45 farther each. Only a full system moves closer in. Only whole steps and rounded numbers, so every computer makes the same one; a match still carries the whole system in its settings (`matchSettings.System`), so that a later
  generator doesn't change saved matches. `sim.New` makes the bodies side by side on several cores.
- **Designed planets** (`designed.go`, `internal/planetspec`, PD-1): `Config.Planet` is a `planetspec.Spec` (name, seed,
  radius 300 to 800, water 0 to 0.7, relief 0.02 to 0.12, 12 to 60 metal spots) that the home planet is generated from,
  with cells as large as the usual planet's. The terrain comes from the Spec's own seed, so a planet is the same in every
  match; the match seed still picks the starts. Moons, orbits and everything else stay as they are, and with a nil `Planet`
  nothing changes, hashes included. `World.CheckHome` says in plain words why a match wouldn't work (too little land, starts
  on separate islands or under 300 units apart, under 2 metal spots beside a start or 4 per player on the shared
  landmass). The answer is for one match seed and number of players, so it is asked again
  before every match; near 70% water it can differ between seeds. `Preview(cfg)` gives the same terrain and the same answer without making the world. `Spec.Hash` is part of the
  state hash. Specs are kept as versioned JSON (`Encode`, `Decode`, `Load`, `Save`); a file that is incomplete, out of
  range or from a newer version is refused. `-planet FILE` plays one, in `cmd/game` and `cmd/simbench`.
- **Designed moons** (PD-3): `Config.Moons`, up to nine `planetspec.Moon`, take the place of the usual satellites: own seed, size,
  water, relief and metal, and an orbit (distance and tilt). `System.Check` keeps the shells that ships fly on apart, so moons never cross.
  A moon takes longer the farther out it is, at the usual moon's pace. `PreviewMoon` makes one without the world.
- **Types of planets, landscapes and orbits** (PD-4). `Spec.Kind` is one of nine (`protocol.PlanetKind`): earth, ocean, lush, desert, ice,
  volcano, moon, metal and gas. `Spec.Typical` gives one the numbers that go with it. The kind reaches the terrain through `planet.Params.Kind`:
  a volcano's `Water` is lava, which nobody sails (`Planet.Sails`, `Naval` for nav's ships, `placement.Terrain.Lava`); land units and buildings keep off
  it as off water, and what hovers or flies doesn't care. A metal planet's noise is read at the middle of 70 unit squares (`deck`), so its plateaus and trenches have straight
  sides. A gas giant is a smooth ball, all of it `Water` that carries nothing: nothing lands, builds or walks there, satellites can circle it, and it can't be the first planet.
  `Spec.Knobs` bend the landscape (`planet.Shape`: roughness, scale, plateaus, ravines, craters, metal clusters) and its look (heat, rain, trees; `TerrainData.Look`,
  only for the client). Every knob at 0 is what planets were before, hashes included.
  `Spec.Around` says what a body circles: the sun, the first planet or any other body, moons of moons too; `Orbit.Parent` 0 is the sun, and `updateBodies` places
  parents first. The first planet can circle a gas giant. `System.Check` compares how far each body reaches with everything that circles it, so nothing collides at any tilt, and
  `Settle` moves bodies out of the way after an edit. Farther flights are faster (`cruise` in `transfer.go`: a flight of more than about 9,500 units takes the
  same time as one of 9,500), and go around the sun.
- **Things placed by hand** (PD-5). `Spec.Stamps` is a string of 8-byte `planetspec.Stamp`s (tool, style, where, size, level, turn), so a `Spec` stays a plain value that
  is compared, copied, hashed and sent like before; at most 500 on a body and 1,500 in a system, which with everything else stays under netplay's 32 KB. `planet/stamps.go` puts them on the finished landscape, so the sea level, the
  cliffs and the metal of the rest of the planet stay where they are: first the ground (hill, plateau, crater, flatten) in the order they were made, then the platforms. Water follows from the new heights. A cell becomes a cliff where the
  change made a step steeper than 0.7, and stops being one where it was levelled. A platform is flat at one radius above the highest ground under it; its rim and the cells beside its walls are cliffs, its ramps climb at 0.45, and one that overlaps
  another at the lowest level is flush with it. `Planet.Ground` keeps the heights without platforms. Metal spots are regrouped, and none stays on a ramp or a cliff. With as many `Landings` as players, `startCells` draws from those. Trees, rocks and cleared ground (`TerrainData.Growth`) are scenery for the client.
- **Second body / moon** (`bodies.go`, Phase 3, T7a): `Config.Moon` adds body 2 (`MoonID`). It has radius 0.5 × home,
  half the home geodesic frequency (T1: 23 vs 45, 5292 cells; the same cell size), 20% water, 10 metal spots and its own nav mesh. Its
  terrain and orbit phase come from a **separate PCG seeded from `Config.Seed`**, so the home planet, spawns
  and all later world RNG draws are identical with or without it (`simbench -seeds` output is byte-identical
  either way). `Orbit{Parent, Radius, PeriodTicks, Phase, Inclination}`: radius 4 × home (2000), period 7200
  ticks (6 min), orbit plane = XZ tilted 0.3 rad about X. `Orbit.At(tick)` gives position and velocity
  relative to the parent from `tick mod period`, so nothing accumulates (no drift, exactly periodic).
  `updateBodies` runs after `tick++` (parents first, since they have lower IDs); bodies without an orbit
  integrate `Vel`. `DefaultConfig` has the moon **off** (tests keep one-body worlds), and `cmd/game` and `simbench` turn it on
  (`-moon`). Players start on body 1, or on another that is marked for it (`startplanets.go`, below). Everything per-unit already keys on `Unit.Body`: movement and
  nav (`w.Body(u.Body)`), separation and combat grid keys (body in the top bits), `validTarget` (same body),
  projectiles (a target on another body is dropped), `CmdMove`/`CmdBuild` (must name the unit's body) and
  placement overlap (same body only). So units on different bodies never interact (`TestUnitsOnDifferentBodiesNeverInteract`).
  Moving units between bodies is T7b.
- **Starts on several planets** (`startplanets.go`, `landing.go`): `planetspec.Spec.Start` marks a body as a place to start; the first
  one always is. `placesFor` gives every player a place on body 1 and one on each marked body that has room (`Spec.Room`, from its land,
  and what `startsOn` finds good ground for), those with the fewest places first. `fillStarts` adds metal to a marked body from its own
  RNG, so body 1 and its starts are the same with or without marks. In the landing phase each player has a `LandingZone` per place, at
  most one of them `Chosen`; who chooses none lands on body 1. With several places the phase lasts `LandingTimeMany`. Without the
  phase `Config.StartOn` says who starts where. `World.StartBodies` goes with `StartPositions`, and `ai.Player.Landed` takes both.
- **Sun and home orbit** (`bodies.go`, S1): the sun is at the system origin and is not a `Body`. `Config.Sun`
  gives body 1 an `Orbit` with `Parent` 0 (= the origin): radius 24 × home radius, 36000 ticks (30 min), phase
  -2.34 rad, in the XZ plane. The moon's orbit is relative to body 1, so it follows. Off in `DefaultConfig`,
  on in `cmd/game` and `simbench` (`-sun`). Units are planet-local, so only body `Pos`/`Vel` (hashed) change.
  A unit in transit keeps its launch system's sun-orbit velocity (`transitState.drift`, the root ancestor's
  `Vel` at launch, hashed), so the moving home system doesn't leave it behind.
- **Unit** (`unit.go`): one type for mobile units and structures. Fields: `ID`, `Def *defs.Def`,
  `Owner`, `Body`, `Layer`, planet-local `Pos`/`Forward`, `Health`, `Built` (0..1), `Cell`
  (nearest cell, also the geo hint), `Orders []Order` (front = current), and a factory `Queue []DefID`.
  `SpawnUnit` snaps to the surface for the unit's layer through `surfaceRadius`: land = ground
  height, naval = sea level, air = max(ground, sea) + `Unit.Alt`, orbital = `OrbitRadius(body)`
  (`OrbitRadiusFactor` 1.3 × body radius, constant). `Unit(id)` is a binary search.
  Attack passes (`Def.Passes`, `flyPass` in `air.go`): a bomber with a target in range flies over it at full
  speed, on until 0.6 of its weapon's range away, then turns (180 degrees a second) and comes back. Other
  aircraft hold still to shoot.
  Air altitude (G4, `air.go`): each air def has a `CruiseAltitude` (70 today). `Unit.Alt` moves
  toward it by at most `ClimbRate` (30/s) per tick in `updateAltitude` (before movement), so units
  built by the air factory take off from near the ground instead of appearing at altitude.
  Weapon range and sight measure air units from the ground point under them (`rangePos`; the
  combat grid is keyed the same way), so altitude never changes who can hit whom.
  **Lanes may add fields to `Unit`, `Order` or `Def`, never rename or remove them.**
- **Commands → orders** (`applyCommands`, shared): a command is ignored unless the player is alive
  and owns the unit. Move/AttackMove go to mobile units on the same body. Attack must target an
  enemy. Build must be in the unit's `Builds` and pass `placement()` (the order stores the snapped site, and `Command.Facing` laid along the ground there, `placement.Facing`). Where only an enemy
  structure is in the way that the player has never seen, the order stands: refusing it would give the enemy away. The builder drops it
  as soon as its side sees the structure, and the client says why (`siteTaken` in `alerts.go`); before the click `spotDoubt` says when a metal
  spot is out of sight or has a radar contact on it. Queue/Cancel
  apply to structures that build the def. `Append` queues the order, otherwise it replaces the list. `CmdHold` clears the orders and sets
  `Unit.hold` until the next one: such a unit fights only what is in its reach, never goes after it and isn't called to help. Stop clears
  orders but not a factory queue. `CmdQueueUnit` always appends to the back of the factory queue and ignores
  `Append` (the usual RTS behavior; decided in T10, so `Append=false` does *not* replace the queue). `CmdAssist`
  (T10) goes to mobile builders and targets an own structure on the same body: unfinished → an `OrderBuild` with
  `Target` already set (it joins that build), finished factory → an `OrderAssist`. `CmdSetRally` (T10) goes to
  structures that build units (finished or not) and sets `Unit.Rally`; zero `Pos` clears it. `CmdRepeat` goes to the same: with
  it on, what a factory finishes goes to the back of its queue again (PA's continuous build). `CmdQueueFirst` puts units behind the
  one in production (`Unit.once`, `onceIn`); they don't go round.
  `CmdFollow` (P1) gives a mobile unit an `OrderFollow` on another own unit on the same body (follow.go).
  `CmdDeleteStructures` (P1) sets an own structure's health to 0 with no killer; `applyCommands` then runs
  `removeDead` at once, so a deleted construction site can't grow back this tick. No refund; it counts in `Lost`.
- **Follow (follow.go, P1, slots in G5):** `updateFollow` runs between combat and movement. Each target's
  current followers, sorted by unit ID, get one slot each (`followSlot`): rings behind the target (opposite its
  `Forward`), the first `FollowGap` from its edge, slots `2r + FollowSpacing` apart, at most `FollowArc` to
  each side, so followers never stand in front of a moving leader. A follower holds within `FollowResume` of its
  slot; further away it inserts a chase `OrderMove` (with `Target` set) in front of the `OrderFollow`. On the
  last leg the chase is re-aimed straight at the moving slot; further out it re-plans after `FollowRepath`. If
  the leader stands between a follower and its slot (it turned around), the follower heads for a point beside
  the leader first (`aroundLeader`). Separation (avoidance.go) makes a follower give way to its leader: the
  leader gets no push from its followers and the follower slides around it like a structure. The follow ends
  (follower stops where it is) when the target dies or leaves the body. `OrderFollow.Pos` remembers the point the
  chase last aimed at, so an unreachable slot costs no path search per tick. Client: right-clicking an own
  mobile unit sends `CmdFollow`, after the enemy-attack and builder-assist cases (rightclick.go).
- **Patrol (patrol.go, G14):** `CmdPatrol` (Pos, Radius) gives a mobile unit an `OrderPatrol`, or makes a
  factory's rally point a patrol (`Unit.RallyRadius`; new units get the patrol order). The patrol never completes:
  whenever it is the current order, every `PatrolPickInterval` ticks, `updatePatrol` inserts an `OrderAttackMove`
  leg (marked by `Radius > 0`, left out of `OrderQueue`) to a waypoint inside the circle, so engagement is plain
  attack-move. Waypoint k is `splitmix64(seed, unit ID, k)` (`Order.Leg` counts them), uniform over the circle's
  area, skipping up to 6 points the layer can't stand on or reach (nav component); no world-RNG draws.
  Client: the order buttons (commandpanel.go) or their keys arm an order mode; patrol is a
  press-and-drag circle painted with the surface decal ring.
- **Landing phase (landing.go, G12):** with `Config.Landing` (setup screen, not in simbench or the demos) `Step` runs
  only `stepLanding`, in three stages (`protocol.LandingStage`): the choice, until every player has sent `CmdLand` or `LandingTime` is
  over; `CountdownTicks` (5 s), when nothing can be changed any more; and `DropTicks` (4 s), while the pods fall. The match begins as
  they touch down. The stage is in `Hash`. Zones come from the seed: the metal
  cluster beside the player's start, with the cells one can land on (`LandingZone.Cells`, shared by snapshots). The
  commanders exist from `New` on, on the starts `spawn.go` picked, but are in no snapshot; `land` moves them and
  `StartPositions`. AIs take the spot they are offered (`ai.Driver`). A viewer is told of its own zones and its allies'; whoever watches, of all.
  Who hasn't chosen in time lands on the planet of an ally who has, if there is a zone (`lateZone`). `Snapshot.Landing` is all the client needs
  (client/landing.go); `FocusOwnCommander` centers on the zone first and on the commander once it is down.
  **The drop** (client/drop.go) is only drawn: `noteDrop` keeps a `fall` for each pod the viewer may see, the camera glides to its own,
  looks up after it (`podGaze`) and comes back down with it. The pod is `lookgen` parts like the rockets', its petals fly off as falling
  pieces of `stage`, and nothing of it is left to draw once the match has begun.
- **Formation lines (client/formation.go, G15):** a right-drag in the planet view collects points under the cursor
  (`formationDrag`). `formationSpots` cuts the line into short pieces, leaves out those the layer can't stand on (sea,
  cliffs) and spreads the units evenly over the rest; rows that don't fit stand behind, toward where the army comes
  from. `formationAssign` decides who goes where: units in line order, then swaps while the sum of squared ways gets
  shorter. The result is one ordinary `CmdMove` or `CmdAttackMove` per unit, so the sim knows nothing about lines.
- **Turned buildings and build lines (client/buildline.go):** pressing the left button with a structure picked starts a
  `buildDrag`, which fixes the spot. `placeEnv.buildLine` gives the sites each frame: one turned toward the cursor, or from
  `lineStep` on a line of them along the great circle to it, each judged by `placement.Check` like a single one. Releasing sends one
  `CmdBuild` with a `Facing` per good site, the later ones with `Append`; the sim knows nothing about lines. `lineStep` leaves room between factories
  for what comes out at their front (`spawnFromFactory`). Structures are circles to movement and placement, so a
  facing changes neither. `Order.Facing` is hashed only where it is set, and the network format carries it (`netplay.Version` 3).
- **Follow assist (G6, follow.go):** a finished builder whose leader put build progress into something last tick
  (`leader.building`, mirrored in the hashed `combat.buildFace`) helps build it too (`followAssist`), if the
  target is an own structure on its body whose def is in the follower's `Builds`: an unfinished structure, or a
  finished factory with a queue item in production (the leader was on `OrderAssist`). Nothing is stored and the
  `OrderFollow` stays as given. `followTick` holds the follower while it is within build range (hold range once
  standing), or chases toward `assistPoint` (just inside build range, on its slot's side of the site).
  `collectBuilds` adds the follower's job via `followBuild` while it is within hold range, so the economy throttles
  it like any builder and `markBuilding` sets its `building` (V4 beam, B1 facing). When the leader stops building,
  the follower returns to its slot. Chains work: a follower of a follower helps one tick later.
- **Snapshot extras (P1):** `UnitState.OrderQueue` lists each unit's orders, sharing one backing array per
  snapshot. Approach and chase moves the sim inserted are left out; build orders carry the ground position and
  the facing the structure will get. `PlayerState.*.Efficiency` is the factor `econ.Step` granted this tick.
  `UnitState.Building` is what the unit put progress into this tick: the site for builders, the factory for
  assisting builders and for factories producing. It is set in `updateConstruction` via `markBuilding`, and
  progress of 0 doesn't count. Neither value is part of `Hash` (both are derived per tick).
  `SnapshotFor(viewer)`, `Snapshot.Viewer`, `Snapshot.Ghosts` and `defs.Def.Vision()` / `DefInfo.VisionRadius`
  are the fog-of-war contract (G7 and G8 below).
- **Fog of war (G7, `visibility.go`):** `World.vis` holds, per body with terrain and per player, one
  `uint64` per terrain cell: 1 + the tick of the last update in which the cell was in that team's vision
  (0 = never). Visible now = `seen[c] == visTick+1`.
- **Ghosts (G8, `ghosts.go`):** `World.ghosts` holds, per player, every enemy structure that team has seen
  (a `protocol.GhostState` as of the last update that saw it, plus its cell), sorted by ID. `updateGhosts`
  runs at the end of every `updateVision`: visible enemy structures are upserted (LastSeen = visTick), then
  entries whose cell is visible but which were not refreshed are dropped (the structure is gone). Entries
  with LastSeen != visTick are the ghosts `SnapshotFor` sends; viewer 0 gets none. Hashed (`hashGhosts`).
  Whoever destroys a structure out of sight (a nuke, a siege gun) knows that it is gone: `removeDead` calls `forgetGhost` for the killer's team.
  The client draws them in `internal/client/ghosts.go` (holoBatch per owner, faded team color, hover info,
  right-click = attack-move to the spot); the AI's `waveTarget` falls back to the nearest ghost.
  `updateVision` runs at tick 0 (`New`) and after every `Step` that leaves `Tick` a multiple of
  `vision.Interval` (4): every unit and structure on a body (finished or not, any layer; air and orbital see
  from the ground point under them) marks `vision.Stamper.Cap(u.Cell, u.Pos.Norm(), u.Def.Vision())`.
  Units in transit (Body 0) see nothing and are seen by everybody (`unitVisibleTo`). The grids and `visTick` are in
  `Hash` (the AI reads them through its snapshot). `BenchmarkVisionUpdate`: ~0.40 ms per update with 500
  units. `Snapshot()` is the unfiltered view (`snapshot(0)`); `SnapshotFor(p)` leaves out enemy units in
  fogged cells and enemy projectiles over fogged cells, fills `OrderQueue`, `Orders`, `Queue`,
  `QueueProgress` and `Rally` only for p's own units (`Making` and `Made`, what is on a factory's pad, for every visible one), shows an own order aimed at a hidden enemy, or at a
  target that is gone (it may have died in the fog; the chase and `updateEngage` keep `o.Pos` on the live
  target regardless of vision), at the ordering unit's position, keeps `Building` (visible enemies) and `WeaponTarget`
  (A1; enemies and own units) only if the target is visible, else 0, and zeroes other players' `Metal`/`Energy` (ID, `Alive`, `Kills` stay).
  `ai.Driver.SnapshotFor` fails closed: it panics if the wrapped sim can't filter (`CanFilter`).
  `StartPositions()` returns each player's start (known map info for the AI). Combat does not consult
  vision (see the TASKS follow-up).
- **Radar** (`radar.go`, R5): `SnapshotFor(p)` fills `Blips`, the enemies on a body within `RadarRadius` of a
  finished radar of p's (over the ground, like vision, but not scaled by `VisionScale`) that p does not see.
  A blip is a body and a position: no ID, type or owner. Only a radar in orbit (`Def.RadarOrbit`) finds satellites, and structures p remembers as
  ghosts have none. `Def.EnergyUse` joins the builds in the economy's demand (`Player.upkeep`); below
  `RadarSupply` (0.9) energy efficiency all of p's radars are off. `Def.RadarSeen` is the share of a radar's range at which it finds that
  unit (`radarFinds`; the Drone Burner's 0.2), for blips and for guns that aim by radar; sight and jammers don't ask for it. A jammer (`Def.JamRadius`, `World.jammed`) takes what its owner has
  around it off everybody else's radar, on the same terms. The client draws blips as red diamonds
  (`client/blips.go`) and a green outline around what the selected radars cover. Combat still doesn't consult
  vision, so artillery fires at whatever is in range, seen or not.
- **Advanced tier** (T2): plain table entries with `Def.Advanced`. `Def.Upgrades` lets a structure be placed on the
  owner's own finished one of that def (`placement.Check`); `dropUpgraded` (build.go) takes the old one away the
  tick the new one is finished. A weapon that outranges its unit's vision aims
  by itself only at what is `spotted` (radar.go). The AI climbs the tier in `ai/advance.go`, with every
  builder's help once it is `rich`.
- **Titans**: a structure def with `Def.Becomes` (the frame, on an advanced fabricator's menu) is built like any
  other; `World.become` turns the finished one into the unit, keeping its ID. Model, icon and tooltip show the titan.
  `Weapon.Stomp` goes off under its own unit and only splashes: a shot straight down that can hit nothing on its way.
  With `SelfDestruct` the unit dies of it, without a wreck (the Firecracker); `goesOff` holds it back on a plain
  move and when others have just gone off for the same target. A radar the income couldn't run at all is off and
  costs nothing (`powers`).
- **Wreckage** (`wreck.go`, R6): `removeDead` turns what dies into a `Wreck` with the unit's ID and half its metal
  (less overkill; unfinished: its share; none for deleted structures or orbit). Wrecks block nothing and stay
  until reclaimed; past `MaxWrecks` (4,000) the smallest go. `CmdReclaim` names one, or a circle (nearest first);
  `updateReclaim` walks the builder there with an `Approach` move and lists the jobs, `runEconomy` charges their
  energy and takes the metal, which is income of the next tick (`Player.reclaimed`). A builder takes no more than
  the metal storage has room for (`Player.reclaimRoom`), and waits while there is none. Each team knows a wreck as it last saw it (`Wreck.seen`, updated with the vision grids).
  `Snapshot.Wrecks` is one list per viewer, made anew when something changes and **shared between snapshots**, so
  thousands of wrecks cost nothing while nothing happens. The client draws them as their unit's model, burnt black and
  fallen (`client/wrecks.go`), and presses those that a unit stands on into the ground (`client/wreckpress.go`), so that the living stand out
  from the dead. That is only a picture: the sim's wreck stays as it is. The AI's idle builders salvage near them (`ai/salvage.go`).
- **Anti-air** (`homing.go`): a shot of a weapon with `Homing` at an aircraft steers (`Projectile.Dir`, hashed): each tick `guide` turns it
  toward where it will meet its target, by at most that rate, and moves it straight on. It leaves the great circle of the other
  shots. One with a `Fuse` goes off where it passes its target closest (`fused`), and only its splash counts then. `simbench -antiair`
  measures how much of each weapon's fire arrives and what raids of bombers lose; `-demo-stage airraid` shows it.
- **Thrown units and mines** (`throw.go`): a projectile with a `Cargo` hits nothing and becomes a unit where it lands (`landThrown`,
  after `updateProjectiles`). The unit cannon (`Def.Holds`) keeps finished units in `Unit.stock`, turns its barrel (`Unit.barrel`, `UnitState.Aim`) to its rally point and throws them there from its muzzle;
  for another body the shot flies the IPBM's three legs (`across.go`). A mine (`Def.Hidden`) is no obstacle, on nobody's radar, and
  visible only within a `Def.MineVision`.
- **Power** (`CmdPower`): `Unit.off` keeps a builder or factory out of `collectBuilds`, and a radar, jammer or teleporter dark and off
  the energy bill (`Def.HasSwitch`). **Area attack** (`sweep.go`): `CmdAttack` without a Target puts one attack order after the other
  in front of an `OrderSweep`, for what the team sees or its radar finds in the circle.
- **Fire orders and pace** (`firemode.go`): `CmdFire` sets `Unit.fire`; `mayFire` is asked wherever a unit picks a target or goes
  for somebody by itself. An explicit attack order passes it. Units inherit their factory's. `Command.Pace` caps an `OrderMove`'s speed; the
  client works it out for each gesture (`keepPace` in client/firemode.go), so the AI and formation lines need nothing new.
- **Repair** (`repair.go`): `CmdRepair` names one own unit or building, or a circle (nearest first). `updateRepair` walks
  the builder there with an `Approach` move and sets `Unit.mending`; `collectBuilds` turns that into a `BuildJob` with
  `Repair` set, so healing is paid for and throttled like building (`Def.RepairCost`). A builder that follows a unit heals
  it, or what that one heals (`repairBuild`). A builder on patrol takes on what is within 1.5 build ranges of it
  (`patrolWork`): the damaged first, then construction sites, then wrecks. The AI heals its commander, and its buildings when it has
  nothing to build (`ai/mend.go`).
- **Step(cmds):** fixed phases, each in its own file owned by one lane:
  `applyCommands` (unit.go) → `updateCombat` (combat.go) → `updateFollow` (follow.go) → `updatePatrol` (patrol.go, G14) → `updateReclaim` (wreck.go, R6) → `updateRepair` (repair.go) → `updateAltitude` (air.go, G4) → `updateMovement` (movement.go, Lane A) →
  `updateEconomy` (economy.go, Lane B) → `updateConstruction` (build.go, Lane B) →
  `updateProjectiles` (projectile.go, C1) → `updateBlasts` (special.go, R3) → `removeDead` (combat.go) → `updateGameOver` (gameover.go) → `noteHistory` (history.go) → `updateShotRates` (special.go, R4) → tick++ → `updateBodies` (bodies.go) → `maybeUpdateVision` (visibility.go, G7).
- **Movement** (`movement.go`, Lane A): on the first tick of a Move/AttackMove order, land and
  naval units plan **one** A* path (`Body.Nav.Plan`, see Streets below); air goes straight. If the target is
  unreachable, the path ends at the closest reachable cell. Units follow the waypoints by pure pursuit
  (aiming `Lookahead` ahead on the planned segment, so they stay on the line the planner proved
  passable). Heading turns at the def's `TurnRate` (rad/s), and speed scales with cos(heading error). A final target counts as reached within the def's `ArriveDist`. Both are per-def fields in `sim/defs` (every unit has 2π and 0.5 for now); `DefaultTurnRate`/`DefaultArriveDist` only cover test defs that leave them zero. Each step is an exact
  rotation on the sphere, and units are snapped to their layer's surface every tick. Land never enters a water
  cell and naval never a land cell; land units also never enter a cliff cell (T2: `passableStep` asks `Body.Nav.Passable`). A blocked unit slides along the boundary (sliding counts as blocked).
  After 0.5 s blocked it replans from where it is (at most 3 times per order), and after 2 s it gives up.
  Bookkeeping is in the unexported `Unit.move`, which `Hash()` includes (`moveState.hashInto`).
- **Streets** (`nav/streets.go`): cells are about 12 world units wide, and so are the gaps in a base, so near buildings every triangle between three cells is split into smaller
  ones with corners about 2.5 apart (the lattice). Each corner knows the room to the next building (`Room` = 34 at most). A* goes over cells in the open and over the lattice near
  buildings, in one search. A step costs its length times `toll(room, size)`: 1 with enough room for the unit, more the more it would have to squeeze, 30 inside a building or where
  there is less than 1 to each side (a row of walls), which is a cost and not a wall, so someone walled in still gets a way. `roomFor` is the size: the unit's radius, and up to 18
  for a crowd, so an army takes a wide street rather than a short one. String-pulling only cuts a corner if that passes no building more closely than the unit needs or its way goes anyway.
  `World.updateStreets` hands over the structures when their set changes; only the cells near the new and the gone ones are worked out again (0.07 ms), and units whose path a
  new one stands on plan again. Slots of the lattice are reused, so ties are broken by `rank`, which doesn't depend on them: the ways follow from the buildings, not from their history.
- **One search for an army** (`nav.Mesh.Plan`): it runs from the goal outward until it has reached every unit that goes there, as Titans' flow fields do, and each unit reads its own way out of it
  (`Plan.Way`, `Plan.Lane`). `findPaths` makes one plan per goal and size of unit, before anybody moves.
- **Turning off early:** within 60 of a waypoint a unit looks every 8 ticks whether it can go straight to the one after it (`cuts`), so a crowd doesn't press for one point. One that pressed
  into structures for 0.5 s on its path plans again. Sent onto a building, or right beside one, it stops next to it (`goalOf`).
- **Armies on the move** (`march.go`, `nav/lanes.go`): the units one command, or a run of commands of one gesture (a formation line),
  sends off are an army (`Order.March`). `muster` ranks them left to right by where they stand (`Order.Side`), and `Plan.Lane` moves each one's
  waypoints out from the corners by up to `Order.Lanes` cells (at most 5), as far as the ground is open and the waypoint still sees its neighbors, so an army
  takes a corner or a ramp side by side. On an attack-move with a `Pace` (`Command.Pace`; the client sends the slowest unit's speed, unless Control is held) `updateMarch`
  sorts each army by the way left every tick. Who is more than `marchSpread` × the radius of the army's packed disc ahead of its 80% mark slows down
  and stops (`Unit.ahead`), out of narrow places first (`tight`), for 60 s + 0.5 s per unit at most. Nobody waits while one of the army fights. The AI
  sends no pace: its waves gather at stops of their own (`ai/march.go`).
- **Where new units wait** (`rally.go`): a new unit's order goes to a free spot of its own: around the rally point in a sunflower pattern, or, without one, in rows in front of
  the factory with a way out in the middle. Places count as taken by who stands there or is on a move there, as far as the owner can see.
- **Approaches** (`Order.Within`, `nav.Goal.Reach`): a builder's, healer's or special weapon's way to its work ends at the cell in reach that is the shortest walk away, not at
  the thing itself, so nobody walks round a ledge to what is right above it.
- **Separation** (`avoidance.go`, Lane A, runs at the end of `updateMovement`): units on the same body
  and layer push apart by def `Radius` (air only meets air). The neighbor search is a uniform 3D grid
  with cell size = 2 × the largest radius. Each entry has a packed `uint64` key (body|layer|x|y|z) and
  entries are sorted by (key, ID), so a unit checks 9 key ranges (z-neighbors are contiguous) by binary
  search. No maps, and not all-pairs. All pushes are computed from the same positions, then applied, so the
  result is order-independent. Structures never move. Two mobile units split an overlap by weight (radius squared), so a titan wades through bots, and two that meet head-on each step to their right (`PassStiffness`), so two crowds pass each other in lanes. Pushes are capped at
  the unit's speed per tick, never enter impassable terrain, and ignore overlaps under 2% (no jitter).
  **Sliding (Phase 2 playtest):** a moving unit pressing into a structure, or into a settled unit while it
  isn't near its goal (final leg and within 2 × its crowded-arrival radius), also gets a sideways push
  (`slideDir`, `SlideStiffness` × overlap) along the side its heading leans to (left when head-on).
  Without it, steering into an obstacle and being pushed straight back cancelled out and the unit stood
  there forever: commanders walking into their own factory, waves trapped between the commander, an
  extractor and a factory. Before: 1962 stuck units over 200 AI-vs-AI games (185 games affected); after: 0.
- **Solid structures (T18):** for land and naval units, structures on the same body and layer are solid
  from the moment they're placed (`Built = 0` sites too, so nobody is walled inside a half-built
  factory). Air and orbital ignore them. The rule: **a unit's center never moves deeper inside a
  structure's solid core than it already is.** The core is the center distance `solidDist` = structure
  radius + (1 − `SolidOverlap`) × unit radius. `SolidOverlap` is 1, so the core is the structure's own
  footprint: a unit may overlap a structure by up to its radius (soft; separation pushes it out as
  before), but its center can't cross the footprint. Depth is measured by center angle, so a tangent
  step never counts as deeper. A unit slides along a structure, and a unit already inside one (spawned
  there, or a structure placed on top of it: placement only checks other structures) can always walk
  or be pushed out, never further in. `solidHit` (avoidance.go) checks a step against a small sorted
  grid of structures (`indexSolids`, rebuilt at the start of each movement phase, keyed by direction ×
  body radius so chord ≤ surface distance). Where it applies:
  - *Steering* (`steer`): a step into a core becomes a full-length step along the footprint's tangent
    (`solidSlide`), on the side of the unit→structure axis that the current waypoint is on (left when
    dead ahead). Choosing by heading, as separation's slide does, flipped every few ticks, because pure
    pursuit aims back at the planned line through the structure. If that slide is blocked too (a second
    structure, a coastline), the terrain slide runs with its headings also checked against structures,
    and it counts as blocked (replan, give up after `BlockedGiveUp`). A target (final or waypoint)
    inside the structure counts as reached. A unit pressed against a structure with no progress for
    `PressGiveUp` (10 s) drops the order.
  - *Separation* (write phase): a push that would go deeper loses its component toward that
    structure. If it still would go deeper, it is dropped. Units stay soft against each other.
  - *Paths* go around structures and through the gaps between them: see Streets above.
  - *Exceptions, both found by the sweep:* a unit pinned between a **coastline and a structure**
    (every slide heading within ±90° is water or a core) squeezes past the structure, soft as before
    T18. AI factories sit against the coast, and their exits sealed units in. A unit on its final leg
    pressed against settled units with no progress for `PressGiveUp` counts as arrived (a target ringed
    by parked ships).
  Before T18, the push out of a structure was capped at the unit's speed and partly sideways, so a unit
  that kept steering into one crawled through it (T17 saw a commander walk through 12 overlapping
  turrets). A fully hard footprint (whole unit radius, no path avoidance) was tried first: 82 of 200
  sweep games got units wedged in the AI's narrow gaps between structures and the coast.
- **Flocks** (`flock.go`): what flies keeps more room than its `Radius` (`Def.Room`: half a radius more in the air, 1.1 in orbit, 10 units at most), since wings reach 1.2 radii and solar
  panels 1.9. `muster` calls `flocks` for each gesture: aircraft, and apart from them satellites, that are sent to one point get a place each around it (`Unit.slot` becomes the order's
  `Pos`). A group that already keeps its room and isn't sprawling keeps its shape; any other gets staggered rows in a full disc, the largest units in the middle (`form`), and `settleFlock` halves units and places
  in turn so that few have to cross. In separation, two that both wait or both move also drift apart until they have their room (`drift`, 8% of what is missing a tick); hulls that touch are pushed as before. With a target they
  close up to 1.25 radii. The grid's cells are per layer for what flies, so land units are found and pushed exactly as before.
- **Crowds:** `Order.Group` is how many units got the order. A unit inside
  `Radius · 1.3 · √Group` of its final target stops when it touches a settled unit, or when it hasn't
  made progress for 0.5 s (stall). The same stall rule moves units on past a waypoint crowded by
  their own group. Measured: 50 tanks to one point settle in 88 ticks; 500 moving units take 0.40 ms/tick.
- **Economy** (`economy.go` + `econ`, Lane B): each tick, Income and Capacity are summed from finished
  units' `Production`/`Storage`. Players start with full storage, or with
  `Config.StartMetal` metal (MN-2): what lies above the capacity (`Account.Over`) can be spent but not refilled. `econ.Step` runs per player in ID order
  over that player's `BuildJob`s (sorted by builder). Efficiency per resource is `min(1, (stored + income·dt) /
  (demand·dt))`, so storage drains before throttling. A build progresses at the minimum efficiency of the
  resources it requests and consumes both at that rate. Surplus above capacity is wasted.
- **Construction** (`build.go`, Lane B): `collectBuilds` (called from the economy phase, read-only) lists
  builders working on a placed structure within `BuildRange + radius` (or hold range, see T17 below), plus finished factories with a queue.
  `updateConstruction` applies the granted progress (`Req.Progress × Factor × dt`; health rises with
  progress), then in unit-ID order: places a structure at `Built = 0` when its builder is in range, joins
  an unfinished structure of the same def at the same spot (group build orders), inserts an `OrderMove`
  in front of the build to walk into range (dropped once in range), and spawns factory output on the first
  passable cell for its layer around the factory.
  - *Re-approach (T10 fix):* if an approach move ends out of range, the builder approaches again as long as the
    last attempt got it at least `approachProgress` (1) closer, up to `maxApproaches` (5) in a row; an attempt
    with no progress means the site is unreachable and the build order is dropped. Reaching range resets the
    count, so a builder pushed away mid-build always walks back. Before T10 any second approach for the same
    order dropped it, abandoning half-built structures (found by the T9c AI work).
  - *Reach and hold range (T17 fix):* **reach** = `BuildRange + structure radius` (center distance). An approach
    move walks in until the builder is within reach, and a builder starts work (or places a new site) within reach.
    Once it has reached range for an order (`buildState.working`, hashed), it **keeps** working while within
    **hold range** = reach + its own radius (BuildRange measured edge to edge); only beyond that does it approach
    again (`canWork`; `collectBuilds` uses the same rule). Before T17 a builder stopped exactly at the edge of reach;
    a fraction of a unit of push (separation, usually out of a structure it overlapped) took it out of range, it
    walked back in, the approach popped at the edge again, and it cycled every 2–5 ticks forever, building only
    part of the time. That was every "stuck commander" in the sweep (12 of 200 games → 0). An approach move also
    ends when it **stalls** (movement's `stall` counter, no progress): after `StallTicks` within hold range the
    builder works from there (it counts as reached); after `approachGiveUp` (3 s) anywhere, the re-approach rule
    decides (usually: no progress, order dropped). Before, only terrain could end a move short of its target.
  - *Assist (T10):* an `OrderBuild` with `Target` set behaves like any helper. An `OrderAssist` on a finished
    factory walks into range and emits a `BuildJob` with `Assist` set and `Target` = the factory, at the
    builder's `BuildRate` for the factory's current queue item (`Unit.producing`); its progress goes to the
    factory's `build.progress`. With nothing ordered after it, the order lasts until the factory dies or the
    builder gets another order (an empty queue just idles the helper, as in PA). With an order behind it, the
    builder goes on to that once the factory has nothing to make (`helpOver`: empty queue, switched off, a silo
    with its missile ready), or after the item in production when the queue repeats (`relieve`).
  - *Rally points (T10):* a factory with `Rally` set gives each mobile unit it spawns an `OrderMove` there
    (`Group` = `rallyGroup` 9, so units arriving one by one at a crowded point stop early instead of shoving).
    `Rally` is hashed and exported as `UnitState.Rally`.
  - *Helping allies:* `startAssist`, `hurt`, `followAssist` and `CmdFollow` take whatever `World.allied` says is on the same side; a `BuildJob`'s
    `Owner` is the builder's, who pays. Teleporters carry whoever has an `OrderTeleport` into them; `reach` finds ways over the own side's only.
    `UnitState.Link` goes to allies as well.
  - *Taking apart (`takeapart.go`):* `CmdReclaim` with the ID of a standing unit as `Target` drains its health for `WreckShare` of its cost, own
    or an enemy's. `Unit.taken` marks the last of it, so that it leaves no wreck and doesn't explode.
  - *Standing orders (`stops.go`):* `CmdSetRally` with `Append` gives a factory another stop, up to 50 (`Unit.stops`): a move, with
    `Count` 1 an attack-move, with `Target` an own unit to follow or a factory or site to help. Each new unit gets them all (`sendOff`).
    `Rally` and `RallyRadius` mirror the first stop. `UnitState.Stops` shows them; the hash holds them only when they are more than a rally point.
    Patrols in a row are a route: after each leg the current one goes behind the others (`route`, `patrol.go`), `Order.Stop` numbers them.
  - *Production progress (T10):* `UnitState.QueueProgress` is `build.progress` when it belongs to `Queue[0]`,
    else 0. Placement (`CanPlace`, `placement()`): the body must exist and have terrain, then
  `placement.Check` (T12, shared with client and AI): structure on the right surface (naval layer = water),
  extractors on a metal spot (snapped to its center), no overlap with other structures except the
  owner's own unfinished one of the same def within `placement.AssistDist` (the order assists it).
  `placement()` normalizes the site itself and feeds Check the body's structures by ID (`structuresOn`).
  `TestSimPlacementIsSharedCheck` pins the sim's answer to Check fed only snapshot data.
  Bookkeeping is in the unexported `Unit.build`, which is hashed.
- **Combat** (`combat.go`, Phase 2): `updateCombat` runs right after `applyCommands`, in unit-ID order.
  Each finished unit with `Def.Weapon.Range > 0` keeps a target. It keeps that target while the
  target stays valid (an enemy, alive, on the same body, on a layer in `Weapon.Targets`) and in range
  (3D center distance ≤ `Range` + target `Radius`). Otherwise it scans for the **best** valid enemy
  in range. Scans run every `ScanInterval` (5) ticks, staggered by unit ID,
  or immediately when the target is lost. The scan uses a per-tick grid of all live units: packed
  `gridKey(body, layer, cell)` with 40-unit cells, sorted by (key, ID). A scan does one binary search
  per (target layer, x, y) column within reach. No maps, not all-pairs.
  - **Target priority (T15, `priority`):** 0 = armed units that can shoot back at the shooter's layer
    (finished, `Weapon.Targets` contains it), 1 = such structures (turrets), 2 = other units
    (unarmed, unfinished, or harmless to this layer), 3 = other structures. Threat first, then units
    over structures; among equals the nearest, then the lower ID. A unit holding a target that isn't
    class 0 rescans on its staggered tick and switches only to a strictly better class, so a tank
    shooting an extractor turns on the tank that shows up. Same grid, same cost per scan.
  - **Sight engagement (T15, `updateEngage`):** `Def.SightRange` (data; ~1.3 × weapon range for every
    armed def, validated ≥ `Range`, 0 for unarmed). An **idle non-builder** (no orders; the commander and
    fabricators stay put) or an **attack-moving** unit with nothing in weapon range looks, on its
    staggered scan tick, for the best enemy within sight (the same scan, reach = sight). If one is found it
    inserts an `OrderEngage` (new `OrderKind`, `Target` set, `Group` 1) in front of its orders; movement
    treats it like a move (A* once, re-planned like a chase when the target moves more than half the
    range, at most once a second). The engagement ends and the order pops, returning the unit to idle or to
    its attack-move, when: something is in weapon range (it stops and fights; idle and attack-moving
    units hold while they have a target); the target dies or becomes invalid; the target leaves the
    **leash**, the sight circle around where the engagement started (so a chase never runs further than
    about `SightRange`); or movement ends the order short of range (unreachable for the layer) or a
    command replaces it. In the last two cases that target goes into `engageSkip` and isn't engaged by
    sight again until the next engagement starts, so an unreachable boat costs one A* search, not one per
    scan. Plain moves, builds and attack orders never divert. Bookkeeping (`engage`, `engageFrom`,
    `engageSkip`) is in `combatState` and hashed. A PM-accepted default (DEVLOG T15): it changes play.
  - **Air cover (`intercept.go`):** an idle fighter (an aircraft whose weapon hits only aircraft) guards the place
    it stands at, its *post* (`combatState.post`, hashed, only set while it is away). The moment an aircraft hurts a
    friend within `InterceptJoin` (3) weapon ranges of the post, `callFighters` alerts it (C3's `alert`), and it
    engages up to `InterceptLeash` (3.5) ranges from the post. Every engagement of a guarding fighter is leashed to
    the post, not to where it is now, so nobody can lead it away bit by bit. With the sky clear it flies back on an
    `OrderAttackMove` marked `Approach`. Any order ends the watch; a fighter with a move, an attack-move or a patrol
    is never called. Aircraft no longer skip a target that left their leash: bombers come back.
  - **Orders:** `OrderAttack` fires at its target when in range. Otherwise a mobile unit inserts a
    chase `OrderMove` with `Target` set in front of it (re-planned at most once a second if the target
    moves away by more than half the range, and dropped when a chase makes no progress). A structure
    drops the order. `OrderAttackMove` units hold position while they have a target (`updateMovement`
    skips them) and resume their path when it is gone. Building and plain-`OrderMove` units fire at
    anything in range but never stop or chase; idle and attack-moving units also engage within sight (above).
  - **Facing (T15, `face`):** a stationary mobile unit (not `moving()`: idle, holding an attack-move,
    attacking in range, building) turns its `Forward` toward its target at its `TurnRate` and fires only
    when the target is within ±30° (`FireArcCos`). While moving (A3) it depends on `Def.Turreted`: a
    turreted unit fires in any direction and its hull follows its path; a fixed-weapon land unit (bots,
    the commander) strafes, turning only its body (`combatState.facing`, hashed) toward the target while
    its heading (`Forward`) keeps following the path, walking at `strafeSpeed` (100/70/50% forward/side/
    back) and firing within the arc; other fixed-weapon units (fighters, bombers, orbital fighter)
    don't turn off course and fire only when the target is within the arc of their heading. With no
    target the body turns back to the heading (`relaxFacing`), unless the unit is building (B1,
    `faceBuild`): then it turns the same way (`turnBody`, without the Turreted shortcut) toward what it
    put progress into last tick (hashed `combatState.buildFace`: a site, or the center of a factory it
    assists). A weapon target wins over a build target; facing never affects build speed. `Unit.Facing()` (the body) is what the
    snapshot reports as `UnitState.Forward`. Structures always fire in any direction (armed ones must be
    `Turreted`), and so does a unit whose target is almost straight above or below it (horizontal
    distance within the two radii, e.g. a bomber over its target). With `TurnRate` 2π the worst case delays
    a shot by ~0.4 s.
  - **Shots:** a ready weapon (`cooldown` = `round(Reload·20)` ticks) fires a `Projectile` (own
    monotonic `ProjectileID`, `World.Projectiles` sorted by ID), or applies damage instantly if
    `ProjectileSpeed` is 0 (fighters). Shots live in `projectile.go` (C1), separate from target
    selection:
    - **Muzzle:** a shot starts at `muzzlePos`: the def's `Weapon.Muzzle` (`Height` above the unit's
      origin, `Pivot` ahead along the body facing for a turret, then `Forward`/`Side` in the frame of the
      horizontal aim direction: toward the target for `Turreted` weapons, the body facing otherwise).
      The table's offsets match the V5 model barrel tips (`client/models.go`, at `Radius` scale).
    - **Aim:** once, when fired, at the target's hit center (`hitCenter`: `HitLift`·`Radius` above its
      origin) led by its velocity (`combatState.vel`, last tick's displacement, sampled at the start of
      `updateCombat` by `sampleVelocities` and hashed). Shots never steer: a target that changes course
      dodges.
    - **Where the gun points (`aim.go`):** `launch` is the direction a shot sets off in: ahead of a moving target, up for a
      weapon with `Arc`, level with the ground for one that follows the planet's curve. `combatState.aim` turns
      there at `gunRate`, and the weapon fires once it is there. The snapshot has it (`UnitState.Aim`), and the client draws
      turrets, arms and upper bodies along it (`stepAim`), corrected for a hull that rolls (`level`). A shot is drawn from the tip of the
      gun it leaves (`joinShots` in `client/gunaim.go`). `TestGunsPointWhereTheyShoot` holds all of that for every armed def.
    - **Flight:** a great-circle arc from the muzzle toward the aim point, with the distance from the
      body center changing linearly along it (`Projectile.plan`: `Axis`, `CosStep`/`SinStep`, `RadStep`
      per tick), so long shots follow the surface instead of sagging into it like a chord.
    - **Hits:** each tick `updateProjectiles` rebuilds the combat grid and `traceHit` tests the segment
      flown against the hit spheres of units on the weapon's target layers (`Layers` bit mask), searching
      only the grid cells around it. The first non-friendly unit along it takes the damage (ties: lower
      ID), whether or not it was the target. Friendly units and structures are passed through.
    - **Terrain** stops only a shot that has passed its aim point (`ToAim` ticks): a miss lands in
      the ground or sea. Before that there is no line-of-fire check.
    - **Expiry:** after `max(Range, path to aim) + ProjectileMargin` (30) of flight (`Life` ticks).
    - **Arcs (R2b):** a weapon with `Arc` lobs its shots: `climb` adds a parabola on top of the path above,
      `Arc` x the distance high at the midpoint. The hit test uses the real height, so a shell passes over
      what stands in between, and it keeps falling once past its aim point.
    - **Splash (R2b):** where a shot lands, on a unit or on the ground, `splash` hurts the enemies around it on
      the weapon's layers: `Splash` within `SplashFull` of the impact, linearly down to 0 at `SplashRadius`
      (to the unit's hit sphere). The unit that was hit takes `Damage` instead. It searches the combat grid
      cells nearby (about 2 µs in a crowd of 1,000).
    - **Bursts and scatter (R2b):** `Burst` shots come `BurstGap` apart, then the `Reload` (`nextShot`,
      `combatState.burst`). A burst whose target gets away goes on with the next one, or is whole again after a reload's time (`lull`). `Scatter` moves each aim point sideways by a hash of the shot's ID.
    - **Energy per shot (R4):** a weapon with `EnergyPerShot` takes that much from its owner's stored energy
      when it fires (`pay`) and stays silent without it. Units shoot in ID order, so the lowest IDs get the last
      of it. `protocol.Resource.Weapons` is the 5 s average per second, for the energy tooltip.
    - **Special weapons (R3, `special.go`):** `Def.Special` (the commander's Uber Cannon) fires only on
      `CmdSpecial`, one shot per order, at an enemy or a point on the ground. The order goes in front of the
      unit's other orders, which carry on afterwards. The unit walks into range (an `Approach` move), and waits
      there for the reload and the energy while its main weapon works on. The AI gives the order when one shot
      reaches at least 250 enemy health and 20,000 energy is stored (`ai/cannon.go`).
    - **Second weapons (`second.go`):** `Def.Second` (the commander's anti-air missiles) works beside the main weapon and
      by itself: its own target and reload (`combatState.second`), every direction, no orders. `ProjectileState.Second`
      marks its shots.
    - **Missiles (R8, `nuke.go`):** a launcher (`Def.Magazine`) is a factory whose product (`Def.Ammo`) adds to
      `Unit.Ammo` instead of spawning. Its `Special` fires one: a projectile that hits nothing on its way, bursts at its
      aim point and hurts friends too. Every player gets it in the snapshot. `updateIntercepts` lets launchers with
      `Def.Intercept` shoot enemy ones down: the nuke's `Doom` counts to the tick the interceptor meets it.
      `Unit.Loaded` says which missile is in the magazine. One with `Def.Interplanetary` (the IPBM, `across.go`) is
      refused on its own body and flies in three legs: up as a shot on its body, through space as a shot on Body 0 in
      system coordinates, aimed anew every tick and around orbits like landers, and down as a shot on `Projectile.To`.
      Interceptors work on the first and the last leg, which are at least 150 high (`acrossDrop`) for that. The client smooths the change of frames (`crossBodies`).
    - **The end of a planet (`planetbreak.go`):** a finished structure with `Def.Breaks` charges for that many seconds
      (`updateBreakers`). At the end `Body.Ends` is set five seconds ahead, which nothing takes back, and in that tick
      `breakApart` takes every unit, wreck, shot, wave and patch of metal of the body, for all sides at once, before anybody
      checks who has lost. A ship on its way there goes to the parent, or to the closest body left. `World.Bodies` never
      shrinks: `World.Body(id)` is nil for a body that is gone, `anyBody` finds it all the same, since its moons go on around
      it. Everybody has `BodyState.Ends`, sees the structure through the fog, and reads `UnitState.Breaks`.
    - **Bodies that run into each other (`ram.go`, `crossing.go`, `flight/ram.go`):** `CmdRam` for finished Planet Engines
      (`Def.Engine`, only on bodies with `Body.Engines`) gives a body a `ram`. Its way is a closed form of the tick, of its old
      orbit and of the target's (`flight.Ram`): out around its own planet (`Around`), around the sun, and down straight on the place that was picked, or as near to it as it gets from its side. `paced` measures the length of it once, so that it can get faster evenly
      until it hits. `Facing` is how it is turned, with its engines behind it: units keep their places on it, `BodyState.Face` tells the client, and nothing else in the sim knows (`client/bodyturn.go` draws the system
      as it is seen from a turned body, and each body in its own frame). So nothing adds up and ships on their way know where it will be (`posAt`). It
      is stopped by `CmdStop` or by too few engines: `settleBody` gives it an orbit around the sun from there, and a `slip`
      in which it loses the rest of its speed. Only bodies that have left their first orbit (`loose`) are looked at:
      `foresee` finds what each will run into and when (`hit`, `hitAt`), again whenever a way changes and every 20 seconds.
      Five seconds before, `Ends` is set for both, and the rest is `breakApart`. Two bodies on one path in opposite
      directions (`Orbit.Back`) are found at the start (`findCrossings`), and stand still during the landing phase. Asteroids are made
      with the world and aren't there before `Body.Comes`: `World.Body(id)` is nil until then, and `BodyState.Gone` is true.
      The client works out the same ways from a snapshot alone (`client/ram.go`, `foresight`), also for a body that is only being aimed.
    - **Shockwaves (`shockwave.go`):** a missile that lands, and a unit with a `Def.Blast` that dies (`updateBlasts`,
      before the dead are removed), hurt nobody at once. They start a wave whose front runs out at `waveSpeed` (120 a
      second, faster than any unit) to the missile's `SplashRadius` or the `Blast.Radius`. `updateWaves`, first in
      `updateProjectiles`, moves each on and hurts whoever the front has got to: friends too, once each (`struck`),
      by `waveForce`, 1 - x^16 of the way (93% at 85%, nothing at the end). Distances run along the ground, so a wave
      goes around a small moon. What turns up behind the front has missed it. A unit it kills can start its own wave.
      Waves are hashed, and are in the snapshot (`Waves`) for everybody (missiles) or for the owner's team, who sees the
      spot and whoever is hurt. The client draws them from there (`client/shockwave.go`), so they stand where the damage is.
    - **Fallout (`fallout.go`):** a `Def.Fallout` stays where its unit blew up: a sphere around that place, whose
      edge is where the damage ends, without a falloff. It opens with the explosion's wave, whose ID it has, and then hurts
      everybody in it twice a second, friends and buildings too (`updateFallouts`, right after the waves). It is hashed and in everybody's
      snapshot (`Fallouts`), and so is the wave of such an explosion. `Def.Trigger` marks a bomb that goes off on `CmdDetonate`, at what it
      was told to attack, or on an attack-move where that is worth it (`worthIt`); idle it never picks a target.
      The client draws it as a small sun (`client/fallout.go`), from the snapshot alone: a darker picture, shadows away from it (High, from a
      copy of the depth, `lookPost.seeDepth`), the glow around it, the line where it cuts the ground, the beam, and the ball, whose shader
      adds up the light along the way the eye looks. It is also a lamp with a softness (`lamp.soft`), which falls off with the square of the
      distance, lights the sea too, and makes what stands before it dark with bright edges.
    - **Hitscan** weapons trace the straight line from the muzzle to the target's hit center at once,
      with the same first-enemy rule.
    Units under construction can be hit.
  - **Kill attribution (T15):** all damage goes through `World.damage(t, amount, by)`. The hit that takes
    `Health` from above 0 to 0 or below records `by` (the projectile's `Owner`, or the hitscan shooter's
    owner) in `combatState.killedBy`; overkill changes nothing. `removeDead` counts the death as a loss for
    the owner and a kill for `killedBy` (`Player.Kills`, `protocol.PlayerState.Kills`, hashed). Units
    destroyed by elimination have no killer. simbench prints kills per player, and the sweep prints totals.
  - **Death:** `removeDead` runs last in `Step`. Units with `Health <= 0` are removed, and other
    units' attack orders, chase moves, engagements and weapon targets on them are dropped. Build orders on a
    destroyed site are ended by `updateBuildOrder` next tick. A unit killed mid-tick finishes that
    tick's later phases. A dead commander is removed like any unit; `updateGameOver` then eliminates its owner.
  - Weapon state (`Unit.combat`), projectiles and the projectile counter are hashed.
    Measured: 250 vs 250 mixed units, 0.37 ms/tick mean (`BenchmarkBattle500`).
- **Game over** (`gameover.go`, Phase 2): right after `removeDead`, a player whose commander was in
  that tick's dead list is eliminated (`Alive = false`, so `applyCommands` ignores them). All their
  remaining units and structures are destroyed in the same tick (Health 0, swept by a second
  `removeDead`, ID order; nobody gets kill credit for them). Their projectiles in flight are removed in
  the same tick (T15), so a dead player hits nothing more. Removing a unit any other
  way (`removeUnit` in tests) is not a death. When an elimination leaves at most one player alive the
  game is over: `Snapshot.GameOver`, `Snapshot.Winner` = the survivor, or 0 for a draw (last commanders
  died in the same tick). After that `Step` keeps advancing ticks but ignores every command, and the
  outcome is frozen: `updateGameOver` returns at once, so a commander killed after game over (e.g. by a
  shot fired earlier) dies like any unit but eliminates nobody. `World.GameOver()` also returns the tick it ended on. `Player.Lost` counts each
  player's destroyed units (stats). All of it is hashed. AI vs AI (`simbench -ai 1,2 -ticks 30000 -stop`,
  seed 1) ends at tick 13294, player 2 winning (after the T5 playtest pass).
- **History** (`history.go`): every five seconds a `protocol.HistoryPoint` per player: average income, finished fighting units and the metal in them,
  what was lost so far, kills. The last one is the moment before the loser's things blow up with the commander; those, and buildings that their owner deletes, are no losses.
  `Snapshot.History` has it for Viewer 0, and for players once `GameOver` is set. Nothing reads it in the simulation, so it is not in `Hash` and every copy of
  an online match keeps its own: no change for the network version. A saved match is played again from its start, so it has all of its points. 2,000 units cost 6 µs per point.
- **Start** (`spawn.go`): each player gets a commander on an inland land cell (all neighbors land, not a
  metal spot). For 2 players, 64 candidates are sampled with the RNG and each is scored: metal spots on the
  same landmass (×2 within 150, ×1 within 300, ×0.5 within 500) plus 2 × the land fraction within 300.
  The pair at least 144° apart and on the same landmass (any landmass if no such pair) with the closest
  scores wins, then the richest, then the farthest apart; a coin flip decides who gets which. The old rule
  (random first start, then the farthest candidate) gave player 2 coastal or island starts: 33% vs 25%
  water nearby on average over 200 seeds, and 1 metal/s less income at 5 min.
  M3: before that, the same search runs over the inland cells 65–105 units from a metal cluster's center
  (128 samples, same landmass only, at least 126° apart), so both commanders start next to a whole cluster;
  only if that finds no pair does the rule above run.
  MN-3: 3 and 4 players use the same search for a group (`fairGroup`, 256 samples; a pair is the group of
  two, with unchanged results). The gap between the best and the worst score is minimized. The minimum angle
  starts at 0.7 of the best possible spacing (84° for 3, 77° for 4) and narrows by 10% at a time, down to
  34° (the areas within 150 don't overlap), until a group scores within 0.75. 5 or more players keep the old
  greedy farthest rule.
  **Since 2026-12-31** all of that holds for two enemies alone (`fairPair`). Everybody else, and any match with allies, goes through
  `teamStarts` (`spawnteams.go`): 256 places are sampled, and an `arrangement` of who starts where is improved by exchanging one place at a
  time from 48 beginnings. What it is worth: how far the closest enemies are, how far enemies are on average, less how far allies are
  from each other (`mateW`), less a little for unequal and poor ground. A score gap over 0.75 or two starts closer than the smallest
  distance costs so much that it is taken only when nothing else is left. Premade planets do the same with their marked places, and
  `placesFor` with the other planets, team by team.
- **Orbital layer** (Phase 3, T6): orbital units live on `LayerOrbital` on the same body at a constant
  radius `OrbitRadiusFactor` (1.3) × body radius: 650 on the default planet, at least ~120 above the highest
  ground and far above air. Only `surfaceRadius` knows about it. Everything else already worked by layer:
  `nav.Paths` is false for orbit, so units fly straight great circles like air and ignore terrain and water;
  factory output spawns anywhere around the launcher; separation and the combat grid key on layer, so orbit
  only meets orbit. A weapon hits orbit only if `LayerOrbital` is in its `Targets`: today that's only the
  Orbital Fighter. The turret, commander, air fighters and frigates can't reach orbit. The Laser Satellite
  shoots land and naval within 40 of the point below it, so it has to fly over its target, and Skylances
  (range 300), Ballistas and Tempests shoot back from below. The Orbital Launcher is a land structure with `Builds`, so the factory queue
  machinery runs it unchanged. Every builder's structure menu has it (hotkey L). The AI builds it late game or to counter enemy orbit
  (T9c, see AI opponent).
  **Rockets** (`liftoff.go`, `Def.Rocket`): what the launcher builds begins on the tip of a rocket, rides straight up for
  `protocol.LiftTicks` (5 s) and puts itself together for `UnfoldTicks` (3 s). Until then `Unit.launching()` holds: it can be hit
  where it is seen, but doesn't move on, shoot, build, see or push others, and orders wait in `launch.then` (`orderAloft`). The next
  rocket leaves `padClear` (4 s) later at the earliest. `UnitState.Launch` says how far it is: 0 to 1 on the rocket, 1 to 2 unfolding.
  **Structures in orbit** (TT-4: `OrbitalFactory`, `OrbitalPlatform`) are `DefStructure` on `LayerOrbital`. `placement.Check` puts them
  above anything, and lets them overlap only with each other in mind (`Structure.Orbit`); a builder works on what is on its own side
  or in its menu (`Unit.helps`), so the Orbital Fabricator also reaches extractors and teleporters below it. The client shows their
  ring on the ground and the hologram in orbit above it (`siteLocal`). The AI skips them (`station`).
- **Teleporters** (`teleport.go`, TP-1): `CmdLink` pairs two of a player's teleporters (`gateState.link`, always both
  ways). A finished pair adds `EnergyUse` at both ends to the energy demand and is open while energy covers all of it.
  `OrderTeleport` steers a land unit into the open end, which is no obstacle to it (`Unit.entering`), and
  `updateTeleports` puts it out at the other one, where its next orders are. `reach` puts those walks in front of a
  move, attack-move, patrol, attack or build order on another body, breadth first over the pairs, for units that can
  walk there. A teleporter that dies or loses its link takes the orders behind it along (`cutOrders`). The client's
  side is `teleporter.go` (clicks, hints) and `teleportfx.go` (light, flash).
- **Transports** (`transport.go`, TP-2): a unit with `Def.Carries` picks up one own land unit up to that radius
  (`OrderLoad`), sets it down (`OrderUnload`) or takes it to another body (`CmdTransfer`, set down on arrival). The load
  stays in `World.Units` with `aboard` set and Body 0, so it counts as `InTransit`: nothing targets it and it takes no
  orders. It dies with the transport (`loseCargo`). The client hangs it in the bay (`carryCargo`).
- **Trips between planets** (`transfer.go`, `internal/flight`; what Titans does and where that is from: DEVLOG 2026-12-30): defs with
  `CanTransfer` (every satellite and the Falcon; only the Orbital Lander, `LandsAs`, comes down as something else) accept
  `CmdTransfer{Units, Body, Pos}`: the destination and a planet-local point on it. Accepted for a finished unit, to another
  existing body, if what lands can stand there. It leaves at once, or with `Append` when its orders are done (`OrderTransfer`).
  Several ships come out side by side around `Pos` (`spread`). `Pos` becomes system coordinates, `Body` becomes **0**, and
  `Unit.transit` holds the rest (hashed).
  - *The way* is `flight.Step`'s: along the orbit first (`flight.Leave`), in a curve across, and into the other orbit along
    that. Every tick aims anew, at where the bodies will be on the next one (`placeBodies`), because they move. No ship enters a
    body's orbit sphere; an aircraft, which starts below one, climbs out of it. `flight.Pace` spools up and brakes, and at
    both ends a ship moves along with the planet there (`glide`). The client draws the line ahead with the same package.
  - *When it is there* is worked out once, by flying the way ahead in steps of 4 ticks (`forecast`; the places of the bodies
    are shared by all that leave in the same tick), and the snapshot counts down to it (`Eta`). `TestFlightsArriveOnTime`.
  - *In transit a unit belongs to no body*: nothing can target it, it targets nothing, there is no turning back. Everybody
    sees it, with `Bound`, `Left` and `Eta`, fog or not, but only its owner `BoundAt`, its cargo and its orders.
  - *Orders behind a trip*: what is queued behind an `OrderTransfer`, or ordered for the destination on the way (`orderAhead`),
    waits in `transit.then` and is in the snapshot's `OrderQueue`. `endOf` is where a unit's orders leave it, over trips and
    teleporters.
  - *Arrival*: `Body` is the destination again, in orbit above the point; an aircraft comes down from there, a transport sets
    its load down unless an `OrderUnload` waits, a lander becomes its `LandsAs` below, with its ID and health fraction.
- **Hash():** FNV-1a over the tick, nextID, serialized RNG state, bodies, terrain summary,
  players, and every unit (including its orders and queue). Used by the determinism tests and printed by simbench, and usable later for desync detection.

## Planet (`internal/sim/planet`)

- **Icosphere:** level `n` has `10·4ⁿ+2` vertices. Every vertex is a **cell**: 12 pentagons,
  the rest hexagons. `Neighbors[i]` (sorted) is the adjacency graph that A* will use.
  Triangles wind counter-clockwise seen from outside (this is tested). Edge midpoints are deduplicated
  with a map that is only used for lookups, never iterated, so the output order is deterministic.
- **Heights:** two seeded Perlin fBm fields (low-frequency continents ×0.75, detail ×0.25),
  normalized to `Radius·(1 ± Relief)` with a default relief of 6%. Heights are absolute radii.
- **Submarines** (`Def.Sub`, TT-12) are ships on the naval layer that only `Weapon.Torpedo` can target or hit (`canHit`,
  `torpedoMask` in a projectile's `Layers`) and only `Weapon.Deep` splash reaches. `findsMine` decides who sees them, by
  `Def.SonarRadius`. Torpedoes fly at sea level and end at the first land cell.
- **Hovering units** (`Def.Hovers`, TT-11) move on their own graph, `nav.Hover`: land and any `Water`, cliffs excepted
  (`moves(def)` in `sim/unit.go` says which graph a unit is on). `Unit.settle` floats them at the higher of ground and sea and
  sets their `Layer` to naval over water and land elsewhere, so targets, collisions and splashes need no special case; ask
  `Def.Layer` where the kind of unit matters.
- **Sea level:** the `WaterFraction` percentile of the heights, so every seed has the requested
  share of water (tested to ±1%). `Water[i] = Heights[i] < SeaLevel`.
- **Metal spots (M3):** in clusters. `Planet.MetalClusters` lists them (center cell, indices into
  `MetalSpots`, sorted by center) for spawn and G12. `ClusterSizeFor` sets spots per cluster from the
  cell count (freq < 40: 2, < 56: 3, < 72: 4, else 6), so 24 spots are 8/6/4 clusters at freq 45/64/80.
  With 3 or 4 players `MinClusters` asks for three clusters per player, which makes 36/48/72 spots for four players at 45/64/80.
  Every spot is within `ClusterRadius` (45) of its center, 20+ apart, connected to the center over land.
  The first two clusters are as far apart as the largest landmass allows; the rest are spread greedily
  with a spacing that shrinks to the no-overlap minimum; leftovers become single-spot clusters.
  `placeMetal` takes exactly two draws from the caller's RNG and uses its own stream after that.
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
  and then bisects to 1e-5 world units (~6 µs). The inner sphere is pulled in by 1e-6 radii, so a ray ending on
  a flat sea (which *is* the minimum surface) can't be missed by rounding (T7a fix). The client passes `max(height, sea)` to pick what is
  drawn; the sim would pass ground heights.
- `NewDual(cells, tris)` (V6, used by the client's hex tiles): the dual mesh. One tile per cell (12
  pentagons, the rest hexagons), corners at the triangles' spherical circumcenters, rings CCW from outside,
  plus the neighbor across each tile edge. Tiles are exactly the cells' Voronoi regions, so a direction lies
  in tile `c` iff `Nearest` returns `c`: drawn tiles and nav cells are the same thing.
- `planet.Planet` wraps these as `CellAt`, `CellAtFrom`, `HeightAt`, `HeightAtFrom` and `WaterAt`.
  Passability is per cell (`Water[cell]`), so point queries agree with the nav graph.

## AI opponent (`internal/ai`)

- **Same interface as a human.** `Player.Think(snapshot) []Command`, called every `ThinkEvery` (20) ticks
  by `Driver`. `Driver` implements the client's `Sim` interface (`Step` + `Snapshot`), so `cmd/game`
  passes it to the client instead of the world. The client didn't change. Player commands pass through
    untouched; the AI's are appended. The AI reads the static `TerrainData` and the `sim/defs` table
  (read-only data). `ai.New` takes its home body's terrain; if the wrapped sim also has
  `Terrain(BodyID) (TerrainData, bool)` (the optional `ai.TerrainSource`; `sim.World` has it), `Driver` passes every
  other body's terrain to each AI once, at the first Think (`Player.AddTerrain`, T16). No protocol or sim change. Unlike the client, it may import defs, because it needs stats the catalog doesn't
  carry (production, weapons).
- **Fog of war (G7, `fog.go`).** If the sim is an `ai.ViewSource` (`sim.World` is), `Driver` gives each AI
  `SnapshotFor(its ID)` instead of the shared unfiltered snapshot, so the AI knows only what its team sees
  (`TestAIViewHasNoHiddenEnemies`). From an `ai.StartSource` it gets the start positions once
  (`SetStarts`). It remembers every rival by itself (AI-4, `rivals.go`): its commander in sight, else where it
  was last seen, else its start; whether it is still in the game; and a grudge for units it brought to the
  AI's base. `chooseRival` picks one: the closest on foot, with a raider counting as 0.4 of its distance, and
  only another at under 0.6 of the current one's distance makes it switch. `remember` turns `enemyCmdr`/`haveEnemy` into "where the enemy commander is believed to
  be": in sight (`seeCmdr`), else its last sighting, else the enemy start. A remembered spot is dropped
  once an own unit is within `lookFrac` (0.75) of its vision radius of it and the commander isn't in the
  snapshot. Waves then target the nearest visible enemy structure, else search metal spots reachable on
  foot, nearest the last known position first (`searchTarget`). Only a commander in sight is attacked by
  ID (`CmdAttack`); otherwise waves and satellites attack-move to the believed spot. `Driver.SnapshotFor`
  passes through for `cmd/game`.
- **Behavior:** idle builders (`UnitState.Orders == 0`) take the first entry of a priority list that has a
  valid site: nearby extractors (within 150 of the builder), an energy plant, a bot factory, energy when
  short, farther extractors (within a 900 walk of the base), a vehicle factory (2 land factories
  first), an air factory and a naval factory (T9b, below), more land factories, for bots and vehicles in turn (`nextFactory`, AI-6; 6 land
  factories, more if income or a stockpile calls for them (`factoryCap`), only while metal is piling up:
  over half of the commander's own storage), one Metal Storage when 6 factories run and metal is about to
  go to waste (AI-3), 2 turrets. (Playtest: with a 600 walk and 3
  factories, AIs took ~5 of the 24 spots each and then sat at full metal storage with idle builders.) Non-extractor sites
  are the nearest valid cells to the base with a 6-unit gap, never covering a metal spot. Sites are
  reserved for 60 s, so builders don't pick the same one. Factories queue one item at a time: a fabricator
  first, then alternating among the combat units that can hit the ground (a second fabricator after 4).
  Units that can only hit air (fighters) are built only for anti-air (T9b, below).
- **Walking distance.** At the first Think the AI runs Dijkstra over land cells from its base
  (`landDistances`), and extractor sites are limited by that walk rather than straight-line distance. A
  spot 200 away across a strait can be a 900-unit detour by land, which used to send builders (and the
  commander) toward the enemy.
- **Commander stays home.** Once a fabricator is finished, the commander only takes extractors within a
  250 walk of the base; fabricators take the far ones. The leash stays after the fabricators die (T9a).
  The AI never gives the commander army orders.
- **Army** (`attack`): the AI keeps a `soldier` per finished combat unit (sorted by ID, merged with each
  snapshot) with a role (home, wave, defend, retreat), its wave number, and the target of its last order.
  Launched waves are kept in `Player.active` (number, size at launch, raid target). Group *strength* is
  Lanchester's total health × total damage per second. Each Think, in order:
  - *Retreat* (T9a, AI-2): a wave pulls out (`CmdMove`) when it is losing (`broken`): below 0.4 of the
    strength of the enemies around it (250), or weaker than them with fewer than half the units it had at
    its last stop. It joins the nearest wave still marching behind it (`fallBack`), or else walks to a rally point
    100 from the base, toward the enemy (not the base itself, where the commander builds). Retreating
    units become home units within 150 of the base or when their move ends, so they merge into the next wave.
  - *Defend:* an enemy mobile unit within 300 of the base, or within 120 of one of the AI's structures,
    is a threat. Home, defend and retreating units attack-move at the threat closest to the base *that
    their weapon can hit* (T9b: per layer, so fighters go for bombers while land units go for raiders,
    and one command is sent per target). Units already heading there (target within 60) aren't
    re-ordered. A unit that can hit none of the threats goes back to home. With no threat left, defenders become
    home units. A *serious* attack (3+ enemy units within 300 of the base, stronger than the home,
    defend and retreat units plus turrets within 300) also recalls wave units, except those within 200
    of the enemy commander. Recalled units come off their wave's size, so they don't count as losses.
  - *March* (AI-2, `march.go`): a wave walks its land route in legs of 350 (`route`, from the walking
    distances to the target, one search shared by the waves after it) with the last stop 400 before the target. At each stop it waits until 80% of its metal has
    arrived, at most 25 s. If the enemies it knows of around that stop and the next are more than its own
    strength / 1.5, it waits for the next waves, which join it there, for at most 3 minutes per stop.
  - *Siege* (AI-3, `siege.go`): turrets within 320 of a wave that could hurt it are taken down first. Units
    that outrange the closest one shoot it, the others wait 40 outside its range; after 60 s everyone attacks.
    Turrets count toward "losing" only when they reach the wave.
  - *Memory* (`foes.go`): armed enemy units count for 45 s after they were last in view, unless the AI
    looks at the spot and it is empty; turrets count for as long as their ghost lasts.
  - *Launch:* home units leave as a wave (480 metal first, then what the AI earns in 60 s and at least
    1,000; every home unit goes; or half a wave after waiting 5 minutes). "Home unit" is a role, not a position: it includes units that still have
    move orders, such as a defender whose threat left or a retreating unit that came within 150 of the
    base or finished its move. Only home units whose weapon can hit the target's layer go (T9b), so
    fighters stay home as base anti-air; naval units are never home units (they are the fleet). They attack-move at the enemy commander, or the enemy structure closest to
    the base if it has none, unless the wave raids.
  - *Raid* (T9a): if the enemy's armed units and turrets within 300 of its commander (not counting the
    commander) are stronger than the wave, the wave attack-moves at the enemy extractor nearest to it
    that is ≥ 300 from the commander and whose own guards (within 150) are weaker than the wave. If none
    qualifies, it attacks the commander anyway. The raid target is re-planned at each re-aim once the
    extractor is gone.
  - *Re-aim* (every 5 s, per wave): wave units within 200 of the enemy commander get `CmdAttack` on it
    (focus fire, raiding or not). The others get a new attack-move at the wave's target only if idle or if
    their order's target is now more than 60 off. Units already on course get nothing, so commands aren't
    spammed (~0.2 unit-orders per Think in a full game).
  - *Fleet* (T9b and AI-5, `fleet.go`, every 5 s): naval combat units have their own role and never join
    waves, defense or retreats. Once 3 are ready they sail, and from then on every naval unit attack-moves
    within its own water body to the water closest to the wave target (the enemy commander) if that brings
    it into range, else beside the enemy building nearest to the fleet that ships can reach (`fleetTarget`),
    so they work their way along the coast instead of parking. A unit is re-ordered only if it is idle out of
    range and away from that water, or the place moved more than 25. When the last one dies, the next fleet
    waits for 3.
  - *Measured (T9a, 200 seeds):* 0 unfinished games (was 9), mean 11.9 min, sd 3.6 (was 12.0, 4.3), 7 over
    20 min. Over 30 seeds the AIs launched 364 waves and picked 457 raid targets; 846 unit retreats and 249
    unit recalls.
- **Air and naval (T9b).** Data-driven by the weapon `Targets` in `sim/defs` (`canHit(def, layer)`), not by
  unit names:
  - *Air factory* once there are 2 land factories and 5 extractors, or as soon as the enemy has armed air.
    Bombers (hit surface) join waves like any land unit; they fly faster and arrive first.
  - *Anti-air:* while the enemy has armed air units on the body (anywhere, not only over the base) and the
    AI has fewer air-capable combat units (finished or queued) than max(3, enemy air), every factory that
    can build an air-capable combat unit builds that first (air factory: fighter; naval factory:
    frigate). Turrets and land units can't hit air in the current defs, so this needs an air or naval factory.
  - *Naval factory* only if a water site within 300 of the base touches a land cell within a 450 walk of the
    base (so a builder can reach it) and its water body comes within 250 of the enemy commander's start.
    Water bodies are labelled once at the first Think (`waterBodies`, BFS in cell order). Otherwise the AI
    never builds one. In the 200-seed sweep 174 of 400 AI players built one.
- **Heavy weapons (AI-8).** What the AI learns, and what it does with it:
  - *Scouts* (`intel.go`): from minute 8 an air factory makes a Gnat, one at a time, that looks at the enemy bases and
    then at metal spots nobody has seen for a while. What only a scout ever saw is kept apart (`setAside`: `scouted`,
    `spiedOn`) and goes to guns, missiles and their defence alone. An army that acted on it lost 46 matches of 80: it
    raided extractors because the base looked strong, and built anti-air against aircraft that stayed at home. Only
    once the army has lost an enemy commander does it take a scout's word for where it is.
  - *Radar* (`radarSite`): one at the base at 90 metal a second, one at the front at 140, and one beside every gun that
    lacks it. A blip that hasn't moved for 10 s counts as a building worth 300 metal; waves go for those when they know
    of nothing else (`echo`).
  - *Artillery* (`guns.go`): a gun goes where it reaches enemy buildings the AI knows of that no other gun reaches
    (`gunSite`): beside its own structures, or on the way to an extractor or blip outside the enemy's base (`outworks`),
    out of every known turret's reach. The Artillery Turret from 100 metal a second, or earlier for a builder with
    nothing else to do; the Siege Cannon from 160, if it reaches an enemy base, and the AI aims it by hand (`aimGuns`).
  - *Missiles* (`nukes.go`): a silo from 180 metal a second, never before minute 10 or while enemies are at the base; advanced
    fabricators help with the missile. `bestStrike` weighs what a blast would take (a commander counts most) against
    the AI's own losses, twice, and leaves out what a known battery covers. A ready missile waits up to a minute for a
    scout to see the commander again. The silo makes an IPBM when the best target is on another body.
  - *The end of a planet (`breaker.go`):* late in a match (20 minutes), with 130 metal a second or, after 30 minutes, 80, no enemy
    commander to walk to at home, and one dug in on another body (seen there, or 6000 metal in buildings), the AI builds a
    unit cannon. It throws eight Maulers and four Foremen to the open place farthest from what it knows the enemy has there (never an easy one). They
    build a teleporter for the army first, then the Worldbreaker where they stand, and the factories at home wait meanwhile (`updateHold`). It spares a body where a
    friend is. Against an enemy's, on its own body, every wave goes at once and for it alone (`mustStop`), satellites take it
    first, and troops on another body too. In a long match it also no longer gives a planet up after three lost landers
    (`landersFor`), and lands the next ones as far from the enemy as it gets.
  - *Planets pushed into planets (`halley.go`, `mover.go`):* only in a system with a body that engines can move. From minute 20 (15 for
    Relentless and Absurd, more or less by style) and with the metal for all of a body's engines, the AI throws a crew at the cheapest one without
    an enemy commander and builds them there. It sends the body at the planet where the enemies have most, commanders first, when nothing else is
    in the way (`wayTo`), and never where a commander of its side is or where it loses more than they do. After minute 30, with all enemies on its own planet,
    it may leave and do that to its own. Against an enemy's engines: at home like against a Worldbreaker, elsewhere a landing, half the army
    through teleporters, laser satellites and missiles. An easy one does none of this.
  - *Leaving a planet (`leave.go`):* when something is on its way to the AI's planet, the commander goes to the safest other one through a
    teleporter or in an Orbital Transport, and the army after him. The AI goes on from there (`moveHome`) with what it knew. If two planets will meet on their orbits it has teleporters
    out ten minutes before; with nowhere to go it lands at the enemy's early and throws everything at his commander in the last seven minutes.
  - *Defence:* an enemy silo in sight or remembered, or anybody else's missile in the air, sets `alarm` for good: then an advanced
    factory comes at 60 metal a second and an Aegis Battery is the first thing its fabricator builds. Satellites go for silos first.
  - *Advanced ships* (`ships.go`): at 110 metal a second the naval factory makes one Shipwright, which builds the advanced naval factory
    in the same sea and then helps it along. That factory doesn't count for the land tier.
  - *At sea* (AI-10, `fleet.go`, `ships.go`): new ships wait at the harbor until three are there. Ships whose guns reach 200
    or more sail apart from the others, so a Dreadnought isn't held to a Sentinel's range. A squad that sees more than 1.6
    times its own strength (hit points times damage) within 300 turns back; submarines count only against ships with torpedoes.
    `pickShip` goes by the enemy ships seen in the last two minutes: Sentinels against submarines, Morays while most of the
    enemy's fleet has no torpedoes, up to a third of the AI's own. The advanced factory alternates Dreadnoughts and Abysses,
    with an Aerie for every fourth from 170 metal a second, and no longer builds Tempests against aircraft. A submarine seen
    near the base brings a Shipwright and two Torpedo Launchers.
  - *The Corona* (AI-10, `corona.go`): at 250 metal a second, with no other titan under way, the launcher sends up three
    Orbital Fabricators, which build one over the base. It attacks with the satellites. One at a time.
  - *Growing late* (`fabsWanted`, `advFrom`): up to three more fabricators, one for every 40 metal a second above 90, and
    from minute 18 the first advanced factory at 80 metal a second instead of 130. Before, a long match stayed at two
    fabricators and the basic buildings for good.
- **Placement is the sim's.** `canPlace` calls `placement.Check` (T12) with the snapshot's structures on
  its body, the same rules the sim applies, so its orders are never rejected for placement.
- **Measured (T9b, 200 seeds, before → after):** wins 98/102 → 95/105, unfinished 0 → 0, mean length
  11.9 → 11.9 min, sd 3.6 → 3.2, max 32.8 → 23.2, games over 20 min 7 → 6. Units built over all games:
  air 0 → 3033 (1173 fighters, 1860 bombers), naval 0 → 1105 (770 frigates, 335 destroyers); land combat
  units 31794 → 22784. 310 air factories and 174 naval factories (of 400 AI players).
- **Orbital (T9c).** Also data-driven: `launcher` is the first structure in the commander's menu that builds an
  orbital-layer unit; a *strike* unit (`isStrike`) is an orbital unit that can hit land or naval and isn't a
  transport (`CanTransfer`); anti-orbit is `canHit(def, LayerOrbital)`. Transports (the orbital lander) are never
  soldiers; since T16 the launcher queues them only for moon expansion (below).
  - *Launcher, late game:* a build-plan step after the naval factory: no launcher yet, ≥ 8 extractors, ≥ 2 land
    factories, ≥ 18 metal/s, and metal floating (over half of the commander's storage), so orbit starts on surplus.
  - *Laser satellites:* the launcher builds strike units while the economy gate (without floating) holds, at most 3
    finished + queued. Role `roleStrike`: never in waves, defense or retreats. `strike` (every 5 s) sends each one
    `CmdAttack` on its `strikeTarget` (T16, below), or attack-moves at the nearest enemy structure if there is no
    enemy commander; units already on their target aren't re-ordered.
  - *Counter:* `orbitThreat` = the enemy has strike units, or armed orbital units while the AI has orbital units.
    `wantAO` = the threat holds and the AI has fewer orbit-capable units (finished + queued) than the enemy has armed
    orbital units. Then the launcher step comes right after the opening (before farther extractors, no economy gate)
    and factories that can build an anti-orbit unit build it first (after fabricator and anti-air). `threats()` treats
    every enemy orbital unit on the body as a threat wherever it is, so home orbital fighters hunt the one closest to
    the base.
  - *Urgent-build priority (T19, `urgent`/`updateHold`):* the flow economy slows every build by the same factor when
    metal runs out, so a counter-launcher competing with the factories crawled (~7% speed in T15's scenario). While an
    orbital threat holds and the launcher is ordered (reserved) or unfinished, or it is up and `wantAO` still holds or a
    factory is building an anti-orbit unit, the build is *urgent*. Then, once metal demand exceeds income and storage is
    below 10% (of the commander's own 1,500), `produce` queues nothing but anti-orbit units (`Player.hold`) until storage is back above 50% or nothing
    urgent is left (the gap stops it flapping). Items already in a queue finish; holding sends no commands.
  - *Escorts (T19, `wantEscort`):* with the economy gate (`orbitReady`) the launcher builds an orbital fighter after
    each of its first satellites, up to 2 orbit-capable units (finished + queued, counter fighters included): laser,
    fighter, laser, fighter, laser. Before, fighters existed only against enemy orbit, so `escort` rarely had anyone.
  - *Skylances (`skylance.go`):* every player is shown an enemy's Orbital Launcher or Orbital Factory from its first moment (`Def.Announced`,
    `World.unitVisibleTo`), and so is the AI. It answers with one Skylance at its base; an easy one waits until the launcher is
    finished. From minute 12 (`skyUntil`) one that is lost isn't replaced. Its army takes the announcement for nothing: a launcher that nobody of its
    own has seen isn't among its enemies (`unseenPad`). Its own satellites stay clear of Skylances it knows of and of places where one was
    lost in the last 5 minutes, and raid the extractors that nothing guards (`stayClear`). From minute 15 its bombers stay out of the waves while a
    Skylance stands beside the enemy commander, and go at it together, 6 the first time and 3 more after each that failed (`openSky`).
  - *Guards (AI-5, `guard.go`):* the AI keeps two orbital fighters at home for every enemy satellite it has seen in the last 5 minutes (6 at
    most), and one against a launcher where Skylances are locked (the war). It builds its own launcher for
    them before its economy would ask for one, and `escort` never sends them out. Two fighters (600 metal) kill a
    satellite (4,000) in 14 s. Guards answer only satellites within 500 of the base and walk home after a chase. From
    minute 18 (`guardsUntil`) none are kept: with guards on both sides 1 game in 40 never ended. Before, the AI had as many fighters as armed enemies in sight, and they came late.
  - *When (`Driver`):* each AI thinks once a second, spread evenly over the ticks of that second. All of them on one
    tick, together with the paths their units then look for, made that tick up to 50 ms long on a large planet. `walk.go`
    keeps the edges of each planet's cell graph, so a search over 64,000 cells takes 5 ms instead of 17.
  - *Armies on other planets (TP-3, `gates.go`):* once an enemy shows up on a body where the AI has two extractors, and
    it makes 100 metal a second, the outpost's builder puts up a teleporter and a fabricator the other end at home. Every
    second `crossings` looks at each outpost: an enemy at one of its structures, or else the closest enemy structure it
    knows of there. If the troops there can't beat what guards that (1.5 times its strength), units waiting at home go
    through, as few as can, at least 5, and nobody while the base is under attack. They gather next to the far end, attack
    together, pull back to it when they are losing, and come home when nothing is left. The pair is linked only while
    somebody uses it, because it takes 2,000 energy a second; the AI builds no power plants for it, and units that
    can't get through within 90 seconds go home.
  - *Body filter:* `observe` drops every unit not on the AI's body from the home view, so units in transit (Body 0)
    and units on the moon are never contacts, army or structures (`TestAIIgnoresOtherBodies`). Since T16 they go to
    `observeOther` instead: the AI's landers in transit, and per other body its structures and the AI's builders.
- **Satellite targeting (T16).** `strikeTarget` picks, for each satellite, the enemy structure that is armed or builds
  units (turret, factory, launcher; by `dpsOf`/`Builds`, not by name) closest to the satellite, among those within 150 of
  its path to the enemy commander (the great-circle arc from the point below the satellite to the commander,
  `arcDistance`) or within 300 of the commander; otherwise the commander. A target it is already on keeps it while it
  still qualifies, so a moving satellite doesn't flip between targets. Every 5 s pass recomputes this from the
  commander's current position, so when the commander walks off, defenses near its new spot come first; a satellite
  whose target died (the sim drops the order) is re-aimed. Extractors and energy plants are never picked.
  *Spread (T19, `strikeTargets`):* the satellites are assigned together, in ID order. First each one on a target that
  still qualifies keeps it (unless a lower-ID satellite already kept it); then the others take their closest
  qualifying target nobody has yet. Only when every candidate is taken does a satellite double up (focus fire): on its
  current target if it qualifies, else its closest. So three satellites hit three turrets, and all three hit the last
  one. A satellite on its target is never re-ordered.
- **Escorts (T16, `escort.go`, every 5 s).** Data-driven: a *charge* is a strike unit or a wave unit on the air or
  orbital layer; an *escort* is a home unit on the same layer whose weapon can hit that layer (so it can fight
  whatever would hunt the charge): orbital fighters escort satellites, air fighters escort a wave's bombers. Ground
  units are never charges. Escorts are dealt over their charges in ID order (wrapping) and attack-move to the charge's
  current position (role `roleEscort`); one on course (aim within 60) or idle next to it isn't re-ordered. `defend`
  runs first, so with an enemy orbital unit on the body (always a threat) or an air threat at the base, the fighters
  defend/hunt instead; escorts don't count toward `homeStrength`. An escort whose charges are gone walks back to the
  rally point (`roleRetreat`) and becomes a home unit again.
- **Moon expansion (T16, `expand.go`).** Every other body is an `outpost` (terrain, locator, its own reservations, and
  per Think its structures, the AI's builders, extractors and turrets), so decisions stay per body. The expansion
  target (`target`) is the first other body with a land metal spot to spare where the AI has no builder yet, so the
  moon comes first and the farther worlds follow, one lander at a time (MP-1).
  - *Lander:* the launcher queues one orbital lander (the `CanTransfer` unit) when the economy is established
    (`orbitReady`), no lander is queued, waiting or in transit, and `target` finds a body: at most 3 are sent
    to each (a lost outpost is retried). It comes after fabricator, anti-air and anti-orbit, before satellites.
  - *Transfer:* an idle lander gets `CmdTransfer` to a land cell next to the outpost's best metal spot: the land spot
    with the most other land spots within 150 (ties: lower cell index), skipping spots with an enemy structure within
    150; it lands on the lowest-index land neighbor that isn't a metal spot.
  - *Outpost builders:* the fabricator it lands as builds extractors on free spots within a 500 walk (nearest first),
    and one turret near its extractors once it has 2. Site choice reuses the home code through `view`, a throwaway
    `Player` that sees the outpost as its own body (terrain, structures, reservations, walk distances cached per start
    cell), so `spotSite`, `baseSite` and `canPlace` (and PR #46's `placement.Check`) work unchanged.
- **Measured (T16, 200 seeds × 40000 ticks, moon on, before → after):** wins 97/103 → 103/97, unfinished 0 → 0, mean
  12.8 → 12.6 min, sd 3.7 → 3.5, max 30.1 → 28.5, stuck 6 → 7 (pre-existing commander/destroyer approach cases, none on
  the moon), no NaN or panic. Orbital: launchers 209 → 192, satellites 151 → 135, orbital fighters 66 → 67. 153 landers
  sent, 143 fabricators landed (in 143 of 400 player-games), 656 moon extractors and 106 moon turrets finished (0 before).
- **Measured (T19, 200 seeds × 40000 ticks, moon on, before → after).** From `simbench -seeds 1-200` and the
  env-gated `TestOrbitSweep` (`internal/ai/sweep_test.go`, ~6 s: `ORBITFALL_AI_SWEEP=1-200 go test -run
  TestOrbitSweep -v ./internal/ai`), which plays the same games and reports what simbench doesn't. Wins 93/107 →
  94/106, unfinished 0 → 0, mean 12.7 → 12.7 min, sd 3.5 → 3.6, max 26.5 → 31.4, no NaN/panic/stuck. Counter-launchers
  (started after the enemy had a satellite) finished 21 of 46 → 29 of 47, mean build 101 → 73 s (67.5 s is the
  commander's floor). Samples where two satellites shot the same structure 346 of 392 → 0 of 142. Orbital fighters 134 →
  275, satellites 199 → 176 (the launcher builds escorts in between), satellites destroyed before the game ended 47% →
  44%. Land combat units 23987 → 23657, land combat metal per player-minute −1.0%. "Only one side had satellites → that
  side won": 63 of 64 → 65 of 66, unchanged; the counter still comes too late (see TASKS).
- **Resuming abandoned factories (T9c, removed in T16).** T9c added `resumeSite` because the sim dropped a build order
  whose builder needed a second approach, leaving factories and launchers unfinished forever. T10 fixed that in the sim.
  Re-measured in T16 (200 seeds, with and without it): only 4 games' end ticks changed, same winners, identical
  mean/sd/max length and unit counts within a handful, so `resumeSite`, `trackProgress` and `stalledFor` were removed.
- **Measured (T9c, 200 seeds, before → after):** wins 95/105 → 99/101, unfinished 0 → 0, mean 11.9 → 12.0 min, sd
  3.2 → 3.2, max 23.2 → 26.7, no NaN/panic/stuck. 151 launchers, 111 laser satellites, 40 orbital fighters. Land
  combat units 22784 → 21389; land combat metal per player-minute −3.8% vs the same AI with orbit off.
- **No naval fabricators.** A naval factory never builds its fabricator: the AI's build sites are on land, so
  a naval fabricator would sit on its first order forever while counting toward the 2 fabricators.
- **Measured:** across 8 seeds, after 4 minutes: 5–8 extractors, a factory and 9–15 combat units (before
  the army logic; `TestAIBuildsEconomyAndArmy` still holds). AI vs AI costs ~13 µs/tick. AI vs AI ends
  (a commander dies) on all of seeds 1–8, between ticks 9953 and 23886 (8–20 min); seed 1 at tick 12969.

## Client (`internal/client`)

The client sees the world only through `TerrainData` and `DefInfo` (sent once at startup) and
`Snapshot` (every tick), and it acts only by appending `protocol.Command`s to `App.pending`, which
go into the next `Sim.Step`. It never imports `internal/sim`. **Pure vs raylib split:** every file
with real logic has no raylib calls and is unit tested (`selection.go`, `chassis.go`, `hud.go`,
`fake.go`). The raylib files (`input.go`, `unitdraw.go`, `hudraw.go`, `shader.go`, `planetmesh.go`,
`camera.go`, `app.go`, `pausemenudraw.go`) read input, draw, and call into them.

**Fog of war (G7, `fog.go`).** `cmd/game` hands the client a `fogView`, whose `Snapshot` is
`SnapshotFor(1)` (the full snapshot once the local player is eliminated or the game is over; `-fog=false`
turns fog off). The client darkens and desaturates fogged cells (`shadeFog`, 45% brightness, half
saturation) by rewriting the planet mesh's vertex colors (`planetMesh.applyFog`, `UpdateMeshBuffer` on
buffer 3) when the mask changes. The mask (`fogMask.rebuild`) comes from the local player's units in the
snapshot and their `DefInfo.VisionRadius` via `vision.Stamper`, once per `vision.Interval` bucket of ticks,
so it equals the sim's grid; no protocol field carries it. Metal spots stay visible. Units or projectiles
that vanish next to a fogged cell get no death/impact flash (`fogHidden`): they may just have left sight.

**Frame loop (`App.Run`).** Window with MSAA and vsync, a 60 FPS target, clip planes 1..20000 (raylib's
default far plane is 1000), and `SetExitKey(KeyNull)` so that Esc cancels menus first (MSAA, vsync, FPS cap, window size and fullscreen
come from the player's settings since U1). Each frame:
- `pollKeys` reads the pressed keys once; `menuKeys` handles Esc, Tab, F1, `ActNorth`, Space, the number row and Settings key capture and leaves the rest for `handleInput`;
- unless the pause menu is open, add the frame time to an accumulator and take fixed `1/TickRate` sim steps
  (at most 5 per frame). **Pausing is the client not calling `Sim.Step`** (U1): the sim has no pause
  state, the accumulator freezes, and the game resumes from the same tick;
- `interpolateUnits` with `alpha = acc/dt`;
- `demoMouse` (screenshot mode only), then `updateHover`, `projectShown`, then `handleInput` (or `pauseInput` while paused: the menu is modal);
- draw: planets (with their metal pads), units, selection rings, placement ghost, then the 2D HUD.

**Lighting (`shader.go`, S1: `sun.go`, `sundraw.go`).** One model for everything. The light direction is
per fragment, from the sun's position (`sunPosition`: the origin, or a fixed far point when the home planet
doesn't orbit). The terminator is a soft ramp (`terminator`), the night side has a cool ambient floor (0.15
planets, 0.22 units), and each body is a shadow-casting sphere (`occluders` uniform, up to 4; penumbra from the
sun's angular size), so the moon eclipses the planet and the planet shadows units in orbit on its night side.
`sun.go` holds a pure Go mirror of the shader (`sunLight`) for tests. `beginScene` sets the uniforms each frame
and `endScene` restores the flat studio light (old `sunDir`, 0.3 ambient) for icons and the lineup. The sun is
drawn first, unlit with additive glow shells and no depth writes; past the far plane it is pulled in along the
view ray at its apparent size (`sunPlacement`).
Two vertex shaders share one fragment shader:
- `litVS`, for the planet through `DrawMesh`;
- `litInstancedVS`, for units, ghosts and metal pads through `DrawMeshInstanced`. It uses raylib's
  `instanceTransform` attribute, and the normal matrix is an inverse-transpose so non-uniform chassis
  scales stay lit correctly.
- An `emissive` uniform (0..1, default 0) blends the light factor toward 1. `lighting.setEmissive` sets
  it on the instanced shader; the metal pads draw at 0.8 and reset it to 0 so units stay sun-lit.

**The night side** is lit by a moon that no body stands for: `moonlight` in `lookshaders.go` (Low and High) adds a
blue light from up high wherever the sun is down, stronger on what faces it so that shapes read, with the ground's
colors paled and the armies' kept. How much is in `sun.go`: `moonGround`, `moonPale`, `moonUnits`. Classic has only
its floors, `ambientTerrain` and `ambientUnits`.

**A match begins in daylight (`openingLight`, `sun.go`).** Starts are far apart, so one sun can't stand over all of them. For the first
three minutes the night side is as bright as the day (`openingSun` in `lookshaders.go`, from where the moonlight comes, with a day sky and
no shadows), and by minute 6 night has fallen there. It goes by the tick alone, so all copies of a match show the same, and the sim
knows nothing of it. Menus, staged scenes with `LookSunDir` and the view of the whole system keep the real light.

**Low air (`lowair.go`).** Aircraft fly 81 above the home planet, and a close camera looks along the ground, so they
would hang above the top of the screen. `updateLowAir` reads the camera once a frame and works out how high an
aircraft may be drawn to stay in the picture over the middle of the screen (`airShown`); `interpolateUnits` draws
aircraft there, and shots from or at aircraft, their hits and their explosions go through the same `lowered`. The sim
knows nothing of it, range and hits are as before, and from farther away everything flies at its real height.

**Alerts (`alerts.go`, `alertsdraw.go`).** A banner stays 8 s and keeps its place on the screen (`alert.slot`); more damage or losses
within 60 units go on the banner that is up. For 0.75 s after it has gone, or another has its place, a click there is still for it
(`alertTracker.gone`). Space (`lastAlert`) goes to the newest of the last eight places and then back through them (`back`); more news from the place it
shows does not send it there again.
Both go to the unit the alert is about, if it is alive and in sight, and leave the selection alone. An alert from between two planets
opens the solar-system view.

**Warnings (`warnings.go`)** are alerts of what is still on its way: an armed satellite within `orbitMargin` of having something of the player's in range, and
`armyLeast` or more armed enemies in one crowd within `armyNear` of a building or the commander, seen or on the radar. The same army is news again when it
has grown by `armyMore`, or after a minute.

**Launchers (`launchalert.go`).** An enemy's Orbital Launcher or Orbital Factory is an alert when its site is marked out and when it is finished, with
the name of what stops satellites if the player has nothing that does. Not an ally's, and not those that stand when a match begins. More from one
player within a minute is no news, and all of them share one banner ("and 2 more"); Space goes to each. On the map they are symbols, with a ring
until they are finished (`mapDraw.pads`).

**Jumps (`jumpTo`)** to alerts, groups, the commander and idle fabricators keep the camera's height above the ground (`eyeHeight`), not
its distance from the planet's middle: hills, the sea and another planet's size would change the first. What a jump couldn't reach (a
moon's view ends sooner) is remembered until somebody zooms (`keptHeight`). From the solar-system view the planet comes up as after zooming in.

**What lies under alerts and tooltips.** An alert's plate turns clear while a unit is under it. A click on it
goes to where it happened, whatever is under it; a box drawn from the plate, and an order that is armed, go through (`handleInput`). A tooltip comes up in the place around its panel that hides the fewest units
(`tipSpot`) and stays there until the pointer leaves the tile.

raylib v0.63 binds the names `vertexPosition`, `vertexNormal`, `vertexColor`, `instanceTransform`, `mvp`,
`matModel` and `colDiffuse` automatically. Materials *borrow* the shaders through `borrowedMaterial`,
which restores the default shader before `UnloadMaterial`, so a shared shader is never unloaded twice.

**Planet mesh (`planetmesh.go`, `hextiles.go`, V6).** Each cell is one flat-colored hex tile of
`geo.Dual`, built once at load and split into chunks of ≤65k vertices (16-bit indices), one raylib
`Mesh` each. Every tile has its own vertices, so nothing is interpolated between tiles. Colors are 7
discrete biome bands (`biomeOf`: deep/shallow water by depth, then beach, grass, hills, rock, snow by
height above sea level). Each face has a thin rim band with its own vertices, so `Settings.Graphics.TileOutlines`
darkens it by rewriting colors only (like fog). Two styles (`Settings.Graphics.TerrainStyle`, `-terrain`):
- `tiles` (a, default): a land tile is cut from the old smooth triangles (the kite of each triangle nearest
  its cell), lit with one smooth normal per tile, so the land *surface* is unchanged. Water tiles are
  flat at sea level, with a short wall where land meets them.
- `terraced` (b): every tile is a flat fan at `max(height, sea)` with walls down to lower neighbors.

`tileSurface` is the pure description of that surface: `at(dir)` (point, normal, tile), `ray` (picking:
128-step march plus bisection), and `lift(dir)`. The sim snaps units to the interpolated smooth surface,
so `interpolateUnits` and the placement ghost add `lift` radially to put units on the drawn tile (≈0
on land in (a); up to half a terrace step in (b)). The vertex colors are **unlit albedo** and the shader
applies the sun. Metal spots are instanced bright-gold cylinder pads at their tile's center, mostly
emissive so they stay easy to find from the default camera.

**Units (`units.go`, `models.go`, `chassis.go`, `unitdraw.go`) — V5 models.**
- `interpolateUnits` merge-joins `prev`/`curr` by ID and lerps `Pos` and `Forward`. New units are drawn
  where they spawn. `makeView` gives each `unitView`:
  - `model` (from `modelOf(def, chassis)`) and `xform`, the unit frame → world transform (`modelFrame`);
  - `ground` and `up`, used for rings;
  - `center` (the model's vertical middle) and `radius`, used for picking.
- **Models are data** (`models.go`, pure): `modelParts` maps each def ID to a list of `modelPart`s:
  primitive mesh (sphere, cube, cylinder, cone, wedge), `at` offset, `rot` in degrees (applied Z, then
  X, then Y), mesh-space `size`, and a `colorClass`. They are defined in the frame of a radius-1 unit
  (X = right, Y = up, Z = forward, origin on the ground) and scaled by the def radius. `compileModels`
  precomputes each part's affine and the model's bounding box. Color classes: `colTeam`/`colTeamDark`
  follow the owner; grey, dark, light and panel are fixed accents; `colBuild` (yellow nozzles, only on
  builders) and `colGlow` (cyan emitters) are drawn mostly emissive. A def without an entry (the fake
  stress-test defs) falls back to a real model of its chassis (`chassisFallback`). Tests check that every
  def in `sim/defs` has a model with ≥ 3 parts, team and accent parts, nozzles exactly on builders,
  distinct part lists, ground contact and footprint.
- The wedge mesh (`wedgeTriangles`) is built in code; the rest are raylib `GenMesh*` primitives at low
  segment counts (low-poly look).
- `unitRenderer` batches parts: `begin` / `add(model, frame, owner, ghost)` / `flush`. Each part goes into
  a bucket keyed by (mesh, palette color, finished/ghost), and each non-empty bucket is one
  `DrawMeshInstanced` call, so the draw-call count is bounded by meshes × colors × 2, not by units.
  Opaque buckets first, ghosts (under construction, 30%→100% size via `buildScale`) after. Measured at
  the 60 FPS vsync cap with 500, 2000 and 4000 fake units.
- `drawModel(def, chassis, frame, tint, mono, alpha)` draws one model immediately (a draw call per part),
  for holograms (V3, `mono`) and icons (U4).
- `chassisShapes` (one primitive per `protocol.Chassis`) is legacy: only the metal pads
  (`planetmesh.go`) still use it, through `instanceTransform`/`drawBucket`.
- **Model lineup** (`lineup.go`, `-demo-lineup`): every catalog def side by side at true scale on a flat
  plane with labels, drawn through the same batched renderer; orbit/zoom to inspect, works with
  `-screenshot` (and `-dist/-yaw/-pitch` for close-ups). `-demo-anim` is the same lineup animated with
  made-up motion (`lineupPose`); in screenshot mode its clock is frame/60, so `-frames` picks a moment.
- **Animations (`anim.go`, pure; A4).** Client-only. Every `modelPart` has a `group` (`grpBody` by
  default; `grpBase` tracks/wheels, `grpLegL/R`, `grpTurret`+`grpBarrel`, `grpTurret2`+`grpBarrel2`,
  `grpRotor`, `grpArm`), tagged in the model table with `in(group, parts...)` and `legs(part)`.
  `compileRig` gives each used group a pivot and axis (defaults from the group's bounds: hips for legs,
  vertical middle line for turrets; builder-arm pivots are explicit in `modelRigs`) and each turret a
  `restYaw` (where its guns point). Parents: turret/rotor/arm under body, barrel under its turret.
  - Per frame, `interpolateUnits` puts the snapshot-pair `speed`, signed `turn` rate and `backward` on
    each view; `animState.update` merge-joins the views with per-unit smoothed state (sorted by ID, no
    maps: speed, accel, turn, walk phase, building blend, time since last shot) and calls
    `computePose`. The pose is one affine per group plus mesh-space per-part effects: rotor spin (about
    each part's own mesh Y), barrel recoil (along the barrel's mesh Y), nozzle pulse (`colBuild` parts)
    and a muzzle-flash ball at each barrel tip. `unitRenderer.add(..., pose)` composes them while filling
    the same buckets, so animation adds no draw calls. Units under construction and idle structures get
    no pose (old path).
  - Motion by kind (`motionOf`): walkers swing legs and bob by speed; vehicles bounce and pitch on
    acceleration; ships rock; aircraft bank by turn rate, rotorcraft hover-bob; builders/factories
    swing, slew or slide their arm group and pulse nozzles while `UnitState.Building != 0`; the
    extractor's crossbars turn. `unitPhase(id)` desyncs time-based motion.
  - Firing has no event in the snapshot: `findShooters` attributes each new projectile to the nearest
    same-owner unit on its body (in `prev`) within `shotReach`, because the sim spawns shots at the
    shooter. Hitscan weapons aren't seen.
  - **Turret aim (A2):** `animInput.aiming`/`aimYaw[i]` (heading relative to the hull, + = right) turns turret i
    from its `restYaw`, and `aimPitch[i]` elevates its barrels about the turret's horizontal axis.
    `unitAnim.aim[i]` holds each turret's offset from rest; `stepAim` finds `WeaponTarget` among the
    frame's views (binary search, views are sorted by ID), aims from the turret pivot at the target's
    drawn center (`aimAt`), and `stepTurret` slews at `turretRate`/`pitchRate`, counter-turning
    against the hull's turn. No target, or one not in the snapshot (G7 zeroes hidden ones): hold
    `aimHold`, then `easeToRest`. grpTurret takes the short way through ±π; grpTurret2 (the
    destroyer's aft mount) stays within ±π of its rest, so it never swings through the bow.

**Build beams (`buildbeam.go`) — V4.** Drawn right after the units, from `UnitState.Building` (P1):
- `beamFor` gives one beam per build nozzle (`colBuild` parts of the model; a model without nozzles
  beams from its top) to the target's drawn center. A producing factory (`Building` == its own ID)
  beams to `factoryBuildPoint`, just past the front of its model, and so does a builder assisting a
  producing factory. No beam if the target isn't drawn or is on another body.
- `beamIntensity(eff, t)` uses the owner's `min(Metal.Efficiency, Energy.Efficiency)`: a steady 1 at
  full efficiency; below that at most 0.8, scaled by efficiency, with a flicker from two sines of the
  frame clock (`rl.GetTime()` plus a per-builder phase from its ID), deeper as efficiency drops. The
  intensity sets the beam's radius (30%–100% of 0.9).
- All beams are one instanced cylinder draw (`drawBucket(meshCylinder, ...)`, emissive 1).

**Selection and orders (`selection.go`, `input.go`).**
- `projectUnits` projects each unit to the screen through a `projectFunc`, so tests use a fake
  orthographic projection. Units behind the camera, or hidden by their own body, are not selectable.
  `hiddenByBody` (T13) tests whether the camera-to-unit segment passes through the body's sphere, at
  radius min(body radius, the unit's distance) − 0.5. So orbital and air units just past the limb, drawn
  against space, stay selectable. (The old test hid any unit whose surface normal faced away from the camera.)
  Units in transit (body 0) are never hidden and pick within 25 units (`pickRadius`), or by their icon.
- Click and box select:
  - a click is a gesture under 6 px: `pickAt` (screen distance ≤ the projected radius, with an 8 px minimum);
  - a drag is `boxSelect`;
  - shift adds;
  - clicking empty ground deselects;
  - only `localPlayer` (1) units can be selected;
  - double-click (G2): `clickTracker` sees two clicks within `doubleClickInterval` (0.3 s) and
    `doubleClickMaxDist` (6 px); time and position are passed in, so it is tested without raylib. The first
    click is an ordinary click. On the second, `doubleClickSelect` picks the friendly unit under the cursor
    and selects `sameTypeOnScreen`: own units with the same `Def` that are `Visible` and project inside the
    viewport rectangle (structures too). Shift adds. A drag disarms the tracker; a triple-click is one
    double-click plus a fresh click.
- `selection` is a sorted ID set. `prune` drops dead units and units that changed owner every frame.
- Right-click order:
  - decided by `rightClickCommands` (`rightclick.go`, pure and tested, T10);
  - enemy unit: `CmdAttack`;
  - own unfinished structure or factory with builders selected: `CmdAssist` for the builders, `CmdMove` to the
    click point for other selected mobile units; the cursor shows "right-click: assist";
  - one of the selected factories, with only factories selected: `CmdSetRally` with zero `Pos`, which clears
    the rally (one command per body, because the sim checks the body; cursor hint "right-click: clear rally point", T13);
  - terrain with only factories (no mobile units) selected: `CmdSetRally`;
  - terrain: `CmdMove` (shift = `Append`);
  - **A** then right-click: `CmdAttackMove`;
  - **S**: `CmdStop`.
- Selected units get a ring painted on the terrain (V1, see "Surface decals" below), and the drag box is drawn while dragging.
  A selected factory with a rally point draws a blue line to it and a flag (post and two rings) there (T10).

**Rockets (`liftoff.go`, `liftofffx.go`).** The rocket, its boosters and its shroud are models of their own (`lookgen/rocket.go`); the
launcher's group `Rocket` hides once it has left (`unitView.bare`). A satellite's builder marks joints (`lookgen/unfold.go`: `fold`, `leaf`,
`umbrella`), so `lookgen.Packed` can cut its model into pieces that fold up under the shroud and unfold again (`Kit.Pose`); the last pose is
the normal model. Only a unit that is launching is drawn in pieces. The boosters and the shroud are only a picture and burn up before they land.
The spent rocket is the sim's (`sim/rocketfall.go`, `Snapshot.Falls`): it lands `FallTicks` after it let go and hurts the units there, friend and foe, but no building.
`fallSpot` picks the closest spot beside the pad with no building or unit of the owner's side in reach, standing or on its way; where buildings
leave none, the rocket burns up. The client marks the spot with a ring
(`drawFalls`) and brings the picture of the rocket down on it (`stage.land`).
To see it: `-ai=false -fog=false -demo-stage launch`, with `-demo-launch-cam` (`fall` for the landing) and `-demo-launch`.

**What stands in a factory (`assembly.go`).** Every visible factory's `UnitState.Making` and `Made` say what is on its pad and how much
of it (enemies' too: it stands there for all to see, unlike their queue). `buildPads` has each factory's pad and where its floor ends.
- `queueMaking` puts the unit's model into the look's batches with M3 = `holoRising` + a height: the unit shader draws light up to there
  and nothing above. The build beams end at that height (`holoTop`). The classic look stretches its translucent parts instead.
- A unit in production is no entity, and a new one stands outside its factory from its first tick. `noteLeaving` finds the factory a new
  unit is from (`madeAt`), and `drawLeaving` draws the unit behind its real place on the way there: solid within `formTime`, then from the pad through the
  gate along where it has been since (`leaver.trail`), until it has caught up. Only the picture: the sim, shots and orders use the real place.
- What the unit cannon (`Holds`) finishes goes down the hatch in its pad (`noteLoading`), and is drawn again as a shot. Its model's trunnions and
  muzzle (`lookgen.UnitCannon`) match `defs.CannonPivot` and `CannonBarrel`; `stepAim` points it where the sim does, and `cannonBlast` is the shot.

**Build-queue holograms (`holograms.go`) — V3.** Drawn last in the 3D pass, from `UnitState.OrderQueue` (P1):
- `queueShown` picks the builders: the local player's, with orders, selected (or every one while Shift
  is held). `buildQueueItems` lists their `OrderBuild` entries in queue order and marks each as started
  (a construction site exists: the order's `Target` is in the snapshot, or an unfinished own structure of that def stands within 1 unit of `Pos`) or not.
- Unstarted items are drawn as holograms: the def's V5 model at full size, facing `Facing`. Every part
  goes into `holoBatch`, one bucket per primitive mesh (all parts share the green tint), flushed once with
  alpha 110, emissive 0.5 and depth writes off, so a frame costs at most `numMeshKinds` draw calls however
  many holograms are shown, and they never hide what is behind them. A site queued by several selected builders is drawn once.
- `queueChain` + `queueArc` + `decalBatch.polyline` draw the line builder → each item (sites and
  holograms) as great-circle arcs projected with V1's `projectPoint`, in one decal batch.
- Settings > Gameplay > Build previews (`GameplaySettings.BuildPreviews`) shows every builder's, the selected ones' or none.
- No client state: a started build turns into the normal construction visual, and a cancelled one
  disappears, on the next snapshot.

**Surface decals (`surfacedecal.go`, V1).** Shapes painted onto a body's terrain. Selection rings use them;
V2 order markers and V3 holograms are meant to reuse them.
- `planetMesh.surfaceAt(dir)` returns the exact point on the *rendered* mesh along a planet-local direction
  (the `geo.Locator` triangle, intersected as a plane, not an interpolated height) and that triangle's
  normal. Since V6 it asks `tileSurface.at`, the drawn tile face; the triangle path remains only for meshes
  built without tiles (GPU-free tests). `App.surfaceOf(body)` hands it out as a `surfaceFunc`, so the projection math is tested without a GPU.
- `projectCircle(surf, center, radius, n)` samples a circle on the tangent plane at `center` (at least
  `n` points, and never more than `decalStep` = 1 unit apart), moves each point radially onto the surface,
  and lifts it `decalLift` = 0.15 along the normal. `projectRibbon` returns paired inner/outer edges.
- `decalBatch` collects ribbon triangles for a frame and draws them in one immediate-mode batch with
  depth writes and backface culling off. Each vertex is pulled toward the camera along its view ray by
  `decalDepthBias(d)` = 0.4 + 0.006·d. That doesn't move it on screen, but it wins the depth test against
  the terrain under it at every zoom (no z-fighting), while hills and units in front still hide it.
  Ribbon width scales with camera distance (`decalWidth`, about 2.5 px, at least 0.6 units).
- Ring radius = def footprint × 1.3 for units and × 1.5 for structures (box corners stay inside).
  Orbital units, units in transit (body 0) and bodies without terrain get a flat, unprojected ribbon
  around the unit instead (`paintedRing` decides), in the same buffer.
- **The marks of a selection (`marks.go`, `decalcrowd.go`, `groundwalk.go`).** Order lines, rings, the outline of sight and the formation
  line are worked out on other cores: `startMarks` begins once units and camera stand for the frame, and `finishMarks` waits for them after
  the ground and the units have been drawn. In between nothing may change the units, the snapshot, the selection or the camera, and
  `gatherMarks` may call no raylib. Each mark is a `decalItem`; `decalCrowd.build` turns them into strips (pairs of corners, 16 bytes each)
  that hang together, so all of them are one buffer with one fixed index buffer (`stripBuffer`) and one or two draw calls. `groundWalk` finds
  their points on the ground by walking from the last one's triangle to the next one's (`groundTris`), which is mostly none or one step.
- **Panels, lists and texts (`panelbatch.go`)**: during a match's 2D pass (`App.draw`, from `drawInfo` to `drawTempo`) every quad is collected
  in Go and goes to the graphics card with one upload. raylib takes one corner at a time, up to three calls out of Go each. The corners are the ones raylib
  makes, so the picture is the same to the pixel. Quads with one texture share a drawing call unless something in between lies where they are.
  All 2D shapes go through `fillRect`, `drawPicture`, `softLine`, `faceText` and the others there; a test looks for raylib's own.
- **Icons, selection circles and bars on the screen (`overlaybatch.go`)** are one instanced draw call: an `overlayUnit` (52 bytes) for each
  unit, all from one small mesh, in the units' order. Drawn with raylib's shapes, icon and circle changed the texture for every unit, which
  made a draw call each. The circles of a selected crowd lie under all of its icons.
- **Which units have icons (`icondistance.go`).** As in Titans an icon lies on the model, which stays: a badge from near by, all there is to see
  from far away. Every unit gets it 260 world units from the camera (`iconDist`), times Settings > Gameplay > Icon distance, or always or never
  (Show unit icons). `markIcons` sets `unitView.icon` (0 to 1) every frame before `markTinyModels`; `iconMemory` keeps the last frame's answer by
  ID, an icon goes again only at 94% of the distance, and it fades in 0.18 s. From half on (`iconic`) the unit is clicked as an icon, an enemy also
  aimed at (`iconPick`). The size (`iconSide`, `unitView.iconPx`) depends on the kind of unit, the window and Settings > Gameplay > Icon size, never on the camera. A model up to
  a fifth larger than its icon isn't drawn (`modelTooSmall`). While the model stands out more, the unit keeps the bar over it; after
  that it is the icon's (`iconAlone`). `projectShown` finds the units' places on the screen, also for those who only watch.
- **Marks on metal (`metalmarks.go`).** The gold pads on deposits come from 420 units away on, or while something is placed on metal. `growMetal` keeps them
  at least `metalMarkPx` wide on the screen, at most five times their size. Settings > Gameplay > Metal marks: always, with a builder selected, never.
  `noteHolds` learns from the snapshot and its ghosts who has each deposit: the player's and allies' have no mark (`hostile` in `teams.go`), an enemy's a small one
  beside the extractor and its icon (`markAside`), all others the full one.

**Order lines (`orderlines.go`, V2).** Where own units are going, drawn through the surface decals.
- `orderChain` turns a unit's `OrderQueue` into legs (pure, tested): unit → first destination → second …,
  colored by kind (`orderColor`: move green; attack, attack-move, engage red; follow, assist blue). Target
  orders end at the target as drawn this frame. A target order whose `Pos` equals the unit's own snapshot
  position is on a hidden or gone target (fog filtering) and is skipped. Build orders draw nothing (V3 owns
  them) but move the chain to their site. Legs shorter than `orderMinLeg` get a marker but no line.
- `arcPoints` samples the great circle between two planet-local points (`Slerp`, at most `orderArcStep`
  = 4 units apart, at most 256 samples) and projects each with `projectPoint`, so lines hug the terrain and
  never cut through the planet. `decalCrowd.orderLine` adds the ribbon to the selection's marks.
- **A crowd's orders (`ordercrowd.go`):** from `orderCrowd` (12) units with lines on, those that start near each other and go to about the same
  place share one line, near markers of one color are one, and fights that units picked themselves are left out. So 500 units give a few
  lines instead of a fan over the whole field.
- `orderLinesShown` applies `Settings.Gameplay.OrderLines`: "on" = all own units, "selected" (default) =
  the selection, "off" = none. Identical markers and lines (a group moved together shares its destinations
  and waypoint-to-waypoint legs) are drawn once per frame (`orderSeen`).

**How the interface looks (`ui.go`, `plate.go`, `armor.go`, `projection.go`).** Two looks, chosen by
Ihsan: the menus before a match are drawn with light, the match screen and everything over it is armor
plate. `inMenus` says which one a frame is in, and the shared widgets (`widgets.go`: `uiPanel`,
`uiKey`, `uiButton`, `uiWell`, `uiTrack`) take that look, so a screen like Settings has both.
- **Text** goes through `drawText`/`measureText` or a face (`faceBody`, `faceBold`, `faceWide`), never
  `rl.DrawText`. The two fonts (Barlow Condensed and Michroma, both under the Open Font License) are
  embedded from `internal/client/fonts`, with their licenses, and made once per size.
- **Plates** are pictures made in Go from a `plateSpec` (shape, size, paint, wear) the first time they
  are needed and then drawn as one textured quad each, so a panel costs what a rectangle did.
- **Sizes** are those of a 1920 × 1200 picture, times `hudK` for the window: `px(v)`. The menus,
  tooltips and dialogs are laid out in the fixed pixels of a 1280 × 800 window and drawn larger as a whole in
  a larger one (`zoom.go`): inside `zoomed` use `winW`, `winH` and `cursor`, not raylib's.
- **Main menu**: `drawMenuMap` draws the coast, heights and grid of the planet's own terrain as lines
  over the side toward the entries. The lines are found once per planet and projected every frame.
- When a match starts the plates slide in (`comingIn`, `hudIn`). They are drawn moved; the rectangles
  that clicks go by are in place from the start.
- To look at it: `-window 1920x1200` opens any size, `-demo-tour -record DIR -frames 620` goes from the
  main menu into a match by itself.

**Build menu, placement, factory queue, resource bar (`hud.go`, `hudraw.go`).**
- **Keymap:** keys resolve through contexts, most specific first: `ctxPlacing` → `ctxBuildMenu` or
  `ctxFactory` → `ctxUnits`. Build-list letters come from the catalog `Hotkey`s. A factory letter shadows
  a global one; that's how later context keys work (P = fabricator in a factory menu, P = patrol with
  units selected): add a binding, no rewrite. Fixed bindings are keyed by `Action`, not by key: the key
  comes from the action map. Esc is not in the keymap (see "Action map, pause menu, settings").
  `ctxBuildMenu` has no fixed keys (there is no B key since U2); it is active while the menu is shown.
- `selectionRoles` splits the selection into builders (mobile units with `Builds`) and finished
  factories of the first factory's def. Builders are also grouped into one `builderTab` per def
  (`buildmenu.go`, U2), sorted by `compareSelectionOrder`: commander, other builders, combat units,
  structures, then by name. The selection panel (U4) reuses that order.
- **Selection panel** (bottom center, U4, `selectionpanel.go` pure + `selectionpaneldraw.go`): one
  box per def in the selection (`selectionGroups`, `compareSelectionOrder`), centered between the
  build menu and the corner with the map, wrapping upward when a row is full. Each box is the def's icon
  (one textured quad) and a count in the bottom-right corner. Icons are rendered once at startup
  (`newIconSet`, after the unit renderer): each def's V5 model, in the local player's team color,
  through the normal instanced renderer into a 128 px render texture with an orthographic camera
  fitted to the model's bounds (`iconCamera`), mipmapped and drawn scaled down. Click = narrow the
  selection to that def, or with one def go there; shift+click or right-click = remove that def. **Tab** (`kinds.go`) lights the
  picture of one kind after the other (`inputState.kind`) and opens its build menu or factory panel, as StarCraft's subgroups; orders still go to all. The panel counts as UI for
  clicks (no box select or orders through it).
- **Build menu** (bottom-left, U2): shown whenever the selection holds a builder, hidden otherwise.
  Its tiles are in three groups, Factories, Defense and Utility (`buildgroups.go`, `groupOf` by what a building does), the advanced ones last in each
  and in a darker blue (`advancedBlue`). A menu of one row has no groups; one of more than 24 tiles has eight in a row where the window has room.
  With two or more builder types it has a tab strip. The type shown is `inputState.kind`
  and falls back to the first tab when that type leaves the selection. A build order goes to every
  selected builder that can build it (`buildersOf`), whichever tab shows. Factories are not builders here: they keep the factory
  panel. Picking a structure starts placement.
- **Placement:** `placeEnv.place` does two client-side snaps, then calls `placement.Check` (T12), the
  same rules the sim applies:
  - metal-spot defs snap to the nearest spot within `metalSnapDist` (none in reach: rejected);
  - hovering the player's own unfinished structure of the same def (within two radii) snaps onto it
    ("assist");
  - Check: the center cell must be land, or water for naval structures; no great-circle overlap with
    structures on the body except the assisted one. Its `Reason` becomes the ghost's text
    ("overlaps <name>" for an overlap).
- **Ghost:** green or red with a reason. Left-click sends `CmdBuild` (shift keeps placing and sets
  `Append`). Right-click or Esc cancels.
- **Factory panel** (bottom-left, above the build menu when both show): click or hotkey sends `CmdQueueUnit` for 1, or 5 with shift.
  Right-click sends `CmdCancelQueue`. Counts are the totals over all selected factories of that def (their
  `UnitState.Queue`s concatenated). Each factory's `Queue[0]` + `QueueProgress` is a `factoryFront`. A row
  gets one green progress segment per factory producing it, side by side (T10, per-factory in T13,
  `factorypanel.go`). The header is three lines (name/count/queue/"N producing", queue controls, rally
  controls) on a panel background, clipped to the panel's width, so it never covers the 3D view.
- **Minimap** (bottom right; `minimap.go` pure and tested, `minimapdraw.go` raylib). Titans has a second camera in that corner, which
  draws the battle twice. Ours is a drawing of its own: each body is a ball of 10,242 points, colored once from its ground
  (`lookgen` `Surface.MapColor`), and units, metal spots, alerts and paths are points and lines on top.
  - `mapLayout` puts the bodies into a space of the map's own, on their real orbits but with sizes that can be seen, so that no body
    ever covers another. `systemEye` frames all of them, `globeEye` one. The balls are turned to the side that the big camera sees, up is up.
  - `mapEye.pick` and `mapEye.ground` turn a point of the map into a spot on a body. A left click or drag moves the camera there with
    `jumpTo` (which keeps its height), and the map stands still while the button is held. Right clicks and armed orders take that spot
    where they would take the ground under the mouse.
  - It is given the same filtered snapshot as the rest of the client, so what isn't scouted isn't on it either; ghosts and radar blips are.
  - It goes into a texture (`mapPainter`), new every second frame on High, every fourth on Low, and every frame with the mouse on it.
    The speed test times it as "map".
  - The compass in its corner (`drawCompass`) is drawn over the texture every frame, and the clicks on it aren't the map's.
- **Assist, Load and Unload** (`areahelp.go`) are order modes of their own, for a click or a circle. The simulation takes them for one target only, so the client
  shares a circle out: `assistArea` gives each builder the thing with the fewest helpers, then the other building sites, and a factory last;
  `loadArea` each empty transport the closest unit left, fighters before builders; `unloadArea` spreads the set-down spots over dry land.
- **Order buttons** (`commandpanel.go`, `commandpaneldraw.go`, `ordericons.go`): two columns of five beside the map, drawn from lines and
  shapes. Their names and keys are in the tooltip, and the line under the selection names keys as well.
- **Detonate** (`detonate.go`): the button sets the selected bombs off at once, without asking, as Titans' self-destruct. Its key is D when nobody
  selected has a special weapon or builds, else Backspace when no building is selected, else none (`detonateKey`). The same file warns
  of somebody else's that went off within 1.5 times its reach of the player's own, and says who stands in radiation.
- **Number row** (`bookmarks.go`): unit groups (Ctrl or Cmd saves the selection, Ctrl + Shift adds to it, the number alone selects it, twice within 0.4 s goes to its biggest crowd, `thickOf`) and camera spots (Shift
  saves, Alt goes back; a spot holds the body, or that it is the system view). Client state only: neither the sim nor other players
  hear of them, and `swapGame` and `restart` clear them.
- **An armed order given with Shift** stays armed until Shift comes up (`inputState.orderGiven`, `shiftUp`).
- **Resource bar** (top center): stored/capacity, income and demand, and "LOW METAL: builds at N%" when
  `efficiency` (same formula as `sim/econ`) is below 1. The bar and the rate have Titans' colors (`gaugeOf`): blue while the
  storage is full and nothing more fits in, green, yellow below 60% while more goes out than comes in, red below 30%.
- UI rows swallow clicks, so they never reach selection or orders.

**Hover.** Each frame `updateHover` picks the mouse ray against every body's visible surface with
`geo.RaySurface` and draws a marker. The overlay shows the cell, land/water/metal, and the height relative to
sea level. A unit in front of the terrain hit takes precedence, and the overlay names it.

**Combat visuals (`combat.go` pure and tested, `combatdraw.go` raylib).**
- **Projectiles:** `interpolateProjectiles` merge-joins `prev`/`curr.Projectiles` by ID and lerps them,
  the same way units are interpolated. A shot only in `curr` was fired this tick and is drawn where it is,
  pointed at its `Target` unit's interpolated center (`App.unitLocal`, a binary search over this frame's
  unit views), so it is a streak from its first frame; with no target (gone, other body) it is a blob.
  A shot only in `prev` has hit and is not drawn. Every shot is lifted along its up vector to at least
  visible ground + 2 (`projectileClearance`). Since C1 sim shots start at the muzzle and follow the
  surface, so the lift rarely applies (a miss sinking toward the ground). They're drawn as sphere-mesh streaks (tip at the position, 12 long, along the travel
  direction), with one `DrawMeshInstanced` per team and the team color mixed toward white, at emissive 1.
- **Bars (2D pass, `drawBars`):** these reuse this frame's `input.projected` (visibility and screen radius),
  so they cost no extra projection. A health bar (green→yellow→red, `healthColor`) shows when the unit is
  selected or damaged. A blue build bar shows while `Built < 1`. Health grows with build progress, so a
  construction site counts as damaged only below `Built × MaxHealth`. The bars sit above the projected disc
  in screen space, so they work at any camera pitch. Unselected units lose their bars near the limb
  (surface normal vs. direction to the camera below cos 0.25, `barMinFacing`) and past 3.6 body radii
  from the camera (`barMaxDist`; the default camera sees the near side at 2.2-3.0 radii, so this only
  bites when zoomed out); `barsCulled`. Measured at the vsync cap with 3000 fake units, half of them damaged.
- **Flashes:** after each sim step, `noteSnapshot` → `spawnEffects` adds an orange death puff for each unit
  ID that vanished and a pale impact for each projectile that vanished, as big as its splash
  (`ProjectileState.Splash`). Low and High burst by what fired it (`From`), where its last tick of flight would have
  taken it (`shotInfo.landing`). They're client-only, capped
  at 256, aged by frame time, and drawn as translucent immediate-mode spheres. Dead units just drop out of
  `interpolateUnits` (it iterates `curr`), so there's nothing to glitch.

**Fake units (`fake.go`).** `-fakeunits N` adds client-only units of every chassis (owners 1 and 2)
to each snapshot the client reads. Their IDs are ≥ 2^30, so snapshots stay sorted and the sim
drops orders that name them. Half of them are damaged, so the health bars get stress-tested too.
`fakeSlots` picks each fake's home once at startup from a 2N-point Fibonacci lattice, on terrain its
layer allows (naval on water, land units and structures on land, air anywhere; at most 64 probes, else
the plain lattice point). Air fakes circle the Y axis; land and naval fakes sway ±0.03 rad around home
and hold still on ticks where the sway would leave their terrain.

**Game over / spectating (`gameover.go`).** Once `Snapshot.GameOver` is set (or the local player is
eliminated while others fight on), `handleInput` hands over to `spectatorInput`: the selection, build
menu, placement ghost, factory panel and attack-move are cleared, no commands are queued, and only
Esc (pause menu, since U1) and Enter (restart, the `ActConfirm` action) do anything. The camera still works. The panel and Enter wait
`overWait` (4 s, `overShown`), so that the commander's explosion can be seen. Restart is **Enter**, not a letter:
letters are reserved for hotkeys and R is the factories' raider key. `Config.Restart` (set by
`cmd/game` to a fresh `newGame` with the same seed and AI) supplies the new Sim; `App.restart` resets all
per-game client state and keeps the planet meshes, catalog and camera (same seed, same planet). Without
`Config.Restart` the overlay only offers the pause menu (where Restart Match is disabled).

**Graphs after a match (`graphs.go` pure and tested, `graphsdraw.go`).** A page over the game-over panel, by its button or G, with four graphs from
`Snapshot.History`. `historyShown` is the one rule on when: the match is over, or the recording of one that was left ends. A player who is out
early gets the unfiltered snapshot, history included, but not the page. `graphStory` puts in words since when the winner earned more and had the larger army.

**List of solar systems (`systemsmenu.go`).** `mmSystems`, "System creator" in the main menu and "Load" in the setup and the lobby, as in Titans, whose designer
opens on a list too. Two pages, saved and premade, a map of the one that is picked, and New system, Edit, Rename, Delete and Play. `matchScreen` says whether it was opened
for a match that is being set up: `useSystem` goes back there with the system, or else opens a new setup. What the designer has that isn't saved is a row of the
list (`systemRow.draft`), so leaving the designer loses nothing. A premade system is edited as a copy with a free name. A file that can't be read is counted, not hidden.
The list in the setup screen has the saved systems first.

**Solar system designer (`designer.go`, `designsliders.go`, `designpreview.go`, `designerdraw.go`; PD-2 to PD-4).** A main menu screen (`mmDesign`) over
the list of systems that edits a `planetspec.System`: one button per body (`designer.body`), a type for each, and pages (`designTab`) of sliders. `designSliders` is one table of all
numbers; a slider says which page it is on, what it can be, and which types it says nothing about. A slider is as wide as the panel, and its number can be typed
(`entering`, `entry`). `change` settles the orbits from the system as it was when the slider was taken (`grabbed`), so dragging back and forth moves nothing for good. After each frame `remember` puts what changed on
the undo list; systems are plain values, so a step is a copy. `orbitMap` is the map of what circles what, in order but not to scale; a click on it picks the body.
The Place page (`designplace.go`, PD-5) has the tools: `place` is a frame of the mouse on the planet, `brush.stamp` what would be placed, and a stroke is one step to undo. Outlines show what isn't on the drawn planet yet.
The body beside the panel is the real one: `designPreview` asks
`Config.PreviewPlanet` (`sim.Preview` of the setup's own config) on another core, one at a time and always for the newest
values, builds the meshes there too (`buildPlanetMesh`, `buildLookBody`), and only the upload happens in the frame. What a
match there would be like is known first. New landscape picks a seed, and the same work tries up to 12 more until a match works on one (`found`). Until the new planet is ready the last one stays, and leaving the menu drops the work.
`showDesign` swaps it in with a `stillSim`, a world with one body and nothing on it. Another body than the first is shown without asking about the match again, because only the home planet decides that, and another orbit makes no new planet (`nowhere`).
A drag beside the panel turns the planet freely, over the poles too, and the wheel goes closer; the sun goes
with the camera (`turnMenuPlanet`), so the side in view is lit, and `besidePanel` shifts the camera off the panel. Planets are
saved in `planets` beside the settings file. Replacing a saved planet, saving one under a new name (rename it, or keep both?), and opening another one or quitting
from the main menu with unsaved changes, puts a
`designQuestion` in place of the buttons, and nothing else works until it is answered. Start asks `PreviewPlanet` again, since the seed or the number of players may
have changed, and shows why when a match wouldn't work.

**Setup screen (`skirmish.go`; G11, MN-1, MN-2).** `GameSetup` holds the choices, `setupUI.update` changes them from one
`wInput` without raylib, and `drawSetup` draws the result. `Slots[i]` is player i+1. The filled slots are always the
first ones (`removePlayer`), because player IDs have no gaps, and only slot 1 can be You, because the window controls player 1.
`GameSetup.New` with `Planets` and `Size` asks for a new system (`GameSetup.System`); a stepper picks how many planets. There are `MaxSlots` (32) slots.
**Teams as cards (`teamcards.go`).** One card for each team (`TeamCount`, empty ones too), its players in it, after the armies in the lobby of Titans. `teamUI` has the widgets, the cards scroll when there are more than fit (`area`, `scroll`; the wheel, the bar, or moving with the keys), and the stepper over them adds and takes computers (`more`, `fewer`). `seats` says who is in each
slot, and `settle` gives whoever has no team one of their own. The setup screen changes `GameSetup`; the host's lobby notes `lobbyChange`s, which go to `netplay.Host.SetSlot` after the teams have been sent.
Tab goes through what is there in the order it is seen (`setupUI.order`). Teams of one are no teams for the simulation (`Together`).
`cmd/game/setup.go` turns a `GameSetup` into a `sim.Config` (`setupConfig`) and builds the match with one AI per other player (`newMatch`).

**Tempo (`tempo.go`).** Against the computer the player can hold the match without a menu, or play it at 0.5, 2 or 4
times the speed. Only `Run`'s clock knows: the simulation gets the same ticks, so saves and replays don't. While it is held a
frame that gives orders plays one tick, so that their lines, sites and queues are in the snapshot, and in a save. With others
in the match, in a lesson and during the landing there is none of it. `tempo.calm` ends a hurry when something can lose the match.

**Circles of reach (`ranges.go`).** Selected turrets, a turret in hand and, fainter, its neighbors show how far they shoot. A selected bomb (`DefInfo.Trigger`) has a red one for what it would take, and an armed attack order a faint one under the mouse.

**Action map, pause menu, settings (`actionmap.go`, `settings.go`, `pausemenu.go`, `pausemenudraw.go`; U1).**
- **Action map:** every keyboard input goes through `ActionMap` (Action → raylib key). `actionDefs` holds each
  action's stable settings name, label, default key and whether it moves the camera (camera actions refuse
  letters). Rebinds take effect at once and are saved. Conflicts are allowed but warned about in Controls.
  To add an action (G9 Delete): a constant, an `actionDefs` entry, and a case where keys are dispatched.
  Build and factory letters are not actions: they are catalog data (`Hotkey`). Shift is a modifier.
- **Esc priority** is the pure `resolveEsc`: key capture → changes not applied (keep editing) → Settings (back) → pause menu (resume) → dialog →
  placement → submenu → attack-move → deselect → open the pause menu. Esc never quits; Quit to Desktop does.
- **Pause menu:** Resume, Settings, Restart Match (the game-over restart path, `App.restart`), Quit to Desktop,
  plus Save Game and Load Game (see "Saved matches").
- **Settings:** tabs General / Graphics / Audio / Controls / Gameplay, built from `settingItems` (toggle,
  choice, slider, key rows). `Settings` is JSON at `os.UserConfigDir()/orbitfall/settings.json`
  (`Config.SettingsPath`, empty in screenshot mode so captures don't depend on the machine). A missing file
  gives defaults; a corrupt one gives defaults and a logged error; values are clamped/validated by `normalize`.
  Applied now: camera rotate/zoom speed, invert zoom, edge panning, window mode (below), resolution, vsync,
  FPS cap, health-bar mode (`unitBars`), UI scale (the match's panels, `hudScale`). Saved only: audio, order lines (V2);
  MSAA after a restart.
- **Apply** (`settingsdraft.go`): the panel edits a draft, a copy of the settings. Apply changes hands all of it to
  `changeSettings` at once; leaving with changes asks (Apply changes, Discard, Keep editing). A new row needs nothing for this, as long as its value is
  in one of the tabs' own structs (or `Settings.Effects`, `Keys`).
- **No hitches:** panel and button pictures (`plate.go`, `visor.go`) are worked out at their edges only and copied in between, on all cores;
  when there are too many, those not drawn for longest go (`staleTextures`), never the ones on the screen. `-settings-tour` times every stop.
- **First launch** (`firstquality.go`): with no settings file yet, the main menu's frames are timed (work only, on High
  with all its pixels) and the quality saved as High or Low.
- **Player colors** (`teamcolors.go`): `teamColors` holds one of two sets; changing it loads the renderers again.

- **Window mode** (`windowmode.go`): windowed or borderless, on Windows also fullscreen. raylib never changes the monitor's
  resolution, so its two full screen modes are the same window; only on Windows does its size matter, because a driver may
  give the whole screen to a window exactly as large as the monitor. Borderless is one line taller there. Older settings files
  have `fullscreen` (true or false) instead; `normalize` turns it into a mode.

**Camera (`camera.go`, `camglide.go`, `camdrag.go`, `focus.go`).** Orbits the focused body: the arrow keys and screen edges move the view, the wheel
zooms, speed scales with altitude but levels off far out (`panRate`). It copies Titans' camera as far as that could be measured; where each number is from
stands in `ASKS.md`, "The camera". **The lean** (`leanAt`): straight down until 400 units over the ground, about 43 degrees at the ground, by the height and
not by the planet's size, so the horizon stays out of view. `Tilt` is a least lean for staged pictures and the menu, `TiltOff` one on top (the drop).
**Weight** (`camGlide`): notches of the wheel wait in `zoom` and pixels of a drag in `drag`, and two thirds of either are done every `camLag` (55 ms), at any frame rate.
A drag let go of on the move runs out with the friction (`spinOn`, Settings > General > Camera friction, Titans' 0 to 50). Whatever puts the camera somewhere else calls `stopCamera`.
A notch is a factor of 1.15 in height, in and out, over a planet and between them (`zoomNotch`). `wheelSense` makes notches of what macOS sends: a mouse wheel's lines are sped up
by the system (a tenth for a slow notch, ten for a quick one), a trackpad sends pixels, and raylib passes both on as one number.
Zooming in keeps the ground that was under the mouse when the wheel began to turn there (`planetGrab.zoomIn`).
An alert about a fight on the planet in view is flown to (`camFlight`, half a second, most of it at once); every other jump is a cut, and taking the camera during a flight lands it at once.
Zooming out, and in beside the planet, stays over the middle, as in PA. There is no limit at the poles (Ihsan wants none; F1 and camera spots are the way back).
Moves on a sphere turn the view a little with every loop. `heading` (`camheading.go`) remembers where up pointed on the ground and takes that turn out
again, from the arrows, the edges, the drag and the zoom alike; it knows no north, so the poles are like any other place. The edges go half
as fast as the arrows, start gently and have a top speed.
**North up** (`north.go`): one key (`ActNorth`, the one left of 1; Titans' N builds things here) or a click on the compass turns the camera about its
own middle until north is up, eased over a quarter to half a second (`northTurn`). It is one turn and holds nothing; a jump or a saved view during it ends it,
and within a degree of a pole, where every way is up, it only says so. In the view of the solar system it turns that camera (`viewCam`).
**Letter keys are never camera controls.**
- **Middle-drag** (`camdrag.go`) turns the planet by what the mouse moves, 1.3 times as far as in the middle of the screen (`dragPace`, `push`), wherever on it
  the mouse is, so nothing leaps at the rim or beside the planet. In the system view the camera slides at the depth of the body under the cursor.
- **Into the system view and back** is one zoom: the free camera begins where the planet camera was and is drawn at once (`camera3D`); only a jump out of it is blended.
- **Zooming between bodies** (`systemcam.go`): `pickZoomBody` takes the front body under the cursor, else one just beside it, else the
  one nearest the middle. `zoomHold` stays with that choice until the cursor or the camera is moved, and only that body takes the focus
  (within `planetExitZoom` radii), however close the way goes by another one. Scrolling in on another body in the planet view does the same.
- The system view draws the seas too, so its near clip plane moves out with the distance to the nearest body (`systemNear`): with a
  fixed one the sea bed would show through.
- **Focus body (T7a):** `App.focus` starts on the body of the local player's first unit (`Config.Focus` /
  `-focus N` overrides it). **Ctrl + Tab** cycles through the snapshot's bodies, and Tab alone does while no more than one kind of unit is selected.
  `Orbit` is a trackball that crosses the poles upside down. Matches start with north up (`startView`); F1 is `App.resetView`, which selects the commander when nothing is.
  The camera target follows the focused body's interpolated position every frame. `OrbitCamera.Reframe` keeps the
  distance as a ratio of the body radius and resets the zoom limits.
- Ground picking (`updateHover`), unit hover (`pickUnit`) and click/box selection (`hideOtherBodies` after
  `projectUnits`) only see the focused body, so every order and placement targets it. Every body is still
  drawn. The HUD line names the focus (`planet 1`, `moon 2`) and its terrain stats.
- **Multi-body drawing:** one `planetMesh` per `TerrainData`, drawn at its body's interpolated system
  position. Units, rings, projectiles and effects are drawn at `bodyPos(body) + local`. Bodies after the
  first get a grey land palette (`moonLand`). The moon orbits 2000 from home, so the farthest view (6 radii from
  the focus, plus the orbit) stays well inside the 20000 far plane.
- **Transfer (T7b, `transfer.go`):** no new key. The selection survives Tab, so the player selects landers
  (`DefInfo.CanTransfer`), Tabs to the moon and right-clicks a land spot there: selected transfer units on
  another body get a `CmdTransfer` to that spot, and the usual move command goes out for the rest. With Shift, those whose
  orders take them there already get the move behind the trip (`headed`).
  A HUD line under the selection count says what to do, or how many are on their way and when they are there.
- **Trips (`trips.go` pure, `tripsdraw.go`):** every ship between two planets, the enemy's too, is its icon on a line in its
  player's color that leads to where it comes out, the enemy's only to the planet. Ships that fly together are one `trip` with
  one text ("5 ships to moon 2, 14 s") and at most nine lines (`lined`); icons that would cover each other are left out. The
  icons go out in one instanced draw call (`App.overlay`). Near by the ship itself is drawn, turning into its way
  (`tripPaint.turnTo`) with its engines at full power (`lookFX.voyage`). The small map has the same lines. `alertTracker.arrivals`
  warns of enemies on their way to a planet where the player has something, and the warning counts down.
  `-demo-trips N` stages one.
- **Landing preview (T13):** while selected transfer units are on another body and the cursor is on the
  focused one, `placeEnv.transferLanding` mirrors the sim's `landable`. The only transfer def lands as a
  bot, so the cell must be land (`DefInfo` has no `LandsAs`). A water cursor snaps to the nearest land cell
  within `landSnapDist` (40). A ring/post ghost is drawn there, green or red, with a line from the cursor
  when snapped, and a cursor hint. Right-click sends `CmdTransfer` to the previewed spot, or no transfer
  when it's red (it used to be dropped silently by the sim).
- **Off-screen body markers (T13, `bodymarker.go` pure, `bodymarkerdraw.go`):** for each body other
  than the focus whose center is off screen, an arrow sits on the screen edge (inset 36 px, above the help
  line) toward it, labelled with its name and the distance from the camera to its surface. `edgeMarker`
  uses the projected point when it's in front of the camera, and the camera frame's right/up components
  when it's behind (raylib mirrors those).

**Flags on `cmd/game`.**

| Flag | What it does |
|---|---|
| `-seed` | world seed |
| `-moon` | add the second body (default true) |
| `-bodies n` | planets and moons, 1 to 4 (default 0: as `-moon` says) |
| `-focus N` | body the camera starts on (default: the local player's start body); Tab cycles in game |
| `-ai` | computer opponent for player 2 (default true) |
| `-yaw`, `-pitch`, `-dist` | initial camera; `-dist` is in planet radii |
| `-screenshot path` | render `-frames` frames (default 30), save a PNG, print the average frame time, exit; keyboard input is ignored |
| `-demo-place def`, `-demo-target metal\|water\|land` | script a screenshot: select own units, place `def`, put the cursor on such a spot |
| `-demo-factory` | with `-screenshot`: before the window opens, `cmd/game/demo.go` has the commander build a bot factory (protocol Commands through `Step`, sim run forward until it's finished), queues 6 units, aims the camera at it unless `-yaw/-pitch` are given, and the client selects only the factory so its panel shows |
| `-demo-factories N` | with `-demo-factory`: build N bot factories (default 1); 2+ shows the multi-factory panel |
| `-demo-battle` | with `-screenshot`: before the window opens, an extra AI plays player 1 (protocol Commands through `Step`) until 9+ projectiles are in flight near one spot, then the camera aims there (`-dist 1.5` unless set) |
| `-demo-orbital` | with `-screenshot` (and `-ai=false`): before the window opens, `cmd/game/demo.go` has the commander build an orbital launcher, which builds 3 orbital fighters and a laser satellite. They spread out above the base, the camera looks across them (`-dist 2.2` unless set) so they stand off the limb, and the client selects only orbital units |
| `-demo-air` | with `-screenshot` (best with `-ai=false`): `cmd/game/demoair.go` has the commander build a bot factory and an air factory, both rally to one point, 4 raiders and 2 fighters + 2 bombers gather there, and the camera is tilted 1 rad off that point so it sits near the limb at the default zoom and air altitude shows in profile (G4) |
| `-demo-shots` | with `-screenshot` (best with `-ai=false -dist 1.35`): `cmd/game/demoshots.go` spawns a defense turret, a tank and a heavy bot in a row beside player 1's commander, with unarmed enemy bot fabricators 70 across, and runs until 3+ shots have just been fired, so the capture shows them leaving the barrels (C1) |
| `-demo-transfer transit\|landed\|ready` | with `-screenshot`: before the window opens the commander builds a launcher, it builds a lander, and the lander transfers to a land metal spot on the moon. `transit` stops halfway and frames home, lander and moon (`-dist 10` unless set); `landed` waits for the landing, orders an extractor on the spot and runs 4 s (add `-focus 2`); `ready` stops before the transfer, for the landing preview (`-focus 2 -demo-target water -ai=false`) |
| `-demo-beams full\|low` | with `-screenshot`: `cmd/game/demobeam.go` has the commander build a bot factory, which makes 2 fabricators then raiders; the commander starts a vehicle factory, one fabricator assists it and the other assists the bot factory. `full` stops while all four beam at 100% efficiency, `low` once metal is empty and efficiency is below 60%. The camera sits 0.1 rad beside the builders, so the cursor's hover marker misses them (V4) |
| `-demo-gameover victory\|defeat\|draw` | with `-screenshot`: kills the losing commander(s) directly (screenshot-only sim write) so the game-over overlay shows; camera at player 1's start |
| `-fakeunits N` | rendering and selection stress test |

`simbench` prints the `-yaw/-pitch` that center each commander.

**cgo gotcha.** Pass raylib a pointer to a standalone `rl.Mesh`, never `&someStruct.mesh`. cgo checks
the whole allocation behind the pointer, and a struct that also holds other Go pointers panics with
"Go pointer to unpinned Go pointer".

## Multiplayer (`internal/netplay`, `internal/netmatch`)

Host-clocked lockstep. Every computer runs the whole simulation, computer players included. Only orders
cross the network, so the size of an army costs nothing: a thousand units told to move are one order of
about 2 KB.

- **The host** (`netplay.Host`) runs inside the hosting player's game. It has the lobby (32 slots, `MaxPlayers`: open, closed,
  AI or a player; ready; start) and then the clock: every 50 ms it closes a turn, one tick and the orders that came
  in since the last, stamps each order with the player of the connection it came in on, and sends it to everybody.
  The host's own player is a client like the others, over a pipe.
- **A player** (`netplay.Client`) plays the turns in order, one `Step` each, and sends orders at any time. They come back
  in one of the next turns. Nobody waits for anybody's orders, only for the slowest computer: each reports how far it is, the
  clock slows down from 25 ticks behind and stands still at 60.
- **Staying the same:** every 100 ticks each computer sends a hash of its state. The host's counts: a
  computer that disagrees is out, and the match goes on without it. Before that, joining compares `netmatch.Check`, a hash of
  the unit table and of a short battle, so two different versions don't start a match at all. The host words the refusal (`otherVersion`), so an older copy too says who has to update.
- **Leaving** is `CmdSurrender` in the next turn: the commander blows up, on every computer in the same tick. The same goes for a
  computer that holds everybody up for a minute. A connection that breaks, or is silent for 15 s, keeps its place ("Coming back"). The host may leave as well (below).
- **Nothing that arrives is trusted**, on either side: messages have a size limit and turns a number, numbers have ranges (no
  NaN), names are cut to what the font has, a unit is named once per order, and a player has 10,000 units' worth of orders per turn. `FuzzCommand`,
  `TestHostileGuests` and `TestHostileHost` try it; `TestAnyOrdersAreSafe` gives the simulation random orders.
- **What isn't protected:** every computer knows the whole world, so somebody who changes their copy of the game can look through
  the fog of war.
- `netplay` knows only `net.Conn`, `protocol` and JSON settings it doesn't read; how the computers find each other is `connect`'s job (below).
  `netmatch.Game` is the simulation on the other side: a `Step` plays the next turn. `cmd/netbench` plays whole matches between processes.

### When the host leaves (`netplay/handover.go`, `netplay/links.go`, NET-4)

Every computer has the whole match, computer players included, so what goes with the host is the clock, the connections and the
orders on their way. Another player's computer takes these over. There is no server and no vote in the usual sense; what counts is that everybody
who plays on has the same turns.

- **Connections beforehand.** As soon as two guests are in a lobby they connect with each other (`JoinConfig.Reach`, which is
  `connect.Reach`: ICE, SCTP and TLS as with the host). The notes for it go through the host, so it needs no relay. With more than nine people only the first eight guests (`meshMost`) connect with everybody: one of them is the next host, and 31 guests with a connection each would be 465. Nothing of the match goes over these
  connections; each side says once a second how it stands (`peerState`).
- **Who is next** the host says (`heirs`): the guest who is connected with the most others first, among equals who came first.
- **When a host is gone:** at once when it says goodbye (`msgLeaving`) or the connection breaks; after 10 s of silence if all guests hear nothing; after
  15 s for one alone. A guest who has lost the host takes nothing more from it. If the others still hear the host, it is that guest who is out.
- **The change.** The first in line who is still there is the heir. Everybody tells it how many turns they have, and sends those it
  lacks: all copies of a turn are the same, so afterwards nobody has played one that the others don't have. Then it starts a `Host` at that tick, sends each
  what they lack in turn, and goes on. Orders that came back in no turn are sent again, once each (`Client.pending`). Whoever has said goodbye surrenders, the old host too; the place of everybody else is kept.
- **How many it takes:** after a goodbye whoever is there. After a silence more than half of the guests (half with the first in line), because somebody who
  hears nobody has probably lost their own connection; with a single guest, that one.
- **An old host that comes back** looks for the match with its new host ("Coming back"). Without a way to do that (`JoinConfig.Dial`) it is told that the others may play on without it (`Host.lookAlone`).
- **The lobby** changes hands the same way. The heir moves to slot 0 and keeps its team (`movedToHost`), gets the host's
  screen, and listens with the same join code (`Lobby.Code`, `connect.Options.Code`). Through a meeting point the code is a new one.
- **What doesn't work:** guests whose networks allow no direct connection between them. They look for the new host by the join code instead, which
  needs a direct way to it as well. The host's menu says whom its heir can't reach before it leaves (`Host.Heir`).
- **Whom one trusts:** as with the host, the heir could make up what it likes; a guest alone, by lying, can't end or stop the match for the others (`TestLiars`).
- `TestHost...` in `handover_test.go` play with pulled cables. Between processes: `cmd/netbench -quit`, `-leave`.

### Coming back (`netplay/back.go`, `client/rejoin.go`, NET-5)

As in Titans the match waits for somebody whose connection broke, and their army stays for ten minutes (`KeepPlace`, `WaitFor`). There are no saved states: a match is its orders,
and playing them again takes 0.3 to 1.3 ms a tick, so 17 minutes with eight players take about 20 s. 1,000 titans in one battle take 5 ms a tick, ten times as fast as it was played.

- **The turns.** Every computer keeps all turns of the match as they came (`history`, 96 MB at most; an hour of play is usually far below one). So whoever is the host by then can hand them out, compressed and a few
  thousand at a time (`Host.feed`), so that a slow connection has the time for them.
- **Who it is.** Each game makes an Ed25519 key when it joins. The public half is in `Start`; whoever comes back signs what the host has just made up (`msgAsk`, `msgProof`), and the host signs as
  well, with its own player's key. Until then nothing that it says counts, because anybody with the code can answer to it. Both signatures include a secret of the TLS connection (`lineOf`), so somebody
  between the two can't pass them on. The other players know the public halves and can't use them.
- **What is missing.** The newcomer says how many turns it has and their hash. If the host's first ones are the same it sends only the rest, and the game goes on as it is. Otherwise, and
  after a crash, it sends all of them, and the match is made again and played from the start on another core (`Client.Rewound`, `App.replayOnline`). Then the player is `behind`, takes part in nothing, and is back once their computer has made the match and is less than 25 ticks behind.
- **The match waits** three minutes in all for one player (`absent.spent`), not for somebody whose army is gone (`Client.Beaten`, only believed from the host's own player), and not once anybody has pressed Play on
  (`Pause(false)`). After ten minutes the army goes like that of somebody who leaves.
- **Finding the host.** The listener stays open during the match, and a new host opens one with the same code. `Client.look` tries the address that the player joined by and the code in turn, every 3 s. A game that was closed has what it takes in `online-match.json` beside
  the settings: the code, the private key, the names and the others' public keys, readable only by the user, written every 30 s and deleted when the match is over or left.
- **Two hosts.** A host that has lost players can't tell whether they are gone or it is, or have gone on with a host of their own. While it waits or plays on, its own player looks for another host
  under the same code (`Status.Apart`); `connect.Options.Not` keeps it from finding itself. When two meet, the one with more players keeps the match, then the one with more turns, then the earlier one
  (`standing.over`); the other folds (`Host.fold`), and its players follow by the code. One that has lost several guests and waits doesn't take the first who comes back before it has looked.
- **No host.** Who looks in vain for 20 s, 7 s more for each player before them, becomes a host itself (`Client.standIn`), so that there is one to find. If nobody comes in ten minutes that is the end, not a win. The same goes for a later host who is alone and hears from another one that its place is gone.
- **Outsiders.** Somebody with the join code of a match under way can learn that it is under way, and which version it has. They can't get in, but to watch (below).
- **What doesn't work:** with addresses only (no join codes), whoever joined by the first host's address can't find the next host. The same goes for a meeting point, which gives the next host a new code.
- `back_test.go` plays it with pulled cables and crashes; `TestProcessesComeBack` and `TestHostSleeps` in `cmd/netbench` between processes, with join codes from a relay.

### Watching (`netplay/watch.go`, `client/watchers.go`)

Up to five `Watchers` beside the slots. They get the turns like everybody and play the match on their own computer, without fog. The host takes no orders, pauses or claims from them,
never waits for them, and passes what they write only to other watchers. They can't become the host; after a change they find the new one by the code. The view is the one for saved matches (`watching`), with everybody's income in the list of players.

- **Behind the match.** A watcher sees everything, so the host holds the turns back (`Host.shown`): one goes to a watcher only when the match is `Delay` turns further, 3,600 (three minutes) by default. It isn't the
  watcher's screen that waits, so a changed copy of the game sees no more. It is counted in turns: a pause brings nobody nearer. What is said and who has left carries its turn (`Say.Tick`, `Left.Tick`), goes out with it and shows with it.
  `Seats` and `Delay` are in the lobby and in `Start`, so the next host does the same. The players' computers have all turns, as for the fog: one of them who cheats could pass them on.
- **Coming later.** Whoever joins once the match has begun, with the join code or address, watches it: `Host.seat` gives a place, or says why there is none, and the turns since the start come as for somebody who comes back. The listener stays open for it, also in a match alone against
  the computer. Whoever is there goes before a watcher who has lost the connection. The players read who watches. Whoever has lost their own place in that match gets that one instead, however they typed where it is (`ticket.at`, `ticket.in` in `client/rejoin.go`).
- **The end.** Once the match is decided (`Client.Beaten`) there is nothing left to tell, and the players leave. So the watchers get all the rest at once and `msgLive` says so; `Client.Waiting` gives it out turn by turn, at the
  match's speed. When the last person leaves, or the one whose leaving decides it (`ends`), the host adds the surrender and five seconds more, for the watchers only (`Host.lastTurns`).
- **The host decides** in the lobby: not allowed, no delay, 1, 3 or 5 minutes (`watchChoices`).
- `watch_test.go` looks all the time that nobody has a turn too early, through pauses, broken connections and a new host; `TestProcessesWatchLate` in `cmd/netbench` does it between processes with the real simulation.

### Finding each other (`internal/meet`, `internal/connect`, `cmd/meetpoint`)

- **By default join codes need no server of the game's own.** The host makes up a code of eight letters and digits, and the two games leave
  each other notes at public relays: Nostr's, an open network where anybody's program may do that without an account. A guest's
  note says where it may be reached, the host's answer the same and the fingerprint of its certificate. Both go to all of
  `connect.DefaultRelays`; one that both reach is enough. The guest repeats its note every 3 s until there is an answer.
- **Those notes are public**, so the code itself protects them: 500,000 rounds of PBKDF2 make a secret from it, which says under which
  topic they are left and encrypts them (AES-GCM, with the topic as additional data). To find a code from a topic takes trying the 850 billion there are.
  The relays see the players' internet addresses, as any server does, and that somebody plays Orbitfall.
- **Nothing is passed on by relays.** Players without a direct way are told so, after 12 s.
- **A meeting point** can be used instead (`Options.Meet`: the setting `online.meeting_point`, or `-meeting-point`), and does pass matches on. It
  is a small server that both players' games can reach. The host keeps a WebSocket open to it and gets a
  code of six letters; a guest sends the code. It passes one note each way: the addresses where each may be reached, and the
  fingerprint of the host's certificate. It keeps nothing but the open matches, in memory.
- **The direct way** is found the way video calls do it: ICE (Pion). Each game asks a public STUN server (Google's or Cloudflare's)
  how it looks from outside, both send to every address the other listed, and home routers let the answers through.
  On top of those packets SCTP (Pion) gives an ordered stream. Its shortest wait before sending again is 150 ms instead of
  a second, because a lost order is felt.
- **When there is no direct way** within 5 s (both routers give every connection another port, or a network lets no UDP out), the
  host opens a second connection to the meeting point, if there is one, and it passes the bytes on: about 1 KB a second for each guest,
  with a limit on the rate and on the length.
- **By address** a guest connects with plain TCP to port 27911, for players in one network or a host who has opened the port.
- **Encryption:** TLS 1.3 on every way. The host makes a certificate for each match, and a guest who came by code accepts only the
  one that was named when they were introduced, so the meeting point can't read what it passes on. By address nobody vouches for the host.
- **Nothing listens** until somebody hosts, and new guests can't come any more once the `Listener` is closed.
- **What a stranger sends** is limited: 30 addresses, none of them this computer's own or a multicast one, 16 new guests at
  a time, 64 KB a note. The meeting point limits connections and tries at codes by address (`meet.Limits`). `FuzzFrames`, `TestHostileOffers` and `TestSilentStrangers` try it.
- **Players see each other's internet address** on a direct connection, and those of their home network.
- **Tried** between network namespaces with a router (NAT) before each player: direct in half a second when at least the ports stay the
  same, with relays that take 150 ms in under a second; passed on by a meeting point after 5 s when both routers change them, or when UDP is blocked on either side.

### Healers of the computer players (`ai/healers.go`, AI-9)

A bot factory makes a Welder for every 14 land units, four at most, once there are 50 metal a second to spend. Healing is
the unit's own business (`Def.Tends`); the AI only has it follow somebody: a unit of a wave or of the defence, or the worst hurt one
at home, and sticks to that one unless another is much more in need.

### Levels of the computer players, and what everybody makes (`client/levels.go`, `ai/level.go`)

As in Titans these are two things. A **level** (Easy, Normal, Hard, Relentless, Absurd) is how well a computer player plays:
the same code with other numbers to start from (`ai.skills`), and the same metal and energy as everybody. A **rate** (the
"Income" column, 0.0 to 5.0) multiplies what a player's buildings make, not what is reclaimed. Every player has one, people too.

- Absurd is all the AI can do, and the zero value of `ai.Level`: `simbench` and the tests that don't say play that.
- `looks`: how often it decides anything. Everything that has finished its job waits for the next look, and attacks are
  answered that much later. Of all that was tried, this and the next one tell most.
- `expandEvery`: the time between two groups of metal spots away from the base (`mayExpand`, `expands`), and between two landers.
- `restLeast`, `restMore`: how long a factory stands between two units (`resting`).
- Easy also wants three times the income before anything advanced, lets a losing wave fight on, doesn't fire the commander's
  cannon and stays on its planet.

The numbers for the pauses and the expansions of Easy and Normal are Titans' own (`ai.js` in the makers' public `pa-ui`
repository). The rest is tuned so that each level beats the one below; `simbench -levels hard,absurd` tries it. In 24 matches each, over the
same planets, Normal lost 18 to Hard, Hard 21 to Relentless and Relentless 13 to Absurd (15 the time before: these two are close). Easy lost
all 8 to Normal. More factories,
fewer builders, a braver judgement of fights (`neural_data_mod`) and shorter pauses were tried too and changed nothing that 16
matches could show.

The war (`internal/warmatch`) doesn't use levels: like Galactic War it gives its enemies less or more income, and those that are
marked easy the limits of `warEasy` on top (`ForIncomes`):

- Their factories stand for 8 to 15 s between two units.
- A wave is worth at most 400 metal, 200 more with each, and 2.5 minutes lie between two.
- The army stops growing at 1,500 metal, 150 more for each minute after the fifth (`full`), with three land factories.
- Until minute 25 there are no laser satellites and nothing advanced (`simple`): somebody has to have won by then.

The setup screen opens with Easy for somebody new, later with the level of their last match (`greet`, `nextOpponent`).

Levels and rates are kept by slot like teams (`GameSetup.Levels`, `GameSetup.Rates`). `simbench -beginner 1` gives a side to
somebody with slow hands (`cmd/simbench/beginner.go`): Absurd, but looking at its base only every 30 s (`-beginner-look`). It is
there to compare versions; nobody measured a person for it.

### How the computer players play, and when they first attack (`client/styles.go`, `ai/style.go`)

A style is a row of numbers, `ai.habits`: Balanced's are the ones that the rest of the package was tuned with, so a match
where nobody chose is the same as before there were styles. What numbers can't say are functions in the same row (`works`, `picks`, `saver`). All of them earn the same and see only what their side sees.

- **Rusher** (`rush.go`): a bot factory before anything else, then a second one. For five minutes it makes little but Scrappers and
  other cheap, quick units. These leave in groups of six and more, make no stops, look at up to three metal spots near the enemy (metal
  spots and starts are known to everybody) and then go for the commander. Slower units march like everybody's.
- **Builder**: three fabricators early, laser towers as the economy grows, no attack before minute 8, and waves of 4,000 metal
  and more, which go on only against half their strength.
- **Flyer** (`wing.go`): an airfield right after the first bot factory, a second and a third as extractors come, and two more for each
  land factory after that. Its bombers keep out of the waves. From three on they leave together (`bombTarget`) for what is worth
  most for its distance, builders and extractors first, among the things whose anti-air (`flak`) would cost them less than
  45% of their health; a group that could kill the commander within a minute goes for it. At half its size it goes home.
  A group past its usual size dares more. From minute 16 on it wants a launcher in any case: two flyers could go on for ever.
- **Turtle** (`turtle.go`): a ring of Laser Towers, most of it where the enemy's way to the base ends (`approach`), walls before them, up to
  five Artillery Turrets behind, up to four AA turrets, an early advanced factory. Its army fights within 560 of the base or against
  what is far weaker (`staysIn`) and leaves after minute 10, 6,000 metal at a time. Siege Cannons, a silo or a titan come late.
- **Artillery** (`artillery.go`): a crew of builders sets one Artillery Turret after the other, each covered by the last, with a radar and a
  tower, along the way to the enemy (`creepSite`, `toGo`). The army, Lobbers behind Bulwarks, waits at the foremost gun (`camp`).
- **Swarm** (`swarm.go`): Arclights, Scrappers and Rippers from as many basic factories as its income feeds, floods of 40 to 130, no towers.
- **Orbiter** (on the setup screen "Orbital", `orbiter.go`): two launchers from minute 5 and up to five Laser Satellites, which go for the
  commander unless a Skylance is there.
- **Striker** ("Bomber strike", `striker.go`): plays like Balanced for four minutes, then keeps its bombers until there are 30 and sends all
  of them at the commander. After two such strikes it goes on like a Flyer.
- **Creeper** ("Tower creep", `creeper.go`): the Artillery's army, and Laser Towers step by step (`towerOn`) instead of guns.
- **Expander** (`expander.go`): five fabricators at once and next to no army before minute 6.5, no attack before minute 9.
- What kills a commander without a battle (Orbiter, Striker) doesn't leave before minute 10 on Easy and Normal (`surprise`), and an Easy one has few guns and towers out there (`novice`).
- **Random** is one of the others, by the match's seed and the slot (`GameSetup.StyleOf`).

`Player.quiet` holds back waves, bombers, fleets, satellites, missiles and guns until the match's first attack time. Everybody
still defends, builds and scouts. The first three waves after a quiet time are at most twice as big as they have to be, not all that
has gathered. `GameSetup.Styles` (by slot) and `GameSetup.Attack` (one for the match) travel with the lobby and with saved
matches; the world is given `Config.Styles` and `Config.FirstAttacks` by player and does nothing with them itself.
`simbench -styles rusher,balanced -quiet 0,10` tries them, and a sweep says when each side first attacked and what it had.
`simbench -seeds 1-4 -matrix all` (or `turtle,swarm:balanced`) plays styles against each other, both ways round, and prints who beat whom and what each
spent its metal on. `game -demo-match 12 -demo-styles turtle,balanced -demo-look-at base` shows one at a moment of a match.

### Saved matches (`client/saves.go`, `playagain.go`, `savesmenu.go`)

A match is its setup and people's orders by tick; the simulation and the computer players are deterministic, so a saved
one is only that. `recorded` (and `recordedOnline`, for the host's turns) wraps the match's `Sim` and notes every tick
with orders in it, and `World.Hash` every 1,200 ticks. A file is a line of JSON about the match and the orders, zipped;
`readHead` and `readMatch` check it like something from a stranger.

- **Go on** (`catchUp`): `Config.NewGame` makes the match anew and the orders are played into it on another core, as fast as it goes.
  A hash that differs means another version of the game made it (the check between two copies of the game in
  `netmatch.Check` doesn't cover the AI), and it is refused.
- **Watch** (`replaySim`): `Config.Replay` makes the match without fog, and each `Step` plays the next saved turn whatever
  it is given. `watching` makes the player a spectator. When a hash differs a line says from when on it isn't the match any more.
- `keepAlong` writes a copy of the match under way every two minutes, on another core and into the file that its end will take.
- `keepMatch` keeps a match of a minute or more when another takes its place or the game closes; the newest ten stay.

### Teams (`sim/teams.go`, `client/teams.go`, NET-3)

`Config.Teams` is each player's team in ID order, 0 = none; nil, or everybody on one team, means everybody for themselves.
`Unit.foe` and `World.allied` are what everything asks that used to compare owners: aiming, retaliation, shots in flight
(they pass through an ally's units), interceptors, mines. Radar, sonar and jammers work for the whole team. Visibility is
the union of a team's eyes, made once for its first player (`lead`) and copied to the others, and allies' units are always
in each other's snapshots. Blasts that hurt one's own side (deaths, nukes) hurt allies. The match is over when everybody
left is on one side (`decided`); `Winner` is the first of them, and `PlayerState.Team` lets the client see whose win it is.
Each player keeps their own economy, orders and commander: nobody commands an ally's units.

In the client `hostile(owner, player)` is the same question, from the last snapshot's players; the AI's is `Player.foe`.
The setup screen and the lobby keep teams by slot (`GameSetup.Teams`). In a match with other people they travel in the
settings, and `netplay.Player.Slot` says which slot each player had.

### Bounty and sudden death (`sim/rules.go`, `client/rules.go`)

Two rules of Titans' lobby, both off unless `Config.Bounty` and `Config.SuddenDeath` say so. `updateGameOver` asks for both once
it knows whose commanders have died. `suddenDeath` adds their allies, who are eliminated in the same tick, and `Player.fell` says with whom.
`payBounties` adds `Config.Bounty` to the income factor of whoever destroyed each commander (`slayer`, noted by `removeDead`), or,
if no enemy did, of the enemy who last damaged anything of that player's (`lastFoe`, noted by `damage`). Somebody who is
out earns nothing. The new state is hashed only while a rule is on. `PlayerState.Bounty` and `Fell` are there for everybody to see.

`GameSetup.Rules` is an index into `matchRules`; it travels in the lobby's settings and in saved matches, where it is left out for the normal
match. The war and the lessons make their own `sim.Config` and never have a rule. `game -demo-rules` shows them.

### Alliances in a match (`sim/alliances.go`, `client/pacts.go`)

With `Config.Alliances`, in a free-for-all only, `CmdAlly` offers player Target an alliance (Count 1) or ends it (Count 0). Two who have both offered are
allied: `World.allied` and `Unit.foe` say so, so everything that holds for a team holds for them. Unlike a team it is between two, a bit for each player in `Player.pacts`
and in each unit. Sight is therefore shared pair by pair, and the match is over when everybody left is allied with everybody else (`decided`).
Only the two know of it (`pactState`) until the match is over.

In the lobby it is the rule "Alliances" (`matchRules`, the last one; the setup screen leaves it out, because computers make none). The marks under the players' boxes
(`drawPact`) offer, accept and end them, and `pactNews` tells of it.

### Sandbox (`sim/sandbox.go`, `client/sandbox.go`)

`Config.Sandbox` lets `CmdSandbox` through: units appear in a sunflower around a spot (`bring`), units are taken away without a wreck or a loss
(`Unit.taken`), and `Player.full` and `Player.still` keep a storage full or drop a player's commands. They are hashed only while set. The client fills the
build menu's tabs from the catalog while nothing is selected (`sandboxMenu`), so tiles, tooltips and lines of buildings work as they do for a builder.
Lifting the fog only changes what one's own computer shows (`fogView.SeeAll`).

### What can be built (`sim/defs/limits.go`)

`defs.Limits` are the choices of the setup's second list beside the rules: no titans, no missiles, neither, no orbit, basic units, land and sea. `Barred`
finds the defs by what they do. `Config.Without` locks them for every player, like the war does (`Config.Tech`), the computers are told with `ai.Player.Without`,
and the client takes its catalog from `fogView.Own`, so that no menu shows them.

### Shared armies (`sim/shared.go`, `netplay/shared.go`, `netmatch/shared.go`, `client/shared.go`)

The people of a team play one army together, as Titans' lobby offers it. To the simulation that army is one player with several commanders
(`Config.Commanders`, `Player.kings`): one storage and one income, and it is out when the last of its commanders is gone. Everybody lands a
commander of their own in the army's zones (`LandingZone.Seat`, and the seat in `CmdLand.Target`). Each brings the metal a match starts
with, and the home planet has metal for the people rather than for the armies (`Config.people`). Sudden death takes the army with its first commander, a bounty is for its last.

Online everybody keeps an ID of their own, `netplay.Player.ID`, for turns, hashes, chat and coming back; `netplay.Player.Army` says whose army they
play (`ArmyOf`, `SeatOf`, `Armies`). Only `netmatch.Game.orders` knows both: it turns a person's order into the army's. When one of several leaves,
nothing happens to the army; the last one's leaving gives it up.

In the client `localPlayer` is the army, `localPerson` who sits here and `localSeat` their commander, where F1 and the match begin. `GameSetup.Shared` has
a bit for each team, set by "Share army" on its card in the lobby, where only people are in it. Computers have armies of their own, as in Titans.

### Chat and pings (`client/chat.go`, `client/ping.go`, `netplay.Say`, NET-3)

Neither is an order: they go beside the turns, so they never touch the simulation. `Client.Say` sends a `Say` to the
host, which cleans the text (Latin letters, 100 characters), fills in who it was, lets six of them through in five seconds
and passes them to everybody. A line for allies reaches the other players' computers too, like the whole match does, and
the game doesn't show it there. A `Say` with a `Body` is a ping: `App.points` keeps it for eight seconds, for
the pin, the arrow at the edge of the screen (`drawPoints`), the rings and the small map (`mapPoints`), and a tile at the top
of the screen in the middle (`client/pingtiles.go`, one for each player, which never moves while others come and go) takes the camera there. A
bell (`sfxPing`) goes with it. Whoever is out of the match sees every team's. `pingInput` takes an armed ping's click before the map and the
orders do, and `letterBuilds` leaves G to an open build menu.
While a line is being written `chatKey` takes every key.

### The players' boxes (`client/playerlist.go`)

A row of boxes in the players' colors at the very top left. `playerBoxes` makes them from the snapshot's players, the teams (the
reader first, then their team, a gap between teams) and `playerKinds`, which `noteKinds` learns from the match's setup. `placeBoxes`
makes them smaller where they would reach the gauges. Who is out is crossed out, who has lost the connection comes and goes, and the
name is only there under the cursor. A click (`toCommander`) flies to that player's commander if the snapshot has it, which is only
when the reader's side sees it. Otherwise it goes to where they saw it last (`playerRow.look` remembers that from the same snapshots)
or says that nobody has found it, so a click never tells more than the fog of war does. With more than eight players they stand in two to four rows (`placeRows`), smaller, each team that fits kept in one row, and the lines under them move down (`boxesLower`).

The lines of `drawInfo` (what is under the cursor, who is idle) are under the row, and `alertsTop` puts the alerts under those.

### The menu and the match on screen (`client/online*.go`, `cmd/game/online.go`, NET-3)

- **Screens** (`onlinemenu.go`): `mmOnline` (name, create, join) and `mmLobby`. The host's lobby is the setup screen with its own slots
  (`setupUI.lobby`), so the systems from the designer, the premade ones and the designer itself are all there (Load). Guests see the same as text, and can ask for another open place (`netplay.Client.Take`). Slots that aren't shown are `SlotClosed`: a new lobby has the host and one open place.
- **`session`** (`online.go`) is the match from the first try to join on: `connect`, `netplay.Host` and `netplay.Client`. `onlineFrame` polls it once a
  frame; nothing on the main thread waits for the network.
- **What the host chose** goes to everybody as `matchSettings` (JSON, a system in planetspec's own format). `decodeMatch` takes only what the
  setup screen could have made. `cmd/game`'s `onlineConfig` makes the world from that alone and ignores every flag, because a
  flag on one computer would make another world there.
- **Who one plays** is `localPlayer`, a variable now. Fog of war is each player's own (`fogView.you`).
- **The clock** (`turnClock`): orders go to the host as soon as they are given. A frame plays a tick when its time has come and the host's turn is there. When
  one is late the game holds still, and has that much more in hand afterwards; with two turns to spare for two seconds it plays 5% faster,
  and more than six behind it catches up, up to five times as fast.
- **Menus don't pause** a match with others. Pausing is an order to the host (`Pause`), and anybody can end it.
- **For recordings and tests:** `-online-demo "Ann host 2"` and `"Bo join 127.0.0.1"` get copies of the game into a match by themselves (`"Ann host 2 allies 5"`: together against five computers) (`demoonline.go`), `-online-leave` takes one out again. `-online-autoplay` lets the computer give this player's orders, `-online-interval` sets the host's clock, and with `-record`
  `-online-record` picks the ticks to save. A frame of the match has the same name on every computer (`m000123.png`), so two recordings fit together.

## The galactic war (`internal/galaxy`, `warmatch/battle.go`, `client/galaxy*.go`)

A run for one player after Titans' Galactic War; the seven matches of `internal/war` are a war of their own, with a file of their own.

- **The map (`chart`)** follows from seed, size, level and the player's side. Stars are scattered so that none is close to another and linked with their
  neighbors (the relative neighborhood graph, which leaves none out, and some links more). The start is at the left rim. `leaders` tries 400 places for the
  three leaders and takes the ones far from the start and each other, with about as much around each. Every other star goes to the side whose leader is the
  fewest links away. Each has a `planetspec` system, which is written out in the file, so that a change to the generator never changes a war under way.
- **A run (`War`)**: `Go` to a free star, or `Battle` for a held one and `End` with its result. Either way `find` takes the star and `deal`s an `Offer` of three
  technologies, from which one is taken (`Take`, with the place to clear when all are full) or none (`Leave`). Offers follow from seed, star and what the player has,
  so that loading the file again changes nothing. With a leader goes the rest of the side. `End` counts a battle only if it is the one that `Battle` gives now (`Key`), so none counts twice.
- **Technology**: what `opens` some buildings, and what makes things better (`battleBoosts`, `sim.Boost`). Whatever no technology opens can always be built: metal, energy, basic towers, radar,
  teleporters, a Skylance. The enemy starts on the player's planet, so no battle needs anything more to be won. A complete factory takes the place of its basic one.
- **A battle (`galaxy.Battle`)** holds everything it follows from and is part of `GameSetup`, so that saved matches and recordings play it again without the war.
  `NewBattle` tries other seeds for starts that everybody can play from, and at last another world. The player is 1, then come the enemies, then the allies.
- **The client**: `galaxyscreen.go` is state and input on rectangles (tests play it without a window), `galaxydraw.go` the picture, `galaxysigns.go` the signs of the technologies and the states for
  `-demo-menu galaxy`, `galaxy-new`, `-offer`, `-full`, `-won`, `-lost` and `-uber`. `galaxy.go` keeps the file, starts battles and notes their end. In a battle the players have the colors and names of
  their sides (`battleColors`). The 3D scene isn't drawn behind the map.
- `cmd/warbench -galaxy 1,2,3 -level 1 -look 15` plays whole wars with a computer that gives orders every 15 seconds.

## The tutorial (`internal/lessons`, `client/tutorial*.go`, `cmd/game/tutorial.go`)

Six lessons from the main menu, each a match that the player plays with the real controls: the camera, landing and income, a factory,
an army, the moon, and a small match to win. The rules, the protocol and the simulation know nothing of them.

- **`internal/lessons`** makes the match: `New(id)` is a `Game`, a `World` with buildings, units and named places on it, whose `Step` adds the
  script's orders (land the opponent, send reserves, raid). All share one planet (`Config`, a seed that was picked for its start), so the next lesson
  needs no loading. The script reads only the world and its tick, so a lesson is as deterministic as a match (`TestSameEveryTime`).
- **`tutorialsteps.go`** is the lessons as a table. A `lessonStep` has a text, `done` (has the player really done it?) and `next`: the move that leads
  on from the match **as it is now**. So a step has no order of its own to get out of: without a selected builder, `next` says how to select one, with
  the camera elsewhere how to get back. `keep` is what later steps need; when it is lost (the factory was destroyed) the lesson goes back there.
- **`tutorial.go`** decides and `tutorialrun.go` feeds it: what the snapshot doesn't show (a key for a view or a group, a line drawn, how far the camera turned)
  is counted by `lessonDid` and `lessonFrame`. Both files before the App's are free of raylib calls, and `tutorial_test.go` plays every lesson
  through them: following the text, after five idle minutes, after two minutes of wrong moves and deleted buildings, without stored metal, with a dead
  commander, and by skipping.
- **Texts** name no key or unit themselves: `[attack_move]` is that action's key as bound now, `[build:energy_plant]` a menu letter and
  `{energy_plant}` a name from the catalog (`lessonText`; `TestLessonTexts` finds what nothing stands for). A new lesson is an entry in the table and a
  case in `lessons.New`.
- **Marks** (`tutorialdraw.go`): rings and an arrow on places, a frame on tiles and buttons, an arrow in the direction of what is off the screen. The plate
  is one of `inputState.pods`, so clicks on it are no orders.
- **Leaving:** `parkLesson` keeps the `lessonRun` with its match, and the list goes on with it. Finished lessons are in the settings file (`tutorial.done`).
  `tutorial.offer` is set on a first launch only and shows a card on the main menu until it is answered or something is played.

## Determinism guarantees (tested)

- Fog of war: two identical runs give equal filtered snapshots for both players and the same hash; the grids are in
  the hash (`TestFogDeterministic`). The client's mask rebuilt from the filtered snapshot equals the sim grid at
  every update tick (`TestFogClientMaskMatchesSim`).

- Same seed and same commands give the same `Hash()` after 1000 ticks; different seeds give different hashes.
- Same RNG state gives a `planet.Generate` result that `reflect.DeepEqual`s the first.
- Same seed and same commands give the same hash with units, orders and spawns present.
- `go test -race ./internal/sim/...` is clean.
- Construction: the same scripted build/queue run gives the same hash, and `simbench -scenario build` prints the same hash on repeat runs.
- Combat: the same 30 vs 30 battle gives the same hash and survivor count after 600 ticks (`TestCombatDeterminism`), and the hash changes if a projectile or weapon cooldown changes. Two idle 12 vs 12 armies within sight of each other give the same hash and kill counts after 900 ticks, and the engagement origin and `Player.Kills` are part of the hash (`TestCombatRefineDeterminism`).
- Game over: the same run through a commander kill gives the same hash every tick, and the game-over state is part of the hash (`TestGameOverDeterministic`).
- Transfer: two runs with a lander flying to the moon give the same hash every tick, and the transit destination is part of the hash (`TestTransferDeterminism`).
- AI: two AIs playing each other give the same hash (`TestAIDeterminism`, and `simbench -ai 1,2` on repeat runs).
- **Across builds and architectures (T11).** Normal, `-race` and `GOARCH=amd64` builds give the same
  hash (checked over 40 full AI games and `-ai 1,2 -ticks 6000` on seeds 1–5; table in the T11 PR).
  Two things used to break it, and the fixes are rules for all sim code:
  - **FMA fusion.** The Go spec lets the compiler fuse `x*y + z` into one FMA instruction, possibly
    across statements and inlined calls. arm64 does it, amd64 (GOAMD64=v1) doesn't, and `-race`
    changes inlining, so the same code rounded differently per binary. An explicit conversion forces
    rounding: **every float product in the sim is written `float64(a*b)`** (and `x = float64(x*y)`
    instead of `x *= y`). Products feeding only `*`, `/` or a comparison don't need it. `mathx`
    (`Scale`, `Dot`, `Cross`) does this, so vector code is safe by construction.
  - **Transcendental functions.** `math.Sin/Cos/Atan2/Acos` are pure Go on both arches, but arm64
    fuses their polynomials, so they differ in the last bit from amd64. `mathx/trig.go` ports the same
    algorithms with rounded products (`mathx.Sin`, `Cos`, `Atan`, `Asin`, `Acos`, `Atan2`): bit-exact
    with `math.*` on amd64, identical everywhere. `math.Sqrt`, `Abs`, `Floor`, `Min`/`Max` are exact
    and stay.
  - **Guard:** `TestNoFusableFloatMath` (`sim/fma_test.go`) type-checks the sim's packages (`sim`,
    `mathx`, `nav`, `planet`, `econ`, `defs`, `geo`, `placement`) plus `internal/ai` (all in `fmaDirs`) and fails
    on any unrounded float product, `*=` on a float, or a non-portable `math` function, naming the file
    and line. It's static, so it doesn't
    change when sim behavior changes (a golden state value would need updating in every sim PR).
    `TestTrigGolden` pins the trig results to fixed bits. The dynamic check is the cross-build
    comparison in WORKFLOW.md.
  - **The AI follows the same rules (T14).** `internal/ai` turns floats into commands, and an AI that
    runs on every peer in lockstep (or in a replay) must pick the same commands in every build, so it
    rounds products and uses `mathx` trig too. Its placement check is the shared, rounded
    `placement.Check` (T12). The client is free to use anything.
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

- The crowd constants (#3) get real groups from the AI's waves. The playtest found units stuck on
  obstacles (fixed by sliding, above) but no crowd problem that retuning the constants would fix, so
  they're unchanged.
- Combat is in the sim and the client draws projectiles, health bars and death flashes. Commander
  death ends the game (game-over overlay in `client/gameover.go`). AI waves re-aim and focus the
  commander, but don't retreat or regroup.
- The sun is at the system origin (S1); `sunPosition` in `client/sun.go` infers it from the home planet's position rather than from the snapshot.
- Placement rules live once, in `internal/placement` (T12); sim, client and AI all call `Check`.
- The client doesn't draw planned paths (not in the protocol).
