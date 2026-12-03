# CLAUDE.md — Orbitfall

IMPORTANT: Do not edit CLAUDE.md yourself. If you think a rule should change, put a 'Suggested CLAUDE.md change' section in your PR description. 

If a PR contains conflicts with any MD files, and it's just that another request has added a task or new line to the MD file, feel free to handle the conflict. If the conflict goes directly against the task or line you're adding, hold off.

Orbitfall is a 3D real-time strategy game in Go, inspired by Planetary Annihilation:
armies fight on small spherical planets. It is a solo honors project built in a 36-hour
sprint with Claude Code as the main developer. The human (Ihsan) is architect, reviewer,
and integrator.

**Speed matters, but working beats ambitious.** Always prefer a playable build over a
half-finished feature. When in doubt, cut scope and say so.

## Scope

**Core (must ship):**
- One spherical planet: terrain heightmap, sea level, metal spots
- RTS controls: orbit camera, click/box select, right-click move, attack, build
- Commander unit (builder, its death loses the game)
- Economy: metal + energy, flow-based (see Economy rules)
- Structures: metal extractor, energy plant, defense turret, 4 factories (bot, vehicle, air, naval)
- Each factory builds 1 fabricator + 2 combat units of its class; build queues
- Movement layers: land (bots, vehicles), naval (water only), air (ignores terrain)
- Combat: health, weapons, projectiles, death
- Opponent: simple AI (builds economy + units, attack-moves at the enemy commander)

**Stretch (only after core is playable):** orbital layer, second planet, orbital
launcher/interplanetary transfer, replays.

**Not planned (but don't make them impossible):** networked multiplayer, planet smashing.

## Tech stack

- Go (latest stable). Rendering/input/audio: `github.com/gen2brain/raylib-go/raylib`
- **No other dependencies without asking the human first.** The standard library is preferred.
- Art: primitive shapes only, colored by team. Bot = sphere, vehicle = box,
  air = cone, naval = flat box, structures = cylinders/boxes. No asset pipeline yet.

## Architecture

```
cmd/game/          entry point: window + game loop (sim and client glued together)
cmd/simbench/      headless: runs the sim N ticks, prints stats (agents use this to self-verify)
internal/protocol/ THE CONTRACT: Command and Snapshot types shared by sim and client
internal/sim/      deterministic game simulation (pure Go, NO raylib import, ever)
internal/client/   rendering, camera, input, UI (raylib lives only here)
docs/              ARCHITECTURE.md, DEVLOG.md, TASKS.md
```

**Data flow:** client → `[]protocol.Command` → sim.Step() → `protocol.Snapshot` → client renders.
The sim never calls the client. The client never mutates sim state directly. Later,
multiplayer means serializing Commands and Snapshots over the network, so keep both plain
data (no pointers into sim internals, no funcs, no channels).

### Rules that keep future features possible
- **Multi-body world.** Planets are `Body` values (ID, position, velocity, radius) in system
  coordinates. There is never a global "the planet". Units store `BodyID` + planet-local
  position. Even with one planet, code goes through this.
- **Layers are data.** `Layer` enum: `Land`, `Naval`, `Air`, `Orbital` (reserved). Movement and
  targeting rules check layers, not unit names.
- **Units are data-driven.** Unit and structure stats live in one definitions table
  (`internal/sim/defs`). Adding a unit should mean adding a table entry, not new logic.

## Simulation rules (determinism)

The sim must give identical results for identical inputs + seed. This makes it
testable, replayable, and network-ready.
- Fixed tick: **20 ticks/sec**. `sim.Step()` advances exactly one tick. The client interpolates.
- No `time.Now()`, no wall-clock, no global `math/rand` in `internal/sim`. Use the seeded RNG on the World.
- **Never iterate a Go map where order affects results.** Go randomizes map order. Use
  slices, or sort keys first.
- No goroutines inside a tick unless the result is order-independent (e.g. a parallel read
  phase that writes into pre-assigned slots). Correctness first, then parallelism.
- Entity IDs are monotonically increasing integers, never reused.
- Use the sim's own `float64` vector math (`internal/sim/mathx`). The client converts to
  raylib's float32 types.

## Planet & movement

- Planet = icosphere (subdivision level ~5–6). Its cells are both the terrain mesh and the nav graph.
- Terrain height comes from seeded noise. Sea level divides land cells from water cells.
- "Up" anywhere is the normalized position vector. Units move tangent to the surface and
  are snapped to the terrain height.
- Pathfinding: first version = great-circle steering + local avoidance. Upgrade to A* over
  icosphere cells (with per-layer passability) when that's in the task list.
- Air units fly at a fixed altitude above the terrain and ignore passability.

## Economy rules (flow-based, like PA)

- Each player has metal and energy: income/sec, storage cap, current stored amount.
- Builders spend resources *continuously* while building, at a rate set by the item's cost
  and the builder's build rate. There is no upfront payment.
- If total demand > income and storage is empty, **every build slows by the same
  efficiency factor** (`min(1, supply/demand)`), calculated separately for metal and energy.
- Metal extractors can only be placed on metal spots.

## Client rules

- Call `runtime.LockOSThread()` in `main`'s `init()`. Raylib/OpenGL must stay on the main
  thread (macOS crashes otherwise).
- Use instanced drawing per unit type. Target: **500 units at 60 FPS** on an M5 Pro MacBook.
- Picking: ray–sphere intersection for ground clicks. Box select: project unit positions to
  screen space and test against the rectangle.
- Controls: left-drag select, right-click command, middle-drag/arrow keys orbit camera, scroll zoom.
  Letter keys (including WASD) are reserved for hotkeys and never move the camera.
  Hotkeys: B = build menu, S = stop, A = attack-move.

## Workflow

- **Before saying a task is done:** `gofmt -l .` is empty, `go vet ./...` passes,
  `go test ./...` passes, `go build ./...` succeeds. For visual tasks, tell the human
  exactly what to look at when they run `go run ./cmd/game`.
- Sim features need tests. Write the test that defines "done" first when possible
  (e.g. "50 tanks reach their destination within 600 ticks without overlapping").
- Small, focused commits. Message format: `area: what changed` (e.g. `sim/econ: add efficiency throttling`).
- Each task happens on its own branch / worktree and ends with a PR to `main` via `gh pr create`.
- **Stay in your lane.** In a parallel session, only edit the packages your task names.
  If you need a change to `internal/protocol`, keep it minimal and additive, and call it
  out at the top of the PR description. That file is the shared contract.
- After each task, add an entry to `docs/DEVLOG.md`: date/time, task, what worked, what
  went wrong, how the human had to steer. (This is the record for the honors project. Be honest.)
- Keep `docs/TASKS.md` current: check off what's done, add follow-ups you discover.
- If a task is ambiguous or would take more than about 2 hours, stop and propose a smaller version.

## Commands

```sh
go run ./cmd/game                 # play
go run ./cmd/simbench -ticks 6000 # headless sim run + stats
go test ./...                     # all tests
go test -race ./internal/sim/...  # race check
go test -bench . ./internal/sim/... # benchmarks
```
