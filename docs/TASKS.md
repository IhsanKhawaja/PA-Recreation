# Tasks

## Handoff summary (2026-12-03)
- **Where things stand:** Phase 0 and Phase 1 (#1–#10) are done and merged. The Phase 2 simple AI is merged (PR #24). `go run ./cmd/game` gives a playable economy and build loop against an AI opponent (player 2). Combat core is in the sim (weapons, projectiles, layer targeting, deaths), and the client draws projectiles, health/build bars and death flashes (T3). Commander death ends the game (VICTORY/DEFEAT/DRAW overlay).
- **Lane sessions are retired.** Phase 1's parallel lanes (A movement, B economy/AI, C client) are finished, and Phase 2+ isn't split into lanes. Lane ownership in `docs/WORKFLOW.md` is now historical: it tells you who wrote what, not who may edit it.
- **Open PR:** #25 (`lane-c/tasks-checkoff`) is superseded by #26, which made the same TASKS.md split. Close it.
- **Next up (Phase 2):** health, weapons, projectiles and target acquisition by layer; then commander death = game over; then a playtest pass, which is when to tune the movement crowd constants and the unit balance in `sim/defs`. Combat touches movement (targets), defs (weapon stats) and the AI (waves should re-aim and fight).
- **Before replays or multiplayer:** see "Determinism across builds" under Lane B below.
- **Playtest pass (T5, 2026-12-03 night):** spawn fairness fixed (AI vs AI is 94/97 over 200 seeds), stuck units fixed (sliding around obstacles), AI takes more spots and builds more factories, heavies buffed. 155 of 200 AI games end in 8–15 min, 9 never end. `simbench -seeds 1-200 -ticks 40000` is the sweep harness.
- **AI air/naval (T9b, 2026-12-03 night):** the AI builds an air factory (bombers in waves, fighters as base anti-air) and, where the sea reaches the enemy, a naval factory whose ships sail as a separate fleet. Defenders pick the nearest threat they can hit, and the AI builds anti-air while the enemy has armed air. Sweep: 0 unfinished, mean 11.9 min, sd 3.2 (was 3.6), longest 23.2 min (was 32.8); 3033 air and 1105 naval units built over 200 games (was 0).
- **AI follow-ups (T9a, 2026-12-03 night):** waves retreat below half strength and merge into the next wave, weak waves raid outlying extractors, and a serious base attack recalls the wave. All 200 sweep games now end (was 9 unfinished); 7 take over 20 min (was 20 incl. unfinished); mean 11.9 min, sd 3.6.
- **Decisions for Ihsan (from T5):**
  - Games are decided by start position (the winner followed the start in 170 of 192 games when sides were swapped), even though starts now score equally. Accept it for v1, or invest in a richer start score (e.g. contested spots, distance to the enemy) or mirrored maps?
  - The remaining stalemates (~5% of AI games past 33 min) are defenders' advantage: waves die near the enemy base to defenders that keep getting reinforced. Fixing that is AI behavior (retreat/merge waves, raid outlying extractors), not numbers. Worth doing before the demo? *Done in T9a (PM-delegated): retreat/merge + raids, 0 unfinished of 200. Drop this decision if the result is acceptable.*
  - Energy is never a constraint: every AI sits at full energy storage with 1 plant, and metal is the only limit. That matches the defs' "metal is scarce" intent, but energy plants are nearly pointless. Keep it, or make units more energy-hungry?
  - Turrets: kept at 120 range, the only static defense, and fragile (600 metal of any land unit kills one for at most one loss). Buff turret health if defense should matter more for human players.
  - Air and naval are never built by the AI, so their balance is untested in play (see the AI follow-up). *T9b: the AI now builds both; the equal-metal duel check for them is still open.*
- **Second body (T7a, 2026-12-03 night):** a moon (body 2) orbits the home planet in `cmd/game` and `simbench`; Tab switches the camera between bodies.
- **AI orbital (T9c, 2026-12-03 night):** once its economy is established and metal floats, the AI builds an Orbital Launcher and up to 3 Laser Satellites that attack the enemy commander. Against enemy satellites it builds a launcher early, plus orbital fighters that hunt enemy orbital units. Idle builders also resume abandoned factories/launchers. Sweep: 0 unfinished, mean 12.0 min (was 11.9), sd 3.2, max 26.7 (was 23.2); 151 launchers, 111 satellites, 40 orbital fighters over 200 games; land combat metal per player-minute −3.8%.
- **Interplanetary transfer (T7b, 2026-12-03 night):** the Orbital Launcher builds an Orbital Lander (hotkey T). Select it, Tab to the moon, right-click a land spot: it flies there and lands as a bot fabricator, which can build on the moon. The AI doesn't use it.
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
  - [x] Follow-up: `TurnRate`/`ArriveDist` are global constants in `movement.go`; move them to per-def fields when Lane B balances units. Done in T5: `defs.Def.TurnRate`/`ArriveDist` (same values on every unit, validated); the globals are now `Default*` for test defs only.
- [x] #3 Local avoidance / separation: sorted 3D grid (no maps, not all-pairs), crowded group arrival, 500 moving units 0.40 ms/tick
  - [x] Follow-up: the crowd parameters (`SeparationStiffness`, `GroupArriveFactor`, `StallTicks`, `Lookahead`) are global constants; tune them in playtests once factories (#7) produce real groups. Checked in T5: the real-group problem was units stuck on structures and parked units (fixed by sliding, `SlideStiffness`), not crowd tuning; the constants are unchanged.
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
  - [x] Follow-up (#10, protocol): progress of the item in production isn't in `UnitState` yet (the sim has it in `Unit.build.progress`). Done in T10: `UnitState.QueueProgress`, drawn as a bar on the factory panel's front item.
  - [x] Follow-up: `CmdQueueUnit` ignores `Append` (it always adds to the back, the usual RTS behavior). Decide whether `Append=false` should replace the queue. Decided in T10 (PM): keep always-append; documented in ARCHITECTURE.
  - [x] Follow-up: right-clicking an unfinished friendly structure should send an "assist" order. Today builders only join a structure when given the same build order at the same spot. Done in T10: `CmdAssist`; also assists a finished factory's production (`OrderAssist`).
  - [x] Follow-up: factory rally points. New units stand at the factory exit; #3 separation pushes the next one aside, so it works, but they pile up there until moved. Done in T10: `CmdSetRally` (right-click with only factories selected), `UnitState.Rally`, marker drawn for selected factories.
  - [x] Bug (found by T9c/#43): a build order was dropped when its builder needed a second approach (pushed out of range, or the first approach ended short), abandoning the structure. Fixed in T10: re-approach while each attempt makes progress (max 5 in a row), reset on reaching range.
  - [ ] Follow-up (T10): the AI's `resumeSite` workaround (T9c) for the approach bug is now only a safety net; consider removing it or extending it to turrets/extractors once AI behavior is re-measured.
  - [ ] Follow-up (T10): no way to clear a rally point from the UI yet (the sim accepts `CmdSetRally` with zero `Pos`); and the rally marker is drawn only for selected factories.
  - [ ] Follow-up (T10): the factory panel shows the first selected factory's progress only; with several factories selected the others aren't shown.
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
  - [x] Follow-up: playtest balance. The turret (120 range) outranges every land unit; only the destroyer (150) outranges the turret (the frigate's 110 doesn't). The AI's waves now re-aim and focus the commander (T4). Done in T5: the turret stays at 120 (range 100 made no measurable difference, and a turret is fragile for its cost); heavy bot 560 HP / 55 damage and tank 70 damage, because heavies lost every equal-metal duel.
    - [ ] Follow-up (T5): air and naval balance is untested in play (the AI never builds them). Run the equal-metal duel check (DEVLOG T5) for them once something builds them. *T9b: the AI builds them now (3033 air, 1105 naval units over 200 sweep games), so this can be done.*
- [x] Commander death = game over screen (`sim/gameover.go`, `client/gameover.go`, `simbench -stop`)
  - [x] Follow-up: the client still sends commands after game over (the sim ignores them). Hide the HUD/build menu or show a "spectating" hint, and maybe offer restart instead of only Esc. Done in T5c: spectator mode (no commands, menus/ghost/selection cleared, camera free), Enter restarts with the same seed + AI, Esc quits.
    - [ ] Follow-up (T5c): the bar thresholds (`barMinFacing` 0.25, `barMaxDist` 3.6 radii) are eyeballed from screenshots; tune in the playtest pass.
    - [ ] Follow-up (T5c): restart rebuilds the world with the same seed only. A "new seed" option would need new terrain meshes in the client (`App.restart` keeps them).
  - [ ] Follow-up: an eliminated player's projectiles in flight still land (they were fired before the commander died). Fine for v1; drop them in `updateGameOver` if it looks wrong.
  - [x] Follow-up: AI vs AI takes ~20 minutes of game time to end (seed 1: tick 23781, `simbench -ai 1,2 -ticks 30000 -stop`); `simbench -ai 1,2 -ticks 6000` ends with both alive. Tune AI aggression or unit balance in the playtest pass. Improved in T4 (AI re-aim, focus fire, third factory): seed 1 ends at tick 12969; seeds 1–8 end between 9953 and 23886. `-ticks 6000` still ends with both alive (first waves arrive around then).
  - [ ] Follow-up: kills aren't attributed to a killer (no damage source); `Player.Lost` counts losses only.
- [x] Simple AI player (Lane B): `internal/ai`, snapshot-driven like a client; player 2 in `cmd/game`, `simbench -ai 1,2`
  - [x] Follow-up: waves need combat to matter. Done in T4: waves re-aim at the enemy commander every 5 s (only idle units or units whose target moved > 60), units within 200 of it get `CmdAttack` on it, and with no commander they go for the nearest enemy structure. AI vs AI now ends on seeds 1–8 (seed 1: tick 12969).
  - [x] Follow-up: the AI only builds land factories (bot, vehicle). Air and naval would need site choice for water and a reason to use them. Done in T9b: an air factory after 2 land factories and 5 extractors (sooner if the enemy has armed air); a naval factory only on water next to land within a 450 walk of the base whose sea comes within 250 of the enemy's start (174 of 400 AI players in the sweep). Bombers join waves, fighters stay home as anti-air, ships sail as a fleet to the water closest to the enemy commander.
    - [ ] Follow-up (T9b): the fleet's effect is unmeasured. It parks at the water cell closest to the enemy commander and shells what's in range; if the commander is inland, ships may sit out of range all game. Count fleet kills, or aim at the nearest enemy structure in range of the water.
    - [ ] Follow-up (T9b): fighters only defend the base. They never escort waves, so a wave's bombers meet enemy fighters alone.
    - [x] Follow-up (T9b): the AI doesn't react to orbital units or build a launcher (still out of scope). Done in T9c: a launcher once established, up to 3 laser satellites attacking the enemy commander, and a counter (launcher early + orbital fighters while the enemy has more armed orbital units; fighters hunt enemy orbital units anywhere on the body).
    - [ ] Follow-up (T9c): when only one side gets laser satellites, that side won 55 of 58 sweep games. Mostly it's the richer side reaching the gate first, but orbit snowballs. The counter usually comes late (the satellite is already over the base). Consider reacting to an enemy *launcher* (it's visible) instead of waiting for the first satellite, or a ground anti-orbit def (T6 follow-up).
    - [ ] Follow-up (T9c): the AI's own orbital fighters only hunt enemy orbital units. They never escort its satellites, so an enemy fighter screen picks the satellites off one at a time.
    - [ ] Follow-up (T9c): satellites `CmdAttack` the enemy commander straight away, shooting what they pass. They could instead take out turrets or factories first, or pick up the commander's position when it moves out of range (the 5 s re-aim only re-orders idle satellites).
    - [ ] Follow-up (T9c, sim): a builder that needs a second approach drops its build order, leaving the structure unfinished (seen with launchers and turrets at 0–0.4%). The AI now resumes abandoned *unit-building* structures. Abandoned turrets, extractors and energy plants are still left behind (resuming them made games longer). A sim-side fix (re-approach instead of dropping, or let a builder resume its own target) would help humans too.
    - [ ] Follow-up (T9c): the gates (8 extractors, 18 metal/s, floating metal; 3 satellites) are tuned from one sweep. Land combat metal per player-minute is −3.8% with orbit on vs off; revisit if orbit gets rebalanced.
    - [ ] Follow-up (T9b): 5-min metal income dropped 15.3 → 13.9/s (the air factory competes with extractors), and the richer player now wins 137 of 184 decided games (was 152 of 174).
  - [x] Follow-up: no defense logic. Done in T4: enemy mobile units within 300 of the base or 120 of an AI structure draw the home units (and new units) out to attack-move at them; they rejoin wave duty when the threat is gone. The commander stays home (walk-limited build leash).
  - [ ] Follow-up: `ai.canPlace` duplicates `World.CanPlace` (kept in sync by a test). If placement rules grow, move them into a shared package that both import.
  - [x] Follow-up (T4): AI vs AI is lopsided: player 2 lost on 6 of seeds 1–8 (7 of 8 in an earlier tuning), usually with lower metal income. Check whether the spawn rule gives player 2 worse starts (fewer nearby metal spots, more water) or whether something in the sim/AI order favors player 1. Done in T5: it was the spawn rule (player 2 got coastal/island starts). Fair scored pair on one landmass with a random side: 94/97 over 200 seeds. Swapping sides showed no order bias.
    - [ ] Follow-up (T5): starts score equally, but the game still follows the start position (170 of 192 when swapped). See Decisions for Ihsan.
  - [x] Follow-up (T4): game length varies a lot (seed 7 takes 23886 ticks, ~20 min). Improved in T5 (900 walk for extractors, up to 6 factories while metal floats): 155 of 200 games in 8–15 min, mean 12.0, sd 4.3, but 9 of 200 still don't end by 40000 ticks, because defenders win at their own base. Waves trickle into the enemy's turrets and defenders; ideas: retreat a wave when it falls below half strength, merge it with the next wave, or attack weaker targets (outlying extractors) first. Done in T9a: all three. 0 of 200 unfinished, mean 11.9, sd 3.6, 7 over 20 min (longest 32.8 min, seed 152).
    - [ ] Follow-up (T9a): raids cut 5-min metal income ~17% (18.9 → 15.6/s), and the richer player now wins 152 of 174 decided games (was 127 of 168). That may sharpen the start-position effect (Decisions for Ihsan). Re-run the side-swap check if starts get reworked.
    - [ ] Follow-up (T9a): strength is hp × dps per group (Lanchester), ignoring range, so turrets (120) and heavies count the same as short-range units with equal hp × dps. The enemy commander is left out of "defenders" on purpose (it's the target). Tune here if raids look too cautious or too eager.
    - [ ] Follow-up (T9a): the AI sees all enemy units (no fog of war in the snapshot). If fog is ever added, raid and recall decisions need "last seen" memory.
    - [ ] Follow-up (T9a): retreating units walk home by `CmdMove` with no regrouping on the way, and units still walking home miss a launch (they join the one after).
  - [ ] Follow-up (T4): the AI uses walking distance (Dijkstra over land cells) only for extractor sites. Waves and defenders still attack-move by straight-line target choice, and base sites (within 300 of the base) are picked by straight-line distance too.
  - [x] Follow-up (T4): defense ignores air/naval threats specifically and never pulls a wave back home. If the base is attacked while the army is away, only new units and the commander respond. *Wave recall done in T9a:* 3+ enemies within 300 of the base that are stronger than the home units + turrets recall the wave (except units within 200 of the enemy commander). Air/naval threats are still not handled specifically. *Done in T9b:* each defender attacks the nearest threat its weapon can hit (per layer: fighters at bombers, land units at raiders and ships), and every factory that can builds anti-air first while the enemy has more armed air than the AI has anti-air (at least 3). Turrets can't hit air in the current defs.
  - [x] Follow-up (T9a): the commander's short leash only held while a fabricator was alive; after they died it walked out to far extractors again. It now keeps the leash once any fabricator has been finished. T9b (PR #39 review): `TestAICommanderLeashOutlivesFabricators` kills every fabricator for 5 minutes and checks the commander stays within the leash (fails at 321 from home with the old check); `hadFab` is set once per Think.
  - [x] Follow-up (PR #37 review): `TestAIBuildsEconomyAndArmy` counted fabricator deaths as combat losses (via `Player.Lost`); it now tracks combat unit IDs test-side. `simbench -debugstuck` printed from goroutines in completion order; it now buffers per seed and prints in seed order. Both done in T9a.
  - [ ] Follow-up (T4, sim): A* sends a land unit on very long detours when the goal is just across water (seed 8: a spot 199 from the base reached through a path 900+ from it). Correct behavior for the nav graph, but a player clicking there would be surprised. Consider warning or refusing build orders with a huge path/straight-line ratio.
- [x] Playtest + bugfix pass (T5): `simbench -seeds` sweep harness; spawn fairness; units no longer get stuck on structures or parked units (1962 stuck units in 200 games → 0); AI expansion and factory caps; heavy unit buffs; per-def turn rate and arrive distance. No NaNs or panics in 200 games.
  - [ ] Follow-up (T5): the 4-player (or 3-player) spawn still uses the old greedy farthest rule; generalize the fair-pair search if more players are ever configured.
  - [ ] Follow-up (T5): `simbench -seeds` health checks don't yet flag economies that stall while spots remain, or units that never leave the factory. Add them if those show up.

## Phase 3 — Stretch (hours 28–34)
- [x] Orbital layer (T6, PM scope cut): `LayerOrbital` at 1.3 × body radius, Orbital Launcher (hotkey L) builds an Orbital Fighter (hits orbit only) and a Laser Satellite (hits land/naval from orbit); only orbit-targeting weapons hit orbit; `ChassisOrbital` saucer; `-demo-orbital` screenshot (`docs/screenshots/t6-orbital.png`)
  - [ ] Follow-up (T6): no ground-based anti-orbital weapon, so the only counter to a laser satellite is orbital fighters. Add one (e.g. an anti-orbit turret def with `LayerOrbital` in Targets) if orbit turns out too strong.
  - [x] Follow-up (T6): the AI never builds a launcher or reacts to orbital units (deliberately out of scope; `internal/ai` was being edited in parallel). Done in T9c (see the AI follow-ups in Phase 2). It never builds the lander (`CanTransfer` units are excluded from combat choices).
  - [ ] Follow-up (T6): orbital balance is untested in play. Run the equal-metal duel check once anything builds orbital units. *T9c: the AI builds them now (111 satellites, 40 orbital fighters over 200 sweep games).*
  - [ ] Follow-up (T6): client selection hides units whose surface normal faces away from the camera; orbital units just past the limb are visible against space but not selectable. Use a horizon test at the unit's own radius instead.
  - [ ] Follow-up (T6): orbital units have no orbit motion of their own (they hover like air until ordered). Real orbits (drifting, fixed-period) would need a design decision.
  - [ ] Follow-up (T6): `-demo-orbital` needs `-ai=false` (the AI kills player 1 before the launcher's output is ready).
- [x] Second planet (T7a, PM scope cut): `Config.Moon` adds body 2 (radius 0.5 × home, own seeded terrain/metal/nav from a separate RNG) in a tick-derived circular orbit (4 × home radius, 6 min period, 0.3 rad tilt); on by default in `cmd/game` and `simbench` (`-moon`), off in `DefaultConfig` (tests). Client: mesh per body (grey moon palette), camera focus body cycled with **Tab**, picking/selection only on the focused body. Screenshots `docs/screenshots/t7a-home-with-moon.png`, `t7a-moon-focus.png`
  - [x] Follow-up (T7a): units only ever start on body 1 and nothing can reach the moon yet. Done in T7b (orbital lander).
  - [ ] Follow-up (T7a): the AI reads only body 1's terrain (`ai.New(..., td)`). It ignores the moon, which is fine until T7b puts units there.
  - [ ] Follow-up (T7a): no on-screen marker for an off-screen body. At the default camera the moon is only in view for part of each orbit. A small HUD label/arrow pointing at the other body would help players find it.
  - [ ] Follow-up (T7a): the sun is fixed (`sunDir`), so whichever side of the moon faces away is always dark. No eclipses or shadows between bodies.
  - [ ] Follow-up (T7a): `-fakeunits` fakes live only on the start focus body.
- [x] Interplanetary transfer via orbital launcher (T7b, PM scope decision: conversion, not loading): the launcher builds an **Orbital Lander** (`CanTransfer`, `TransferSpeed` 150, `LandsAs` bot fabricator). `CmdTransfer{Units, Body, Pos}` (protocol, additive) sends it in system coordinates (`Body` 0 while in transit, untargetable, ignores commands), re-aimed at the moving target body each tick and sliding around orbit spheres; on arrival the same entity becomes a fabricator on the surface. Client: select landers, Tab to the moon, right-click a land spot; in-transit units drawn in system space with a marker. `sim/transfer_test.go` covers rejection, the flight, arrival, untargetability, determinism and expansion (launcher → lander → moon → extractor). Screenshots `docs/screenshots/t7b-transit.png`, `t7b-landed.png`
  - [ ] Follow-up (T7b): the AI doesn't expand to the moon (never builds a launcher or lander, and reads only body 1's terrain).
  - [ ] Follow-up (T7b): only conversion is implemented. Carrying an existing unit (e.g. the commander) needs load/unload orders and a cargo slot.
  - [ ] Follow-up (T7b): transfer only lands at the clicked spot; a water click is rejected silently. The client could show a ghost/validity like placement, or snap to the nearest land cell.
  - [ ] Follow-up (T7b): no way to transfer back from the moon (a lander becomes a fabricator; it could build a launcher on the moon, which works, but nothing tests it).
  - [ ] Follow-up (T7b): the flight is a straight chase with orbit-sphere sliding: no acceleration, no interception, and the arrival snaps the last <7.5 units. In-transit units have no destination in the snapshot, so the client can't draw their path.
  - [ ] Follow-up (T7b): in-transit units can't be selected by clicking (no focus body); they stay selected if they were.

## Phase 4 — Wrap (hours 34–36)
- [x] README with screenshots/GIF, build instructions (`README.md`, hero `docs/screenshots/readme-hero.png`; no GIF, since recording one would need a new dependency)
  - [ ] Follow-up: a battle GIF would show the game better. `-screenshot` saves one frame; a frame-sequence flag plus an external encoder (e.g. ffmpeg, outside the repo) could make one.
- [ ] Final DEVLOG reflection
