# Feasibility scope for the next big features (SC1)

Sizes are agent-hours (one coding agent, including tests, docs and review rounds): S = under 3,
M = 3 to 8, L = 8 to 20, XL = 20+. All are estimates from reading the code, not measurements.

## Where the code stands

- `sim.Body` already carries ID, position, velocity, radius, `Terrain`, `Nav`, an optional circular
  `Orbit` and an `Atmosphere`. Today `newGame` builds the sun, body 1 (home) and optionally body 2
  (moon). `CmdTransfer` (`internal/sim/transfer.go`) moves units between bodies.
- Terrain is `planet.Generate(rng, planet.Params{Radius, Freq, WaterFraction, MetalSpots, Relief})`,
  published to the client as `protocol.TerrainData` (cells, heights, water, triangles, neighbors).
- Units and structures are one table in `internal/sim/defs/defs.go` (27 defs). PA values are
  recorded in `docs/PA_UNITS.md` (section 10 = what we implemented).
- The sim is deterministic (20 Hz, seeded, `Hash()`), with `cmd/simbench` sweeps as the safety net.
  Players are `Config.Players`, always starting on body 1.
- The main menu (`internal/client/mainmenu.go`, 243 lines) has two screens (`mmMain`, `mmSetup`)
  with hard-coded buttons: size, mode (vs AI / AI vs AI), planets 1 or 2, seed.

## 1. More planets

**Update (MP-1, 2026-12-28):** the first slice is done. Up to four bodies from a table in `bodies.go`, picked in the
setup screen, and the AI settles all of them for metal. Still missing: starts on other planets, armies that fly
between bodies, and orbits a player can choose.

**Before that:** two bodies work end to end (orbits, eclipses, transfer, focus/system camera, per-body
terrain and nav). The menu offers 1 or 2.
**Missing:** `newGame` and `setupFreqs` assume exactly home + one moon. N bodies need a generator
for the body list (orbit radius, period, phase, inclination, size, water, metal), start placement
rules when there are more than 2 players or players on different bodies (players always start on
body 1 today), a transfer range/time model for far bodies, and client checks (body markers, system
camera, picking and fog are per-body already but untested at N > 2). Hashing and nav cost grow
linearly, so 3 to 5 small bodies is fine; frame time needs a check.
**Size:** M (3 to 4 bodies, same rules as the moon); L if players may start on other planets.
**Risks:** the AI only plays on its home body, so extra planets stay empty unless the AI learns to
expand (a separate, large item); sweep stalls; more eclipse/shadow cases.
**Depends on:** nothing, but the planet designer (2) first if bodies are to be authored rather
than generated.
**First slice:** make `newGame` take a body list (`[]BodySpec`), generate 3 bodies (home, moon, a
third) from the seed, test that every body is reachable by `CmdTransfer`, and let the menu choose
1 to 3 planets.

## 2. A planet designer

**Today:** every terrain knob exists in `planet.Params` (radius, frequency, water fraction, metal
spots, relief), but the menu only exposes a coarse size and the seed. Generation is pure and fast,
and the menu background already renders a planet outside a game.
**Missing:** a designer screen (sliders for the Params, later the T2 cliff/ravine settings), a live
preview (regenerate the mesh on change, throttled), a serializable `PlanetSpec` (JSON, hash
stable) that the sim accepts in `Config`, validation (start and metal reachability, which T2
adds), and save/load of specs on disk. The sim side is small: `Config` takes a spec instead of
hard-coded values.
**Size:** M for sliders + preview + a spec; L with save/load and per-body specs.
**Risks:** the UI is hand-drawn raylib (no widget library), so sliders and text entry cost time;
degenerate parameters (no land, no metal, sealed regions) must be rejected or the sweep guarantees
break; preview rebuild cost at high frequency.
**Depends on:** T2 (terrain depth) for the interesting options; the menu widgets (5); feeds "more
planets".
**First slice:** `PlanetSpec` + a config hook for body 1, a screen with 4 sliders (water, relief,
metal spots, size) and a spinning preview, no save/load.

## 3. Every PA unit and building

