# Tasks

## Phase 0 — Foundation (single agent, hours 0–4)
- [x] Repo skeleton per CLAUDE.md layout, go.mod, raylib-go builds and opens a window
- [x] internal/protocol: Command + Snapshot types (first draft of the contract)
- [x] internal/sim/mathx: Vec3 (float64), basic ops, tests
- [x] internal/sim: World, Body, fixed 20 Hz Step(), seeded RNG, entity IDs
- [x] Planet: icosphere + seeded heightmap + sea level + metal spots (sim side, tested)
- [x] Client: render planet (land/water colors), orbit camera, sim/render loop with interpolation
- [x] cmd/simbench: headless N-tick run printing stats
- [x] docs/ARCHITECTURE.md written from the actual code

### Phase 0 follow-ups
- [x] Hotkey conflict resolved (Ihsan): camera = arrow keys + middle-drag + wheel only. All letter keys (incl. WASD) are reserved for structure/unit hotkeys.
- [ ] Lighting is baked into vertex colors with a fixed sun; switch to a lighting shader if we want a moving sun or units lit the same way.
- [ ] Metal spots are drawn with immediate-mode cylinders; fold them into instanced drawing with structures in Lane C.
- [x] Cell lookup shared by Lanes A and C: `internal/geo.Locator` (nearest cell, containing triangle, interpolated height, ray–terrain picking); `planet.Planet.CellAt/HeightAt/WaterAt`; client hover readout.

## Phase 1 — Parallel (hours 4–20)
### Lane A: movement (internal/sim/nav, units)
- [ ] Surface steering + snapping to terrain, per-layer passability
- [ ] Local avoidance / separation
- [ ] A* over icosphere cells (land vs naval graphs)
### Lane B: economy + fabrication (internal/sim/econ, defs)
- [ ] Unit/structure definitions table
- [ ] Flow economy with efficiency throttling (tests first)
- [ ] Commander + fabricators build structures; factories with build queues
### Lane C: client + controls (internal/client)
- [ ] Instanced unit rendering by chassis + team color
- [ ] Picking, click/box select, right-click move
- [ ] Build menu, placement ghost, resource bar
- [ ] (later) Context-sensitive hotkeys: the same key means different things depending on selection (e.g. P = build fabricator from the factory menu, P = patrol when units are selected)

## Phase 2 — Combat + opponent (hours 20–28)
- [ ] Health, weapons, projectiles, target acquisition by layer
- [ ] Commander death = game over screen
- [ ] Simple AI player
- [ ] Playtest + bugfix pass

## Phase 3 — Stretch (hours 28–34)
- [ ] Orbital layer
- [ ] Second planet + orbital launcher

## Phase 4 — Wrap (hours 34–36)
- [ ] README with screenshots/GIF, build instructions
- [ ] Final DEVLOG reflection
