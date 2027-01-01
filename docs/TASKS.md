# Tasks

## Handoff summary (2026-12-04, end of the PM session; next: overnight PM run on Round 7)
- **Where things stand:** main is a full game: main menu and game setup → play vs the AI (or AI vs AI) on a planet with a moon, with sound and music. Rounds 1–6 of Ihsan's playtest feedback are all merged (PRs #56–#126). Balance is **PA values 1:1** (docs/PA_UNITS.md section 10), with PA-style energy (units and structures cost metal only; every builder and factory drains energy per metal). Guessed numbers live in `ASKS.md`.
- **Health of main** (after #126, `simbench -seeds 1-40 -ticks 40000`): p1 22 / p2 18, 0 unfinished, no NaN/panic, mean 17.3 min. Seeds 41–80 had 1 long game (seed 42) before #126. Hashes: `-ticks 3000` e30cffe75dd20e26, `-ai 1,2 -ticks 6000` 9fed2c0749f1e828.
- **Next work:** Round 7 below (details and acceptance criteria in `docs/FEEDBACK.md` → Round 7). **All Round 7 items are pre-approved by Ihsan** (see Overnight rules).
- **How the PM runs:** `docs/auto-manager.md` is the starting prompt. Coder and reviewer briefs are in `docs/pm/`. `scripts/pm/refresh.sh <branch>` merges main into a PR branch and resolves doc-only conflicts.
- **Open decisions for Ihsan:** ASKS.md (storage capacities, sight ranges, orbital launcher build rate). The 1-40 sweep leans slightly to p1.
- **Biggest open follow-ups:** R2b (splash damage, artillery arcs, and their counter tests), R3 (commander loadout + Uber Cannon), AI that builds AA turrets, culling models when zoomed far out (~8 ms at 500 units in icon view), per-weapon fire sounds, the pause menu's "Main Menu" button.
- **Biggest open follow-ups:** R2b (splash damage, artillery arcs, and their counter tests), R3 (commander loadout + Uber Cannon), AI that builds AA turrets, culling models when zoomed far out (~8 ms at 500 units in icon view), per-weapon fire sounds, live volume changes.
- **Branches:** merged branches were deleted on 2026-12-04. The locked `.claude/worktrees/lane-a|b|c` worktrees are from the retired lane sessions and can be removed by Ihsan.
## Handoff summary (2026-12-05, end of the overnight PM run on Round 7)
- **Where things stand:** main is a full game: main menu and setup → play vs the AI (or AI vs AI) on a planet with a moon, sound and music, now with cliffs and plateaus, clustered metal, alerts, icon health bars, a vision outline and AI anti-air. Rounds 1–6 plus 9 of the 12 Round 7 items are merged. Balance is **PA values 1:1** (docs/PA_UNITS.md section 10); guessed numbers live in `ASKS.md`.
- **Merged overnight:** Round 7: #129 SC1 (docs/SCOPE.md), #130 CAM6+I3, #131 AL1, #132 W1, #133 I4, #134 V9, #135 G13, #138 M3, #143 T2. Follow-ups: #136 pause-menu "Main Menu" + no 3D bars when icons show, #137 live volume, #139 icon-view model culling (~2 ms), #142 follow test made start-independent, #144 no building on cliffs, #145 AI builds AA turrets and adds Skyhooks to waves, #146 AI placement honors cliffs.
- **Open PRs for Ihsan:** **#140 G14 patrol 🔒👁**: reviewed READY (additive protocol, sweep 0 unfinished, screenshots OK) and refreshed onto main after T2, but the reviewer's merge command was denied by the permission system, so per the rules the PM did not merge it on its behalf. **#141 Skyhook/AA Turret models 👁**: reviewed READY, not pre-approved, so it waits for you.
- **Not started:** G15 (formation line) and G12 (landing phase). Both build on G14 (input.go, protocol), and PRs are never stacked on unmerged branches. Merge #140, then run them in that order. *Both are in since 2026-12-28 (#180, #182).*
- **Health of main** (cc8a680, after #146; `simbench -seeds 1-40 -ticks 40000`): p1 15 / p2 25, 0 unfinished, no NaN/panic. Seeds 41–80: 1 stalemate (seed 78, also before AI anti-air). Hashes: `-ticks 3000` d7dce7c436d07c70, `-ai 1,2 -ticks 6000` 36a7065f1c82daa9.
- **Open decisions for Ihsan:** (1) The 1–40 split moved from 22/18 to 16/24 with T2 and is now 15/25; changes since were symmetric, so look at cliff/start fairness. (2) Icon-view culling only recovered ~2 of ~8 ms without visual change; the rest needs "no models under icons at all" (a look change). (3) ASKS.md (storage capacities, sight ranges, orbital launcher build rate). (4) The "Decisions made overnight" list under Round 7.
- **Biggest open follow-ups:** G15, G12 (after #140), R2b (splash, artillery arcs), R3 (commander loadout + Uber Cannon), seed 78 stalemate, alert click-to-jump and missed "lost" alerts for one-shot kills, cliff faces as vertical walls, `-yaw/-pitch` overridden by G13 focus in screenshot mode, help line missing Q/P (after G14), per-weapon fire sounds. *2026-12-28: only the cliff walls are left (seeds 1-80 all finish since AI-3).*
- **Cleanup for Ihsan:** the permission system denies deleting remote branches. Merged but still on GitHub: client/cam6-i3-tilt-icons, client/al1-alerts, sim/w1-world-sizes, client/i4-icon-health, client/v9-vision-outline, client/g13-start-on-commander, client/pause-mainmenu-iconbars, client/live-volume, client/iconview-culling, sim/m3-metal-clumps, sim/follow-test-robust, sim/t2-cliffs, sim/no-build-on-cliffs, ai/anti-air, ai/placement-cliffs (and docs/handoff-round7-overnight after this PR). Old worktrees from earlier sessions (`.claude/worktrees/lane-a|b|c`, agent worktrees on sim/r2a-roster and sim/at2-lower-layers) were left alone.
- **How the PM runs:** `docs/auto-manager.md` is the starting prompt; briefs in `docs/pm/`; `scripts/pm/refresh.sh <branch>` merges main into a PR branch and resolves doc-only conflicts. Tell reviewers not to delete remote branches and to run `gh pr merge` as its own command.
- **How to verify anything:** the done checks in `docs/WORKFLOW.md`. `go run ./cmd/simbench -ai 1,2 -ticks 6000` is a quick deterministic smoke test; `-seeds 1-40 -ticks 40000` a fuller one.

## Ihsan's notes from playing on Windows (2026-12-29)
- [x] 9: a tutorial. *Done: six lessons in the main menu (`internal/lessons`, `client/tutorial*.go`).*

## Ihsan's quick changes (2026-12-29)
- [x] 4: nukes 10% bigger, and big explosions do their damage with a shockwave 👁🔒. *Done: `sim/shockwave.go`, `client/shockwave.go`, `-demo-stage shockwave`.*
  - [ ] Follow-up: the Colossus's stomp still hurts everybody at once.
## Ihsan's changes of 2026-12-29
- [x] 1: factories show a rising hologram of what they make, and the finished unit leaves through the gate 🔒👁 (`client/assembly.go`,
  `UnitState.Making` and `Made`; `-demo-stage works` and `docks`).
- [x] 5: the unit cannon is a cannon 👁: a howitzer that turns to its rally point, recoils and blasts bots out of its muzzle (`-demo-stage battery`, `landing`).

## What players complain about in strategy games (Ihsan, 2026-12-30: "Do research on players complaints about strategy games and see if we have those")
- [x] 👁 Pause and give orders, and four speeds, against the computer (`client/tempo.go`).
- [x] 👁 Circles around what turrets reach, selected and while placing one (`client/ranges.go`).
- [x] A match under way is on disk every two minutes (`client/saves.go`, `keepAlong`).
- [x] S clears the queues of selected factories. The warnings have their own volume. The setup screen says what each level of the computer makes.
  - [ ] Follow-up: nobody has tried the keys on a real Mac or Windows keyboard. On keyboards without a backslash key of its own they have to be set in Settings.

## Minimap (Ihsan, 2026-12-29: "add a minimap, check how PAT does it")
- [x] 👁 A map of the whole solar system in the bottom right corner (`client/minimap.go`, `minimapdraw.go`), with clicks, drags and orders on it.
- [x] 👁 Order buttons as small pictures without key names at the right edge; the factory panel moved to the left.
- [x] The order buttons cost speed on Low (Mac, 1,000 small units: 234 FPS before the map, 208 with it): their pictures are drawn once into a texture and kept (`commandpaneldraw.go`).
- [x] What the map still cost after that (Mac, #270: 215 FPS, 230 before the map): it goes on the screen without a blend mode of its own, its stars are drawn once, and above 120 FPS its picture isn't renewed more often than at 120.
  - [ ] Follow-up: time it on the Mac against 3088d5b (before the map) and b262092 (#270), also with `-perf-skip map`. Titans from near came out at exactly 240 FPS with the map and at 262 to 276 without; nothing in the code sets such a limit.
  - [ ] Follow-up: Titans' other buttons for its second camera: swap the two views, copy the big view, follow the alerts.
  - [ ] Follow-up: a key that hides the map (Titans: Q, which is Move here).
  - [x] The README's battle picture shows the new corner.
- [x] Selecting a huge army costs a third of the speed (Ihsan, 2026-12-30: "Speed up selection"; Mac, 1,000 titans on Low: 163 FPS, 115 with the army
  selected, 88 with a line held as well): the marks on the ground are worked out beside the drawing and go to the graphics card as one buffer
  (`marks.go`, `decalcrowd.go`), icons, circles and bars are one draw call (`overlaybatch.go`).
  - [ ] Follow-up: time it on the Mac against e6b5696 (the commands are at the end of `docs/measure/MEASURE.md`).

## Icons at one size (Ihsan, 2026-12-31: "give icons no max size by the way, just always overlay on your screen at a certain size")
- [x] 👁 One size at every zoom, close to Titans' own, on top of the models instead of in their place (`client/icondistance.go`).
- [x] 👁 Settings > Gameplay > Show unit icons: always, by distance or never, as in Titans. It was a switch in Graphics that nobody found.
- [x] 👁 The look stays as it was (Ihsan: "Change back to the old icon look"); a solid one with dark marks, as in Titans, was tried and taken back.
- [x] 👁 Settings > Gameplay > Icon size, 0.75x to 2x.
  - [ ] Follow-up: time it on the Mac against 5e494b7 (`docs/measure/MEASURE.md`, "Icons at one size").

## Icons by distance (Ihsan, 2026-12-31: "it should be based on units and how far the units are from the camera")
- [x] 👁 Each unit turns into an icon by its own distance from the camera, larger ones later (`client/icondistance.go`).
- [x] 👁 Icons grow a little the higher the camera is, up to a limit.
- [x] 👁 Settings > Graphics > Icon distance, as in Titans ("Icon Display Distance").
- [x] 👁 A selected crowd's circles no longer hide its icons, and those who only watch have icons and health bars.
  - [ ] Follow-up: time it on the Mac against 222ffd3 (`docs/measure/MEASURE.md`, "Icons by distance").

## Controls that StarCraft and Titans players expect (Ihsan, 2026-12-29: "Fix those five")
- [x] 👁 A group's number twice goes to the group.
- [x] 👁 Space goes to the last alert, then back; banners keep their place, last 8 s and take late clicks and clicks over enemies.
- [x] 👁 Jumps keep the camera's height above the ground, and a click on a banner is always the banner's (Ihsan, after the clip).
- [x] Esc deselects before it opens the menu.
- [x] F is idle fabricators everywhere: factories queue theirs with C, and the Flak Cannon is click only.
- [x] 👁 Zooming in goes to the ground under the mouse.
  - [ ] Follow-up: nobody has tried any of it with a real keyboard, mouse or trackpad on a Mac or on Windows.

## The camera as in Titans (Ihsan, 2026-12-31: "the camera feels really akward, look how pat does it")
- [x] 👁 What is under the mouse stays there while zooming in; the wheel glides instead of jumping, and in and out are the same size.
- [x] 👁 The view runs on for a moment after the arrows, and a planet that is let go of while it is pulled turns on.
- [x] The arrows no longer whirl the planet past from far out. Two at once are no faster than one.
- [x] Alt + middle-drag and Ctrl or Command + left or right turn the view, Ctrl or Command + up or down zoom, as in Titans.
- [x] An alert about a fight on the planet in view is flown to. Other jumps are cuts.
- [x] A Mac's slow wheel notches count in full and its quick ones don't leap; a trackpad is four times calmer, and sideways swipes don't zoom.
  - [ ] Follow-up: try the wheel and the trackpad on a real Mac. The numbers are from what macOS is documented to send (`wheelSense`).
  - [ ] Follow-up: pinching does nothing. raylib doesn't pass it on, so it takes a little Mac code of our own, which has to be built and tried on a Mac.
- [x] 👁 Second round (Ihsan: "mimic the camera with how it looks and functions exactly like PAT"): measured in his recording of Titans and in a streamed match. The lean by height (instead of CAM6's 4.5 to 85 degrees), the drag, the wheel's step, the lag, one zoom from the planet to the system, a second press of a group's number follows it, and Titans' settings: mouse pan speed, key pan speed, zoom speed, friction. The numbers and what is still a guess: `ASKS.md`, "The camera".
  - [ ] Follow-up: a recording of Titans with the arrow keys held, a planet flicked, the closest zoom and a click on an alert would settle what is left.
  - [ ] Follow-up: `CamAirAltitude` and `CamOrbitAltitude` in the protocol have no reader any more. Take them out with the next change of the network version.

## The rest of the playtest and of the practice match (Ihsan, 2026-12-29: "fix whatever needs fixing")
- [x] 👁 Ctrl + Shift + number adds to the group; Shift + number saves the view, as before (Ihsan). On a Mac groups are Command + number (Control is macOS's own).
- [x] 👁 Tab goes through the selected kinds, and a click on the only kind's picture goes there.
- [x] 🔒 H holds the position (`CmdHold`).
- [x] The edges of the screen move the view half as fast, and it no longer turns on drags.
- [x] 👁 A big army's orders are a few lines. The unit cannon says when it fires, and its barrel can be clicked.
- [x] A build order goes to all selected builders who can build it.
- [x] What a player's own missile destroys is gone from the map at once.
- [x] 👁 Units press the wrecks they stand on into the ground.
- [x] 👁 Warnings of armed satellites and armies on their way; a hint before building on a metal spot out of sight.
- [x] 👁 The end of a match can be watched for 4 seconds before the panel comes.
- [x] The release run compares only the battle's picture, and tries Apple silicon only when asked to.
  - [ ] Follow-up: all of the keys are untried on a real Mac or Windows keyboard, and the thresholds of the warnings in a real match.

## Moving and fairness (Ihsan, 2026-12-29: "fix whatever needs fixing")
- [x] 👁 Armies on an attack-move keep together and go side by side around corners and up ramps (`sim/march.go`, `nav/lanes.go`).
- [x] 👁 New units get a free spot each, in front of the factory or around its rally point (`sim/rally.go`).
- [x] Builders, healers and the Uber Cannon stop at the nearest place in reach; the Uber Cannon doesn't walk through a crowd.
- [x] Walking bombs don't all go off at the same crowd.
- [x] The easy computer player pauses between units, as in Titans, and sends smaller waves (`ai/level.go`).
  - [ ] Follow-up: nobody has played any of it yet; how long an army waits is a matter of taste (`marchSpread`, `marchWait`).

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
  - [x] Follow-up (T10): the AI's `resumeSite` workaround (T9c) for the approach bug is now only a safety net; consider removing it or extending it to turrets/extractors once AI behavior is re-measured. Done in T16: removed; with it off the 200-seed sweep changed only 4 games' end ticks (same winners, same mean/sd/max).
  - [x] Follow-up (T10): no way to clear a rally point from the UI yet (the sim accepts `CmdSetRally` with zero `Pos`). Done in T13: with only factories selected, right-click one of them (cursor hint "right-click: clear rally point").
  - [ ] Follow-up (T10): the rally marker is drawn only for selected factories.
    - [x] L3: the rally flag rings and line are painted on the terrain now (decal path).
  - [x] Follow-up (T10): the factory panel shows the first selected factory's progress only; with several factories selected the others aren't shown. Done in T13: queue counts are totals and each row has one progress segment per factory producing it (`-demo-factories 2`, `t13-multi-factory.png`).
  - [x] NIT (#44 review): the factory panel title overlapped the rally flag in the `-demo-factory` shot. Done in T13: three-line header on a background, clipped to the panel column.
- [x] Determinism across builds: a `-race` build hashed differently from a normal build once units moved (FMA fusion; the Go spec allows it). Done in T11: every float product in the sim is explicitly rounded (`float64(a*b)`), and the sim uses `mathx.Sin/Cos/Atan/Asin/Acos/Atan2` (ported from Go's math with rounded products) because `math.*` trig differs between arm64 and amd64. Normal, `-race` and `GOARCH=amd64` builds now give the same hash (40-game sweep identical). `TestNoFusableFloatMath` guards it statically; the cross-build command is in WORKFLOW.md. See ARCHITECTURE.md, Determinism.
  - [x] Follow-up (T11): `internal/ai` still has 4 unrounded float products and `math.Sin/Cos` (`ai.go`: `s.hp * s.dps`, three `AngleTo(...) * Radius`, the wave-point rotation). No measured game changed, but before lockstep multiplayer with AI on every peer, apply the same rules there and add `../ai` to `fmaDirs` in `sim/fma_test.go` (or move the check to a shared test helper). Done in T14: three products rounded and `mathx.Sin/Cos` in `rally`; `TestNoFusableFloatMath` covers `../ai` via `fmaCommandDirs`. The fourth product is in `canPlace`, which PR #46 rewrites, so it's exempt through `fmaPending`.
    - [x] Follow-up (T14): once PR #46 lands, delete the `ai.go:canPlace` entry from `fmaPending` in `sim/fma_test.go` (and the mechanism if empty), and merge `fmaCommandDirs` into `fmaDirs` (they were kept on separate lines to avoid a conflict with #46). Done in T12 (#46): `fmaPending` removed entirely, `../ai` is in `fmaDirs`.
  - [x] Follow-up (T11): cross-architecture is verified only for darwin/arm64 vs amd64 under Rosetta (GOAMD64=v1). A `GOAMD64=v3` build may use FMA on amd64 too; the rounding rule should cover it, but it's untested. *Tested 2026-12-28: a `GOAMD64=v3` simbench gives the same hashes as the normal build, and it is part of every round's checks since.*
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
  - [x] Follow-up (#10): placement rules are mirrored in `client/hud.go` (`placeEnv.place`) as well as `sim/build.go` and `internal/ai`. Keep them in sync, or move them to a shared package. Done in T12: `internal/placement`, called by all three.
- [ ] (later) Context-sensitive hotkeys: the same key means different things depending on selection (e.g. P = build fabricator from the factory menu, P = patrol when units are selected). The structure is in place (#10: `keymap` and `contextStack` in `client/hud.go`, most specific context first); add bindings there. Patrol also needs a new `CmdPatrol` in protocol and sim.

## Phase 2 — Combat + opponent (hours 20–28)
- [x] Health, weapons, projectiles, target acquisition by layer (`sim/combat.go`; 500-unit battle 0.37 ms/tick)
  - [x] Follow-up (client): draw `Snapshot.Projectiles` (interpolate by ID, team color from `Owner`). Projectiles fly a straight chord, so long shots dip up to ~6 units under the surface curve; draw them a little above it or lift the muzzle. Done in T3 (`client/combat.go`): instanced team-colored streaks, lifted to ground + 2; also health/build bars and death/impact flashes. Screenshot `docs/screenshots/t3-combat.png` (`-demo-battle`).
    - [x] Follow-up (T3): a shot fired this tick has no direction yet and draws as a round blob for one tick. Could aim it at `Target` instead. Done in T5c: new shots point at their target's interpolated center.
    - [x] Follow-up (T3): bars are drawn for every visible unit, including ones on the horizon limb, and they can overlap in dense blobs. Fine at 3000 fake units (still at the vsync cap); consider hiding bars past a camera distance if it gets noisy. Done in T5c: `barsCulled` hides unselected bars near the limb and past 3.6 radii from the camera.
    - [ ] Follow-up (T3): `-demo-battle` waits for the first AI-vs-AI fight with 9+ shots near one spot (seed 1: tick 10860). AI fights are small (12+ shots never happened in 40 min on seeds 1–5), so the screenshot shows a skirmish, not a big battle.
  - [ ] Follow-up: projectiles ignore terrain (no blocking by hills) and always hit (homing). Fine for v1; revisit if combat feels too predictable.
  - [x] Follow-up: no area damage (bombers and destroyers deal single-target damage), no friendly fire, no veterancy or armor classes. *R2b: splash is in. No friendly fire, veterancy or armor classes, like PA.*
  - [x] Follow-up: units don't turn to face their target, and structures and the commander don't prefer high-value targets. Nearest-in-range only. Done in T15: target priority (armed threats to my layer, then armed structures, then other units, then other structures; nearest, then lowest ID; a unit on a lower-class target switches on its next scan), and stationary mobile units turn at `TurnRate` and fire within ±30° (moving units and structures fire in any direction).
  - [x] Follow-up: idle units only engage enemies already in range; they don't walk to fight enemies they can see (no sight radius yet), and attack-move units don't chase. Done in T15: `Def.SightRange` (~1.3 × range); idle non-builders and attack-moving units walk toward the best enemy in sight (`OrderEngage`), leashed to the sight circle where the engagement started; plain moves don't divert.
    - [ ] Follow-up (T15): `BenchmarkBattle500` 0.37 → 0.48 ms/tick (worst 0.7 → 1.25 ms): engagement moves keep more units moving (separation) and each engagement plans one A* path (repaths at most once a second). Fine at 500 units; if it matters, skip A* for short engagements on open ground.
    - [ ] Follow-up (T15): `engageSkip` remembers one target per unit (an unreachable or escaped target is not engaged by sight again until the next engagement starts). A unit can still chase two alternating escapees; never seen, but a per-unit cooldown would bound it fully.
    - [ ] Follow-up (T15): builders (commander, fabricators) never engage by sight when idle, to keep commanders from walking into fights. Revisit if idle commanders feel too passive.
    - [x] Follow-up (T15): `internal/ai`'s `TestAIUsesOrbital` was pinned to seed 4, which T15 made end before either side had a satellite. Done (PM extended the scope to that test file): the scenario is now built directly (player 2 established with a launcher, player 1 below the gate, tough commanders) and must happen on at least one of seeds 1, 2, 3, 7, 8; hard rules are checked on every run. After #49 (T16) about 1 seed in 3 misses (player 1's launcher never finishes; possibly sniped by T16 lasers, unverified). If misses grow, look at that before adding seeds.
    - [x] Follow-up (T15, AI): a counter-launcher can starve. The factories take all the metal, so the launcher builds at ~7% efficiency, and the commander hovers at the edge of build range (52.5–54.7 vs reach 53). Seen in the built orbital scenario (seed 3, 4 extractors: unfinished after 20000 ticks). Pause factory production while the counter-launcher is under construction, or have the builder approach to well inside range. *T17 fixed the hovering (builders keep working within reach + their radius once in range); the starvation (AI economy) remains.* Done in T19: while the counter-launcher (or its anti-orbit units) is building and metal storage is below 10% with demand over income, the other factories queue nothing until storage is back above 50%. Sweep: counter-launchers finished 21 of 46 → 29 of 47, mean build 101 → 73 s (floor 67.5 s).
    - [x] Follow-up (T15 sweep): "stuck" games 6 → 14 of 200 (13 commanders, 1 destroyer; 7 → 12 after #49), all with the same signature as on `main`: a commander on a build-approach move ~54 from a site, wedged against its own structures (seed 43: 13.6 from an energy plant and 12.1 from a turret, overlapping both). Not caused by T15 code paths (the commander is a builder with no weapon target; the count is 15 with facing disabled). It's a movement/placement issue: AI structures placed close enough to trap the commander. *Done in T17: not a trap but a 2–5 tick cycle at the edge of reach (in range → approach move popped → pushed out of the structures it overlapped → out of range → approach again). Builders now keep working within reach + their own radius once in range, and a stalled approach ends. Sweep: 12 stuck games → 0 (the destroyer case also gone, by divergence; it was a different signature).*
    - [x] Follow-up (T17): structures are porous to a unit that keeps pushing. The separation push is capped at the unit's speed per tick, and part of it goes into the sideways slide, so steering (also speed per tick) wins and a unit crawls through a tight ring of turrets (seen while writing the T17 tests). That's why commanders end up overlapping their own structures. Consider not capping the push from structures (or capping only the slide). *Done in T18: a unit's center can't move deeper into a structure's footprint (steering slides along it, separation drops the inward push), A* avoids cells around structures (`nav.SetAvoid`), and a unit pinned between coast and structure squeezes past. Sweep: 0 → 1 stuck (a terrain pocket, not a structure), 0 unfinished.*
      - [ ] Follow-up (T18): units may still overlap a structure by up to their own radius (`SolidOverlap` = 1; only the center is hard-blocked). Smaller values wedged units in the AI's narrow gaps. Paths model unit size now (`nav/streets.go`) and the AI keeps factory doors free, so a smaller value is worth another try.
      - [ ] Follow-up (T18): the coast-squeeze exception (pinned between coast and structure → soft) has no unit test, only the sweep. Seed 153 still has one scout stuck in a coastal pocket (water on three sides, no structure in contact), the old terrain signature.
      - [ ] Follow-up (T18): separation's own slide (`slideDir`) still picks its side by heading, while steering's `solidSlide` picks by the waypoint's side. They agree in the common case; unify if units are seen jittering at structure corners.
  - [ ] Follow-up: a chase toward a moving target re-plans A* at most once a second per unit. Watch the cost if hundreds of units get `CmdAttack` on fleeing targets.
  - [x] Follow-up: playtest balance. The turret (120 range) outranges every land unit; only the destroyer (150) outranges the turret (the frigate's 110 doesn't). The AI's waves now re-aim and focus the commander (T4). Done in T5: the turret stays at 120 (range 100 made no measurable difference, and a turret is fragile for its cost); heavy bot 560 HP / 55 damage and tank 70 damage, because heavies lost every equal-metal duel.
    - [ ] Follow-up (T5): air and naval balance is untested in play (the AI never builds them). Run the equal-metal duel check (DEVLOG T5) for them once something builds them. *T9b: the AI builds them now (3033 air, 1105 naval units over 200 sweep games), so this can be done.*
- [x] Commander death = game over screen (`sim/gameover.go`, `client/gameover.go`, `simbench -stop`)
  - [x] Follow-up: the client still sends commands after game over (the sim ignores them). Hide the HUD/build menu or show a "spectating" hint, and maybe offer restart instead of only Esc. Done in T5c: spectator mode (no commands, menus/ghost/selection cleared, camera free), Enter restarts with the same seed + AI, Esc quits.
    - [ ] Follow-up (T5c): the bar thresholds (`barMinFacing` 0.25, `barMaxDist` 3.6 radii) are eyeballed from screenshots; tune in the playtest pass.
    - [ ] Follow-up (T5c): restart rebuilds the world with the same seed only. A "new seed" option would need new terrain meshes in the client (`App.restart` keeps them).
  - [x] Follow-up: an eliminated player's projectiles in flight still land (they were fired before the commander died). Fine for v1; drop them in `updateGameOver` if it looks wrong. Done in T15 (PM decision: drop them).
  - [x] Follow-up: AI vs AI takes ~20 minutes of game time to end (seed 1: tick 23781, `simbench -ai 1,2 -ticks 30000 -stop`); `simbench -ai 1,2 -ticks 6000` ends with both alive. Tune AI aggression or unit balance in the playtest pass. Improved in T4 (AI re-aim, focus fire, third factory): seed 1 ends at tick 12969; seeds 1–8 end between 9953 and 23886. `-ticks 6000` still ends with both alive (first waves arrive around then).
  - [x] Follow-up: kills aren't attributed to a killer (no damage source); `Player.Lost` counts losses only. Done in T15: the lethal hit's owner gets `Player.Kills` / `PlayerState.Kills` (projectile and hitscan); units destroyed by elimination credit nobody; simbench prints kills.
    - [x] Follow-up (T15, client): show kills in the HUD or game-over screen (`PlayerState.Kills` is in the snapshot). *Done on the game-over screen: a line under the banner's detail line, "Player N: K kills" per player in team colors (`gameOverKills`, tested); the band grew 170 → 200 px and "Return to menu" moved down with it. Screenshots `docs/screenshots/t15-kills-{before,after}.png`. Not in the in-game HUD.*
    - [ ] Follow-up (T15): `-demo-gameover` kills the commanders directly, so its screenshot always shows 0 kills. Running the game AI vs AI for a while first would show real numbers.
- [x] Simple AI player (Lane B): `internal/ai`, snapshot-driven like a client; player 2 in `cmd/game`, `simbench -ai 1,2`
  - [x] Follow-up: waves need combat to matter. Done in T4: waves re-aim at the enemy commander every 5 s (only idle units or units whose target moved > 60), units within 200 of it get `CmdAttack` on it, and with no commander they go for the nearest enemy structure. AI vs AI now ends on seeds 1–8 (seed 1: tick 12969).
  - [x] Follow-up: the AI only builds land factories (bot, vehicle). Air and naval would need site choice for water and a reason to use them. Done in T9b: an air factory after 2 land factories and 5 extractors (sooner if the enemy has armed air); a naval factory only on water next to land within a 450 walk of the base whose sea comes within 250 of the enemy's start (174 of 400 AI players in the sweep). Bombers join waves, fighters stay home as anti-air, ships sail as a fleet to the water closest to the enemy commander.
    - [x] Follow-up (T9b), done in AI-5: the fleet's effect is unmeasured. It parks at the water cell closest to the enemy commander and shells what's in range; if the commander is inland, ships may sit out of range all game. Count fleet kills, or aim at the nearest enemy structure in range of the water.
    - [x] Follow-up (T9b): fighters only defend the base. They never escort waves, so a wave's bombers meet enemy fighters alone. Done in T16: home fighters with no air threat at the base escort the waves' bombers (`escort.go`).
    - [x] Follow-up (T9b): the AI doesn't react to orbital units or build a launcher (still out of scope). Done in T9c: a launcher once established, up to 3 laser satellites attacking the enemy commander, and a counter (launcher early + orbital fighters while the enemy has more armed orbital units; fighters hunt enemy orbital units anywhere on the body).
    - [x] Follow-up (T9c), the launcher part done in AI-5: when only one side gets laser satellites, that side won 55 of 58 sweep games. Mostly it's the richer side reaching the gate first, but orbit snowballs. The counter usually comes late (the satellite is already over the base). Consider reacting to an enemy *launcher* (it's visible) instead of waiting for the first satellite, or a ground anti-orbit def (T6 follow-up).
    - [x] Follow-up (T9c): the AI's own orbital fighters only hunt enemy orbital units. They never escort its satellites, so an enemy fighter screen picks the satellites off one at a time. Done in T16: with no enemy orbital unit to hunt, they escort the satellites.
    - [x] Follow-up (T9c): satellites `CmdAttack` the enemy commander straight away, shooting what they pass. They could instead take out turrets or factories first, or pick up the commander's position when it moves out of range (the 5 s re-aim only re-orders idle satellites). Done in T16: `strikeTarget` (turrets/factories within 150 of the path or 300 of the commander first, recomputed every 5 s from the commander's current position).
    - [x] Follow-up (T16): satellites pick targets independently, so all three can stack on the same turret. Unmeasured whether spreading them (or skipping targets another satellite already has) would end games sooner. The sweep has no per-target counter. Done in T19: `strikeTargets` assigns distinct targets (kept targets first, lower ID wins; focus fire only when every candidate is taken). Samples with two satellites on one structure 346 of 392 → 0 of 142 (`TestOrbitSweep`); game length unchanged (mean 12.7 min), so spreading didn't end games sooner.
    - [x] Follow-up (T16): orbital fighters exist only when the enemy had orbital units (`wantAO`), so satellite escorts are rare (67 orbital fighters over 200 games). Consider building one or two fighters per satellite once the enemy has a launcher. Escorts are covered by unit tests, but their effect isn't measured in the sweep. Done in T19: the launcher builds a fighter after each of the first satellites, up to 2 (`wantEscort`, economy gate). Orbital fighters 134 → 275, satellites 199 → 176, satellites destroyed before the game ended 47% → 44%, land combat metal per player-minute −1.0%.
    - [x] Follow-up (T19), the launcher part done in AI-5: "only one side had satellites → it won" is still 65 of 66 (63 of 64 before T19; 55 of 58 in T9c). A faster counter-launcher doesn't help when it starts only after the first satellite is overhead. Next: start the counter when the enemy *launcher* appears (it's visible), or a ground anti-orbit def (T6 follow-up).
    - [ ] Follow-up (T19): the urgent-build hold looks only at metal. Energy doesn't limit anything today (T5); if that changes, hold for energy too (the efficiency factor is per resource). *E1 made energy limit builds; tracked as an E1 follow-up in Phase 5.*
    - [ ] Follow-up (T19): "only one side had satellites → it won" is still 65 of 66 (63 of 64 before T19; 55 of 58 in T9c). A faster counter-launcher doesn't help when it starts only after the first satellite is overhead. Next: start the counter when the enemy *launcher* appears (it's visible), or a ground anti-orbit def (T6 follow-up).
    - [x] Follow-up (T19): the urgent-build hold looks only at metal. Energy doesn't limit anything today (T5); if that changes, hold for energy too (the efficiency factor is per resource). *E1 made energy limit builds; tracked as an E1 follow-up in Phase 5.* *Same as the E1 follow-up in Phase 5.*
    - [ ] Follow-up (T19): `TestOrbitSweep` (`internal/ai/sweep_test.go`, skipped unless `ORBITFALL_AI_SWEEP` is set) measures what simbench's sweep doesn't (satellites/fighters per player, counter-launcher time, pile-on, the one-side-orbit ratio). Fold those counters into `cmd/simbench` if they're wanted there.
    - [x] Follow-up (T9c, sim): a builder that needs a second approach drops its build order, leaving the structure unfinished (seen with launchers and turrets at 0–0.4%). The AI now resumes abandoned *unit-building* structures. Abandoned turrets, extractors and energy plants are still left behind (resuming them made games longer). A sim-side fix (re-approach instead of dropping, or let a builder resume its own target) would help humans too.
    - [ ] Follow-up (T9c): the gates (8 extractors, 18 metal/s, floating metal; 3 satellites) are tuned from one sweep. Land combat metal per player-minute is −3.8% with orbit on vs off; revisit if orbit gets rebalanced.
    - [ ] Follow-up (T9b): 5-min metal income dropped 15.3 → 13.9/s (the air factory competes with extractors), and the richer player now wins 137 of 184 decided games (was 152 of 174).
  - [x] Follow-up: no defense logic. Done in T4: enemy mobile units within 300 of the base or 120 of an AI structure draw the home units (and new units) out to attack-move at them; they rejoin wave duty when the threat is gone. The commander stays home (walk-limited build leash).
  - [x] Follow-up: `ai.canPlace` duplicates `World.CanPlace` (kept in sync by a test). If placement rules grow, move them into a shared package that both import. Done in T12: `canPlace` calls `placement.Check`; the mirror test is replaced by `TestSimPlacementIsSharedCheck` and direct tests in `internal/placement`.
  - [x] Follow-up (T4): AI vs AI is lopsided: player 2 lost on 6 of seeds 1–8 (7 of 8 in an earlier tuning), usually with lower metal income. Check whether the spawn rule gives player 2 worse starts (fewer nearby metal spots, more water) or whether something in the sim/AI order favors player 1. Done in T5: it was the spawn rule (player 2 got coastal/island starts). Fair scored pair on one landmass with a random side: 94/97 over 200 seeds. Swapping sides showed no order bias.
    - [ ] Follow-up (T5): starts score equally, but the game still follows the start position (170 of 192 when swapped). See Decisions for Ihsan.
  - [x] Follow-up (T4): game length varies a lot (seed 7 takes 23886 ticks, ~20 min). Improved in T5 (900 walk for extractors, up to 6 factories while metal floats): 155 of 200 games in 8–15 min, mean 12.0, sd 4.3, but 9 of 200 still don't end by 40000 ticks, because defenders win at their own base. Waves trickle into the enemy's turrets and defenders; ideas: retreat a wave when it falls below half strength, merge it with the next wave, or attack weaker targets (outlying extractors) first. Done in T9a: all three. 0 of 200 unfinished, mean 11.9, sd 3.6, 7 over 20 min (longest 32.8 min, seed 152).
    - [ ] Follow-up (T9a): raids cut 5-min metal income ~17% (18.9 → 15.6/s), and the richer player now wins 152 of 174 decided games (was 127 of 168). That may sharpen the start-position effect (Decisions for Ihsan). Re-run the side-swap check if starts get reworked.
    - [ ] Follow-up (T9a): strength is hp × dps per group (Lanchester), ignoring range, so turrets (120) and heavies count the same as short-range units with equal hp × dps. The enemy commander is left out of "defenders" on purpose (it's the target). Tune here if raids look too cautious or too eager.
    - [ ] Follow-up (T9a): the AI sees all enemy units (no fog of war in the snapshot). If fog is ever added, raid and recall decisions need "last seen" memory. *G7: fog is in; the AI remembers the enemy commander (last sighting, else the start) but raids, recalls and threat counts use only enemies in sight.*
    - [x] Follow-up (T9a): retreating units walk home by `CmdMove` with no regrouping on the way, and units still walking home miss a launch (they join the one after). *Done in AI-2: they join the wave behind them.*
  - [x] Follow-up (T4), done in AI-5: the AI uses walking distance (Dijkstra over land cells) only for extractor sites. Waves and defenders still attack-move by straight-line target choice, and base sites (within 300 of the base) are picked by straight-line distance too.
  - [x] Follow-up (T4): defense ignores air/naval threats specifically and never pulls a wave back home. If the base is attacked while the army is away, only new units and the commander respond. *Wave recall done in T9a:* 3+ enemies within 300 of the base that are stronger than the home units + turrets recall the wave (except units within 200 of the enemy commander). Air/naval threats are still not handled specifically. *Done in T9b:* each defender attacks the nearest threat its weapon can hit (per layer: fighters at bombers, land units at raiders and ships), and every factory that can builds anti-air first while the enemy has more armed air than the AI has anti-air (at least 3). Turrets can't hit air in the current defs.
  - [x] Follow-up (T9a): the commander's short leash only held while a fabricator was alive; after they died it walked out to far extractors again. It now keeps the leash once any fabricator has been finished. T9b (PR #39 review): `TestAICommanderLeashOutlivesFabricators` kills every fabricator for 5 minutes and checks the commander stays within the leash (fails at 321 from home with the old check); `hadFab` is set once per Think.
  - [x] Follow-up (PR #37 review): `TestAIBuildsEconomyAndArmy` counted fabricator deaths as combat losses (via `Player.Lost`); it now tracks combat unit IDs test-side. `simbench -debugstuck` printed from goroutines in completion order; it now buffers per seed and prints in seed order. Both done in T9a.
  - [ ] Follow-up (T4, sim): A* sends a land unit on very long detours when the goal is just across water (seed 8: a spot 199 from the base reached through a path 900+ from it). Correct behavior for the nav graph, but a player clicking there would be surprised. Consider warning or refusing build orders with a huge path/straight-line ratio.
- [x] Playtest + bugfix pass (T5): `simbench -seeds` sweep harness; spawn fairness; units no longer get stuck on structures or parked units (1962 stuck units in 200 games → 0); AI expansion and factory caps; heavy unit buffs; per-def turn rate and arrive distance. No NaNs or panics in 200 games.
  - [x] Follow-up (T5): the 4-player (or 3-player) spawn still uses the old greedy farthest rule; generalize the fair-pair search if more players are ever configured. *Done in MN-3 (`fairGroup`).*
  - [ ] Follow-up (T5): `simbench -seeds` health checks don't yet flag economies that stall while spots remain, or units that never leave the factory. Add them if those show up.

## Phase 3 — Stretch (hours 28–34)
- [x] Orbital layer (T6, PM scope cut): `LayerOrbital` at 1.3 × body radius, Orbital Launcher (hotkey L) builds an Orbital Fighter (hits orbit only) and a Laser Satellite (hits land/naval from orbit); only orbit-targeting weapons hit orbit; `ChassisOrbital` saucer; `-demo-orbital` screenshot (`docs/screenshots/t6-orbital.png`)
  - [ ] Follow-up (T6): no ground-based anti-orbital weapon, so the only counter to a laser satellite is orbital fighters. Add one (e.g. an anti-orbit turret def with `LayerOrbital` in Targets) if orbit turns out too strong.
  - [x] Follow-up (T6): the AI never builds a launcher or reacts to orbital units (deliberately out of scope; `internal/ai` was being edited in parallel). Done in T9c (see the AI follow-ups in Phase 2). It never builds the lander (`CanTransfer` units are excluded from combat choices).
  - [ ] Follow-up (T6): orbital balance is untested in play. Run the equal-metal duel check once anything builds orbital units. *T9c: the AI builds them now (111 satellites, 40 orbital fighters over 200 sweep games).*
  - [x] Follow-up (T6): client selection hides units whose surface normal faces away from the camera; orbital units just past the limb are visible against space but not selectable. Use a horizon test at the unit's own radius instead. Done in T13: `hiddenByBody` (sight line vs. the body's sphere).
  - [ ] Follow-up (T6): orbital units have no orbit motion of their own (they hover like air until ordered). Real orbits (drifting, fixed-period) would need a design decision.
  - [ ] Follow-up (T6): `-demo-orbital` needs `-ai=false` (the AI kills player 1 before the launcher's output is ready).
- [x] Second planet (T7a, PM scope cut): `Config.Moon` adds body 2 (radius 0.5 × home, own seeded terrain/metal/nav from a separate RNG) in a tick-derived circular orbit (4 × home radius, 6 min period, 0.3 rad tilt); on by default in `cmd/game` and `simbench` (`-moon`), off in `DefaultConfig` (tests). Client: mesh per body (grey moon palette), camera focus body cycled with **Tab**, picking/selection only on the focused body. Screenshots `docs/screenshots/t7a-home-with-moon.png`, `t7a-moon-focus.png`
  - [x] Follow-up (T7a): units only ever start on body 1 and nothing can reach the moon yet. Done in T7b (orbital lander).
  - [x] Follow-up (T7a): the AI reads only body 1's terrain (`ai.New(..., td)`). It ignores the moon, which is fine until T7b puts units there. Done in T16: `Driver` passes every body's terrain (`Player.AddTerrain`) when the sim has `Terrain(BodyID)` (optional `ai.TerrainSource`); no protocol or sim change.
  - [x] Follow-up (T7a): no on-screen marker for an off-screen body. At the default camera the moon is only in view for part of each orbit. A small HUD label/arrow pointing at the other body would help players find it. Done in T13: screen-edge arrow with name and distance (`t13-body-marker-*.png`).
  - [ ] Follow-up (T7a): the sun is fixed (`sunDir`), so whichever side of the moon faces away is always dark. No eclipses or shadows between bodies.
  - [ ] Follow-up (T7a): `-fakeunits` fakes live only on the start focus body.
- [x] Interplanetary transfer via orbital launcher (T7b, PM scope decision: conversion, not loading): the launcher builds an **Orbital Lander** (`CanTransfer`, `TransferSpeed` 150, `LandsAs` bot fabricator). `CmdTransfer{Units, Body, Pos}` (protocol, additive) sends it in system coordinates (`Body` 0 while in transit, untargetable, ignores commands), re-aimed at the moving target body each tick and sliding around orbit spheres; on arrival the same entity becomes a fabricator on the surface. Client: select landers, Tab to the moon, right-click a land spot; in-transit units drawn in system space with a marker. `sim/transfer_test.go` covers rejection, the flight, arrival, untargetability, determinism and expansion (launcher → lander → moon → extractor). Screenshots `docs/screenshots/t7b-transit.png`, `t7b-landed.png`
  - [x] Follow-up (T7b): the AI doesn't expand to the moon (never builds a launcher or lander, and reads only body 1's terrain). Done in T16: lander → `CmdTransfer` next to the best moon metal spot → extractors + one turret (`expand.go`); 153 landers, 656 moon extractors over 200 sweep games.
  - [ ] Follow-up (T16; AI-5: in 12 games with the moon no outpost lost an extractor, because only landers can fly there; the one danger is a rival's outpost turret nearby. It stays as it is until armies can fly): the AI's moon outpost is economy only: one turret, no army, no factory or launcher there, and no reaction to enemy units on the moon (it only stops landing at spots with an enemy structure within 150). Up to 3 landers are sent in all, so a contested moon is given up after that.
  - [ ] Follow-up (T16): the AI learns the other bodies through `ai.TerrainSource`, an optional method on the wrapped sim. A networked AI (or one wrapping something other than `sim.World`) would need every body's `TerrainData` from the startup message instead; nothing sends that over the wire yet.
  - [ ] Follow-up (T7b): only conversion is implemented. Carrying an existing unit (e.g. the commander) needs load/unload orders and a cargo slot.
  - [x] Follow-up (T7b): transfer only lands at the clicked spot; a water click is rejected silently. The client could show a ghost/validity like placement, or snap to the nearest land cell. Done in T13: landing ghost + hint, water snaps to the nearest land cell within 40, farther is red with a reason and sends nothing (`t13-transfer-preview.png`).
    - [ ] Follow-up (T13): the client's landing rule assumes the transfer unit lands as a land unit (true for the only def). `DefInfo` has no `LandsAs`; add it (protocol, additive) if a naval or air lander appears.
  - [ ] Follow-up (T7b): no way to transfer back from the moon (a lander becomes a fabricator; it could build a launcher on the moon, which works, but nothing tests it).
  - [x] Follow-up (T7b): the flight is a straight chase with orbit-sphere sliding: no acceleration, no interception, and the arrival snaps the last <7.5 units. In-transit units have no destination in the snapshot, so the client can't draw their path. Done 2026-12-30 (`internal/flight`, `client/trips.go`); no interception, as in Titans.
  - [x] Follow-up (T7b): in-transit units can't be selected by clicking (no focus body); they stay selected if they were. Done in T13: clickable and hoverable through their wire marker from any focus.

## Phase 5 — Playtest feedback, round 1 (from `docs/FEEDBACK.md`)
Item IDs match `docs/FEEDBACK.md`, which holds the desired behavior and acceptance criteria. Use the ID in branch names and PR titles. One item per PR.
**Review rules (from FEEDBACK.md):**
- 🔒 the protocol batch (P1) and 👁 visual items are **left for Ihsan to merge**. All of the protocol changes behind the 🔒 items (V2, V3, G5, G7, G8, G9) land in P1, so their later logic PRs change no protocol. Those follow the normal flow unless they're also 👁. The reviewer subagent reviews them and comments, but doesn't merge.
- Everything else follows the usual reviewer-merges flow.
- Visual PRs attach before and after `-screenshot` images.

**Energy direction (Ihsan, 2026-12-03, resolves the T5 "energy never limits anything" decision):**
- Metal is the physical material units and buildings are made of. Energy powers fabrication, turning metal into finished units.
- Most energy should be spent during unit fabrication, and by buildings that are powering an active task (a factory producing, the orbital launcher building).
- Constructing buildings should cost more metal than energy.

- [x] **P1 — protocol batch** 🔒 (one PR, Ihsan merges). Covers:
  - unit order queues and build queues in `Snapshot` (V2/V3);
  - a `Follow{TargetID}` command (G5/G6);
  - a `DeleteStructures{IDs}` command (G9);
  - a per-team filtered `Snapshot` with a ghost list, and a vision radius in defs (G7/G8).
  - Logic that isn't built yet is stubbed. Blocks V2, V3, G5, G6, G7, G8 and G9.
  - Also added: `Resource.Efficiency`, the sim's exact granted factor (for U3), and `UnitState.Building`, what a unit put build progress into this tick (for V4).
  - Real now: order queues, `Resource.Efficiency`, delete, and a minimal follow. Stubbed: fog filtering and ghosts (`SnapshotFor` sends everything).
  - Follow-ups: G5 refines follow spacing (followers spread around the target instead of separation alone) and makes the client issue `CmdFollow`. G7 makes `cmd/game` and the AI use `SnapshotFor(player)`, and fills `OrderQueue` only for the viewer's own units. U3 can switch from its client-side efficiency estimate to `Resource.Efficiency`. Decide whether deleted structures should count in `Player.Lost` (they do now).
- [x] **E1 — energy economy rework** (sim/defs costs and econ, AI tuning, sweep). Implements the energy direction above. *Done: structures cost 3–4x more metal than energy, units 3x more energy than metal (air/orbital 4x); factory/launcher build rate 15 → 20 keeps unit build times; commander energy 50 → 20/s (storage 5000 → 1500), plant 30 → 20/s. No new defs field: a factory's energy draw comes from its unit costs, so it draws only while producing. The AI keeps energy income ≥ 1.4x metal income and reacts to a dry energy store. 40-seed sweep: energy throttles 7% of AI ticks (0% before; 33–46% when the AI ignores energy), 2.9 plants per player per game (1.0 before).*
  - [ ] Follow-up (E1): structures are about half their old total cost, so they build ~2x faster (commander: extractor 8 → 4 s, factory 30 → 16.5 s) and the first AI factory lands ~20 s sooner (5-min metal income 12.5 → 17/s). Game length didn't move (mean 12.9 → 12.1 min). Lowering builder rates (tried 15/8/10) didn't change the sweep, so they were left alone; revisit if the opening feels rushed in play.
  - [ ] Follow-up (E1): the T19 urgent-build hold still looks only at metal. Energy now throttles builds, so it could hold for energy too.
  - [ ] Follow-up (E1): optional per-def "active energy" (a factory drawing extra energy/s while producing, on top of unit costs) was not needed; add it if factories should cost energy beyond their units.
- **Client: readability**
  - [x] **V1** — selection ring projected onto the terrain 👁. Its projection helper is reused by V2/V3. `client/surfacedecal.go`: `projectCircle` / `projectRibbon` onto the exact rendered mesh, `decalBatch` draws every ring in one batch with a view-ray depth bias. Screenshots `docs/screenshots/v1-unit-slope-{before,after}.png`, `v1-structure-{before,after}.png`.
    - [x] Follow-up (V1): the hover ring and placement-ghost ring (`hudraw.go`), the transfer landing ring and the rally flag rings (`input.go`) still use flat `drawRing`. Move them onto `decalBatch` once U1 is done with those files (V2 can do the rally/landing ones). *Done: placement and transfer landing rings are decals too.*
    - [x] Follow-up (V1): if V6 (hex tiles) changes the terrain mesh, `planetMesh.surfaceAt` must follow the new triangles, or decals will float or sink again. *Done in V6: `surfaceAt` and `pick` query the tile surface (`tileSurface.at` / `.ray`).*
    - [x] Follow-up (V1): no move-order click marker exists yet. V2's markers should be built on `decalBatch.ring`. *Done: V2 and `clickpulse.go`.*
  - [x] **V2** — order lines and markers for selected units 👁 🔒. `client/orderlines.go`: every order in an own unit's `OrderQueue` gets a ring marker at its destination (`decalBatch.ring`), chained unit → first → second … by great-circle lines projected onto the terrain (`arcPoints` + reusable `decalBatch.arc`), all in one decal batch. Move = green, attack / attack-move / engage = red, follow / assist = blue (to the target as drawn); lines are a darker shade. Build orders draw nothing (V3) but move the chain to their site. Reads `Settings.Gameplay.OrderLines`. `-demo-orders N`; screenshots `docs/screenshots/v2-orders-{before,after,stress}.png`.
    - [x] Follow-up (V2, sim): `appendOrderStates` leaves `Body` 0 on target orders (attack, assist, follow, engage); it should copy the target's body (`st.Body = t.Body`). The client treats Body 0 on a target order as "same body" meanwhile. Done: the snapshot sets `Body` with `Pos` (the target's when visible, the unit's own when the target is hidden or gone, per G7); V2's Body-0 workaround in `orderlines.go` is removed.
    - [x] NIT (#77 review): `-demo-battle` screenshots unfiltered by fog. Checked: already filtered since G7 (`main.go` wraps the demo game in `playerView`, 42 units drawn with fog vs 88 with `-fog=false`, fog shading visible). `TestDemoBattle` now asserts the demo game gets a fogView that hides units.
    - [ ] Follow-up (V2): lines run into the middle of each marker ring and under units; trimming them at the ring and at the unit's selection ring would read cleaner.
    - [x] Follow-up (V2): no click feedback marker when an order is given (a short-lived pulse at the right-click point); the queue marker appears on the next snapshot only. *Done: `clickpulse.go`.*
    - [x] Follow-up (V1/V2): the factory rally line and flag (`input.go`) are still flat `drawRing`/`DrawLine3D`; they could use `decalBatch.arc` / `ring` now. *Done in V8.*
    - [ ] Follow-up (V2/V3): V3's `queueArc` + `decalBatch.polyline` (holograms.go) and V2's `arcPoints` + `decalBatch.arc` (orderlines.go) both sample great circles on `projectPoint` and build ribbons. Unify on one helper (V3 can call `decalBatch.arc` per leg) in a follow-up PR.
  - [x] **V3** — holograms for queued buildings 👁 🔒 (needs P1 and V5). `client/holograms.go`: while a builder is selected, every build order in its `OrderQueue` that has no construction site yet is drawn as a mono-green V5 model at 43% opacity (instanced in `holoBatch`, one draw per primitive mesh, half emissive, after every opaque pass with depth writes off), and a line on the terrain runs builder → current site → next hologram → … in queue order. Shift shows every own builder's queue. Started = the order's `Target` exists, or an unfinished own structure of that def stands at its Pos. `-demo-holograms`; screenshots `docs/screenshots/v3-holograms-{before,after}.png`.
    - [x] Follow-up (V3): `queueArc` (great-circle sampler on V1's `projectPoint`) and `decalBatch.polyline` duplicate what V2's order lines need; unify with `orderlines.go` once both are on main. *Same as the V2/V3 follow-up above.*
    - [x] Follow-up (V3, review of #82): holograms were one draw call per model part (`drawModel`). They now go through `holoBatch`: one instanced draw per primitive mesh (at most `numMeshKinds`) for every hologram on screen.
    - [ ] Follow-up (V3): the queue line is one color. Non-build orders between builds (a move queued between two plants) are skipped by the line; V2's order lines cover those.
  - [x] **V4** — build beam from builder to target, dimmer at low efficiency 👁. `client/buildbeam.go`: a beam per build nozzle while `UnitState.Building != 0`; producing factories (and builders assisting them) beam to a build point in front of the factory; below 100% efficiency (min of metal and energy) beams get thinner and flicker from the frame clock. All beams are one instanced draw. `-demo-beams full|low`; screenshots `docs/screenshots/v4-beams-before.png`, `v4-beams-full.png`, `v4-beams-low.png`.
    - [ ] Follow-up (V4): the beam's color is fixed (one instanced draw has one color), so "weaker" is thinner and flickering, not dimmer. A per-instance color/alpha attribute in the instanced shader would allow a real fade.
    - [ ] Follow-up (V4): no spark/glow at the beam's end or at the factory build point. That would be a second instanced draw (sphere).
    - [ ] Follow-up (V4): when A4 animates builder arms, `beamFor` should read the animated nozzle transform instead of the static `model.local`.
- **Client: UI**
  - [x] **U3** — net rate on the resource bar, with the breakdown on hover. Each bar shows `METAL 299/500  -3.0/s` (net = snapshot `Income − Demand`; green up, red down, white when it rounds to 0.0). Hover shows income, spending, net and build efficiency %; the low-resource warning stays. Pure helpers in `hud.go` (`netRate`, `formatRate`, `rateSign`, `resourceTooltip`, `lowResourceWarning`, `resourceBarRects`), tested in `hud_test.go`. Screenshots `docs/screenshots/u3-before.png`, `u3-after.png`, `u3-after-tooltip.png`.
    - [ ] Follow-up (U3): the efficiency % (tooltip and warning) is the client's estimate from the snapshot (`min(1, (stored + income·dt) / (demand·dt))` on post-tick storage), not the factor the sim granted that tick. Exact would need an additive `Efficiency` field on `protocol.Resource`; fold it into a later protocol batch if the estimate is ever visibly off.
    - [ ] Follow-up (U3): no demo flag hovers the bar, so `u3-after-tooltip.png` was taken with a temporary, uncommitted hover override. A `-demo-mouse x,y` flag (cmd/game + Config) would make tooltip shots reproducible.
    - [ ] Follow-up (U3): the tooltip is right-aligned under the bar to stay clear of the top-left debug text, which `app.go` draws after the HUD. On windows narrower than ~1000 px they can still overlap; drawing tooltips last would fix it.
  - [x] **G1** — box select picks units or structures, not both (units win ties). `preferUnitsOrStructures` in `client/selection.go`; shift+drag filters only the new box, then merges, so a deliberate mixed selection is still possible.
    - [ ] Follow-up (G1): unfinished structures (blueprints) count as structures. If box-selecting a base with many blueprints feels wrong, exclude them from the count.
  - [x] **G2** — double-click selects all similar units on screen. `clickTracker` + `sameTypeOnScreen` / `doubleClickSelect` in `client/selection.go`; interval 0.3 s, 6 px tolerance; shift+double-click adds.
    - [ ] Follow-up (G2): make `doubleClickInterval` a user setting once a settings menu exists.
    - [ ] Follow-up (G2): unfinished structures of the same def are selected too; exclude blueprints if that feels wrong in play.
  - [x] **U2** — build menu opens automatically for builders, with one tab per builder type; the `B` key is removed. Tab logic in `client/buildmenu.go`; factories are not builders (they keep the factory panel); `-demo-builders` screenshot flag.
    - [ ] Follow-up (U2): the commander is recognized by its def ID (`"commander"`). An `IsCommander` flag on `protocol.DefInfo` would be cleaner (U4 needs the same rank).
    - [x] Follow-up (U2): Esc with a builder selected now quits (it used to close the menu first). Consider Esc = clear selection before quit, as part of U1. *U1: Esc never quits; with nothing else open it opens the pause menu.*
  - [x] **U4** — selection panel with unit icons and counts 👁 (icons come from the V5 models). *Done: bottom-center panel, one box per def in `compareSelectionOrder`, icon rendered once at startup from the V5 model into a render texture, count bottom-right. Click narrows, shift+click or right-click removes that type. `-demo-selection N`. Screenshots `docs/screenshots/u4-*.png`.*
    - [x] Follow-up (U4): UI scale (U1) sizes every panel of a match at once, from 0.75 to 1.25; menus, tooltips and dialogs grow with the window (`client/zoom.go`).
    - [ ] Follow-up (U4): no per-group health in the boxes (FEEDBACK didn't ask). A thin bar under each icon with the group's total health would be cheap if playtests want it.
    - [x] Follow-up (U4): the top-left "selected: N units" text is now redundant with the panel; drop it or move the total into the panel. *Done: dropped; the lander transfer hint moved up into its row. Screenshots `docs/screenshots/u4-seltext-{before,after}.png`.*
    - [ ] Follow-up (U4): `-demo-selection N` selects only the commander on main: cmd/game passes no client flag for it, so the spawned army is not selected (seen 2026-12-26). `-demo-box before` selects every mobile unit meanwhile.
  - [x] **U1** — pause menu, settings, and an action map for rebindable keys. Esc pauses (the client stops calling `Sim.Step`); `client/actionmap.go` (Action → key, rebind, conflicts, reset), `settings.go` (JSON in `os.UserConfigDir()/orbitfall/settings.json`), `pausemenu.go` (Esc priority, menu and tab logic) + `pausemenudraw.go`; `-demo-pause` / `-settings` flags.
    - [ ] Follow-up (U1): saved but not applied yet: order lines (V2 reads `Settings.Gameplay.OrderLines`), tile outlines (V6 reads `Settings.Graphics.TileOutlines`). MSAA applies after a restart (raylib picks it before the window opens).
    - [x] Follow-up (U1): G9 registers its Delete/Backspace action in `actionDefs` (the comment at the top of `actionmap.go` lists the three steps).
    - [ ] Follow-up (U1): build/factory letters come from the catalog's `Hotkey`s and aren't rebindable; Controls warns since 2026-12-28 when a rebound action shares a letter with one (the menu letter wins while that menu is shown).
    - [ ] Follow-up (U1): shift (add to selection / queue 5) is a modifier, not a bindable action. The G2 double-click interval could become a setting here.
    - [x] Follow-up (U1): Main Menu done (shares returnToMenu with game over); Save Game and Load Game stay disabled "coming soon".
- **Client: art**
  - [x] **V5** — distinct multi-part models for every unit and structure 👁. Unblocks V3 and U4. *Done: `client/models.go` is a table of parts per def ID (mesh, offset, rotation, scale, color class), 5–13 parts each, plus a code-built wedge mesh. Team color on bodies, grey/dark accents, glowing yellow nozzles only on builders. One `DrawMeshInstanced` per (mesh, palette color, ghost); 4000 fake units still at the 60 FPS vsync cap. `-demo-lineup` shows every model. `unitRenderer.drawModel(def, chassis, frame, tint, mono, alpha)` is the hook for V3/U4. Screenshots `docs/screenshots/v5-*.png`.*
    - [x] Follow-up (V5): the placement ghost (`hudraw.go`, U3's file during V5) still draws the old one-primitive chassis. Switch it to `drawModel(..., mono=true, alpha)`; V3 will do this anyway. *Done.*
    - [x] Follow-up (V5): turret heads and unit guns don't track targets: the snapshot has no per-unit target or aim. If P1 or a later batch adds one, rotate the parts above the turret ring (a model needs a "turret" part group). *Done in A2.*
    - [ ] Follow-up (V5): fake units (`-fakeunits`) draw one fallback model per chassis (`chassisFallback`), not all 24 models. Cycling fakes through the real catalog would make the stress test cover every model.
    - [ ] Follow-up (V5): `chassisShapes` / `protocol.Chassis` now matter only for the metal pads and the fallback. With the pads done another way, `chassisShapes` can go (keep `Chassis` in protocol: it's additive-only).
    - [ ] Follow-up (V5): small units (raider r=3, scouts) are ~10 px at the default zoom. That's the def radius, not the model. If they're too hard to read, a client-side minimum draw size or strategic icons (PA-style) at far zoom would help.
  - [x] **V6** — flat hex-tile terrain 👁. Render both (a) smooth heights and (b) terraced tiles; Ihsan picks. Both are built (`internal/client/hextiles.go`, `geo.Dual`); `Settings.Graphics.TerrainStyle` (`tiles` default, `terraced`) or `-terrain`, restart to switch. Tile outlines toggle live (`-outlines` forces them on).
    - [x] Follow-up (V6): once Ihsan picks (a) or (b), delete the other style (done in V6b) (the `flat` flag in `tileSurface`, the lift for units if (a), the Settings choice).
    - [x] Follow-up (V6): (b) only: a decal crossing a terrace step is a straight chord between the two faces, so selection rings and order lines show a small kink at each step. Inserting a sample exactly at the tile edge would make it drape cleanly. *(b) is gone since V6c.*
    - [x] Follow-up (V6, V6b): the per-unit lift costs a cold `Nearest` walk per unit per frame (+0.5–1.1 ms at 500 units uncapped). Caching each unit's last cell as a hint would make it ~free.
    - [x] Follow-up (V6): `a.ground` (shot lift, combatdraw.go), the hover readout and `placeEnv.place` still use the smooth interpolated surface. Harmless in (a) (land matches it exactly); in (b) shots can start up to half a terrace step off. *(b) is gone since V6c.*
- **Sim: orders and movement**
  - [x] **G4** — air units fly higher; altitude is a per-def field, with smooth takeoff and landing. `Def.CruiseAltitude` (70 on the three air defs), `Unit.Alt` climbing at `ClimbRate` 30/s from the air factory (`sim/air.go`); weapon range ignores altitude (`rangePos`). Demo: `go run ./cmd/game -ai=false -demo-air -screenshot out.png`.
    - [ ] Follow-up (G4): optional terrain shadow dot under air units (client-only, skipped to stay clear of V5's unit-drawing rewrite).
    - [ ] Follow-up (G4): air still follows the terrain exactly every tick, so fast units hop up and down over sharp ridges. If that looks jumpy, smooth the absolute height (e.g. ride the max of nearby cells) rather than per-cell snapping.
    - [ ] Follow-up (G4): there is no landing yet (air units never land). `updateAltitude` already descends at the same climb rate if a future feature lowers `Alt`'s target.
  - [x] **G3** — queue units on an unfinished factory; nothing is spent until production starts.
    - [x] Follow-up (G3): deleting an unfinished factory clears its queue. Covered by G9's `TestDeleteUnfinishedFactoryWithQueue` (`internal/sim/p1_test.go`).
    - [ ] Follow-up (G3): the AI still queues only on finished factories. Queueing earlier gains nothing today, since it refills queues every think, so it was left alone.
  - [x] **G5** — right-click a friendly unit to follow it 🔒 (needs P1). Followers take slots in rings behind the leader, step around it when it turns back, and give way to it in separation.
    - [ ] Follow-up (G5): tanks (speed 22) are slower than the commander (30), so tanks following a moving commander trail it (up to ~110 over a 250 leg) and catch up when it stops. Balance call: speed up tanks, or have a leader slow to its slowest follower (that would be a leader-side "formation" order, not follow).
    - [x] Follow-up (G5): V2 should draw the follow line (`OrderQueue` already lists `OrderFollow` with the target's ID and current position). *V2 draws it (`orderlines.go`).*
    - [x] Follow-up (G5): input.go's right-click comment still says "Attack, assist, rally or move" (input.go was V1's file); add "follow". No cursor/marker feedback for a follow click yet. *Both done.*
  - [x] **G6** — builders following a builder assist its construction (needs G5). Followers that could build the leader's target walk into reach, help build it (or the factory it assists) under the normal economy, and go back to their slots when it moves on. The follow order is never replaced.
    - [ ] Follow-up (G6): every mobile builder has the same `structureMenu`, so the "can't build it" rule only matters for non-builders today (it is tested with a trimmed def). Revisit if builder menus diverge (e.g. tiered fabricators).
    - [ ] Follow-up (G6): a follower that can't reach build range of the site (e.g. naval fab following the commander inland) just keeps following; there is no approach-retry like `approach` has for build orders.
- **Sim: visibility**
  - [x] **G7** — fog of war 🔒, per team in the sim, with a filtered snapshot. The AI obeys it (needs P1). *Done: per-body, per-team cell grids (`sim/visibility.go`), updated every 4 ticks from every unit's `Def.Vision()` with the shared `internal/vision` rule; `SnapshotFor` drops enemies outside vision, enemy projectiles over fogged cells, enemy intentions (orders, queues, rally) and enemy economy; the grids are in `Hash`. The AI gets its own team's view and remembers the enemy commander (start position as known map info, then last sighting, then a metal-spot search). The client darkens fogged tiles from a mask it derives from its own units (no new protocol). `-fog=false` reveals the map. Sweep 40×40000 (after merging A1/B1/V4): wins 22/18 → 18/22, 0 unfinished, mean 12.6 → 12.3 min (max 21.7 → 22.8). Update 0.40 ms per 500 units, every 4 ticks. Screenshots `docs/screenshots/g7-*.png`.*
    - [ ] Follow-up (G7): combat ignores fog. Units auto-engage within `SightRange` (always inside their own vision; artillery turrets fire at anything in range), but an attack order on a target that walks into the fog keeps chasing it, and `CmdAttack` on a hidden unit's ID is accepted. Make the sim reject or stop attack orders on targets the team can't see, if that matters in play.
    - [ ] Follow-up (G7): the AI places structures knowing only visible enemy structures, so near a hidden enemy base its sites can be rejected by the sim. It has never shown up in sweeps (the AI builds at home).
    - [ ] Follow-up (G7 sweep): seed 4 had two naval destroyers stuck for 30 s on a sim-inserted engage order toward a target out of reach over water (the game still ended). This is the engage leash/pathing for naval units, not fog logic.
    - [ ] Follow-up (G7): units in interplanetary transit are invisible to everyone but their owner (no grid for space). Revisit with an orbital/space vision rule.
    - [ ] Follow-up (G7): the client's death/impact flash is skipped for anything that vanishes next to a fogged cell (it may have just left sight), so kills at the edge of vision don't flash.
    - [x] Follow-up (G7, for G8): the grid already stores "last seen" per cell (`bodyVision.seen` holds 1 + the update tick, see `visibility.go`). Ghosts need the structure list as last seen, plus an "is this spot visible now" check (`CellVisible`).
  - [x] **G8** — ghosts 🔒 (last-seen snapshots) of enemy structures (needs G7).
    - [ ] Follow-up (G8): ghosts are hover-only (like enemy units, they can't be selected). If an info panel for enemies is ever added, show ghosts there too.
    - [ ] Follow-up (G8): the AI uses ghosts only as wave targets (after the commander and visible structures). Its structure placement (`p.structs`) still ignores them; see the G7 placement follow-up above.
    - [ ] Follow-up (G8): ghost memory is never trimmed for a player who is eliminated; harmless (the game ends at one player left) but grows with team count if teams come later.
  - [x] **G9** — delete your own structures 🔒, with a confirmation and no refund (needs P1, and U1 for the keybind).
    - [x] Follow-up (G9): the delete dialog is modal for keys only. Mouse clicks still select and order while it is open; it keeps the IDs it opened with. Consider closing it when the selection changes. *Done: no click reaches the game while it is open, and one beside it cancels.*
    - [ ] Follow-up (G9): no refund. Revisit with reclaim (FEEDBACK decision table).
- **Tooling**
  - [x] **Demo flags fix** — `-demo-orbital` and `-demo-battle` broke after E1/G4. `-demo-orbital` builds the launcher by command, then spawns its 3 fighters and laser satellite directly (`SpawnUnit`; the commander's 2 metal/s couldn't pay for them before the AI won). `-demo-battle` plays the AI game to its end, picks the tick with the most shots near one spot, and replays a fresh world to it, so seeds 1–6 all find a fight. `cmd/game/demo_test.go` runs every sim-side demo headless, so a balance change that breaks one fails `go test`.
    - [ ] Follow-up (demo fix): `-demo-air` with the AI on can lose raiders to an early AI attack before the capture (README says `-ai=false`, and the test only covers that). Spawning its units like `-demo-orbital` would make it AI-proof.
    - [ ] Follow-up (demo fix): the best "fight" `-demo-battle` finds is now often only 7–8 shots (the commander-kill fight). If the hero image looks thin, aim at the biggest cluster of units instead of shots.

- **Unit liveliness** (Ihsan, 2026-12-03, after reviewing V5: "detail makes a game feel more alive, and attacking while moving is a big thing"). State on main at the time:
  - Turret parts are static.
  - A moving unit fires in any direction without visibly aiming.
  - A stationary unit turns its whole body toward the target.
  - There are no animations.
  - [x] **A1 — weapon aim in the snapshot** 🔒: add a `UnitState.WeaponTarget` field (the sim already has `Unit.WeaponTarget()`). Small and additive, so Ihsan merges it. *Done in A1: filled for every armed unit and structure; `Forward` (already in `UnitState`) stays the hull facing, so no extra field was needed.*
    - [x] Follow-up (A1, for G7): `WeaponTarget` can name an entity the viewer cannot see (a unit with weapon range beyond its team's vision). That leaks only an ID, not a position, but G7 may want to zero it when the target is filtered out. A2 must handle a target missing from `Units` either way.
  - [x] **A2 — turrets rotate independently of the hull** 👁 (needs A1 and A4's part pivots).
    - Turret and barrel parts yaw toward the weapon target at a turn rate; the hull keeps facing its movement.
    - Covers tanks, ships, the defense turret, and any other model with a turret.
    - Done: tank, scout, frigate, destroyer (both mounts; the aft one never swings through the bow) and defense turret slew at 3 rad/s, barrels elevate at 1.5 rad/s (-15° to +60°), and a tracking turret counter-turns against the hull's turn. `WeaponTarget` 0 or not in the snapshot (fog, death): hold the last aim 1 s, then ease back to rest in about 1 s. `-demo-aim` screenshot flag. `BenchmarkAnimUpdate` 0.10 ms (main) → 0.10–0.11 ms; with all 500 units aiming 0.13 ms.
    - [ ] Follow-up (A2): the laser satellite is turreted in the sim but its model has no turret group, so nothing turns. Give it a rotating emitter group if it should visibly aim.
    - [ ] Follow-up (A2): C1 spawns shots at the muzzle from the sim's per-def offset, which doesn't know the client's turret angle. If shots should leave the drawn barrel tip, the sim would need its own turret heading (or the client would draw the shot's first segment from the barrel).
  - [x] **A3 — turreted vs fixed-weapon combat** (sim):
    - Each def gets a `Turreted` flag. Turreted units fire in any direction while moving.
    - Fixed-weapon units (bots, aircraft) must face the target to fire, so they strafe: they keep following their path while turning the body toward the target, maybe at reduced speed.
    - Balance changes, so this needs a sweep.
    - Done: turreted = tank, scout, frigate, destroyer, laser satellite, defense turret. Bots (commander included) strafe at 100/70/50% speed (forward/side/back). Fixed-weapon air and the orbital fighter fire only within the arc of their heading while moving. `UnitState.Forward` is now the body facing. 40-seed sweep: wins 21/19 → 21/19, 0 unfinished, mean length 12.6 → 12.7 min.
    - [x] Follow-up (A3): the client could show a strafing bot's legs walking sideways/backward (A4 leg swing reads velocity, so it may come for free). Check once A4 lands. Done in A4: the legs swing at the unit's speed in any direction, and the cycle runs in reverse when it moves against its body facing. There is no sideways step: legs only swing fore and aft.
    - [ ] Follow-up (A3): the AI doesn't account for strafing (a commander fleeing while shooting walks at half speed). Consider whether a retreating unit should stop shooting to run at full speed.
  - [x] **A4 — minor animations** 👁 (client only, driven by time and interpolated velocity, staying instanced):
    - bots: leg swing while walking;
    - vehicles: body bob and tilt;
    - aircraft: banking and hover bob;
    - drone fabricator: spinning rotors;
    - builders: nozzle and arm motion while building;
    - weapons: muzzle flash or recoil when firing;
    - factories: arm motion while producing.
    - Introduces part groups and pivots in the V5 model data, which A2 reuses. Keep the cost negligible at 500 units.
    - Done: `anim.go` + groups in `models.go`, `-demo-anim` lineup. About +0.2 ms/frame at 500 units (2.86–2.90 → 3.02–3.14 ms) and +0.35 ms at 2000 (3.93–4.02 → 4.29–4.33 ms), uncapped.
    - [ ] Follow-up (A4): the shooter is guessed from where a new projectile appears, and hitscan weapons aren't seen at all. An additive `ProjectileState.Shooter` (the sim's `Projectile` already has it), or a "fired this tick" flag on `UnitState`, would make recoil exact. That needs a protocol change, so it was left out.
    - [x] Follow-up (A4): A2 fills `animInput.aiming`/`aimYaw` from A1's `WeaponTarget`. The groups, pivots and rest headings are already there and tested.
    - [ ] Follow-up (A4): there is no animation toggle in Settings. The cost is small, but a "reduce motion" option would be a one-line check in `animate`.
  - [x] **B1 — builders face what they're building** (sim; Ihsan: "treat the beams as a target as well … same as strafing while shooting"):
    - Done: a mobile builder that put progress into something last tick (hashed `combatState.buildFace`, a copy of `Unit.building`) and has no weapon target turns its body toward it through A3's code path (`turnBody`): in place when stationary, strafing at the A3 speed factors when a land builder walks while building, hovering air fabricators turn, flying ones don't. Assisting a factory faces the factory center (the sim has no build point). Weapon target wins over build target. Factories don't turn. Build speed is unchanged. 40-seed sweep: wins 21/19 → 22/18, 0 unfinished, mean length 12.7 → 12.6 min.
    - [ ] Follow-up (B1): if V4 adds a factory build point to the sim, face that instead of the factory center.

- **Combat feel** (Ihsan, 2026-12-03, after testing A3/V4/A4):
  - [x] **C1 — straight-line projectiles that hit the first enemy in their path** (sim).
    - Shots are aimed point-and-click and no longer home. They fly in a straight line, and the first non-friendly unit they touch takes the damage.
    - Terrain blocks them, if that's cheap.
    - Each shot starts at the weapon's muzzle (the turret or barrel tip) instead of the unit's center; muzzle spawn is bundled into C1 (per-def muzzle offset).
    - Balance changes, so this needs a sweep.
    - Done: `sim/projectile.go`. `defs.Weapon.Muzzle` (height, turret pivot, forward, side), matched to the V5 barrel tips. Each shot is aimed once, at the target's hit center led by its last-tick velocity (`combatState.vel`, hashed), and flies a great-circle arc at a linearly changing height, so it follows the surface. Each tick it tests the stretch it flew against hit spheres on its weapon's target layers through the combat grid. The first enemy takes the damage; friendly units and structures are passed through. Hitscan traces the same line. Terrain stops only misses past their aim point. Shots expire after max(range, aim distance) + 30. 6 AI games: 91% of shots hit their target, 2% hit another enemy, 7% miss. 40-seed sweep after merging G7: wins 18/22 → 21/19, 0 unfinished, mean 12.3 → 12.8 min (one 31.6-min outlier, seed 38); seeds 41–80: 25/15 → 23/17, mean 12.3 → 12.5, max 22.0 → 22.1. No balance numbers changed. `-demo-shots` flag; screenshots `docs/screenshots/c1-shots-{before,after}.png`.
    - [ ] Follow-up (C1): real line-of-fire. Terrain doesn't block a shot before its aim point, because ordinary slopes would eat most shots (a turret's shot at a raider 100 away up a 14-unit rise hit the hill) and units don't know to move for a clear shot. Doing this needs a line-of-fire check in target selection (don't fire, or reposition), then the cheap terrain test in `updateProjectiles` can apply from the muzzle on.
    - [ ] Follow-up (C1): the heavy bot fires only from its right shoulder cannon, and the destroyer only from its fore turret. Alternating barrels would need per-unit barrel state.
    - [ ] Follow-up (C1): the client still guesses the shooter for recoil (A4 follow-up). With muzzle spawn the nearest-unit guess is better, but `ProjectileState.Shooter` would make it exact.
    - [ ] Follow-up (C1): the lead uses last tick's displacement, so a unit pushed by separation is led by that push too. Fine in the sweep; revisit if shots look off at crowded fronts.
  - [x] **C2 — units keep their assigned target through move orders** (sim).
    - A unit told to attack X keeps attacking X when it later gets a move order: it fires on the move, strafes (A3), and turrets track.
    - When X dies, the unit picks a new target using a mix of distance and priority. Priority goes to whatever can hurt it, and to the commander.
    - Needs C1 first, since both change combat.go.
    - Done: `combat.focus` (hashed) = target of the last attack order, kept through move/attack-move/build orders and shot whenever in range; cleared by stop, replaced by a new attack, dropped on death or when the team loses sight of it. Auto-acquire uses `score` (distance/range + named `Score*` constants in combat.go), with `RetargetMargin` hysteresis.
    - [ ] Follow-up (C2): a unit already shooting an armed threat only rescans if its target can't hurt it, so a commander walking into range doesn't pull fire off a tank. Rescanning everyone each ScanInterval would fix it at about twice the scan cost.
    - [ ] Follow-up (C2): the client draws no marker for a focus target once the attack order is gone. It would need an additive `UnitState` field.
  - [x] **A2 note:** buildings with weapons (the defense turret) rotate their turret toward their target too. Done in A2.

- **Round 3 feedback** (Ihsan, 2026-12-03, after V6/U4):
  - [x] **V6b — terraced terrain by default, with thinner outlines** 👁: (b) terraced is the chosen style. Make it the default and delete the smooth-tiles option. Turn tile outlines on by default at half the current thickness. *Done: `-terrain` and the style setting are gone; outlines default on, band 0.035 (was 0.07); the lift reuses the previous unit's cell as a hint (not measured at 500 units). Open: decal edge sample, `a.ground`/readout/placement still on the smooth surface.*
  - [x] **V6c — flat tiles, not terraced** 👁: Ihsan mixed (a) and (b) up and wants (a): smooth land heights with flat-colored hex tiles, thin outlines kept (on by default, 0.035). Restored as the only style (`hextiles.go`); terraced code deleted. Land is the old smooth surface, so unit lift is about 0 on land.
  - [x] **M1 — stronger metal income** (sim balance): metal feels weak.
    - In docs/PA_UNITS.md a T1 extractor makes 7 metal/s for 170 metal and the commander makes 20/s. Ours are 2/s each.
    - Move toward PA's ratios, about 3–4× the current metal income (commander most of all), keeping E1's energy rules.
    - Needs the 40-seed sweep.
  - [x] **U5 — icon build menus** 👁: the build menu (U2) and factory panel (G3) use icon tiles like U4's selection panel instead of text rows, so the UI stays tidy as the roster grows.
  - [x] **M2 — metal and energy storage buildings** (sim and defs, plus models): raise the storage cap. PA's Metal Storage costs 450 metal. Add the AI, if it's cheap.
    - [x] M2 follow-up (done in AI-3): the AI does not build storage yet (it rarely nears the cap); add "build storage once stored stays near cap" if it ever floats.
  - [x] **U6 — rich tooltips on build icons** 👁 (after U5). *Done: client/tooltip*.go, also on U4 selection icons; stats are read from sim/defs because DefInfo lacks them.* Hovering a building or unit icon shows:
    - its name, a short description and cost;
    - key stats: metal or energy produced per second for economy buildings; damage per hit, DPS and range for weapons; HP and speed.
    - [x] Follow-up (U6, from Ihsan's click-through 2026-12-27): the Vehicle Factory tooltip's "Drains 45 energy per metal built (675 energy/s at full rate)" ran outside the box. *Done: `layoutTooltip` (pure, tested) wraps every line (title, description, stat lines, footer), narrower beside the 3D model; the box grows to fit. Checked for every def. Screenshots `docs/screenshots/tooltip-wrap-{before,after}.png`.*
  - [x] **S1 — a visible sun, planet orbit, shadows** 👁: draw a sun in the sky and have the home planet orbit it. Lighting follows the sun direction, and the planets cast shadows. Sim side, if bodies move: positions stay deterministic (multi-body rule). *Done: `Config.Sun` (on in cmd/game and simbench) puts body 1 on a 24-radius, 30-minute orbit around the origin; transit units keep the launch system's drift. Client: sun sphere with glow, per-fragment sun direction, soft terminator, cool night ambient, analytic sphere shadows (moon eclipses, planet shadow on orbiting units), `-demo-system` and `-demo-eclipse`.*
    - [x] Follow-up (S1): an in-game system view (zoom out past the planet to the orbit view). Today it is the `-demo-system` flag only. *Done in CAM1.*
    - [ ] Follow-up (S1): the night side of a base gets dark for ~15 of every 30 minutes. If playtests find it hard to read, raise `ambientTerrain`/`ambientUnits` (client/sun.go) or slow the year (`HomePeriodTicks`).
    - [ ] Follow-up (S1, for S2): the analytic sphere shadows don't cover units or structures. S2 needs its own blob/decal or shadow-map pass; the lit shader already has world `fragPos` and a `shadow` factor to multiply into.
  - [x] **S2 — unit shadows** 👁 *(done: soft blob decals under units/structures via V1 `decalBatch`, away from the sun, fade at night, small and faint for air; `shadows.go`)*: cheap shadows under units and structures (blob or projected decals via V1, or shadow-map if S1 adds one).
- **PA unit reference** (docs/PA_UNITS.md, added by Ihsan): lower priority, for when we approach a real playable build. Tasks R1–R6 are defined there:
  - R1: display names plus stable def IDs
  - R2: first roster 🔒
  - R3: commander loadout
  - R4: energy-per-shot weapons
  - R5: radar 🔒
  - R6: wreckage and reclaim
  Each is ticked here when done.
  - [x] R1 *(done: defs renamed to the PA_UNITS.md IDs, display names set; vehicle_scout and orbital defs keep their IDs until R2)* · [x] R2 · [ ] R3 · [ ] R4 · [ ] R5 · [ ] R6
  - [x] R2a *(done: section 9 roster with PA_UNITS stats 1:1 (cost, HP, DPS, build rates, economy, speeds; build rate is now metal/s), Skyhook replaces the scout, AA Turret added, weapon `TargetLayers` bitmask, builder `EnergyPerMetal`, DefInfo stats 🔒, AI waves sized by metal, placeholder models; counter tests in sim/roster_test.go)*
    - [x] R2b (2026-12-28, "Titans combat" at the end): splash damage (radius + falloff) and ballistic arcs; Lobber gets the arc, Lobber and Anvil get splash. Tests: Lobbers outrange Laser Towers, Anvils devastate clumped ground units, Kites beat Anvils.
    - [x] Follow-up (R2a): proper V5 models for the Skyhook and AA Turret (done: tracked hull with four angled missile tubes and a radar dish; squat discs with twin skyward barrels).
    - [x] Follow-up (R2a): sweep stalemates. AI waves are now sized by metal (480 / +120 / cap 1000): seeds 1-40 have 0 unfinished.
    - [x] Follow-up (R2a): seeds 41-80 still have 1 stalemate (seed 42). Stalls move between seeds with every wave tweak; a real fix is AI-side (Lobbers sieging towers, retreat/regroup), not stats. *Done in AI-2 and AI-3: 0 unfinished on seeds 1-80.*
    - [x] Follow-up (R2a), done in E2: units and structures cost metal only; factories and the Shipwright got PA EPMs (45/40/57.1); energy drain is `metal rate x builder EPM`. Storage capacities remain guesses, see `ASKS.md`.
    - [x] Follow-up (E2): apply PA vision radii (section 10) once G7 fog of war lands (done with R5).
    - [ ] Follow-up (R2a): the commander moves at PA speed 8 (was 30) and ground units at PA speed (10-20). Check the game feel in playtest.
    - [x] Follow-up (R2a): the AI never builds AA Turrets yet. Done (ai/anti-air): 1 + airSeen/3 AA Turrets (max 4), mobile AA in waves.

- **Round 4 feedback** (Ihsan, 2026-12-03, after S1/V6c/U6):
  - [x] **L1: brighter world** 👁 *(done: fogLight 0.45 to 0.61, ambientTerrain 0.15 to 0.164, ambientUnits 0.22 to 0.241, new lightExposure 1.05)*. The world is too dark.
    - Fog-of-war darkening is about 35% less strong.
    - Dark areas (night side, shadows) are about 15% brighter.
    - Everything, bright areas included, is about 5% brighter overall.
    - Bundled with S2, since both touch the lighting shader.
  - [x] **CAM1: zooming out enters a free system camera** 👁.
    - [ ] Follow-up (S2): blobs ignore eclipses (moon shadow) and the fog; a real shadow map would also shade units on slopes.
    - Scrolling out past a threshold detaches the camera from the planet into a free camera around the solar system, with orbit paths drawn (S1 has `-demo-system` and orbit rings).
    - Zooming back in on a body re-attaches to it.
  - [x] **CAM2: tilt the camera with right-drag** 👁.
    - Holding right-click with nothing selected and dragging changes the camera's elevation angle.
    - The default view is tilted slightly off top-down, about 6.7° (Ihsan: "about 6.7%"; confirm when reviewing).
    - Right-click with a selection still gives orders.
    - Follow-ups: right-drag tilt is not in the U1 action map (it is a mouse binding, the map is keys only); system view hides units instead of drawing markers; double-click on a body in system view does not re-focus yet (zoom in only).
  - [x] **G10: box select picks combat or support by majority** 👁.
    - Each unit is support (anything that can build: fabricators, the commander?) or combat.
    - A drag-select keeps only the larger group, so a box over a fight doesn't grab the fabricators.
    - Decide during implementation whether the commander counts as support, and how this works with the G1 filter and shift-add.
  - [x] **G11: main menu and game setup screen** 👁. Menu (Play/Settings/Quit) over an AI-vs-AI battle, setup (seed, size 32/45/64, you vs AI or AI vs AI, 1-2 planets), Return to menu on game over. Follow-ups: pause menu "Main Menu" button; no unit tests for the menu UI.
    - [x] Follow-up (G11, from Ihsan's click-through 2026-12-27): after a match, Pause > Main Menu (and game-over Return to menu) showed the menu over the match's zoomed-in camera, with the grey hover marker and line under the cursor. *Done: `resetMenuView` gives the menu the launch camera (and leaves system view); the cursor picks nothing while the main menu is up (`hoverPicks`). Tested. Screenshots `docs/screenshots/menu-after-match-{before,after}.png`, `menu-launch.png`.*
    - [x] **MN-1: menu widgets** 👁 (docs/SCOPE.md section 5, first slice, part 1). *Done: `widgets.go` has Slider, Toggle, Dropdown and Button as plain state plus rectangles, an input struct (`wInput`) and a Tab focus ring, all tested without raylib; the menu has a screen stack (Esc or Back pops; an open dropdown closes first); the setup screen runs on the widgets with the same options. Screenshots `docs/screenshots/mn1-setup-{before,after}.png`, `mn1-setup-open-after.png`; `-demo-menu main|setup|setup-open`.*
      - [x] **MN-2: player slots and starting metal** 👁 (docs/SCOPE.md section 5, first slice, part 2). *Done: four slots with their team colors (1: You or AI, 2: AI, 3 and 4: AI or Empty) and starting metal Normal (1,500), Double (3,000) or Full storage (20,000), through `GameSetup` → `sim.Config` (`cmd/game/setup.go`). The default setup keeps its state hash. Screenshots `docs/screenshots/mn2-*.png`.*
        - [ ] Follow-up (MN-2): You can only be player 1 (blue), because the client and `fogView` use a fixed `localPlayer`. Picking a slot or color needs that to become a setting.
        - [x] Follow-up (MN-2): red and green, the colors of players 2 and 3, look alike to people with red-green color blindness (CIE76 distance about 20, against 121 for other people). A second palette in Settings would fix it. *Done: Settings > Gameplay > Player colors, white instead of green (32 apart at least); `teamcolors.go`.*
        - [ ] Follow-up (MN-2): the setup panel is 1,120 px wide; a window dragged narrower than that cuts it off (every size in Settings fits).
        - [ ] Follow-up: Slider and Toggle (MN-1) are still on no screen.
      - [x] **MN-3: fair starts for 3 and 4 players** (T5 follow-up). *Done: `fairGroup` in `spawn.go` generalizes the two-player pair search. Over 40 seeds at Small, scores differ by at most 0.69 (limit 0.75), every start has a full cluster within 150 and a land path to the others. Two-player starts are unchanged. `simbench -players N` runs sweeps with 1 to 4 players.*
        - [x] Follow-up (MN-3): the AI goes for the nearest enemy start first, whoever that is, so with 3 or 4 players distance between starts matters too; the start score doesn't include it. *AI-4: it now goes for the closest on foot, or for whoever raids it. The start score still leaves distance out.*
        - [x] Follow-up (MN-3), done in MN-4: 3 metal clusters per player with 3 or 4 players, on every size; worst score gap 0.66 over 40 seeds. Before: 4 players on Large have 4 metal clusters for 4 starts, so there is no choice: 5 of 40 seeds (cliffs on) miss the 0.75 limit (worst 3.17), and on 1 of 40 all four start with no cluster within 150. More clusters when there are more players (`placeMetal`) would fix both. Medium misses it on 1 of 40.
      - [x] Follow-up: keyboard focus for the main menu buttons: Tab or the arrows, then Enter. *Done: `mainKeys`.*
      - [ ] Follow-up: the game-over "Return to menu" button, the pause menu and Settings are still mouse-only (Enter restarts there).
      - [ ] Follow-up: the seed text field is not a widget yet (digits and Backspace only, no cursor).
  - [x] **Commander basic attack one-shots a raider**: it is what PA's numbers do: 80 damage against a Scrapper's 40 health. *Settled 2026-12-28: Ihsan took PA's gun as it is, 80 damage twice a second.*
  - [x] Follow-up (U6): move unit stats (HP, speed, weapon, production, storage, build rate) into `protocol.DefInfo` 🔒, so the client stops importing `sim/defs`. *Done 2026-12-28: every stat comes from `DefInfo`; only the 2D icon table still names IDs from `sim/defs`.*

- **Round 5 feedback** (Ihsan, 2026-12-03):
  - [x] **S3: sun-projected silhouette shadows** 👁 (done: `shadows.go` `shadowProjection`; every model flattened onto the ground plane along the sun, length capped at 5x height, faded at the terminator, fainter for air, animation poses included; S2 blob kept only as the no-model fallback).
    - [ ] Follow-up (S3): shadows lie on the tangent plane so they clip on steep slopes; no eclipse/fog handling.
  - [x] **CAM3: fully free camera** 👁. Quaternion-free frame (Dir, Up), no pole limits, right-drag rotates, middle-drag pans in system view, scroll onto a body focuses it. Follow-ups: right-drag no longer changes tilt (CAM2 drag removed; default 6.7° stays, `-tilt` works); unit orders in system view are still disabled.
  - [x] **I1: strategic 2D icons** 👁 (done: `strategicicon*.go`; follow-ups: icon hover tooltip in icon view, health bars on icons, unit-count merge for dense clusters).
    - Design a simple 2D icon for every unit and building.
    - Zooming out toward the orbital layer, a little before CAM1's system view, draws units and buildings as these icons in team color.
    - The fabrication menus (U5 build/factory tiles, and U4 selection icons) use the 2D icons too.
    - The U6 hover tooltip shows the 3D model.
  - [x] **V7: raider bot drawn 50% bigger** 👁. It's hard to see. Scale the model only; the sim hit radius stays the same unless a gameplay change is wanted.
  - [x] **L2: units and buildings give off light** 👁. Each gives a small glow covering a handful of tiles around it. Do it cheaply, e.g. additive light decals, and keep 60 FPS at 500 units.
    - [ ] L2 follow-up: hide the pools in the icon view once I1 lands (only the `sys.mix` system-view gate applies today); air units glow smaller on the ground below, tune if it looks odd.
  - [x] **T1: double the tile count** (sim and client). Geodesic frequency 45 (`planet.NewGeodesic`, `Config.Freq`): 20252 cells, moon 23 → 5292. Follow-ups: client fog rebuild and sim vision update roughly doubled (0.47→0.82 ms, 0.40→0.78 ms; 500-unit frame 5.3→6.7 ms) and could be made incremental; L2 light radii are world units (`lightTile` = 5), so "4 tiles" now spans about 5.6 of the smaller tiles.
    - Today there are 10242 cells. Icosphere levels jump 4× (level 6 = 40962), so doubling needs a geodesic frequency subdivision (about 20k cells) or a decision for Ihsan.
    - Cells are both the nav graph and the fog grid, so this changes the sim. It needs perf checks and a sweep.
  - [x] **F1: vision radius +67% for every unit and building** (sim defs). Needs a sweep.
  - [x] **C3: retaliation** (retaliate.go tests; combat.go updateRetaliation). Follow-up: a leash-exit retaliator stops where it is rather than walking back to its start.
    - A unit under attack fights back, even if idle or out of range, within a leash.
    - Nearby friendly combat units join in.
    - Player move orders still win over retaliation. Needs a sweep.

**PM order:**
1. **Wave A, in parallel:** P1, E1, U3, G1, V5.
2. **Wave B:** G2 after G1, U2 after U3, G4 after E1, V1 after V5 (both edit the client's unit-drawing files, and V1's ring sizes to the V5 footprints).
3. **Wave C:** G3, U4, V4, U1.
4. **Once P1 is merged:** V2, G5 → G6, G7 → G8, G9, V3.
5. **Last:** V6.

## Phase 4 — Wrap (hours 34–36)
- [x] README with screenshots/GIF, build instructions (`README.md`, pictures `docs/screenshots/readme-*.jpg`, brought up to date on 2026-12-28; no GIF, since recording one would need a new dependency)
  - [ ] Follow-up: a battle GIF would show the game better. `-screenshot` saves one frame; a frame-sequence flag plus an external encoder (e.g. ffmpeg, outside the repo) could make one.
- [ ] Final DEVLOG reflection
- [x] Mac app: `scripts/macapp.sh` builds `dist/Orbitfall.app` (Info.plist, ad hoc signature) and installs it to `~/Applications` (README "Mac app").
  - [x] Follow-up: no app icon yet (Finder shows the generic one). An `.icns` drawn from a team-colored planet with `iconutil` would fit the primitive-shapes art. *Done: `cmd/appicon` draws it in Go and `scripts/macapp.sh` puts it in the app.*
  - [x] Follow-up: the build is native arch only; a universal (arm64 + amd64) app would need a cross cgo build and `lipo`. *Done: `--universal`, used for the downloads.*
- [x] Downloads for Mac, Windows and Linux: `.github/workflows/release.yml` builds and tries them and makes a draft release (README "Releases").
  - [ ] Follow-up: the downloads aren't signed. Apple's and Microsoft's warnings would go away with paid certificates.
  - [ ] Follow-up: the game doesn't show its version anywhere, though everybody in a match needs the same one.

- **Round 6 feedback** (Ihsan, 2026-12-03):
  - [x] **L3: lights tuning + sun highlight -5%** 👁. Light peak 0.1375 -> 0.066 (12% of the original 0.55), radius +25% (4 -> 5 tiles units, 7 -> 8.75 structures), lights fade out as local direct sunlight goes 0 -> 50% (off at >= 50%), sun-lit shader term x0.95.
  - [x] **V8: rally line on the ground** 👁. Factory rally line is a terrain-following great-circle arc (`queueArc` + `polyline`); flag rings use `decalBatch.ring`.
  - [x] Fabrication icons upside down + hologram effect ~30% weaker (client/holo-icon-fix): hologram bake pass now flips once (bakeSrcRect); tint 1.0->0.7, scanline 0.20->0.14, rim x0.7.
  - [x] **CAM4: system camera fixes** 👁. Blended camera now uses the system camera's up (the sun flip / inverted middle-drag), right-drag moves the camera in system view only, zooming out keeps eye and look direction. Follow-ups: none.
  - [x] **CAM5: tilt follows zoom** 👁. Planet view tilt eases (quadratic) from 6.7° at max zoom-out to 80° (10° under the horizon) at closest zoom; `OrbitCamera.TiltOff` adds a user offset, total clamped to [0, 80°]. Follow-ups: nothing drives `TiltOff` yet; the help line fits 1280px since 2026-12-28 (`helpline.go`).
  - [x] **SK1: galaxy skybox** 👁. Procedural sky (faint Milky Way band, muted dusky-blue/purple/teal nebulae, 6000 point stars of alpha 0.02-0.10) computed per pixel in a fragment shader on a camera-centred inside-out sphere, drawn first with no depth. Brightness capped by `skyStrength` (0.18) in `skybox.go`. Follow-ups: none.
  - [x] **AT1 👁🔒: atmospheres on non-moon planets** (v2 after Ihsan's review). Additive `protocol.TerrainData.Atmosphere` (height, density, color; zero = airless) plus `AirAltitude`/`OrbitAltitude`. Home atmosphere height 0.40 ± 0.05 R per seed (SplitMix hash of seed and body, not the world RNG); moon airless. Soft exponential density that reaches 0 at the shell top (16-step ray integration in the shader). Air cruises at 0.9 × atmosphere height (`AirAltitudeFactor`; defs keep their ratios via `defs.AirCruise`); the moon keeps the def's 70. I1 icon view starts at the air altitude (exit at 0.9×). CAM5 tilt eases 80° → 4.5° at the halfway altitude between the air and orbital layers and holds 4.5° beyond it. Icon view now overlays the 2D icons on the 3D models (with S3 shadows and L2 lights) instead of replacing them; health bars stay hidden there.
    - [x] AT1 decision (Ihsan): orbital layer now flies at the per-body `OrbitAltitude` (Radius + 2.5 x atmosphere height; the airless moon keeps 1.3 R). Orbital range is measured from the ground point below, like air (`Unit.Alt` = orbit altitude, `rangePos`). Laser satellite keeps range 200.
    - [x] Follow-up (AT1): seed 31 of the 40-seed sweep is still unfinished at 40000 ticks. *Resolved by R2a/E2 (#123, #126): seeds 1-40 have 0 unfinished.*
    - [ ] Follow-up (AT1): with icons from the air altitude up, the 3D-model view is always below the air units, which fly at or above the camera.
    - [x] Follow-up (AT1, done in iconview-culling: models whose projected size is below their icon are skipped, with their shadows; ~2 ms of the ~8, not more, since culling bigger models would show): drawing models under the icons costs ~8 ms/frame at 500 units in icon view (2.2 → 10.6 ms, still ~95 FPS uncapped). Culling models below a pixel size when zoomed far out would win it back.
    - [ ] Follow-up (AT1): `-demo-air` fails on main too ("units not built after 24000 ticks").
  - [x] **AT2 👁: air and orbital layers 55% lower, icon trigger 35% further out.** Air = 0.405 x atmosphere height, orbit = 1.125 x (moon fallbacks x0.45: air 31.5, orbit 1.135 R); range is measured from the ground point so reach is unchanged. Additive `TerrainData.CamAirAltitude`/`CamOrbitAltitude` keep the AT1 heights (0.9 / 2.5) for the CAM5 tilt curve, so tilt and system-view entry (7 R) do not move. Icon trigger altitude above the surface is 1.35 x the 9-degree tilt altitude (`scaleIconTrigger`), hysteresis band unchanged.
  - [x] **I2: a unique strategic icon for every unit and building** 👁. Why they read as dots: the glyphs were ~3 px at the 12 px minimum size, and fakes had no table entry. Now bold marks (about 1.5x), a thick dark outline, naval = boat hull, fighter = up arrow, bomber = down arrow, factories = solid class shape, "?" fallback by class for unknown defs. `-demo-iconlegend` shows the legend; fake units borrow real def IDs. Follow-up: none.
    - [ ] Follow-up (AT1): the client still tells the moon apart by "not the first body" (`moon` flag for grey land in app.go). The moon's eclipse shadow does not darken the air.
  - [x] **U7: box select changes** 👁. Box select picks mobile units only (never structures; a single click or double-click still selects a building). While dragging, the units the release would select get the green ring and show in the U4 panel (`dragResult`, shared with the release; shift previews current + box). A box over only structures leaves the selection unchanged. `-demo-box drag` for screenshots. Follow-up: strategic icons and health bars still follow the real selection during a drag.
- [x] AU2: recordings instead of generated sound: 109 takes of 28 sounds and nine orchestra pieces (`internal/client/sounds`, `SOURCES.md` says whose), a mixer that varies them (`soundbank.go`), music that follows the battle (`music.go`), a new click and a hover sound (`uisound.go`). Replaces AU1's synthesis. Ihsan is to judge how it sounds.
- [x] AU1: procedural sound effects (fire, death, placed, finished, click, ack) and a quiet ambient pad; rate-limited, distance-attenuated, `-mute`. Per-weapon fire sounds and the fighters' guns are in since 2026-12-28 (`weaponsound.go`). Live volume changes done (master and music applied each frame).

- **Round 7 feedback** (Ihsan, 2026-12-04). Details and acceptance criteria: `docs/FEEDBACK.md` → Round 7.

  **Overnight rules (Ihsan, 2026-12-04):** every Round 7 item is **pre-approved**. The reviewer merges Round 7 PRs marked 👁 (after checking the screenshots) and additive 🔒 without waiting for Ihsan. Open game-design choices: pick the PA-like option, note it in the PR and under "Decisions made overnight" below. Everything else in CLAUDE.md still applies.

  - [x] **SC1: feasibility scope** (docs/SCOPE.md): more planets, planet designer, every PA unit/building, multiplayer, expanded play menu.
  - [x] **T2: cliffs, ravines and plateaus** 👁. `planet/cliffs.go`: ~20% of land raised a 14-unit step (plateaus), ~6% lowered (ravines, canyons through plateaus), seeded from a hash of the base noise. Cliff rim cells (~4–5% of land) are impassable for land via `nav.NewLayers`; naval/air/orbital unaffected. Ramps every ≥100 units along cliffs plus a 0-1 BFS join for any region still cut off, so every landmass stays one walkable region (tested at 45/64/80). `Config.Cliffs` (off in `DefaultConfig`, on in cmd/game and simbench), additive `TerrainData.Cliff`, dark rim tiles in the client. `DefaultFreq` stays 45.
    - [x] Structure placement refuses cliff cells (`placement.Check` reason `OnCliff`, `Terrain.Cliff`; sim and client hud pass it). AI `placeTerrain` passes `Cliff: p.td.Cliff` so the AI skips cliff sites itself (test: `TestPlaceTerrainCarriesCliffs`).
    - Follow-up: `-yaw/-pitch` are overridden by G13's `FocusOwnCommander` in screenshot mode, so demo shots can only frame the commander.
    - Follow-up: the cliff face is drawn as the smooth slope between rim and low cells (dark rim tile); true vertical walls would need tile-surface changes (lift/picking).
  - [x] **CAM6: tilt starts at 2× the altitude** 👁, ends at 85° (5° under the horizon) at closest zoom.
  - [x] **I3: icons 9–28 px, appear 2.3× further out** 👁.
  - [x] **I4: health bar under each icon**, hidden at full health 👁.
    - [x] Follow-up: with "Icons at all times" the 3D bars above models still draw next to the icon bars (drawBars only skips in icon view); suppress them in app.go.
  - [x] **W1: Medium world = today's Large** (default), Small/Large rescaled around it.
  - [x] **M3: metal in clusters**; bigger planet = fewer, richer clusters. 24 spots = 8×3 / 6×4 / 4×6 at freq 45/64/80 (`planet.ClusterSizeFor`), `Planet.MetalClusters` for G12, starts next to a cluster (ring 65–105 from its center, ≥126° apart).
    - [x] Follow-up done: `TestFollowSpreadKeepsUpWithoutBlocking` was a test-setup artifact, not a sim bug (see DEVLOG 2026-12-04, follow test). The follow spacing itself could still use a look.
    - Follow-up: expose `MetalClusters` in `protocol.TerrainData` when G12 needs it on the client (additive).
    - Follow-up: AI waves die to enemy bombers on the way in some even games (seed 3 probe: 85 tanks vs 4, no kill for 15 min); waves bring no AA cover. Done (ai/anti-air): a wave takes 1 Skyhook per 6 enemy air seen (max 2); AA Turrets at the base and beside extractors. Follow-up: seed 78 (41-80 sweep) still ends in a 40000-tick stalemate, on main too.
  - [x] **G12: landing phase** 🔒👁: random unique spawn zones near metal clusters, click to land (needs M3). *Done in `sim/landing.go` and `client/landing.go`; additive `CmdLand` and `Snapshot.Landing`. simbench and the demos start at once as before; `-landing` turns it on without the menu.*
    - [x] Follow-up (G12): the commander simply appears. PA drops it from orbit in a pod; an entry with a dust cloud would fit. *Done for Low and High: a trail, a flash and dust (`touchdown`). No pod model.*
    - [x] Follow-up (G12): a zone on the night side is hard to read; the phase could light it. *Done: every match begins in daylight (`openingLight`, `client/sun.go`).*
  - [x] **G13: start on your commander**, selected. `FocusOwnCommander(sel)` is reusable for G12 (call it after landing).
  - [x] **G14: patrol** 🔒: right-side Move/Attack/Patrol buttons, P hotkey (move Energy Storage's hotkey), drag a circle, units wander inside it. Energy Storage is now Y, Move is Q. Factories take a patrol as a patrol rally point.
    - Follow-up: the bottom help line (app.go) does not list Q move / P patrol yet (app.go was G13's file). *Done: `helpline.go` names the keys that work right now.*
    - Follow-up: the AI never patrols; it could patrol its base with a few units.
    - Follow-up: a patrolling unit's engagement leash is measured from where the engagement starts, so a chase can leave the circle by about the sight range before it returns.
  - [x] **AL1: alerts**: enemy first sighted, unit damaged, unit lost, enemy commander sighted; top notification + soft sound, rate-limited.
    - [x] Follow-up: click a banner to jump the camera there (cut: camera is in flux with CAM6); alerts use only snapshot diffs, so a one-shot kill of a full-health unit gives no "lost" alert. *Both done: a click goes there, and any finished unit that is gone counts as lost unless the player deleted it.*
  - [x] **G15: formation line** 👁: hold right-drag to draw a line, units spread evenly along it. *Done in `client/formation.go`, one move order per unit, no protocol change. `-demo-stage line` and `line-done`; `-horde tiny -horde-select -horde-line` times it with 500 units.*
    - [ ] Follow-up (G15): units face the way they walked when they arrive, not across the line. Facing would need a field on the move order.
  - [x] **V9: merged light-blue vision outline** for selected units 👁. Follow-up: the outline steps at the 5 Hz vision tick, so it lags a moving unit slightly.

  **Decisions made overnight** (for Ihsan to review in the morning):
  - G12: the zone is centered on the metal cluster, not on the start, so whoever runs out of time lands on the fair start `spawn.go` picks beside the cluster and not on the metal in the middle. That spot is marked, and Enter takes it. With only AI opponents the game starts as soon as you choose. The AIs always take their marked spot, and as before they know where everybody starts. AI against AI skips the phase. You see everybody's zone, so you know roughly where each rival starts, which the fog hid before. *Changed on Ihsan's word: you see only your own.*
  - G15: too many units for one row stand in more rows behind the line, and a line too short for a big army is made longer, so it stands in a block. Aircraft and ships each get the whole line for themselves. Water and cliffs under the line are left out. A right-press may move 14 pixels (was 5) and still be a click; before, a small slip gave no order at all.
  - W1: setup sizes Small 45 / Medium 64 (default) / Large 80; `sim.DefaultFreq` stays 45 so simbench baselines are comparable. Sim cost at 80: ~192 µs/tick (AI vs AI).
  - CAM6+I3: the icon trigger keeps its pre-CAM6 curve and is stretched 2.3× from the closest zoom, so CAM6's tilt change doesn't move it. Checked to stay below MaxDist on every planet size and the moon.
  - AL1: "enemy sighted" fires once per enemy unit type; "unit lost" only for units under 50% health or hit in the last 2 s (so deleting healthy structures stays quiet); cooldowns 5 s / 8 s / 3 s / 20 s; click-to-jump cut.
  - G13: in AI-vs-AI spectate the camera centers on player 1's commander without selecting it.
  - V9: outline colour (110,190,255), own units and structures with a vision radius, recomputed at the 5 Hz vision tick.
  - M3: always 24 metal spots (8×3 / 6×4 / 4×6 at 45/64/80); starts need only 126° separation (fairer start scores than 144°), so `TestStartsAreFair` tolerance went 0.5 → 0.75. AI only: `spotRadius` 900→1300, `waveWait` 90→75 s.
  - G14 (PR #140, unmerged): Energy Storage hotkey P → Y, new Move button on Q; left-click now confirms attack-move instead of cancelling it; a plain click patrols a 40-unit circle.
  - AI anti-air: after seeing armed enemy air, build 1 + airSeen/3 AA Turrets (max 4), Skyhook production follows air seen (3–10), each wave takes 1 Skyhook per 6 air seen (max 2), memory 150 s.
  - Icon-view culling: a model is skipped only when it projects smaller than its own icon (no visual change).
  - T2: `sim.DefaultFreq` stays 45. Features are sized in world units (plateau noise on the sphere, ramps every 100 units), so the largest plateau is a fraction of the map at every size; more cells only make the rim finer. Cliffs are one terrace step (2.8% of radius); a ramp at least every 100 units along any cliff (PA-like: cliffs shape routes, never wall off a region).

- **Balance: ASKS numbers** (Ihsan picked PA values, 2026-12-27):
  - [x] **BAL-1: replace the guessed numbers in `ASKS.md`**: Metal Storage +20,000, Energy Storage +300,000, Energy Plant stores nothing, Orbital Launcher build rate 30, commander vision 150 (x `VisionScale`). The "sight ranges, all units" row stays until radar exists. AI fix for the two stalls this caused: after 15 minutes laser satellites shoot the enemy commander whenever it is in sight (`strikeCommanderAfter`). Sweep 1-40: 0 unfinished (main 0), p1 20 / p2 20 (main 15 / 25), mean 14.2 min (main 16.3).
    - [ ] Follow-up: the commander's engagement `SightRange` stays 130 while its vision is 150; decide with the sight-ranges ask.
    - [x] Follow-up: the AI still never builds storage (M2 follow-up). With +20,000 per building, "build storage when it floats" would now change its economy a lot; test it with a sweep. *Done in AI-3: "piling up" is now measured against the commander's own storage.*
    - [x] Follow-up: `internal/sim/defs/defs.go-E` is a stray tracked file (a BSD `sed -i -E` backup) on main; delete it. *Deleted.*
    - [x] Follow-up: long AI games are mid-map trickle stalemates (small waves stream in and die one by one, deaths peak halfway between the bases in seed 37). The satellite breaker ends them, but ground waves that regroup before attacking would be the better fix. *Done in AI-2 below.*

- **Smarter AI** (overnight round, 2026-12-28; technical changes pre-approved by Ihsan):
  - [x] **AI-2: waves regroup before they attack.** Waves march in legs, gather at each stop, wait for the next wave when the enemies they know of ahead are too strong, and pull back when they lose. Wave size follows income (60 s of it). `simbench` sweeps now print attack sizes, how many friends a lost unit had beside it, how long games stay even, and metal lost to full storage.
  - [x] **AI-3: sieges, storage and stockpiles.** Lobbers take turrets down from outside their range while the rest of the wave waits. A Metal Storage once six factories run and metal would go to waste, and more than six land factories (with the energy for them) when income or a big starting stockpile calls for it.
    - [ ] Follow-up (AI-3): building the storage earlier (after two factories) ended the waste (2.3% to 0.1%) but lost 46 of 80 games to the AI without it: 450 metal hurts early.
    - [x] Follow-up, done in AI-6: the unit mix is fixed (Scrapper, Lobber, Bulwark in turn). The AI could build more of what trades best.
  - [x] **AI-4: a rival at a time.** With three or four players the AI remembers where every enemy commander was last seen, attacks the closest on foot, turns on whoever raids its base, and goes straight to the next one when a rival is out.
  - [x] **AI-5: ships, satellites and walking distance.** Fleets shell buildings along the coast when the commander is out of reach. The AI keeps orbital fighters home as soon as it finds an enemy launcher or satellite. Building sites, raids and targets go by the walk, not the straight line.
  - [x] **AI-6: a better army.** As many bot as vehicle factories, and few Scrappers after the opening: Lobbers behind Bulwarks. 101 wins of 160 against the old mix.
    - [ ] Follow-up (AI-6): the mix doesn't react to what the enemy builds.
  - [x] **AI-8: radar, artillery, missiles and big ships** (2026-12-29). The AI scouts, builds radar and goes by its blips, puts Artillery Turrets where they reach something, builds a silo at 180 metal per second and fires at enemy commanders or bases, answers a silo with an Aegis Battery, and builds Dreadnoughts and Tempests on sea maps. It knows only what its units, radar and scouts have seen. Against the old AI over 380 matches with sides swapped: 94 of 200 on the default planet, 38 of 80 on Dry Heights, 25 of 60 on Great Lakes, 28 of 40 on Four Worlds, where it fired six missiles and killed five commanders.
    - [ ] Follow-up (AI-8): in an ordinary match the income for a silo comes too late (one silo in 200 matches on the default planet, 17 in 40 on Four Worlds). Whether that is right is a question of feel.
    - [ ] Follow-up (AI-8): Aegis Batteries have shot down missiles in tests only, never in a match between computers.
    - [ ] Follow-up (AI-8): it scouts with Gnats from minute 8, so it knows little about the enemy before that; earlier scouts cost more games than they won.
    - [ ] Follow-up (AI-8): the Siege Cannon is rare, because an ordinary base is too far from the enemy's for it.
  - [x] **AI-10: ships, submarines and the Corona** (2026-12-29). The AI's ships sail in groups, long guns apart from short ones, and turn back from a stronger fleet. It builds Morays, Abysses and the Aerie, answers submarines with Sentinels and Torpedo Launchers, and builds a Corona at 250 metal per second. On Great Lakes it won 56 of 100 against the AI from before AI-8 (AI-8 itself: 25 of 60) and 35 of 60 against AI-8; 29 of 60 on the default planet.
    - [ ] Follow-up (AI-10): it builds no Corsairs any more; how they would do beside the fleet is untried.
    - [ ] Follow-up (AI-10): it links no teleporter to its Corona.
  - [x] **MP-1: up to four planets.** The Planets list on the setup screen goes to 4: the moon, a small dry world and a large one farther out, all with metal. The AI settles them one after the other. `-bodies 4` does the same from the command line.
    - [x] Follow-up (MP-1): only landers fly between bodies, so nobody can attack an outpost. PA sends armies with teleporters and orbital transports. *See "Armies between planets" at the end.*
    - [ ] Follow-up (MP-1): frame rate with four bodies is unmeasured on the Mac.

  **Decisions made overnight** (for Ihsan to review):
  - AI-2: a wave is as big as 60 seconds of income buys, and waits at most 3 minutes at a stop for backup.
  - AI-3: a turret is besieged for at most a minute, then everyone attacks. One Metal Storage, after six factories.
  - AI-4: computer players don't team up on the human, and they don't pick the weakest; distance and raids decide.
  - AI-5: two orbital fighters stay home per enemy satellite seen, six at most, until minute 18; after that satellites have to be able to end a stalemate. The moon outpost gets no extra defense, because armies can't fly there yet.
  - MP-1: sizes, distances and metal of the two new worlds are mine; the default match still has the home planet and its moon.

- **Planet designer** (overnight round, 2026-12-28; SCOPE.md section 2):
  - [x] **PD-1: planets as data.** `Config.Planet` takes a designed home planet (seed, size, water, relief, metal), checked so that everyone has land, metal and a way to the others, saved as JSON. `-planet FILE` plays one. Without it nothing changes.
  - [x] **PD-2: the designer screen** 👁. Play > Design: sliders for size, water, mountains and metal, a seed, a name, saved planets, and the planet turning beside them as it looks in a match. Use it plays the match there. *Approved by Ihsan after a video of it. Pictures at every window size in `docs/screenshots/planet-designer/`.*
    - [x] Deleting a saved planet, and a question before changes that aren't saved are dropped or another planet is replaced.
    - [ ] Follow-up (PD-1): about 3 in 100 AI matches on the largest planet are still going after 37 minutes: equal armies grind each other down in the middle. Larger waves for longer walks (branch `ai/long-marches`) were tried and made no clear difference over 100 paired games.
    - [x] Follow-up (PD-2): sliders for plateaus and ravines, and biomes. *PD-4.*
  - [x] **PD-3: whole solar systems** 👁. The designer has a button for the planet and for each of up to three moons, with two more sliders for a moon's distance and orbit tilt, and a small map of the orbits. The setup screen lists four premade systems and the saved ones. Planets saved before still open. `-planet "Four Worlds"` plays one, in `simbench` too.
    - [x] Follow-up (PD-3): moons can't circle other moons, and the home planet's distance from the sun is fixed. *PD-4.*
  - [x] **PD-4: types of planets, landscapes and orbits** 👁. Nine types: earth, water world, lush forest, desert, ice, volcano, moon, metal and gas giant. New landscape makes another one that a match works on. Big sliders on four pages, with numbers that can be typed. Up to six bodies, each around the sun or any other one. Undo and redo. Three more premade systems. *Ihsan's list of December 29, points A, C, D and E.*
  - [x] **PD-5: placing things by hand** 👁. The designer's Place page: click or paint hills, plateaus, craters, flat ground, metal platforms with ramps, trees of six kinds, rocks, cleared ground, metal spots and starts straight on the planet, once or on two or four sides at a time, with an eraser. Platforms stand on land, in the sea and on lava, and are built on like ground. A new premade system, Four Forts, is made with it.
    - [x] Follow-up (PD-5): a placed thing can be erased but not picked up and moved. *PD-7.*
    - [ ] Follow-up (PD-4): everybody starts on the same planet (PA can spread the players over several).
    - [ ] Follow-up (PD-4): nothing can be earned from a gas giant yet; in PA rigs in its orbit make metal and energy.
  - [x] **PD-6: the system creator in the main menu** 👁 (Ihsan, 2026-12-31). A list of saved and premade systems with a map of each: new, edit, rename, delete, play. Load in the setup and the lobby opens it for the match. *Approved by Ihsan from pictures.*
    - [x] Follow-up (PD-6): sharing a system as a code; a small picture of each planet, as in Titans. *PD-7.*
    - [ ] Follow-up (PD-6): a guest keeping the host's system.
  - [x] **PD-7: closer to Titans' system editor** 👁 (Ihsan, 2026-12-31: "Further improving system creation"). The creator opens on a large map: drag planets around their orbits, farther out or over to another planet. + opens a gallery with a picture of every type, your own saved planets and those of all systems. Planets of 2, 3, 4, 6 or 12 equal parts. Names for planets. Select moves, turns and changes what was placed, with Titans' keys. Starts are shown for any number of players. Copy code and Paste code share a system. Approved Jan 1, 2027.
    - [ ] Follow-up (PD-7): landing zones for some numbers of players only, as Titans' have; equal parts by mirroring as well as by turning.

  **Decisions made overnight** (for Ihsan to review):
  - PD-5: platforms can be walked onto over their ramps only, but for the lowest, which is a step high. Starts you place count when there is one for each player; who gets which is drawn. Trees and rocks are scenery as before: units walk through them, buildings clear them.
  - PD-4: lava stops land units and ships as water stops land units, and nothing is hurt by it: units never walk in. PA is the same. Only the type sets where ice, sand or lava is; warmth and rain change how a planet looks, not how it plays. Moving or growing a planet pushes the others out of its way instead of refusing. Far worlds are reached by faster flights, at most a few minutes.
  - PD-2: the setup screen's World size row is now Home planet, with your planet as a fourth choice beside Small, Medium and Large. The list shows the 10 newest saved planets.
  - PD-1: a planet has its own seed, so it looks the same in every match, and the match seed only picks the starts. Only the home planet can be designed; its moons stay the usual ones. Islands are refused, because the AI attacks mostly on land. Metal stays as designed with 3 or 4 players, so a planet with little is refused instead of getting more.

- **Detailed graphics** (see `docs/looktest/README.md`):
  - [x] One tank, one factory and the ground on Low and High, measured on the Mac.
  - [x] All 27 models, effects, and Classic, Low and High in Settings (Ihsan: "Full upgrade").
  - [x] Ihsan: hex tiles on or off in the new look? Off: the outlines and their setting are removed at every level.
  - [x] Livelier planets 👁: smooth coasts and cliffs over the unchanged sim cells, nine biomes, 11 kinds of plants and rocks that make way for buildings.
  - [x] The "Art: primitive shapes only" item in `CLAUDE.md` now describes the generated art (Ihsan: "Merge it").
  - [x] Follow-up: pick the first quality by a short speed test at first launch. *Done: `firstquality.go`, High or Low.*
  - [ ] Follow-up: measure Low on a weak computer; only an M5 Pro was tested.
  - [x] Follow-up: turn `-fast` on for Classic too (same picture, 91 to 201 FPS close up). *Done: the slow way and the flag are gone.*

- **Hordes at 60 FPS** (overnight, 2026-12-28; technical changes pre-approved by Ihsan). The game must hold 500+ small units, 100+ large ones or 1,000+ titans on screen. `-horde tiny|large|titans` stages each, `docs/measure/MEASURE.md` says how to time them.
  - [x] Staged battles, frame timing (`-perf`, `-perf-skip`) and `simbench -horde`.
  - [x] Simulation: 4 to 14 times shorter worst ticks with the same results, and the next tick is worked out on another core while the current one is drawn.
  - [x] Drawing: textures and glow read through mipmaps, shadows without the waste, army marks and lights on several cores, High's extra edge smoothing eases off while frames run late.
  - [x] Real titans (2026-12-28): `-horde colossi` stages 120 a side of the game's own, which cover the half planet one screen shows (they are 20 to 24 in radius; 1,000 don't fit on the default planet). 1.3 ms per tick on the cloud machine. `-horde titans` keeps the smaller stand-ins for the count of 1,000.

  **Decisions made overnight** (for Ihsan to review):
  - Stand-ins: small = Scrappers and Lobbers as they are; large = a light tank and a Lobber drawn 1.7 and 2 times as big; titans = the same two 2.5 and 3 times as big, with 9,000 health. The big ones exist only in the test.
  - Once a tick takes more than 1.5 ms, the next one is worked out early, so an order given just before it can take effect one tick (1/20 s) later than before.
  - High draws up to 2 x 2 pixels per screen pixel (fewer in a large window). Under 60 FPS it eases off when that helps, so edges get a little less smooth.
  - The ground is slightly less grainy than before, with paler sand and greener dry grass from high up.
  - Lighter models for big armies (#169) were built and dropped: they no longer gained anything.

- **Titans combat** (overnight, 2026-12-28). Pre-approved: technical changes and new units are merged once they are reviewed; remodels of existing units and major UI changes wait. Facts come from palobby.com and the PA forums; guesses go to `ASKS.md`.
  - [x] **R2b: splash damage, artillery arcs and bomb runs.** Lobbers lob slow shells over what stands in the way; Anvils drop sticks of 6 bombs with splash. `-demo-stage barrage` shows both.
    - [x] Follow-up: bombers hovered over their target; they fly passes now, as in PA (`Def.Passes`, `flyPass` in air.go).
    - [ ] Follow-up: fighters still stop to shoot. Tried passes for them: they cut a fighter's damage by 60%, since it can fire only ahead; tight circles are worse. PA's fighters chase and overshoot.
    - [ ] Follow-up: shells still ignore hills until they pass their aim point.
  - [x] **R3 + R4: Uber Cannon and energy per shot** 🔒. D or the new button on the command panel, then click an enemy or a spot: 700 damage within 20 for 10,000 energy. Anvil bombs cost 75 energy each. A dying commander explodes (3,000 within 130). `-demo-stage uber` and `blast` show them.
    - [x] Follow-up: the commander has no answer to aircraft but the cannon. *It has PA's anti-air missiles now (`sim/second.go`).*
  - [x] **R5: radar and artillery** 🔒👁. Fabricators build a Radar (R): enemies within 450 that you can't see show as red blips. It takes 150 energy/s and goes dark when energy runs short. The Artillery Turret (U) shells the ground 240 away. All units see as far as in PA now. `-demo-stage radar` and `outpost`.
    - [x] Follow-up: (R5) the AI builds radar and artillery and reads `Snapshot.Blips` (AI-8, `ai/intel.go`, `ai/guns.go`). *Tried on 2026-12-28: a radar at 45 metal a second and up to two Artillery Turrets at 70 lost 53 of 80 games to the AI without them, so it has to use the blips first.*
    - [ ] Follow-up: radar jammers, radar on units (T2 has some).
    - [x] Follow-up: the lineup (`-demo-lineup`) showed no models in the detailed looks.
  - [x] **R6: wreckage and reclaiming** 🔒👁. Everything that dies leaves a burnt wreck with half its metal. Builders take it with C (drag a circle) or a right click; the AI's idle builders do too. `-demo-stage wrecks`.
    - [ ] Follow-up: builders on patrol reclaim by themselves in PA; shots don't hurt wrecks yet; the commander leaves none.
  - [x] **Advanced (T2) bots and vehicles** 🔒👁. Riggers and Wrenches build their class's advanced factory (B). It makes the Foreman or Gantry, which build the Advanced Extractor (on top of a basic one), Energy Plant and Laser Tower, and the Mauler, Longshot, Warhammer, Siegebreaker and Juggernaut. The AI starts on it at 130 metal per second, or with a big stockpile. `-demo-stage advanced`, `-demo-stage parade -demo-parade <ids>`.
    - [ ] Follow-up: few AI matches reach that income (3 of 80 AIs). Starting at 80 came to 43 of 80, but lost 8 games of 80 that the AI would have won, against an AI without the tier.
    - [ ] Follow-up: both barrels of the Warhammer flash at every shot; the Siegebreaker's feet don't fold when it drives.
  - [x] **Advanced (T2) aircraft and ships** 🔒👁. The Hoverwright and Shipwright build theirs (B): the Skywright, Vulture, Falcon and Stormcrow; the Dockmaster, Tempest and Dreadnought. Every advanced fabricator also builds the Flak Cannon and the Siege Cannon. `-demo-stage airstrike`, `seabattle`, `harbor`.
    - [ ] Follow-up: the AI builds no Flak Cannons yet. (Advanced ships and Siege Cannons: AI-8.)
    - [x] Follow-up: bombers hovered and dropped instead of making passes, the Stormcrow too.
    - [ ] Follow-up: the AI sends its Laser Satellites past Tempests as if nothing on the ground could hit them.
  - [x] **The first three titans** 🔒👁. The Foreman builds the Colossus, the Gantry the Behemoth and the Skywright the Thunderhead (W), 30,000 metal each, in place: the finished frame gets up and walks off. The AI builds one at a time once it has 250 metal per second to spend, which it doesn't reach in ordinary matches against another AI (peaks of 115 to 132). Fed 300 metal per second from outside, it built titans in four matches of four. `-demo-stage titans`, `storm`.
    - [x] Follow-up: the Colossus as a six-legged spider mech instead of one with two big feet 👁. `-demo-stage colossus`, `stomp`.
    - [ ] Follow-up: Helios (orbital) and Ragnarok, and PA's second weapons.
    - [ ] Follow-up: walking titans push small units aside and don't crush them; check in PA which it is.
  - [x] **R7: the rest of the basic roster** 🔒👁. Bots: Arclight (lightning), Needler (anti-air), Firecracker (blows itself up). Vehicles: Ripper, Kiln (flamethrower), Skimmer (scout). Gnat (scout plane), Minnow (patrol boat). Advanced Radar, which reaches over four fifths of the default planet, for the advanced fabricators (no key: their menu is out of letters). `-demo-stage skirmish`.
    - [ ] Follow-up: the AI builds no Firecrackers. (Scouts and radars: AI-8.)
    - [ ] Follow-up: Arclights without energy stand in range and wait, as every land unit with energy per shot does; scouts on an attack-move run ahead of the army.
    - [x] Follow-up: walls, jammers, mines, Combat Fabricators and submarines (TT-5, TT-6, TT-9, TT-12).
  - [x] **R8: nuclear missiles and the defence against them** 🔒👁. The Doomsday Silo builds a missile of 30,000 metal and launches it anywhere on its planet (D or the Launch button, then a click): 33,000 damage within 125, friends too, and everybody is warned. The Aegis Battery shoots enemy missiles down by itself, one interceptor each. Both from the advanced fabricators, click only. `-demo-stage silo`, `nuke`.
    - [x] Follow-up: missiles don't reach other planets; PA's do. *The IPBM does.*
    - [ ] Follow-up: the AI doesn't get out of the way of one. (It builds both: AI-8.)
    - [ ] Follow-up: burning ground after the blast.
  - [x] **R9: Skylance and Ballista** 🔒👁. The Skylance shoots satellites from the ground, which nothing on land could. The Ballista is an advanced missile tower against land, sea and orbit. Both click only.
    - [ ] Follow-up: the AI builds no Ballista. (Skylances: below, "Launchers are no secret".) *Tried on 2026-12-28: up to two Skylances against enemy satellites won it 97 of 159 matches against itself without, but 1 match in 40 no longer ended: its satellites are what breaks a stalemate.*

  **Decisions made overnight** (for Ihsan to review):
  - R2b: the unit that is hit takes the weapon's damage and everything around it takes the splash, never both. Splash never hurts friends. Lobber shells now fly at PA's speed (80, was 200), so units that change course dodge them, as in PA.
  - R3: the Uber Cannon fires only on command, like PA's. The shot goes in front of the commander's orders, and it carries on with them afterwards. The main gun no longer hits aircraft (PA_UNITS R3).
  - R3: the commander's death explosion hurts its own side too. The AI uses its cannon on groups, keeping 10,000 energy in reserve.
  - R5: the "sight ranges, all units" ask is settled with PA's vision radii now that radar exists. With `VisionScale` everything still sees farther than it shoots, artillery excepted.
  - T2: names are ours (Foreman, Gantry, Mauler, Longshot, Warhammer, Siegebreaker, Juggernaut), numbers PA's. The basic extractor works until the advanced one on top of it is done. One weapon a unit, so PA's second weapons (torpedoes, missile defence) are left out. Weapons that shoot farther than their unit sees (the Siegebreaker, and now the Artillery Turret) aim by themselves only at what somebody sees or radar finds.
  - R6: a builder waits by the wreck while the metal storage is full, instead of wasting it as PA does. What still stands comes down all the same (2026-12-31). Building over wrecks is allowed; they stay reclaimable underneath. At most 4,000 wrecks lie around, the smallest go first.
  - R5: the Artillery Turret (PA's Pelter) came along, since radar and artillery belong together.

- **Armies between planets** (overnight, 2026-12-28; technical changes pre-approved by Ihsan). Facts come from palobby.com and the PA forums.
  - [x] **TP-1: teleporters** 🔒👁. Fabricators build one (D, 1,000 metal). Select it and right-click another one, on this planet or after Tab on the next, to link the two. Then right-click it with land units to send them through, or give them an order on the other planet: they find the way themselves. `-demo-stage gate`.
    - [ ] Follow-up (TP-1): aircraft and ships can't go through.
    - [ ] Follow-up (TP-1): a factory's rally point can't lie behind a teleporter yet.
    - [ ] Follow-up (TP-1): units that follow another one stop when it goes through.
    - [ ] Follow-up (TP-1): in PA units can use an enemy's teleporter.
  - [x] **TP-2: the orbital transport** 🔒👁. The Orbital Launcher builds it (G, 200 metal). It carries one land unit, titans excepted, and flies back for the next. With transports selected, right-click a unit to pick it up (several also take the ones next to it), the ground to set it down, or a spot on another planet to fly there and set it down. `-demo-stage airlift`.
    - [ ] Follow-up (TP-2): a transport picks up and sets down from orbit at once; PA's comes down for it.
    - [ ] Follow-up (TP-2): a transport sent to another planet before it has picked up its unit leaves empty; it should wait.
    - [ ] Follow-up (TP-2): an enemy's transport doesn't show what it carries.
  - [x] **TP-3: the computer opponent uses teleporters**: attacks what an enemy has on another planet and sends help to its outposts.
    - [ ] Follow-up (TP-3): it doesn't build transports, and never looks for an enemy it hasn't seen on another planet.

  **Decisions made overnight** (for Ihsan to review):
  - TP-3: the computer opponent builds teleporters only on a planet where it has an outpost and has met an enemy, and sends as many units as the target takes instead of a whole wave. Whoever holds the home planet still wins.
  - TP-1: as in PA, a pair is linked by hand, each end has one link, and the two together use 2,000 energy a second for as long as they are linked, also when nobody walks. They close when energy runs short, and units wait in front.
  - TP-1: the commander can walk through one but can't build one (PA's can): the letters are used up, and D is its Uber Cannon. *Changed on Ihsan's word: it can, click only.*
  - TP-2: the Orbital Lander stays as it is, a one-way trip that brings its own fabricator for the same price. The transport is a unit of its own.
  - TP-2: a right-click on the ground sets the load down, where PA has an unload command. A move with Q keeps it aboard.
  - TP-1: small units go through faster than big ones: 100 Scrappers in 13 seconds, 60 Bulwarks in 30.
- **Seen while testing main as a whole** (2026-12-28), not fixed:
  - [x] With four players the computer opponents all planned on the same tick. On a large planet that made ticks of up to 50 ms. Now they plan in turn, and measuring the walks across a planet takes a quarter of the time.
  - [ ] The first time many new models come into view, one frame can take up to 82 ms.
  - [x] Buildings showed buttons for orders they can't carry out. Now a button is there, and its key works, only when somebody selected can: a factory has Rally point (it said Move) and Patrol, for the units it builds, and the Doomsday Silo has Launch once a missile is ready.
  - [ ] 👁 The line about the unit under the cursor (top left) can run into the alert banners.
  - [ ] `TestModels` takes several minutes and can hit Go's 10-minute limit on a busy machine.
- **Seen while filming the trailer** (2026-12-28):
  - [x] 👁 Smoke, fire and trails above the horizon lay under the air and the clouds. Now they lie over them.
  - [x] 👁 In battles of about 1,000 units no explosion showed, a missile's least of all: the smoke of flying wreckage took all 5,000 particles. Now what matters most gets its room first. `-horde tiny -horde-nuke 3 -horde-low`.
    - [ ] Follow-up: time it on the Mac (`docs/measure/MEASURE.md`, "Explosions in a horde"). The earlier horde numbers were taken with hardly an explosion on screen.

- **Overnight decisions, settled by Ihsan** (2026-12-28). He went through the choices above that differ from Planetary Annihilation. What isn't named here stays as it is.
  - [x] **Commander's main gun: PA's 160 damage a second** (was 80, PA's damage per shot).
  - [x] **The commander shoots at aircraft by itself**: PA's missiles, 400 damage a second, range 150. `-demo-stage antiair`.
  - [x] **Death explosions keep hurting their own side**, commander's and titans', on purpose unlike PA.
  - [x] **You see only your own landing zone**, so rivals have to be found.
    - [ ] Follow-up: the computer opponents still know where everybody starts (`SetStarts`).
  - [x] **The commander can build teleporters**, click only: D is its Uber Cannon.
  - [x] The controls line in `CLAUDE.md` names the formation line (Ihsan approved the wording).
  - [x] **Two kinds of nuclear missiles from the same silo**: the ICBM for its own planet, the IPBM for the others. Both 30,000 metal, the same blast, one in the silo at a time. `-demo-stage across`.
  - To judge in a match: whether the AI is hard enough now that it uses radar, artillery and missiles (AI-8); whether fighters that stop to shoot look parked; whether satellites end matches too cheaply after minute 18.

- **Multiplayer** (Ihsan, 2026-12-28: "work towards multiplayer features", over the internet, players connected directly where that works).
  - [x] **NET-1: computers play the same match** 🔒 (`CmdSurrender`). `internal/netplay` and `internal/netmatch`: the host's clock, everybody's orders, the state compared. Tried between processes with `cmd/netbench`: 2 to 4 players, whole matches, slow and late connections, somebody leaving, and armies of 1,000.
    - [ ] Follow-up (NET-1): no way back into a match after a lost connection. It needs either the whole state sent, or the match played again quickly from its orders.
    - [ ] Follow-up (NET-1): a changed copy of the game can look through the fog of war, because every computer knows the whole world.
    - [x] Follow-up (NET-1): when the host leaves, the match is over for everybody. Now another player's computer takes over (NET-4).
  - [x] **NET-2: finding each other over the internet.** `cmd/meetpoint` (join codes; only the standard library) and `internal/connect` (direct with Pion, passed on by the meeting point where that fails, or by address). Tried behind simulated home routers.
    - [x] Join codes without a server or an account (Ihsan, 2026-12-28): by public Nostr relays, `internal/nostr`. The meeting point is only for those who want one.
    - [ ] Follow-up (NET-2): players whose routers don't allow a direct connection can't play by code without a meeting point. Asking the host's router to open a port (UPnP, NAT-PMP) would help some of them.
  - [x] **NET-3: Multiplayer on the main menu.** Create and join, a lobby with the setup screen's choices (premade and designed systems included), and the match itself: own fog of war, pausing for all, who left, losing the connection.
    - [x] Follow-up (NET-3): teams, in matches with other people and against the computer.
    - [x] Follow-up (NET-3): chat, and showing allies a place.
    - [x] 👁 Follow-up (NET-3): pings as in Titans (G or the pin over the map, then a click), and a list of who plays at the top left (Ihsan, 2026-12-31).
    - [x] 👁 Follow-up: a ping's alert at the top middle with a bell, the players as a row of boxes that can be clicked, no numbers at the top left (Ihsan, 2026-12-31).
    - [x] 👁 Follow-up (NET-3): shared armies, several people with one army, as in Titans (network version 50). Approved Jan 1, 2027.
      - [ ] Follow-up: who gave an order, or has what selected, isn't shown to the others in the army. I found nothing about that in Titans.
    - [ ] Follow-up (NET-3): chat in the lobby; alliances made during a match, as in Titans' free-for-all.
    - [ ] Follow-up (NET-3): chat in the lobby; shared armies.
  - [x] **MN-5: eight players, eight teams, ten planets** 👁. The setup screen and the lobby have a card for each team, with + AI, + Player, move and remove; new solar systems of 1 to 10 planets are made from a seed; guests can take any open place.
    - [ ] Follow-up (MN-5): what Titans' lobby has and ours doesn't: picking one's color.
    - [x] 🔒👁 **Bounty and sudden death** (`sim/rules.go`, `client/rules.go`): the Rules list of the setup and the lobby, normal by default.
      (`removeDead` runs twice in that tick, and `updateGameOver` looks at the second only). Older than the rules.
    - [x] 👁 **Starts on several planets** (`sim/startplanets.go`, `ai/planets.go`, `client/starts.go`): the planets marked on the setup's map or in the designer are places to start, each player picks one when landing, and a computer with nobody else on its planet settles it and invades. The usual match still has only the first.
      - [ ] Follow-up: a computer invades by landers and teleporters, missiles and the Worldbreaker. It doesn't throw armies with unit cannons, and its laser satellites stay home while it has its planet to itself.
      - [x] Follow-up: in the landing phase nobody sees where the others have chosen, as before. Titans shows allies. *Done 2026-12-31 with the commander drop (network version 48): allies see each other's zones and spots.*
    - [ ] Follow-up (MN-5): single ticks of a match with eight computers can take longer than 50 ms, when many paths are looked for at once. Up to four have the same.
    - [ ] Follow-up (MN-5): how fast eight colors draw on a real graphics card (`docs/measure/MEASURE.md`).
  - [x] **NET-4: the match goes on without its host** 🔒 (network version 28). Guests connect with each other beforehand; when the host leaves, crashes or stays away for ten seconds, one of them has its place, in the match and in the lobby (docs/ARCHITECTURE.md, "When the host leaves"). Tried between processes with up to 8 players, 80 ms there and back and 2% lost packets.
    - [ ] Follow-up (NET-4): guests who can't connect with each other. Whoever has no direct connection with the new host is out; one of the others could pass their messages on.
    - [ ] Follow-up (NET-4): a match between real homes, with the host leaving.
  - [x] **NET-5: coming back to a match, and watching one** 🔒👁 (network version 46). A broken connection, a crash or a computer that was asleep keeps its place for ten minutes; the match waits up to three. Up to three watchers from the lobby (docs/ARCHITECTURE.md, "Coming back", "Watching").
    - [ ] Follow-up (NET-5): the new host's address for those who joined by address, and the same code for a new host at a meeting point.
    - [x] 🔒👁 **Spectate a match, some minutes behind** (network version 47): by the lobby's **Watch**, or by joining a match that has begun; the host holds the turns back for 3 minutes, or as long as they choose, or lets nobody watch.
      - [ ] Follow-up: showing only what one player sees; a list of matches to watch (it needs a server, or public notes about them).
    - [ ] Follow-up (NET-5): between real homes: a router that restarts, a laptop that sleeps.
- [x] **AI-7: Easy, normal, hard and extreme computer players**, chosen by slot: 0.5, 1, 1.5 and 2.2 times the usual income.
  - [ ] Follow-up (AI-7): an easy one could also react more slowly and attack later.
- [x] **SV-1: Saved matches.** Save Game, Load Game, going on with a match and watching one again, also those with other people.
  - [ ] Follow-up (SV-1): jump back and forth in a match being watched (PA can, also in a running one); share a file from inside the game.

- **Controls** (Ihsan, 2026-12-28: "Fix those 4 for now", with camera shortcuts and unit groups).
  - [x] **Factories repeat their queue** 🔒 (`CmdRepeat`, `UnitState.Repeat`): W or the Repeat button.
    - [x] Follow-up: one unit out of turn while repeating (PA: Ctrl + click puts it first and leaves it out of the loop).
  - [x] An order given with Shift no longer leaves attack-move (or move, patrol, reclaim, Uber Cannon) armed after Shift comes up.
  - [x] 👁 ~~The camera stops at the poles with north up.~~ Taken back (Ihsan, 2026-12-29: he never wanted that). The camera is free, with no setting; F1: back to the commander.
  - [x] Builders on their way to a metal spot stop when it turns out to be the enemy's, with an alert. A spot remembered as taken can't be ordered.
  - [x] Camera spots: Shift + 1 to 0 saves, Alt + 1 to 0 goes back.
  - [x] Unit groups: Ctrl or Cmd + 1 to 0 saves, 1 to 0 selects.
    - [ ] Follow-up: these two can't be rebound yet.
  - [x] Idle fighters come to the help of friends under air attack and fly back to their post afterwards (`sim/intercept.go`).
    - [ ] Follow-up: a fighter on patrol isn't called to a raid inside its circle; it fights what it meets there.
  - [x] 👁 Aircraft stay in the picture at every zoom: drawn lower as the camera comes in (`client/lowair.go`).
  - [x] 👁 Alerts turn clear over units and let box selections through (clicks too until 2026-12-29: Ihsan wants those to go to the alert); tooltips come up where they hide the fewest units.
  - [x] 👁 Moonlight on the night side, on every quality.
    - [ ] Follow-up: satellites over a close camera are still out of the picture, as anything in orbit.

- **Interface** (Ihsan, 2026-12-28: "stray away from the 8 bit style interface to a more sci fi holographic or realistic menu style"; of four styles he picked "2, with 1's menu").
  - [x] 👁 **Menus of light**: main menu with the entries on orbits around the planet, match setup, multiplayer, lobby, designer and Settings.
  - [x] 👁 **Armor plate in a match** (replaced by the visor on 2026-12-31): resources, building and factory panels, orders, selection, alerts, tooltips, pause menu, Settings, dialogs and end screen. New fonts everywhere. A Stop button beside the other orders.
    - [ ] Follow-up: match setup is 1,120 pixels wide whatever the window, so it is cut off in a window narrower than that.
    - [ ] Follow-up: health bars over units and the frame around the unit under the cursor look as before.

- **Camera and window** (Ihsan, 2026-12-29, after playing 0.2.0 on Windows).
  - [x] 👁 No limit at the poles, whatever a settings file says. Camera spots and F1 stay.
  - [x] 👁 Middle-drag pulls the planet: the ground stays under the cursor.
  - [x] 👁 Seas stay in the solar-system view, on Low and High.
  - [x] Arrow keys and screen edges move the view their way (they were inverted).
  - [x] Window mode: windowed, borderless windowed, and on Windows fullscreen.
    - [ ] Follow-up: try borderless on a real Windows computer with two monitors; it was only tried with Wine.
  - [x] Scrolling in goes to the planet under the cursor, else the one nearest the middle, also out of the planet view.
- **Building** (Ihsan, 2026-12-29: "buildings should be able to rotate", "it should que a line of that building rotated towards the mouse").
  - [x] 👁 🔒 **Buildings turn with the mouse** (`Command.Facing`): press fixes the spot, the front follows the mouse until the button comes up. Factories let their units out at the front.
  - [x] 👁 **Lines of buildings**: drag farther than one building. Blocked spots are left out, extractors take the metal spots along the way, Shift queues.
    - [ ] Follow-up: the AI doesn't turn its buildings.
    - [ ] Follow-up: several builders all follow the whole line; they could share it out.

- **Closer to Planetary Annihilation: Titans** (Ihsan, 2026-12-29: "work towards making it as 1 : 1 as you can"; merged overnight on his word).
  - [x] **TT-1: repair** 👁 🔒 (`CmdRepair`, `OrderRepair`). Builders heal units and buildings, one or a circle (comma or the Repair button),
    beside a unit they follow, and on patrol, where they also finish sites and take wrecks. It costs what building that much would.
    `-demo-stage repair`.
    - [ ] Follow-up (TT-1): the AI's army goes home to die; it could be healed there.
  - [x] **TT-2: selecting from the keyboard** (`client/armykeys.go`), on Titans' keys: idle fabricators, commander, factories, the army or
    its land, air and sea part. And **one unit out of turn** 🔒 (`CmdQueueFirst`): Ctrl + click in a factory's panel.
  - [x] **TT-3: fire orders** 🔒 (`CmdFire`, `UnitState.Fire`): at will, return fire, hold fire (period, or the button). **Groups keep together
    on a move** 🔒 (`Command.Pace`): at the speed of the slowest, Ctrl + right click lets everybody run. Attack-moves are as before.
    - [ ] Follow-up (TT-3): Titans also switches off what uses energy, and pauses factories.
  - [x] **TT-4: bases in orbit** 🔒👁. Seven satellites and two structures that float in orbit (`docs/PA_UNITS.md`, "Orbit"): a fabricator
    and a factory up there, power, radar, a platform, a railgun and a battleship. Every satellite flies to other planets, with Shift
    behind its other orders (`OrderTransfer`). `-demo-stage orbit`.
    - [ ] Follow-up (TT-4): the computer opponents build none of it, and leave structures in orbit alone.
  - [x] **TT-5: bots that heal, and gas rigs** 👁. The Welder and the Overhauler go with the army and heal what is damaged around them, by
    themselves and on the way (`Def.Tends`). The Gas Rig makes metal and energy over gas giants, which gave nothing before.
    - [x] Follow-up (TT-5): the computer opponents take Welders along (AI-9).
    - [ ] Follow-up (TT-5): they build neither the rigs over gas giants nor the other units that heal.
  - [x] **TT-8: power and area attack** 🔒 (`CmdPower`, `UnitState.Off`, `CmdAttack` with a circle): semicolon or the button switches
    fabricators, factories, radars, jammers and teleporters off and on; A and a drag clears a circle.
  - [x] **TT-9: mines, the Slinger and the Unit Cannon** 🔒👁 (`ProjectileState.Cargo`, `UnitState.Held`, `RallyBody`; `docs/PA_UNITS.md`,
    "Mines and thrown units").
    - [ ] Follow-up (TT-9): the computer opponents walk into mines, and use the Unit Cannon only for a Worldbreaker's crew.
  - [x] **TT-13: the Aerie**, a carrier that launches drones 👁 (`Weapon.Throws` an aircraft, `Def.Lifetime`, `sim/carrier_test.go`).
    - [x] Follow-up (TT-13): the computer opponents build the Aerie (AI-10).
  - [x] **TT-12: submarines, torpedoes and sonar** 👁 (`Def.Sub`, `Weapon.Torpedo`, `Def.SonarRadius`, `sim/subs_test.go`).
    - [ ] Follow-up (TT-12): PA's commander has torpedoes too, and torpedo launchers stand on land as well.
  - [x] **TT-11: units that hover** 👁: Skiff, Corsair, Warden (a mobile anti-nuke) and Hive (`Def.Hovers`, `nav.Hover`, `sim/hover_test.go`).
    - [ ] Follow-up (TT-11): Titans' commander and some bots walk on the sea floor, and its Piranha crosses shallows; ours don't.
  - [x] **TT-10: the Corona** 👁, Titans' orbital titan: a teleporter's far end that flies (`Unit.entrance`, `World.outFrom` in `sim/teleport.go`).
    - [x] Follow-up (TT-10): the computer opponents build the Corona (AI-10).
    - [x] Follow-up (TT-10): Titans' fifth, Ragnarok, destroys a planet (below, the Worldbreaker).
  - [x] **TT-6: walls, jammers and four ground units** 👁. Rampart, Sentry Gun, Shroud Tower and Shroud (`Def.JamRadius`), Thresher, Reckoner
    and Adjutant (`docs/PA_UNITS.md`, "More on the ground"). The computer opponents build the Thresher.
  - [x] **TT-7: more aircraft, a repair barge and a missile bot** 👁. Stork (`Def.Carries`, like the orbital transport), Sunwing, Shrike, Harrier,
    Guardian, Bosun and Trebuchet (`docs/PA_UNITS.md`, "More in the air").
- [x] **Takeoff** 🔒👁 (`UnitState.Alt`): aircraft leave the factory with a fast run and then climb with their nose up (`flyOut` in `sim/air.go`,
  `climbPitch` in `client/anim.go`). `-demo-stage takeoff`.
- [x] **Guns point where they shoot** 🔒👁 (`UnitState.Aim` for every armed unit, `ProjectileState.Shooter` and `Step`): `sim/aim.go`,
  `client/gunaim.go`, `TestGunsPointWhereTheyShoot`. `-demo-stage broadside` and `turrets`.
  - [ ] Follow-up: a shot that hits within the tick it was fired in is never drawn, and its gun doesn't flash.
- **Units that move like the real thing** (Ihsan, 2026-12-29: "tanks always stay horizontal", "Mechs just walk and glide", "The titan
  mech's feet rotate as other legs push it forward"; "add plenty of settings for these and all visual effect changes").
  - [x] 👁 **Weight** (`sim/weight.go`, `docs/PA_UNITS.md`, "Weight"): speeding up, braking, and hulls that take time to turn.
    - [ ] Follow-up: land units drive right along the foot of a cliff; staying a hull's width away needs its own balance run.
  - [x] **Less work per frame**: poses only for what is seen, matrices once, faster ground lookups and particle sorting.
  - [x] 👁 **Feet and hulls on the ground** (`client/walker.go`, `client/ride.go`): feet that stay where they step, the Colossus included,
    and vehicles that lie on slopes and ledges.
    - [ ] Follow-up: the dead drop instead of tipping over, and trees all fall at one speed.
  - [x] 👁 **Settings for every animation and effect** (`client/effects.go`): tabs Animation and Effects, more on Graphics, and `-effects`.
    A new effect gets a row in `effectInfos`.
- **Three problems from the practice match** (Ihsan, 2026-12-29: "Fix those three now").
  - [x] 🔒 **Satellites fly over what they shoot**: the Laser Satellite has all of the SXX-1304's numbers (range 40 instead of 200, energy
    per shot) and the Skylance its second gun, so one beside a missile silo saves it (`TestSkylanceSavesSiloFromSatellite`). This replaces
    the AT1 decision to keep range 200.
  - [x] 👁 **Panels out of the way**: smaller tiles, buttons and boxes, see-through plates, clicks go through them except at a button
    (`inputState.onButton`), and tooltips wait 0.3 s.
  - [x] 🔒 **Helpers move on**: a builder helping a factory or silo goes on to its next order when there is nothing left to help with
    (`helpOver`, `relieve` in `sim/build.go`). `-demo-stage helpers`.
- **Practice matches in the night of 2026-12-30** (Ihsan: "keep notes / comparisons to Starcraft and unless it's a big change, make that change").
  - [x] 🔒 **Builders reach their site** past their own buildings (`Unit.short` in `sim/movement.go`, `TestBuilderPassesOwnStructureToSite`).
  - [x] 👁 **Warnings by kind**: own commander with its health, units, buildings, factories, "ready" (`client/alerts.go`).
  - [x] 👁 **Idle line and own unit count** at the top left (`idleNote` in `client/hudraw.go`), F2 for the army (`armykeys.go`), red prices
    only in a shortage (`spare`), the metal spot hint (`coversMetal`), cursor text clear of the panels (`besideCursor`).
  - [x] 👁 **Ships, satellites and wasted metal**: `alertFleet`, `skyGuard` (`client/warnings.go`), `fullResourceWarning`, `specialTooFar`.
  - [x] 👁 **Missiles say where and when**: `drawLandings`, `landsText` (`client/nuke.go`), `ProjectileState.Dest` and `Eta`; "ICBM ready".
  - [x] 👁 **Warnings by weight** (`alert.weight`), with the planet's name (`alertPlace`); no missile alarm for thrown units.
  - [x] 👁 **Trips to other planets** (`transitText`), **gold markers only on free metal** (`noteTaken`), a switched-off factory, the length of the match.
  - [x] **Titans get around cliffs**: `cuts` and `cornerDist` (`sim/movement.go`), `nav.Mesh.Clear`; `TestTitansGetAroundCliffs`.
  - [x] 👁 **Allies in the warnings** (`client/allies.go`): their attacks, their base and commander, who is out, whose side at the mouse; watching on after the own commander's death (`outFor`).
- **Trips between planets like in Titans** (Ihsan, 2026-12-30: "For interplanetary travel, look at what PAT does, then implement a similar thing").
  - [x] 🔒👁 **The way**: out along the orbit, across in a curve, in along the other orbit (`internal/flight`, `sim/transfer.go`), side by side in groups.
  - [x] 🔒👁 **Everybody sees every trip**: line, icon and time left, on the small map too, and a warning of enemies on their way (`client/trips.go`).
  - [x] 🔒 **The Falcon flies between planets**, and **orders behind a trip** are done on the other side (`orderAhead`).
  - [ ] Follow-up: the computer opponents send no Falcons to other planets.
  - [x] 👁 **The defeat screen says how long the match took** (`gameover.go`).
- **How the computer plays** (Ihsan, 2026-12-30: "Solve all", of four complaints; this one: Easy overruns beginners and all opponents feel alike).
  - [x] 🔒👁 **Styles**: Balanced, Rusher, Builder, Flyer, Random (`ai/style.go`, `rush.go`, `wing.go`, `client/styles.go`).
  - [x] 🔒👁 **Seven popular plans** (Ihsan, 2026-12-30: "take note of any good or posibly popular strategies like turtling or artillery spam and add AI
    that will focus on those tactics"): Turtle, Artillery, Swarm, Orbital, Bomber strike, Tower creep, Expander.
  - [ ] Follow-up: races to a missile and to a titan (branch `wip/nuker`): they lose nearly everything when they are the plan from the start.
  - [x] 🔒👁 **First attack**: the level's own, right away, or after 5, 10 or 15 minutes (`Player.quiet`).
  - [x] 🔒 **An Easy for beginners**: small groups, a limited army, no early satellites (`ai/level.go`), and suggested for the first match (`App.greet`).
  - [ ] Follow-up: a real beginner against Easy; so far only slow hands of the computer's own.
- **Finding your way, and learning from a match** (Ihsan, 2026-12-30, on the complaints that were left: "Solve all then give it a playtest").
  - [x] 👁 **North up by one key** (`client/north.go`), a compass on the small map and a button back to the commander. A turn, never a limit.
  - [x] 🔒👁 **Graphs after every match** (`sim/history.go`, `client/graphs.go`): income, army and losses of each player, for matches played, watched and gone on with.
- **Something to do alone** (Ihsan, 2026-12-30, on the complaints that were left: "Solve all then give it a playtest").
  - [x] 🔒👁 **A war of seven matches** (`internal/war`, `internal/warmatch`, `client/war*.go`, `cmd/game/war.go`): goals, a clock, marked buildings, upgrades, three levels, progress in `war.json`.
  - [x] 🔒 **Who can build what, and what is better** per player (`sim.Config.Tech`, `sim/tech.go`); the computer keeps to it (`ai/without.go`).
  - [x] **`cmd/warbench`** plays the matches with slow hands in the player's place.
  - [ ] Follow-up: nobody but the computer and a script has played matches 3 to 6; the numbers are in `internal/war/missions.go`.
- **A last titan ends long standoffs** (Ihsan, 2026-12-30: "Solve all", on what players complain about).
  - [x] 🔒👁 **The Worldbreaker** (`sim/planetbreak.go`, `Def.Breaks`): everybody sees it from the first second, and after 2:56 the planet and
    all on it are gone. Network version 26.
  - [x] 👁 **The end of a planet** (`lookgen/shatter.go`, `client/planetchunks.go`): cracks, a flash, 30 pieces that drift apart, rubble.
  - [x] 👁 **Warnings, a countdown, the small map, the view and saved views** (`client/planetbreak.go`).
  - [x] **The computer opponents** build it, rarely and late, on a planet where an enemy is dug in, and stop yours (`ai/breaker.go`).
    `simbench -apart` and `-fort` play the matches that had no end.
  - [ ] Follow-up: a commander whose planet is about to break doesn't leave it, as a computer opponent.
- **Less like toys** (Ihsan, 2026-12-30: "the yo and graphics appear still a little toy ish, can you make it seem more realistic?"; of the samples he picked "the current main menu, for ingame use visor, and the field gear shader / look").
  - [x] 👁 **Field gear**: camouflage and worn plates, dusty air, dry ground, thin clouds from orbit (`client/lookshaders.go`). The menus' planets stay clean (`inField`), Low has a plain version.
    - [ ] Follow-up: time High and Low on a real graphics card with 500 small units, 200 large ones and 1,000 titans.
  - [x] 👁 **No rows on snow and lava** ("Fix the pattern first"): sea ice, lava, its cracks, snow and stains are bent and laid over a turned copy (`lookStray`, `patches`); Low's ground too, from 140 units on.
  - [x] 👁 **Visor in a match** (`client/visor.go`): dark glass with soft edges, thin lines and holograms instead of the armor plate, for everything seen during a match. Setup, lobby and the main menu keep their light.
    - [x] 👁 Letters in the build and factory menus stand clear of the pictures (`keyBox`, Ihsan: "Approve, fix letters").
    - [x] 👁 The number of queued units (×10) stands clear of the picture the same way (`countBox`).
- **A first evening with the game** (Ihsan, 2026-12-30: "put yourself in the mind of a player").
  - [x] The landing banner names the aim, "No team".
  - [x] Casual, the advice beside a full metal bar and the idle commander ("Build all three"), replaced the same evening by the next three:
  - [x] 👁 **As in Titans** ("Match Titans"): Easy, Normal, Hard, Relentless and Absurd differ in skill, not income; every player has an income of 0.0 to 5.0 times the usual.
  - [x] 👁 The bars' colors say what to do about metal and energy, without a text.
  - [x] 👁 The idle line leaves the commander out; Alt+C selects him.
  - [ ] Follow-up, his call: an arrow to the nearest free metal spot, the camera keys at the start, a briefing in "Play", a landing mark nearer the metal, one level down after a defeat.
- **Orbital units go up by rocket** (Ihsan, 2026-12-30: "add a rocket launch animation ... refer to PAT how it does it").
  - [x] 🔒👁 **The ride** (`sim/liftoff.go`, `Def.Rocket`): 5 s up, 3 s to unfold, orders wait, it can be shot down on the way. Network version 29.
  - [x] 👁 **Rocket, flames, smoke, falling stages, seven units that unfold** (`client/liftoff.go`, `lookgen/rocket.go`, `lookgen/unfold.go`) and their sounds.
  - [x] 🔒👁 **The spent rocket falls and hurts** (Ihsan, 2026-12-30: "Add rocket damage"; never its own launcher; then "hurt units only", "allied too"): `sim/rocketfall.go`. Titans' own does no damage today.
- **Launchers are no secret** (Ihsan, 2026-12-30: "orbital fabricator buildings should be seen / alert players of the creation of one. AI should use that and build sky lancers then").
  - [x] 🔒👁 **Every player sees an Orbital Launcher or Orbital Factory** from its first moment (`Def.Announced`), with an alert when it is begun and finished and a
    symbol on the small map (`client/launchalert.go`). Titans does that for Halleys, Catalysts and the Ragnarok, not for launchers.
  - [x] **The computer opponents answer with a Skylance**, fly their own satellites around them, and bomb them late in a match (`ai/skylance.go`).
  - [x] Follow-up: a big army stays at home while the last enemy lives. *It was a fleet, not a land army: see "Fix armies".*
- **Fix armies** (Ihsan, 2026-12-31: "Keep it, fix armies").
  - [x] **No ships for nothing** (`ai/seawork.go`): a naval factory makes a ship only if something is in its guns' reach from that sea, against an enemy fleet, or
    to have three on watch. The advanced one makes Corsairs otherwise, which go ashore.
  - [x] A fleet also goes for what only a scout saw.
  - [x] `simbench -seeds` names every big army or fleet that does nothing for long (`cmd/simbench/idle.go`).
  - [x] **A commander on separate land isn't safe** ("Close the island gap", `ai/landing.go`): scouts look there once he is lost, Artillery Turrets go up on the shore
    that reaches him, and a flying fabricator puts up a teleporter over there for the army. `simbench -island 2 -ai 1` plays it, `-fort` makes him a fortress.
- **Spacing** (Ihsan, 2026-12-31: "unit distanfcing for Air and Orbital is really akward", "planet distance for the auto generated ones are really akward").
  - [x] 🔒👁 **Aircraft and satellites get a place each** (`sim/flock.go`, `Def.Room`). Network version 35.
  - [x] 🔒👁 **Even orbits** in new systems (`planetspec/generate.go`), on the small map too (`client/minimap.go`), and faster long flights (`farOff`).
- **More of Titans, night of 2026-12-31** (Ihsan: "further replicate PAT overnight and do any changes needed / find tasks that can be done").
  - [x] 🔒👁 **Factories pass on several orders**: `Unit.stops` (`sim/stops.go`), moves, attack-moves, patrols, following a unit, helping a factory; `rcRallyWith` (`client/rightclick.go`). `-demo-stage factory-orders`.
  - [x] 🔒👁 **Patrol along a route** with Shift, round and round (`sim/patrol.go`). `-demo-stage patrol-route`.
  - [x] 🔒👁 **A circle past the planet's edge is the whole planet** (`patrolDrag.whole`, `PatrolMaxRadiusFactor`).
  - [x] 🔒👁 **Reclaim what stands**, own or an enemy's: `sim/takeapart.go`, `client/takeapart.go`. Half the cost comes back. `-demo-stage take-apart`.
  - [x] 🔒👁 **Allies heal, help build and follow each other's things, and use each other's teleporters**; an enemy's too, on a move order (`World.allied` in `sim/repair.go`, `build.go`, `follow.go`, `teleport.go`; `enemyGateCommands` in `client/teleporter.go`).
  - [x] 🔒👁 **Sandbox matches**: `Config.Sandbox`, `CmdSandbox` (`sim/sandbox.go`), the menu in `client/sandbox.go`. `-sandbox -demo-stage sandbox`.
  - [x] 🔒👁 **What can be built** is a choice of the match: `defs/limits.go`, `Config.Without`, `simbench -limit`. Not one unit at a time, as Titans' list has it.
  - [x] 👁 **The camera goes along with the selection**: `client/camfollow.go`, the apostrophe key. `-demo-stage follow-camera`.
  - [x] 👁 **Jumping in a match one watches**: `client/replayjump.go`. `-demo-menu watch`.
    - [ ] Follow-up: a state every few minutes, so that going far back in a long match takes no time.
  - [x] 👁 **Extractors on all the metal in a circle**, or on the whole planet: `buildArea` (`client/buildline.go`). `-demo-stage extractor-area`.
  - [x] 👁 **Assist, Load and Unload for everything in a circle** (`client/areahelp.go`), with buttons, `[` and `]`. `-demo-area assist`, `load`, `unload`.
  - [x] 👁 **Settings for metal marks and build previews** (`client/metalmarks.go`, `holograms.go`): always, selected, never. Marks keep a size on the screen from far away; an enemy's deposit has a small one, the own side's none.
  - [x] 🔒👁 **Alliances made and ended during a free-for-all** (network version 51): `CmdAlly`, `sim/alliances.go`, `client/pacts.go`. `-demo-rules alliances`.
- **Pathfinding in bases** (Ihsan, 2026-12-31: "Pathfinding in bases is really bad and in tight spaces. fix that").
  - [x] **Streets** (`sim/nav/streets.go`): ways between buildings by the size of the unit, one search for an army, passing on the right, pushing by weight.
  - [x] **Factory doors** stay free in computers' bases, and a blocked factory lets its units out at the side.
  - [x] `simbench -tight all` counts how units get on in 13 tight places.
  - [ ] Follow-up: cliffs and coasts still know no unit size: a titan's body hangs over a cliff's edge where the way is one cell wide.
  - [ ] Follow-up: all of an army that takes a street takes the same one, though the next one may be free.
- **Found while working** (Ihsan, 2026-12-31, for the night: "do any changes needed / find tasks that can be done").
  - [x] 👁 **The night's changes played together** (DEVLOG, 2026-12-31 18:00): the hint about pings names a key that works, menus fit a narrow window, arrows stay clear of the map for watchers.
  - [x] The panels of a match cost the processor a sixth of what they did (`client/panelbatch.go`), with the same picture.
    - [ ] Follow-up: time it on the Mac against 21a4e71 (`docs/measure/MEASURE.md`, "Cheaper panels").
  - [x] 👁 Every match begins in daylight, and night falls on the dark side between minutes 3 and 6 (`openingLight`, `client/sun.go`).
  - [x] 👁 The arrows to other planets stay clear of the gauges, the player list and all panels (`App.covered`, `client/bodymarkerdraw.go`).
  - [x] 👁 **Anti-air that hits** (`sim/homing.go`): missiles home in on aircraft and flak bursts beside them, as in Titans. `simbench -antiair` measures it.
    - [ ] Follow-up: the Sentinel's gun and its anti-air are one weapon; Titans' has a gun, torpedoes and a missile rack. `Def` has room for two weapons that work by themselves.
    - [ ] Follow-up: the Ballista's and the Tempest's big missiles still fly straight.
  - [x] 👁 **Build menu in groups** (`client/buildgroups.go`): Factories, Defense and Utility as in Titans, advanced buildings in a darker blue, shorter tooltips. Approved Dec 31.
- **Drawing 10,000 units** (Ihsan, 2026-12-31: "10000 units on screen at once").
  - [x] A mass death no longer stops the picture, and each frame's work on units is shared among the cores (`client/crowd.go`, `doorways` in `client/combat.go`).
  - [ ] Follow-up: time it on the Mac and on a mid-range graphics card (`docs/measure/MEASURE.md`, "Ten thousand").
  - [ ] 👁 Follow-up, if a graphics card needs it: simpler models and shadows in very large crowds. In the front view 3,300 bombs are 1.7 million triangles, half of them shadows.
- **Less text on screen** (Ihsan, 2026-12-31: "reduce the amount of descriptive text in general").
  - [x] 👁 Labels on every screen, explanations under the mouse (DEVLOG, 2026-12-31 11:10).
- **Settings** (Ihsan, 2026-12-31: "there's freezing whenever you open settings, change that if you can. [...] Add an apply changes button").
  - [x] 👁 Opens without a hitch, and changes wait for Apply changes (DEVLOG, 2026-12-31 16:30). Approved Dec 31.
  - [ ] Follow-up: time it on the Mac (`docs/measure/MEASURE.md`, "Settings").
- **10,000 units on screen** (Ihsan, 2026-12-31: "10000 units on screen at once. My friends tested it with 6000 exploding bomb bots. And started lagging").
  - [x] 🔒 The simulation of 10,000 takes about two fifths of the time, with the same matches (`sim/touch.go`, `sim/spots.go`, `sim/nav/shared.go`, `combatGrid` in `sim/combat.go`). `-horde bombs` and `simbench -horde bombs` stage it.
- **More players** (Ihsan, 2026-12-31: "Adding support for more players and ai / removing limits maybe").
  - [x] 👁 🔒 **Up to 32 players and teams, 16 planets and 5 spectators** (network version 49, DEVLOG 2026-12-31 22:30), the most that Titans allows. Approved Jan 1, 2027.
  - [ ] Follow-up: time 24 and 32 players on the Mac and on a mid-range PC (`docs/measure/MEASURE.md`, "More players").
  - [ ] Follow-up: nobody has played with more than eight people between homes.
- **Faults seen while filming** (Ihsan, 2026-12-31: "Fix both").
  - [x] 👁 Clouds on High without a mirror image, and pings and the war's target names under the panels (DEVLOG, 2026-12-31 20:10). Approved Dec 31.
  - [x] The game ends with a message when it can't open its window, in place of a crash (DEVLOG, 2026-12-31 22:00).
    - [ ] Follow-up: look at the dialog once on Windows and once on a Mac.
  - [x] 👁 Snow stays white, and trees, boulders and grass out of sight are as dark as the ground (DEVLOG, 2026-12-31 22:00). Approved Jan 1.
- **More of Titans: the war as a run across a galaxy** (Ihsan, 2026-12-31: "making the war a galactic rogue like thing similar to PAT").
  - [x] 👁 The galactic war: map, technologies, leaders, loadouts, its battles and its file (`internal/galaxy`, `warmatch/battle.go`, `client/galaxy*.go`). The seven matches stay.
  - [ ] Follow-up: nobody has played a war by hand yet. Look at the length of battles, at Relentless and Absurd near the start, and at which technologies nobody takes.
  - [ ] Follow-up, later and only on Ihsan's word: sides with units of their own (commander types and factions).
- **Asteroid belts, and planets that run into each other** (Ihsan, 2027-01-01: "Build both.", "you can have planets collide with eachother durig orbit").
  - [x] 🔒👁 **The Planet Engine** (`sim/ram.go`, `flight/ram.go`, `client/ram.go`, `client/engineburn.go`): pushes moons and asteroids into planets, aimed in the
    view of the system, seen and counted down by everybody, stopped by destroying it. Network version 53.
  - [x] 🔒👁 **Planets that meet on their own orbits** (`sim/crossing.go`): a clock for everybody, and a tie for whoever is left.
  - [x] **The computer opponents** send, stop and flee them (`ai/halley.go`, `ai/mover.go`, `ai/leave.go`).
  - [x] 👁 How the belt and its asteroids look, in the system, on the small map, close up and on their way in (`client/belt*.go`, `arrive.go`, `lookgen/asteroid.go`).
  - [x] 👁 A choice of 3, 5 or 8 asteroids in match setup and lobby, a Belt page in the creator, belts far out in the galactic war.
  - [x] 👁 Two planets on one path in opposite directions, in the creator and as the ready-made system Collision Course (`planetspec/against.go`).
  - [ ] Follow-up: look at all of it once on a real graphics card.
- **The Drone Burner** (Ihsan, 2027-01-01: "add an expensive unit, like the manhattan nuke tank but faster, more damage, less health [...] called the drone burner").
  - [x] 🔒 The unit, its order, the radiation and how radar finds it (`sim/fallout.go`, `sim/radar.go`). Network version 54.
  - [x] 👁 The Detonate button, the circle of its blast, hover text and warnings (`client/detonate.go`).
  - [x] 👁 Two bots that carry the bomb, walking on four feet (`lookgen/burner.go`, `walker.go`), the blue blast, the beam and the white sun with the line around it, which is a clock (`client/fallout.go`).
  - [x] Computer players build, use and avoid it (`ai/burner.go`, `ai/fallout.go`).
  - [x] 1,000 health and an explosion that grows three times as fast as the others (Ihsan).
  - [ ] Follow-up: it still hardly ever reaches a well guarded target alone; to judge in matches.
