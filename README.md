# Orbitfall

## Quick start

```sh
git clone https://github.com/IhsanKhawaja/PA-Recreation.git
cd PA-Recreation
go run ./cmd/game        # opens the main menu: Play -> game setup -> Start
```

Needs **Go 1.27.1+** and **cgo with a C toolchain** (macOS: `xcode-select --install`; Linux: a C
compiler plus OpenGL/X11 dev headers). The first build is slow because raylib's C code compiles.
Add `-mute` to start without sound. Full details: [Requirements](#requirements), [Build and run](#build-and-run), [Controls](#controls).

Orbitfall is a 3D real-time strategy game in Go where armies fight on small spherical planets,
inspired by *Planetary Annihilation*. It is a solo honors project built in a 36-hour sprint with
[Claude Code](https://claude.com/claude-code) as the main developer and Ihsan as architect,
reviewer and integrator. Art is deliberately primitive (spheres, boxes, cones, cylinders, colored
by team); the effort went into a deterministic simulation, flow economy, pathfinding on a sphere,
and an AI opponent.

![AI vs AI skirmish on the planet: a blue army with health bars and shots streaking toward a red raid](docs/screenshots/readme-hero.png)

<p>
  <img src="docs/screenshots/t5c-battle.png" width="32%" alt="Close-up of a fight: team-colored shot streaks, health bars, factory panel">
  <img src="docs/screenshots/10-build-metal.png" width="32%" alt="Build menu and placement ghost on a metal spot">
  <img src="docs/screenshots/t5c-gameover.png" width="32%" alt="Victory overlay with restart hint">
</p>

## Features (what's on `main` today)

- **Matches with other people** (up to 4, over the internet or in one network): **Multiplayer** on the main menu. Whoever creates
  the match picks the solar system, the starting metal and which places are for people, for the computer or closed, and gives the others a join code or an address.
  More under [Playing with others](#playing-with-others).
- **Main menu and game setup:** Play / Multiplayer / Settings / Quit over a live AI battle. Setup picks the seed
  (or Random), solar system (a small, medium or large planet with 1 to 4 bodies, one of four premade systems, or your own), starting metal, and who plays in
  each of four slots: you or an AI in the first, an AI in the second, an AI or nobody in the others.
  "Return to menu" after a game ends.
- **Solar system designer:** Play > Design opens a screen that makes the home planet and up to three moons, with sliders for size,
  water, mountains and metal, and for how far out a moon circles. The one you are at turns beside them. Save keeps the system, Use it plays the match there.
- **Landing phase:** a match starts with a zone around a metal cluster for every player, and 30 seconds to click where
  your commander comes down (Enter takes the marked spot).
- **Sound:** procedurally generated sound effects (fire, deaths, construction, acknowledgements,
  UI clicks) and a quiet ambient space track, all generated in Go at startup with no audio files.
  Volumes are kept low and use the Settings sliders.
- **Visuals:** sun lighting with day/night, sun-projected unit shadows, team-colored unit lights
  at night, an atmosphere on planets (not moons), a subtle procedural galaxy skybox, flat hex
  tiles, and unique 2D strategic icons per unit and building that overlay the models when zoomed out.
- **Spherical planet:** a geodesic sphere (20,252 cells, frequency 45) with seeded noise terrain, a sea level that
  splits land from water, and metal spots. The cells are both the terrain mesh and the nav graph.
- **Three movement layers:** land (bots, vehicles), naval (water only) and air (fixed altitude,
  ignores terrain). A* over icosphere cells per layer, path smoothing, local avoidance and
  replanning when blocked.
- **Flow economy like PA:** metal and energy with income, storage and continuous spending while
  building. When demand outruns supply, every build slows by the same efficiency factor.
- **PA balance:** costs, HP, DPS, ranges, speeds, build rates and the economy use Planetary
  Annihilation's values 1:1 (`docs/PA_UNITS.md` section 10). Units and structures cost metal
  only; builders and factories drain energy per metal, like PA.
- **Units and structures from one data table** (`internal/sim/defs`): commander; metal extractor
  (metal spots only), energy plant, storage, Laser Tower, AA Turret; bot, vehicle, air and naval factories, each
  building a fabricator plus two combat units with a build queue.
- **Combat:** health, weapons with range/reload, projectiles, targeting by layer with priority
  (armed units first), sight range (idle and attack-moving units engage what they see), units
  turn to face before firing, kills credited per player. Commander death ends the game
  (victory / defeat / draw), then spectator mode with restart.
- **Orbital layer:** an Orbital Launcher builds orbital fighters (hit orbit only) and Laser
  Satellites (hit the ground from orbit; only orbital weapons can hit them).
- **A second body:** a moon orbits the home planet with its own terrain, metal and nav graph.
  An Orbital Lander flies there (re-aiming at the moving moon) and lands as a fabricator, so
  players can expand to the moon.
- **AI opponent:** reads snapshots and sends commands like a player would. Builds the economy,
  land, air and naval factories, an orbital launcher and laser satellites late game, and expands
  to the moon. Waves re-aim, retreat below half strength and merge, raid outlying extractors;
  the base defends itself per layer; fighters escort satellites and bombers.
- **Client:** orbit camera (north up, or free over the poles; scroll onto a body in the solar-system view to focus it, tilt follows zoom), click and box select, right-click
  move/attack/assist/rally, attack-move, build menu with placement ghost, factory panel with
  per-factory progress, resource bar, instanced rendering per chassis, health/build bars, shot
  streaks, death flashes, off-screen body markers and a landing preview for landers.
- **Deterministic sim:** fixed 20 ticks/s, seeded RNG, no map-order dependence, and a state hash
  so identical inputs give identical games. Float products are explicitly rounded and trig is
  ported, so normal, `-race` and amd64 builds give the same game (guarded by a static test).

## Controls

| Input | Action |
|---|---|
| Left click / left drag | Select / box select (Shift adds to selection) |
| Right click | Move; on an enemy: attack; on your unfinished structure or factory with builders selected: assist |
| Right-drag with units selected | Draw a line: on release the units spread out evenly along it, in several rows if they are too many for one. With A pressed first they attack-move there, with Shift it is queued. Left click or Esc takes the line back |
| Right click with only factories selected | Set rally point (on a selected factory: clear it) |
| Scroll toward a body (solar-system view) | Focus and orbit that body (Tab also cycles bodies) |
| Right-drag in the solar-system view | Rotate the camera (trackball, no pole limit) |
| Middle-drag | Orbit a planet; pan the free camera in the solar-system view |
| Right click a teleporter with another one selected | Link the two (on itself: take the link away) |
| Right click a teleporter, or another body, with land units selected | Send them through |
| Right click a land unit, the ground or another body with transports selected | Pick it up, set it down, fly there and set it down |
| Right click on another body with landers selected | Send them there (Tab to that body first) |
| A, then left or right click | Attack-move |
| Q, then left or right click | Move (Command panel on the right: Move / Attack / Patrol buttons) |
| P, then left-press and drag | Patrol: the press is the center, the drag length the radius; units wander inside the circle and attack-move what they meet. A click gives a 40-unit circle. With factories selected it sets a patrol rally point |
| B (a fabricator selected) | Its advanced factory, the way to the second tier |
| W (an advanced fabricator selected) | Its titan |
| C, then left-press and drag | Builders: reclaim the metal of every wreck in the circle (a click: 40 units). Right click on a wreck reclaims that one |
| D, then left or right click | Commander: Uber Cannon, one shot at an enemy or a spot (10,000 energy) |
| S | Stop |
| Select a builder | The build menu opens by itself (one tab per builder type; press the letter shown next to a structure or click it; left click places, Shift keeps placing) |
| Letter keys with a factory selected | Queue units (shown in the factory panel) |
| W, or the Repeat button, with factories selected | Repeat: what a factory finishes goes to the back of its queue again, until it is switched off |
| Ctrl or Command + 1 to 0 | Save the selected units and buildings as that group. Who dies drops out of it |
| 1 to 0 | Select that group |
| Shift + 1 to 0 | Save the view as that camera spot: the planet or moon (or the solar-system view), the place, the zoom and the direction |
| Alt + 1 to 0 (Option on a Mac) | Go back to that camera spot |
| F1 | Camera back to your commander, north up, as at the start of a match. MacBooks need fn + F1 unless the F keys are set to be F keys |
| Arrow keys | Orbit camera. North stays up and the poles are as far as it goes, unless Settings > General > Keep north up is off |
| Scroll wheel | Zoom (the camera tilts toward the horizon as you zoom in; icons appear when zoomed out) |
| Left-click an alert banner | Turn the camera to where it happened |
| Tab or arrows, Enter | Main menu: choose and press a button |
| Esc | Cancel placement / move / attack-move / patrol; otherwise open the pause menu (pauses the game; Resume, Settings, Restart Match, Quit to Desktop) |
| Enter (after game over) | Restart with the same seed |

Letter keys are hotkeys only; WASD never moves the camera. Every fixed key above (Esc, S, A, Q, P, C, D, Enter, Tab, F1,
arrows, W for Repeat) can be rebound in Esc > Settings > Controls. Settings are saved to
`<user config dir>/orbitfall/settings.json` (on macOS `~/Library/Application Support/orbitfall/`).
The first launch, before there is a settings file, times itself for two seconds on the main menu and starts on Low
instead of High when this computer needs it. Settings > Gameplay > Player colors has a set without green for people
who can't tell red from green.

## Requirements

- **Go 1.27.1** or newer (see `go.mod`).
- **cgo and a C toolchain**, because [raylib-go](https://github.com/gen2brain/raylib-go) compiles
  raylib from C.
  - **macOS:** Xcode command line tools (`xcode-select --install`).
  - **Linux:** a C compiler plus the OpenGL and X11 (or Wayland) development headers from your
    distribution. See the raylib-go README for the exact package list.
- No other dependencies; `go` fetches raylib-go on first build.

## Build and run

```sh
git clone https://github.com/IhsanKhawaja/PA-Recreation.git
cd PA-Recreation
go run ./cmd/game            # main menu; set up a game and play as blue vs the AI
go build ./...               # build everything
go test ./...                # run all tests
```

The first build takes a while because raylib's C code is compiled.

### Mac app (`scripts/macapp.sh`)

```sh
scripts/macapp.sh               # build dist/Orbitfall.app and install it to ~/Applications
scripts/macapp.sh --no-install  # only build dist/Orbitfall.app
open ~/Applications/Orbitfall.app
```

Builds `./cmd/game` for this Mac's architecture into `dist/Orbitfall.app` with an `Info.plist`
(name Orbitfall, bundle ID `io.github.ihsankhawaja.orbitfall`, high-resolution display on,
version `0.1.<commit count>`, the commit hash under `OrbitfallCommit`), signs it ad hoc
(`codesign --sign -`, fine for this Mac, not for distribution) and copies it to
`~/Applications`, replacing any older copy, so Launchpad, Spotlight and `open` list it. Uses only
Go and tools that ship with macOS. The app behaves like `go run ./cmd/game`: it opens on the main
menu and uses the same settings file. Flags pass through `open`, e.g.
`open ~/Applications/Orbitfall.app --args -mute`. Rerun the script after pulling to update the
installed app.

### Useful flags (`cmd/game`)

| Flag | What it does |
|---|---|
| `-seed N` | World seed (terrain, spots, starts). Default 1. |
| `-ai=false` | No computer opponents. |
| `-mute` | Start with audio off. |

Any flag other than `-seed`, `-ai`, `-moon`, `-sun`, `-fog`, `-settings`, `-mute`, `-meeting-point` skips the main menu and starts a game directly.

| Flag | What it does |
|---|---|
| `-screenshot out.png` | Render a few frames (`-frames`, default 30), save a PNG and exit. |
| `-yaw -pitch -dist` | Initial camera angles (radians) and distance (planet radii). |
| `-demo-menu main\|online\|setup\|setup-open\|setup-players\|setup-slot\|setup-metal` | With `-screenshot`: show the main menu, the setup screen, or setup with the Home planet list open (MN-1), four players and double metal, that with player 4's list open, or the Starting metal list open (MN-2). `designer`, `designer-islands`, `designer-small`, `designer-unsaved` and `setup-designed` show the planet designer (PD-2). |
| `-landing` | Without the menu: start with the landing phase (G12), as after Play. |
| `-demo-players N` | Players when the game starts without the setup screen, 2 to 4 (MN-2). |
| `-demo-colors` | With `-screenshot -demo-players 4 -fog=false`: AI plays every side until all players' units are near one spot, camera aimed at it (MN-2). |
| `-demo-battle` | With `-screenshot`: AI plays both sides, then the game's biggest fight is replayed and the camera aimed at it. |
| `-demo-factory` | With `-screenshot`: build a bot factory, queue units, show it selected. |
| `-demo-builders` | With `-screenshot`: a bot factory builds a fabricator, then all own mobile units are selected (build menu with Commander and Bot Fabricator tabs). |
| `-demo-holograms` | With `-screenshot`: the commander queues 5 energy plants in a row and is shown selected while building the first (V3 build-queue holograms). |
| `-demo-beams full\|low` | With `-screenshot`: commander, two assisting fabricators and a factory all building, at 100% or below 60% efficiency (V4 build beams). |
| `-demo-aim` | With `-screenshot`: three tanks drive past an enemy factory and heavy bot while their turrets and a defense turret track them (A2 turret aim). |
| `-demo-selection N` | With `-screenshot`: N combat units (tanks, raiders, heavies, scouts) plus 2 bot fabricators, an air fabricator and a bot factory next to the commander, every own unit selected (U4 selection panel). Try `-dist 1.7`. |
| `-demo-orders N` | With `-screenshot`: units with orders next to the commander, selected (V2 order lines): a raider with 4 queued waypoints, a group of N tanks, an attack and an attack-move. Above 6, every tank queues 2 more waypoints (stress test). Try `-dist 1.75`. |
| `-demo-patrol on` | With `-screenshot`: the commander patrols a circle around itself and a second patrol circle is held mid-drag beside it, with the command panel shown (G14). |
| `-demo-place DEF -demo-target metal\|water\|land` | With `-screenshot`: show the placement ghost for a structure. |
| `-demo-gameover victory\|defeat\|draw` | With `-screenshot`: capture the game-over overlay. |
| `-demo-orbital` | With `-screenshot`: build a launcher, then 3 orbital fighters and a laser satellite are spawned in orbit over it. |
| `-demo-air` | With `-screenshot -ai=false`: raiders and air units gather near the planet's limb, so air altitude shows (G4). |
| `-demo-shots` | With `-screenshot -ai=false -dist 1.35`: a turret, a tank, a heavy bot and the commander fire a volley at unarmed targets, so the shots show leaving the barrels (C1). |
| `-demo-lineup` | Show every unit and structure model side by side (orbit/zoom to inspect; works with `-screenshot`). |
| `-demo-transfer transit\|landed\|ready` | With `-screenshot`: show a lander in flight, landed, or ready. |
| `-demo-pause menu\|general\|graphics\|audio\|controls\|gameplay` | With `-screenshot`: open the pause menu or a Settings tab. |
| `-settings PATH` | Use this settings file. Screenshots use the defaults unless this is set. |
| `-planet FILE` | Play in a designed solar system (PD-1, PD-3), e.g. `docs/planets/highlands.json` or `"Four Worlds"`. |
| `-moon=false` | One-planet world (the moon is on by default). |
| `-focus N` | Start with the camera on body N. |
| `-fakeunits N` | Client-only stress test: draw N fake units of every chassis. |

The hero image above is `go run ./cmd/game -screenshot out.png -demo-battle -dist 2.2`.

### Headless simulation (`cmd/simbench`)

`simbench` runs the sim without a window and prints stats and a state hash. Agents use it to
verify their work; running the same command twice must print the same hash.

```sh
go run ./cmd/simbench -ticks 6000                    # 5 minutes of game time
go run ./cmd/simbench -ai 1,2 -ticks 30000 -stop     # AI vs AI until a commander dies
go run ./cmd/simbench -scenario build                # scripted opening, economy every 10 s
```

```sh
go run ./cmd/simbench -seeds 1-200 -ticks 40000       # AI-vs-AI sweep: wins, game length, health checks
go run ./cmd/simbench -planet docs/planets/highlands.json -ai 1,2 # on a designed planet
go run ./cmd/simbench -players 4 -seeds 1-20 -ticks 40000 # the same with 4 AIs in each game
```

Other flags: `-seed N`, `-freq N` (geodesic frequency, 10·N²+2 cells; default 45), `-subdiv N` (old icosphere level instead), `-moon=false`.

### Playing with others

1. One player: **Multiplayer > Create match**. The lobby shows a join code, and the address for players in the same network.
2. The others: **Multiplayer**, type the code or the address, **Join**, then **Ready**.
3. The first player presses **Start match**.

Everybody's game has to be the same version; it says so if one isn't. Join codes go by free public relays, without a server
or an account of the game's own; the match itself then runs directly between the players' computers. Some networks don't allow that, like
many at schools and offices. Then there is the address: in one network that works as it is, over the internet the host has to open TCP
port 27911 in their router. Or somebody runs [a meeting point](docs/MEETING-POINT.md), which passes such matches on. macOS may ask whether Orbitfall may accept connections
or find devices in the network: say yes, or nobody can join.

Esc opens a menu, but the match goes on; **Pause Match** there stops it for everybody. Whoever leaves gives up, and when the host leaves
the match ends for all. To try it alone, open two copies of the game and join `127.0.0.1`.

### Headless matches over the network (`cmd/netbench`)

`netbench` plays a match between separate processes, on one computer or several. Every copy must print the same states.

```sh
go run ./cmd/netbench -host 127.0.0.1:7777 -interval 1ms     # hosts, faster than real time
go run ./cmd/netbench -join 127.0.0.1:7777 -lag 40ms         # in another terminal
```

With a join code, as the game does it, or from a meeting point (`docs/MEETING-POINT.md`) on one computer:

```sh
go run ./cmd/netbench -relays                                         # which public relays work right now?
go run ./cmd/netbench -point public                                   # hosts, and prints a code
go run ./cmd/netbench -point public -join ABCD-EFGH                   # with that code, anywhere
go run ./cmd/meetpoint                                                # gives out the codes
go run ./cmd/netbench -point http://127.0.0.1:8080                    # hosts, and prints one
go run ./cmd/netbench -point http://127.0.0.1:8080 -join ABC-DEF      # with that code
```

## Project layout

| Path | Role |
|---|---|
| `cmd/game/` | Entry point: window and game loop, sim and client glued together |
| `cmd/simbench/` | Headless sim runner: stats, state hash, AI vs AI, scenarios |
| `internal/protocol/` | The contract: `Command` and `Snapshot` plain-data types shared by sim and client |
| `internal/sim/` | Deterministic simulation (pure Go, never imports raylib): world, units, movement, economy, construction, combat, game over |
| `internal/sim/defs`, `econ`, `nav`, `planet`, `mathx` | Unit table, flow-economy math, A* pathfinding, icosphere terrain, float64 vectors |
| `internal/geo/` | Spatial queries on icosphere cells (nearest cell, picking), shared by sim and client |
| `internal/ai/` | Computer opponent: snapshot in, commands out |
| `internal/client/` | raylib rendering, camera, input, HUD (the only package that imports raylib) |
| `docs/` | Architecture, task list, devlog, workflow, screenshots |

Data flow: client sends `[]protocol.Command` to `sim.Step()`, which produces a
`protocol.Snapshot` for the client to render. The sim never calls the client.
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) describes the design as built.

## How it was built

Claude Code wrote almost all of the code; Ihsan set the architecture and rules
([CLAUDE.md](CLAUDE.md)), reviewed, and integrated. Work ran as parallel Claude Code sessions,
each in its own git worktree and branch, working on one task and ending with a pull request to
`main`. Phase 1 ran as three lanes (movement, economy, client), later phases as delegated
subagents, with a reviewer subagent checking PRs. Each task had to pass `gofmt`, `go vet`,
`go test`, and a deterministic `simbench` run before review. The process and its lessons are in
[docs/WORKFLOW.md](docs/WORKFLOW.md), and [docs/DEVLOG.md](docs/DEVLOG.md) is the honest per-task
log of what worked, what went wrong, and how the human steered.

## Status and roadmap

Core is playable and has had a headless playtest pass (200-seed AI-vs-AI sweeps: wins close to
even, every game ends, typically in 8–15 minutes). Stretch goals done: orbital layer, a second
body (moon), and interplanetary transfer. Not done: replays (the deterministic,
cross-build sim is the groundwork). Known gaps include: projectiles always hit and ignore terrain,
no area damage yet (R2b), units can push through structures, and air/naval/orbital balance is only
checked by AI sweeps, not by human play. See [docs/TASKS.md](docs/TASKS.md) for the full task
list, open follow-ups and decisions waiting on Ihsan.
