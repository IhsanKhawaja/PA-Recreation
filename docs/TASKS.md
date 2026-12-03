# Tasks

## Handoff summary (2026-12-03)
- **Where things stand:** Phase 0 and Phase 1 (#1–#10) are done and merged. The Phase 2 simple AI is merged (PR #24). `go run ./cmd/game` gives a playable economy and build loop against an AI opponent (player 2). Combat core is in the sim (weapons, projectiles, layer targeting, deaths), and the client draws projectiles, health/build bars and death flashes (T3). Commander death ends the game (VICTORY/DEFEAT/DRAW overlay).
- **Lane sessions are retired.** Phase 1's parallel lanes (A movement, B economy/AI, C client) are finished, and Phase 2+ isn't split into lanes. Lane ownership in `docs/WORKFLOW.md` is now historical: it tells you who wrote what, not who may edit it.
- **Open PR:** #25 (`lane-c/tasks-checkoff`) is superseded by #26, which made the same TASKS.md split. Close it.
- **Next up (Phase 2):** health, weapons, projectiles and target acquisition by layer; then commander death = game over; then a playtest pass, which is when to tune the movement crowd constants and the unit balance in `sim/defs`. Combat touches movement (targets), defs (weapon stats) and the AI (waves should re-aim and fight).
- **Before replays or multiplayer:** see "Determinism across builds" under Lane B below.
- **How to verify anything:** the done checks in `docs/WORKFLOW.md`. `go run ./cmd/simbench -ai 1,2 -ticks 6000` is a quick end-to-end smoke test: AI vs AI, deterministic hash.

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
- [x] (#8) Lighting is baked into vertex colors with a fixed sun → one lit shader shared by planet, units and structures (moved to #8 to avoid a second shader).
- [x] (#8) Metal spots drawn with immediate-mode cylinders → instanced structure path (moved to #8 to avoid a throwaway instancing path).
- [x] Cell lookup shared by Lanes A and C: `internal/geo.Locator` (nearest cell, containing triangle, interpolated height, ray–terrain picking); `planet.Planet.CellAt/HeightAt/WaterAt`; client hover readout.

## Phase 1 — Parallel (hours 4–20)
Tracked as GitHub issues (label `phase-1`). **#1 must land before the lanes fork.**
- [x] #1 Kickoff: shared unit entity core + DefInfo catalog (blocker)
- Unit-free parts started in parallel by the lane agents: #4 (A* library), #6 (econ math), #9 (selection/command logic)
### Lane A: movement (internal/sim/nav, units)
- [x] #2 Surface steering + snapping to terrain, per-layer passability
  - [ ] Follow-up: `TurnRate`/`ArriveDist` are global constants in `movement.go`; move them to per-def fields when Lane B balances units.
- [x] #3 Local avoidance / separation: sorted 3D grid (no maps, not all-pairs), crowded group arrival, 500 moving units 0.40 ms/tick
  - [ ] Follow-up: the crowd parameters (`SeparationStiffness`, `GroupArriveFactor`, `StallTicks`, `Lookahead`) are global constants; tune them in playtests once factories (#7) produce real groups
  - [x] Follow-up: movement state (`Unit.move`) and `Order.Group` are now in `Hash()` (done in the #3 PR, per WORKFLOW.md's "add new state to Hash()")
- [x] #4 A* over icosphere cells (land vs naval graphs): `internal/sim/nav` library + `Body.Nav` built at load, one path per order, pure-pursuit waypoint following (worst case 0.45 ms)
  - [x] Follow-up (#3): replan when blocked. Done in #3: a unit blocked for 0.5 s replans from where it is, at most 3 times per order
  - [ ] Follow-up: the client could draw the planned path for selected units (needs path waypoints in the snapshot: protocol change, Lane C)
### Lane B: economy + fabrication (internal/sim/econ, defs)
- [x] #5 Unit/structure definitions table
  - [x] Settled: `BuildRate` is total cost (metal + energy) per second, matching `econ.RequestFor` (#6).
  - [x] Follow-up for Phase 2: `Def.Weapon` stats are placeholders; only `Range > 0` (armed) is used so far. Done in Phase 2 combat: real Damage/Range/Reload/ProjectileSpeed/Targets, validated.
- [x] #6 Flow economy with efficiency throttling (tests first)
  - [x] Follow-up for #7: implement `collectBuilds` (build.go) to emit `BuildJob`s sorted by builder ID, and advance `Built` by `Req.Progress × Factor × TickDT` in `updateConstruction`. Done in #7.
- [x] #7 Commander + fabricators build structures; factories with build queues
  - [x] Follow-up (#10, protocol): each factory's queue in `UnitState.Queue` (#19 protocol + #22 sim).
  - [ ] Follow-up (#10, protocol): progress of the item in production isn't in `UnitState` yet (the sim has it in `Unit.build.progress`).
  - [ ] Follow-up: `CmdQueueUnit` ignores `Append` (it always adds to the back, the usual RTS behavior). Decide whether `Append=false` should replace the queue.
  - [ ] Follow-up: right-clicking an unfinished friendly structure should send an "assist" order. Today builders only join a structure when given the same build order at the same spot.
  - [ ] Follow-up: factory rally points. New units stand at the factory exit; #3 separation pushes the next one aside, so it works, but they pile up there until moved.
- [ ] Determinism across builds: a `-race` build hashes differently from a normal build once units move (FMA fusion; the Go spec allows it). Same-binary determinism is tested and holds. Before replays or multiplayer, force rounding in hot float paths (explicit `float64(x*y) + z`) or confirm every peer runs the same binary. See ARCHITECTURE.md.
### Lane C: client + controls (internal/client)
- [x] #8 Instanced unit rendering by chassis + team color
  - [x] Follow-up (#8): metal-spot pads are noticeably dimmer under the new shader lighting than the old bright-gold markers; raise their albedo or emissive so spots stay easy to find (noticed during the #17 merge check). Done in T0: brighter gold + `emissive` 0.8 shader uniform.
  - [x] Follow-up (#8): `-fakeunits` places naval fakes on land too (rendering-only stress test; doesn't matter until someone uses it for movement). Done in T5c: `fakeSlots` homes naval fakes on water and land fakes on land; they sway around home without leaving it.
- [x] #9 Picking, click/box select, right-click move
  - [x] Follow-up (#9): right-click on an enemy unit sends `CmdAttack` (done in #10).
  - [x] Follow-up (#9): selection rings use immediate-mode lines. Measured in #8: 2000 selected units still at the 60 FPS vsync cap, so no change needed.
- [x] #10 Build menu, placement ghost, factory queue, resource bar (client in PR #19, sim fields in PR #22)
  - [x] Decided (Ihsan): option A. PR #22 fills `DefInfo.NeedsMetalSpot` (`defs.Info`) and `UnitState.Queue` (`World.Snapshot`). Both merged; #10 closed by the wrap-up PR.
  - [x] Follow-up (#10): no screenshot of the factory panel yet. #7 has landed, so it's possible now: extend the `-demo-*` screenshot hook (`hudraw.go`) to select a finished factory. The panel logic is unit tested. Done in T0: `-demo-factory`, `docs/screenshots/t0-factory-panel.png`.
  - [ ] Follow-up (#10): placement rules are mirrored in `client/hud.go` (`placeEnv.place`) as well as `sim/build.go` and `internal/ai`. Keep them in sync, or move them to a shared package.
- [ ] (later) Context-sensitive hotkeys: the same key means different things depending on selection (e.g. P = build fabricator from the factory menu, P = patrol when units are selected). The structure is in place (#10: `keymap` and `contextStack` in `client/hud.go`, most specific context first); add bindings there. Patrol also needs a new `CmdPatrol` in protocol and sim.

## Phase 2 — Combat + opponent (hours 20–28)
- [x] Health, weapons, projectiles, target acquisition by layer (`sim/combat.go`; 500-unit battle 0.37 ms/tick)
  - [x] Follow-up (client): draw `Snapshot.Projectiles` (interpolate by ID, team color from `Owner`). Projectiles fly a straight chord, so long shots dip up to ~6 units under the surface curve; draw them a little above it or lift the muzzle. Done in T3 (`client/combat.go`): instanced team-colored streaks, lifted to ground + 2; also health/build bars and death/impact flashes. Screenshot `docs/screenshots/t3-combat.png` (`-demo-battle`).
    - [x] Follow-up (T3): a shot fired this tick has no direction yet and draws as a round blob for one tick. Could aim it at `Target` instead. Done in T5c: new shots point at their target's interpolated center.
    - [x] Follow-up (T3): bars are drawn for every visible unit, including ones on the horizon limb, and they can overlap in dense blobs. Fine at 3000 fake units (still at the vsync cap); consider hiding bars past a camera distance if it gets noisy. Done in T5c: `barsCulled` hides unselected bars near the limb and past 3.6 radii from the camera.
    - [ ] Follow-up (T3): `-demo-battle` waits for the first AI-vs-AI fight with 9+ shots near one spot (seed 1: tick 10860). AI fights are small (12+ shots never happened in 40 min on seeds 1–5), so the screenshot shows a skirmish, not a big battle.
  - [ ] Follow-up: projectiles ignore terrain (no blocking by hills) and always hit (homing). Fine for v1; revisit if combat feels too predictable.
  - [ ] Follow-up: no area damage (bombers and destroyers deal single-target damage), no friendly fire, no veterancy or armor classes.
  - [ ] Follow-up: units don't turn to face their target, and structures and the commander don't prefer high-value targets. Nearest-in-range only.
  - [ ] Follow-up: idle units only engage enemies already in range; they don't walk to fight enemies they can see (no sight radius yet), and attack-move units don't chase.
  - [ ] Follow-up: a chase toward a moving target re-plans A* at most once a second per unit. Watch the cost if hundreds of units get `CmdAttack` on fleeing targets.
  - [ ] Follow-up: playtest balance. The turret (120 range) outranges every land unit; only the destroyer (150) outranges the turret (the frigate's 110 doesn't). The AI's waves now re-aim and focus the commander (T4).
- [x] Commander death = game over screen (`sim/gameover.go`, `client/gameover.go`, `simbench -stop`)
  - [x] Follow-up: the client still sends commands after game over (the sim ignores them). Hide the HUD/build menu or show a "spectating" hint, and maybe offer restart instead of only Esc. Done in T5c: spectator mode (no commands, menus/ghost/selection cleared, camera free), Enter restarts with the same seed + AI, Esc quits.
    - [ ] Follow-up (T5c): the bar thresholds (`barMinFacing` 0.25, `barMaxDist` 3.6 radii) are eyeballed from screenshots; tune in the playtest pass.
    - [ ] Follow-up (T5c): restart rebuilds the world with the same seed only. A "new seed" option would need new terrain meshes in the client (`App.restart` keeps them).
  - [ ] Follow-up: an eliminated player's projectiles in flight still land (they were fired before the commander died). Fine for v1; drop them in `updateGameOver` if it looks wrong.
  - [x] Follow-up: AI vs AI takes ~20 minutes of game time to end (seed 1: tick 23781, `simbench -ai 1,2 -ticks 30000 -stop`); `simbench -ai 1,2 -ticks 6000` ends with both alive. Tune AI aggression or unit balance in the playtest pass. Improved in T4 (AI re-aim, focus fire, third factory): seed 1 ends at tick 12969; seeds 1–8 end between 9953 and 23886. `-ticks 6000` still ends with both alive (first waves arrive around then).
  - [ ] Follow-up: kills aren't attributed to a killer (no damage source); `Player.Lost` counts losses only.
- [x] Simple AI player (Lane B): `internal/ai`, snapshot-driven like a client; player 2 in `cmd/game`, `simbench -ai 1,2`
  - [x] Follow-up: waves need combat to matter. Done in T4: waves re-aim at the enemy commander every 5 s (only idle units or units whose target moved > 60), units within 200 of it get `CmdAttack` on it, and with no commander they go for the nearest enemy structure. AI vs AI now ends on seeds 1–8 (seed 1: tick 12969).
  - [ ] Follow-up: the AI only builds land factories (bot, vehicle). Air and naval would need site choice for water and a reason to use them.
  - [x] Follow-up: no defense logic. Done in T4: enemy mobile units within 300 of the base or 120 of an AI structure draw the home units (and new units) out to attack-move at them; they rejoin wave duty when the threat is gone. The commander stays home (walk-limited build leash).
  - [ ] Follow-up: `ai.canPlace` duplicates `World.CanPlace` (kept in sync by a test). If placement rules grow, move them into a shared package that both import.
  - [ ] Follow-up (T4): AI vs AI is lopsided: player 2 lost on 6 of seeds 1–8 (7 of 8 in an earlier tuning), usually with lower metal income. Check whether the spawn rule gives player 2 worse starts (fewer nearby metal spots, more water) or whether something in the sim/AI order favors player 1.
  - [ ] Follow-up (T4): game length varies a lot (seed 7 takes 23886 ticks, ~20 min). Waves trickle into the enemy's turrets and defenders; ideas: retreat a wave when it falls below half strength, merge it with the next wave, or attack weaker targets (outlying extractors) first.
  - [ ] Follow-up (T4): the AI uses walking distance (Dijkstra over land cells) only for extractor sites. Waves and defenders still attack-move by straight-line target choice, and base sites (within 300 of the base) are picked by straight-line distance too.
  - [ ] Follow-up (T4): defense ignores air/naval threats specifically and never pulls a wave back home. If the base is attacked while the army is away, only new units and the commander respond.
  - [ ] Follow-up (T4, sim): A* sends a land unit on very long detours when the goal is just across water (seed 8: a spot 199 from the base reached through a path 900+ from it). Correct behavior for the nav graph, but a player clicking there would be surprised. Consider warning or refusing build orders with a huge path/straight-line ratio.
- [ ] Playtest + bugfix pass

## Phase 3 — Stretch (hours 28–34)
- [ ] Orbital layer
- [ ] Second planet + orbital launcher

## Phase 4 — Wrap (hours 34–36)
- [x] README with screenshots/GIF, build instructions (`README.md`, hero `docs/screenshots/readme-hero.png`; no GIF, since recording one would need a new dependency)
  - [ ] Follow-up: a battle GIF would show the game better. `-screenshot` saves one frame; a frame-sequence flag plus an external encoder (e.g. ffmpeg, outside the repo) could make one.
- [ ] Final DEVLOG reflection