**Today:** 27 defs: commander, 3 combat units and a fabricator per factory class, AA, the orbital
layer, economy structures, turrets, a lander and the orbital launcher. Defs are data-driven, and
`TargetLayers`, EPM and build rates follow PA 1:1. `PA_UNITS.md` section 8 lists the T1 and T2
structures.
**Missing:** about 100 more PA units and buildings (T2 factories and Advanced Fabricators, T2
units, storage, radar, jammers, artillery, nukes, teleporter, Anti-Nuke, orbital units). Each
needs a def row, and many need logic data cannot express: splash, artillery arcs, stealth/radar,
assist, ammo (nukes), special abilities, the Orbital Factory tree. Each also needs a shape recipe
and icon (icon-uniqueness tests), tooltip text, AI usage and balance retesting.
**Size:** XL overall; per-tier slices are M each (T2 bots/vehicles, T2 air/naval, support
structures, artillery/nukes, orbital tree).
**Risks:** balance and sweep stalls with every addition (the R2a devlog shows stalls move with each
tweak); the AI must know each new unit or it is dead content; PA data gaps (see `ASKS.md`); icon
legend and build menu space.
**Depends on:** nothing technically; AI waves are sized by metal value, so they scale.
**2026-12-28:** radar, artillery, storage and the advanced land tier are in (12 defs), and so are advanced aircraft, ships, flak and the siege cannon (11), three titans, the rest of the basic units (9) and nuclear missiles with their defence (4) and two more defences (2). The table has 76 defs now.
**First slice:** T1 support structures (Metal/Energy Storage, Radar) plus the T2 factory tier
(factory upgrade, Advanced Fabricator) with 2 T2 units per factory; the AI builds them last.

## 4. Multiplayer

**Today:** the architecture is shaped for it: commands in, snapshots out, plain-data protocol,
fixed tick, determinism enforced by `Hash()`, seeded RNG, no map-order dependence, and a test that
bans fusable float math (cross-machine float determinism). `Players` is a config value, and
spectate (AI vs AI) exists.
**Missing:** a transport (standard library TCP/UDP, no new dependency), a host/join flow,
command serialization with the player ID stamped by the server, a lockstep loop (commands tagged
with a target tick; all peers step once everyone's commands arrived), desync detection by
periodic hash exchange, pause/disconnect handling. Fog is client-side today, so hidden units are
visible to a cheating client; a first slice can ignore that. The client owns the game loop in
`cmd/game`, and its `Sim` interface is the seam where a network sim plugs in.
**Size:** XL; L for a 2-player lockstep prototype with no lobby UI.
**Risks:** any hidden non-determinism (floats across machines, goroutines, map order) shows up as
desync; hard to test without two machines; reconnection; latency feel.
**Depends on:** a stable sim (best after the big content features so desyncs do not chase a
moving target); the menu work (5) for lobby screens.
**First slice:** command encode/decode with round-trip tests, then a headless two-process
lockstep run where both print the same hashes for 6000 ticks, no UI.

## 5. A more expansive play menu

**Today:** `mainmenu.go` has Play / Settings / Quit and a setup page (size, mode, planets, seed,
Random) over a live background battle. A pause menu and game-over "Return to menu" exist.
**Missing:** a screen stack instead of two enum values, game options (number of AI players, AI
difficulty, starting resources, team colors), a skirmish screen listing player slots, a settings
split (video, audio, controls), saved-game or replay screens (only if replays are built), a
designer entry, and later a multiplayer lobby. The widget set is one `menuButton`; sliders,
dropdowns and text fields are needed.
**Size:** M for a widget set + skirmish setup with player slots; L with settings categories and
persisted options.
**Risks:** every option must flow into `sim.Config` (AI difficulty needs real AI work, otherwise
the option is fake); resolution scaling; keep the background battle cheap.
**Depends on:** nothing; the designer and the lobby both want its widgets.
**First slice:** widget helpers (slider, toggle, dropdown) + a setup screen with player count (2
to 4, AI slots) and a starting-metal option wired through `Config`.

## Recommended order

1. **Play menu widgets + skirmish setup (5).** Smallest, unlocks the UI work the designer and
   lobby need, no sim risk.
2. **Planet designer (2).** Builds on T2 terrain, reuses the widgets, improves every game.
3. **More planets (1).** Mostly sim generation on top of the designer's `PlanetSpec`.
4. **Every PA unit and building (3), in per-tier slices,** interleaved whenever the sweep is
   green. It is the largest and most open-ended item, so cut it to the slices that make games
   more fun instead of aiming for completeness.
5. **Multiplayer (4),** last, once sim content has settled. The headless lockstep slice is cheap
   and independent, so it can run earlier if desync risk should be learned about sooner.

The recommended first slices total about 20 to 30 agent-hours; the full list is far past the
project's 36-hour sprint, so pick slices, not features.
