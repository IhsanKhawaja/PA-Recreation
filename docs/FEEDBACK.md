# Playtest Feedback — Round 1

**Source:** Ihsan's playtest of `main` on 2026-12-03.
**Status:** Open. Round 2 is coming; append it below, don't rewrite this section.

## How to use this file

- Every item has an ID (`V1`, `U3`, `G7`...). Reference it in issue titles, branch names, and
  PRs (e.g. `G5: follow command`). One item per PR unless items are marked as bundled.
- **Desired behavior** describes what the player should experience. **Acceptance criteria**
  define done. **Notes** are suggestions, not requirements. If you find a better approach
  that meets the criteria, use it and explain why in the PR.
- Items marked 🔒 **Protocol** need changes to `internal/protocol`. Do those first, as one
  batch, and leave that PR for human review (see [Dependencies](#dependencies--suggested-order)).
- Items marked 👁 **Visual** need a human check. Attach `-screenshot` output (before and
  after) to the PR, and leave it for human review.
- `CLAUDE.md` still applies. This file adds to it; it doesn't override it.

### Decisions already made

| Topic | Decision |
|---|---|
| Terrain style | **Flat hex tiles**, one solid color per cell, crisp edges (V6) |
| Resource readout | **Net rate on the bar, full breakdown on hover** (U3) |
| Box-select tie (units = structures) | Select **units** (G1) |
| Double-click scope | Same unit type, same team, **on screen only** (G2) |
| Delete refund | **No refund** for now (G9). Revisit when reclaim exists. |

---

## Visual

### V1 — Selection ring must be projected onto the terrain 👁
![Selection ring clipping into the ground](feedback-img/v1-selection-ring-clipping.png)

**Problem:** The selection indicator is a flat ring placed around the unit. On sloped or
uneven terrain, parts of it sink below the ground (see the screenshot: the ring disappears
into the surface on the right side) and other parts float.

**Desired behavior:** The ring looks *painted onto the planet* under the unit. It follows
the terrain's shape, like a decal.

**Acceptance criteria**
- The ring is never hidden by terrain and never floats noticeably above it, on any slope,
  at any camera angle or zoom.
- Ring size scales with the unit's footprint (bigger for structures).
- No z-fighting or flicker.

**Notes:** One option is to sample ~32–48 points in a circle on the tangent plane, project
each onto the terrain surface (height lookup), offset slightly along the surface normal,
and draw a line strip or thin triangle strip. A decal shader also works. Reuse the same
helper for V2, V3, and move-order markers.

---

### V2 — Show where selected units are going (order lines) 👁 🔒
**Problem:** After giving orders, there's no way to tell what a unit is doing or where it's
headed.

**Desired behavior:** For **selected** units:
- Each move destination is a green marker on the planet's surface.
- A slightly darker green line connects the unit to its current destination.
- With a queue of orders (Shift + right-click), each queued waypoint gets its own marker,
  and a line connects each waypoint to the one before it, so the whole path reads as a chain.
- Lines follow the planet's curve (great-circle arcs just above the terrain). They never cut
  straight through the planet.
- Different order types use different colors: move = green, attack / attack-move = red,
  build = covered by V3, follow/assist = covered by G5.

**Acceptance criteria**
- Select a unit, Shift + right-click 4 points: you see 4 markers and a connected chain
  starting at the unit.
- When a waypoint is reached, its marker and line disappear.
- With 50+ selected units holding queued orders, the game still runs at 60 FPS (batch the lines).
- Markers use the V1 projection helper, so they sit on the terrain.

**Notes:** The client needs each unit's order queue. If `Snapshot` doesn't expose it yet,
that's a protocol addition (part of the protocol batch).

---

### V3 — Holograms for queued buildings 👁 🔒
**Problem:** When a builder has several structures queued (e.g. the commander building a
row of energy plants), only the current one is visible. The plan is invisible.

**Desired behavior:** While a builder is selected:
- Every queued structure, apart from the one under construction, appears at its placement
  as a **semi-transparent green hologram** of the actual structure model.
- Lines connect them in build order: builder → current construction → next hologram → ...
- When a structure starts construction, its hologram becomes the normal construction
  visual (and the line continues to the next one).

**Acceptance criteria**
- Queue 5 energy plants with the commander: 4 holograms plus the active construction,
  connected in the right order.
- Holograms use the same model as the real structure (from V5), tinted green, about 35–50% opacity.
- Holograms and lines only show while that builder is selected.
- Cancelling a queued build removes its hologram right away.

**Notes:** Optional nice-to-have: holding Shift shows the build queues of *all* your
builders, not just the selected ones.

---

### V4 — Build beam from builder to target 👁
**Problem:** It's not obvious which unit is building what.

**Desired behavior:** While a unit is actively building, a beam or particle stream goes from
a fixed point on the builder (its "nozzle": arm tip, turret, or underside for air) to the
structure or unit being built.

**Acceptance criteria**
- The beam shows only while building progress is actually happening.
- When builds are slowed by low resources (efficiency < 100%), the beam looks weaker:
  dimmer, flickering, or thinner. The player can tell a stalled economy at a glance.
- Works for factories producing units too (a beam or glow at the factory's build point).
- Assisting builders (G6) each show their own beam to the shared target.

---

### V5 — Distinct models for every unit and structure 👁
**Problem:** All units are one shape (a sphere) and all structures are boxes, so nothing can
be identified at a glance. Single-primitive shapes also look bad.

**Desired behavior:** Every unit and structure is a simple model **built from several
primitives** (boxes, cylinders, cones, spheres, wedges). It should be identifiable at a
glance at the default zoom, by silhouette alone. The look is "low-poly toy", not detailed.

**Acceptance criteria**
- No model is a single primitive. Each one has **at least 3 parts**.
- Each unit/structure has a distinct silhouette. Builders look clearly different from combat
  units of the same class. Factory types look clearly different from each other.
- Models are defined as **data** (a list of parts: primitive type, offset, rotation, scale,
  color tint) in the client, keyed by the unit's def ID. Adding a unit means adding an entry.
- Team color is applied to some parts (e.g. the body), with neutral grey/dark accents on others.
- Rendering stays instanced and holds 500 units at 60 FPS.
- PR includes a screenshot of a "model lineup" (every model side by side; a debug flag for
  this is fine).

**Starting design suggestions** (change freely if something reads better):

| Unit / structure | Suggested shape |
|---|---|
| Commander | Larger, chunky bot: wide torso, two arm cylinders, a shoulder "backpack" box. Biggest unit on the field. |
| Fab bot | Small bot body with 2 thin mechanical arms (angled cylinders) |
| Combat bots | Upright body + legs (2 thin boxes) + a gun barrel; slightly different proportions per type |
| Tank | Flat hull + wedge front + turret box + barrel cylinder |
| Fab vehicle | Same hull family as the tank, but with 2–3 jointed arm segments instead of a turret |
| Fighter | Narrow fuselage cone + swept wings (thin flat wedges) + tail fin |
| Bomber | Wider, chunkier fuselage + straight wings |
| Fab aircraft | Drone: central box/sphere + 4 small rotor disks on arms |
| Naval fab | Boat hull (wedge) + crane arm |
| Combat ships | Boat hull + deck box + turret(s) |
| Metal extractor | Ring base + central drill cylinder + small top cap |
| Energy plant | Cylinder core with a square panel on each side (4 panels) |
| Turret | Round base + rotating head box + barrel |
| Bot factory | Medium footprint, upright gantry/arch + 2 arms |
| Vehicle factory | **Wider** than the bot factory, low roof, 3–4 arms, visible "garage" opening |
| Air factory | Flat landing pad + small tower + angled ramp |
| Naval factory | Dock-like structure: base open on one side toward the water |

**Notes:** If combat units have turrets, rotating them to face their target is a cheap,
big readability win. Optional.

---

### V6 — Flat hex-tile terrain (no blur between cells) 👁
![Blurred colors between terrain cells](feedback-img/v6-terrain-blur.png)

**Problem:** Terrain colors blend between cells. Coastlines look jagged *and* blurry at the
same time (see the screenshot), which is ugly up close.

**Decision:** Go with a **clean, tiled look:** the planet is made of hexagonal tiles, each
one solid color.

**Desired behavior**
- Each terrain cell renders as a flat-colored hexagon (the 12 unavoidable pentagons are fine).
  This is the dual of the current icosphere: one tile per existing cell/vertex, so the visual
  tiles match the nav cells.
- Colors come from discrete biome bands (deep water, shallow water, beach, grass, hills,
  rock, snow). There is **no color interpolation** across tiles.
- Water tiles render flat at sea level.
- Simple directional lighting on top, so the planet still reads as 3D.

**Acceptance criteria**
- Zoomed in, every tile border is crisp. No gradients across a tile or between tiles.
- Tile count stays around the current ~10k (coarser or finer is a separate discussion).
- Metal spots, units, and the V1 ring still sit correctly on the new surface.
- Still 60 FPS.

**Open for the agent to propose:** **(a) smooth heights with flat colors** or **(b) terraced
tiles** (each hex raised to its own height with short side walls). Render both with
`-screenshot` in the PR. The human picks.

**Notes:** Optional setting: thin darker tile outlines, toggled in Settings → Graphics (U1).

---

## UI

### U1 — Pause menu + Settings (scaffold for the future)
**Problem:** Esc quits the game instantly. There's no menu and no settings.

**Desired behavior**
- **Esc** opens a pause menu and **pauses the simulation** (single-player vs AI). Esc again,
  or "Resume", closes it.
- Esc priority: if something smaller is open (build placement ghost, confirmation dialog, a
  submenu), Esc closes **that** first. The pause menu opens only when nothing else is open.
- **Pause menu:** Resume · Settings · Restart Match · Quit to Desktop. Also include disabled
  placeholders for future features, greyed out with a "coming soon" tooltip: Save Game ·
  Load Game · Main Menu.
- **Settings** replaces the pause menu with a tabbed panel and a Back button:
  - **General:** camera rotate speed, zoom speed, invert zoom, edge panning on/off, UI scale
  - **Graphics:** windowed/fullscreen, resolution, VSync, FPS cap, MSAA, tile outlines (V6)
  - **Audio:** master / music / effects sliders (no audio exists yet; wire them to settings
    so they're ready)
  - **Controls:** list every keybind. Click one to rebind it. Detect conflicts and warn.
    Include "Reset to defaults".
  - **Gameplay:** health bars (always / damaged only / selected only), show order lines
    (on / selected only / off)
- Settings save to a config file in the user's config directory (`os.UserConfigDir()`) and
  load at startup. This is client-only and must never touch the sim.

**Acceptance criteria**
- Opening the menu stops the tick counter. Closing it resumes from the same tick.
- Changing a keybind in Controls works immediately and survives a restart.
- Every setting listed above exists in the UI. A setting with no effect yet is fine if it's
  saved and loaded.

**Notes:** Since keybinds become rebindable, route all input through one action map
(`Action → Key`) instead of checking hardcoded keys. Later work (G9 Delete, etc.) should
register its action there.

---

### U2 — Build menu opens automatically when a builder is selected
**Problem:** The build menu hides behind the `B` key, so it isn't obvious that a builder is selected.

**Desired behavior**
- If the selection contains at least one unit that can build, the build menu is shown
  automatically. If not, it's hidden.
- With several builder types selected (e.g. commander + air fab), the menu has **one tab per
  builder type**, in the same order as the selection panel (U4). Commander first.
- **Remove the `B` keybind.**

**Acceptance criteria**
- Select the commander → menu appears. Click empty ground to deselect → menu disappears.
- Box-select a mix of tanks and one fabricator → the menu appears with the fabricator's options.
- Choosing an option from a tab issues the build to the builders of that type.

---

### U3 — Merge income and spending into one net rate
![Current resource bar with separate + and − values](feedback-img/u3-resource-bar.png)

**Problem:** Showing `+2.0 -17.0` for each resource is more detail than needed during play.

**Desired behavior**
- Each resource bar shows **stored / capacity** and **one net rate per second**, e.g.
  `METAL 0/500  -15.0/s`. Positive rates are green, negative red, zero neutral.
- **Hovering** a bar shows a tooltip: income, spending (demand), net, and the current build
  efficiency %.
- Keep the existing low-resource warning ("LOW METAL: builds at 11%"). It's useful.

**Acceptance criteria:** the numbers match the sim's economy values exactly (net = income − demand).

---

### U4 — Selection panel with unit icons and counts 👁
**Problem:** "5 units selected" doesn't tell the player *what* is selected.

**Desired behavior**
- A selection panel (bottom of the screen) shows **one box per unit type** in the selection.
  Each box holds an **icon** of that unit, with the **count in the bottom-right corner**.
- Icons are generated automatically by rendering each unit's V5 model to a small texture
  (render-to-texture at startup). No hand-drawn art.
- Box order: commander first, then builders, then combat units, then structures.
- **Click** a box to narrow the selection to just that type. **Shift + click** a box to
  remove that type from the selection.

**Acceptance criteria**
- Selecting 1 commander + 2 fab bots + 1 air fab shows 3 boxes: commander (1), fab bot (2),
  air fab (1).
- Icons are recognizable and match the in-world models.
- Works for structure selections too.

**Notes:** If render-to-texture turns out to be hard, fall back to text boxes
(`2× Fab Bot`) and note it in the PR. The icon version is preferred.

---

## Gameplay

### G1 — Box select picks either units or structures, not both
**Desired behavior:** When drag-selecting, count the units and the structures inside the box.
- More units (or a tie) → select **only the units**.
- More structures → select **only the structures**.

**Acceptance criteria:** Drag across a base with 3 tanks and 2 structures → only the 3
tanks are selected. 1 tank and 4 structures → only the 4 structures.

---

### G2 — Double-click selects all similar on screen
**Desired behavior:** Double-clicking a unit or structure selects **every friendly unit of
the same type that's currently visible on screen**. Structures work the same way.

**Acceptance criteria**
- Double-click a tank → every on-screen friendly tank is selected. Off-screen tanks and
  other unit types are not.
- Double-click an energy plant → every on-screen friendly energy plant is selected.
- The double-click interval comes from a constant (and can later be a setting).

---

### G3 — Queue units on a factory that's still under construction
**Desired behavior:** A factory can be selected and given a build queue while it's still
being built. Production starts automatically the moment construction finishes.

**Acceptance criteria**
- Place a bot factory, select it mid-construction, queue 3 bots → the queue shows in its
  UI, and the bots start building when the factory completes.
- If the unfinished factory is destroyed or cancelled, its queue is cleared and nothing is spent.
- Economy rule: queued items under an unfinished factory use **no** resources until
  production actually starts.

---

### G4 — Air units fly higher
**Problem:** Air units fly too close to the ground. They're hard to tell apart from land units.

**Desired behavior:** Raise cruise altitude noticeably (start at about 2.5× the current
value and tune by playtesting). Altitude is a **per-unit field in the defs table**, not a
global constant.

**Acceptance criteria**
- At the default camera distance, air units are clearly above ground units, including over
  hills and mountains.
- Takeoff and landing at the air factory move smoothly to and from cruise altitude, with
  no teleporting.

**Notes:** Optional readability boost: a faint dark "shadow" dot on the terrain under each
air unit.

---

### G5 — Right-click a friendly unit to follow it 🔒
**Desired behavior:** With units selected, right-clicking a **friendly** unit gives them a
**Follow** order. They move with the target and keep a short, loose distance behind or
around it. (Right-clicking an **enemy** stays an attack order.)

**Acceptance criteria**
- 5 tanks told to follow the commander stay near it as it moves, without stacking on top
  of each other or blocking it.
- When the followed unit stops, the followers stop nearby.
- If the target dies, the follow order ends and the followers stop where they are.
- Follow works with Shift-queuing like any other order.
- Order lines (V2) show a line from each follower to the unit it's following (team color or blue).

**Notes:** Needs a new `Follow{TargetID}` command in the protocol batch.

---

### G6 — Builders following a builder assist its construction
**Depends on:** G5.

**Desired behavior:** If a unit that can build is following another unit, and that unit is
building something, the follower **helps build the same target**. Its build rate adds to
the total. When the leader moves on, the follower goes back to following.

**Acceptance criteria**
- Commander builds an energy plant alone → takes T seconds. With 2 fab bots following and
  assisting → noticeably faster (roughly proportional to the added build rate, if resources
  allow).
- Assisting builders spend resources under the normal flow-economy rules (efficiency
  throttling applies to them too).
- Each assisting builder shows its own build beam (V4).
- Builders can only assist with things they could build themselves. Otherwise they just follow.

---

### G7 — Fog of war 🔒
**Problem:** The whole map is visible, including the enemy commander and base. That removes
scouting and much of the strategy.

**Desired behavior**
- Every unit and structure has a **vision radius** (a field in the defs table).
- Each team sees only what's inside its combined vision. Everything else is fogged: tiles
  outside vision are darkened or desaturated, and enemy **units** there are hidden.
- Terrain shape, water, and metal spots are always visible (the map is known; the enemy isn't).
- The **AI follows the same fog rules.** It only acts on what its own team can see. No cheating.

**Acceptance criteria**
- At match start, the enemy commander and base aren't visible.
- Send a scout toward them: enemy units appear when they enter the scout's vision and
  disappear when they leave it.
- Visibility is computed **in the sim, per team, deterministically**. The `Snapshot` the
  client receives is filtered to what the player's team can see. The client must not get
  hidden enemy data and simply skip drawing it. (This keeps the sim multiplayer-ready.)
- Holds 60 FPS with 500 units (use a cell-based visibility grid on the existing tiles,
  updated every few ticks, not per frame).

---

### G8 — Last-seen snapshots ("ghosts") of enemy structures 🔒
**Depends on:** G7.

**Desired behavior:** When an enemy **structure** leaves your vision, it doesn't vanish. You
keep seeing a **ghost**: a snapshot of the structure as it was when you last saw it (same
model, faded or desaturated, no health bar).
- A ghost is only updated or removed when your team **sees that spot again**. If the
  structure is gone by then (destroyed, deleted, whatever), the ghost disappears. If it's
  still there, the ghost becomes the real structure again.
- New enemy structures built in the fog stay invisible until they're seen.
- Enemy **units** don't leave ghosts.

**Acceptance criteria**
- Scout an enemy energy plant, pull the scout away → a ghost stays.
- Destroy that energy plant with artillery from outside vision → the ghost **stays** (you
  haven't seen it die). Send the scout back → the ghost disappears.
- Ghosts are stored per team in the sim, and sent in the filtered Snapshot.

---

### G9 — Delete your own structures (with confirmation) 🔒
**Desired behavior**
- With your own structures selected, pressing **Backspace** (the Mac "delete" key; also bind
  the forward **Delete** key) opens a confirmation dialog: *"Delete 3 structures? Enter to
  confirm · Esc to cancel"*.
- Confirming removes them. **No refund for now.**
- Units can't be deleted this way (structures only), and enemy structures are never deletable.
- The keys are registered in the U1 action map, so they're rebindable.

**Acceptance criteria**
- Select 2 energy plants, press Backspace → dialog. Esc → nothing happens. Backspace again,
  Enter → both are gone, and the economy updates.
- Deleting a structure that's under construction cancels it.
- Deletion goes through a `protocol` command (e.g. `DeleteStructures{IDs}`). The client
  never removes sim entities directly.

---

## Dependencies & suggested order

### Step 1: Protocol batch (one PR, human review) 🔒
Add every protocol change these items need **together**, before the lanes start, so no lane
waits on another:
- Unit order queues and build queues exposed in `Snapshot` (V2, V3)
- `Follow{TargetID}` command (G5/G6)
- `DeleteStructures{IDs}` command (G9)
- Per-team filtered `Snapshot` + ghost list, and a vision radius in defs (G7/G8). The
  fields and types can land here even if the logic comes later.

Stub any logic that isn't built yet, so the client lanes can code against the real types
right away.

### Step 2: Parallel lanes

| Lane | Items | Notes |
|---|---|---|
| **Client: readability** | V1 → V2 → V3 → V4 | V1's projection helper is reused by V2/V3 |
| **Client: UI** | U2, U3, U4, G1, G2, then U1 | U1 (action map) should land before G9's keybind |
| **Client: art** | V5, then V6 | V5 unblocks V3 holograms and U4 icons. Get V5 merged early. |
| **Sim: orders/movement** | G4, G5 → G6, G3 | G6 depends on G5 |
| **Sim: visibility** | G7 → G8, then G9 | Biggest item. Deserves its own lane and Opus/high effort. |

### Priority if time gets short
1. **Feel/readability first:** V1, V2, U2, U3, G1, G4, U4
2. **Then core RTS behavior:** G5, G6, G3, G9, V3, V4, G2, U1
3. **Then big-ticket items:** V5, V6, G7, G8

(V5 and V6 are high-impact but independent of everything else, so an art lane can run them
in parallel from the start.)

---

## Rounds 2–6

Rounds 2–6 were given in chat and recorded directly as task lines in `docs/TASKS.md`
(sections "Round 3 feedback" to "Round 6 feedback"). All of them are done.

---

## Round 7 (Ihsan, 2026-12-04, before the overnight run)

**Pre-approved.** Ihsan approved every Round 7 item in advance because he is asleep while they
are built. The reviewer may merge Round 7 PRs marked 👁 (after opening the screenshots and
checking they show the feature) and 🔒 (additive protocol changes only) without waiting for him.
When an item leaves a game-design choice open, pick the option that best matches Planetary
Annihilation, record it in the PR, and add it to "Decisions made overnight" in `docs/TASKS.md`
so he can reverse it in the morning. CLAUDE.md, the determinism rules and the done checks still
apply in full.

### SC1 — Feasibility scope for the next big features (docs only)
Write `docs/SCOPE.md`: for each of **more planets**, **a planet designer**, **every PA unit and
building**, **multiplayer**, and **a more expansive play menu**, give what exists today, what's
missing, a rough size (S/M/L/XL in agent-hours), risks, dependencies, and a suggested first
slice. Read the code (multi-body `Body`s, `TerrainData`, defs table, deterministic sim,
`mainmenu.go`) and docs/PA_UNITS.md. **Done when** the file exists with one section per feature
and a recommended order. No code changes.

### T2 — Terrain depth: cliffs, ravines and plateaus 👁
Planets need terrain challenges: steep cliffs, ravines and plateaus that land units must path
around, with ramps or gaps so no region is sealed off. If a single ravine or plateau would cover
too much of the map, raise the cell count 1.5–2× (geodesic frequency 45 → about 55–64; see W1,
which changes the default size).
**Acceptance criteria**
- Seeded generation (hash of the seed, not the shared RNG); same seed, same planet.
- Cliff edges are impassable for land units (per-layer passability in the nav graph); air and
  orbital ignore them; naval unaffected.
- Every land region that contains a start or metal is reachable from every start (test it).
- Cliffs read clearly on screen (height steps and a darker cliff face or edge outline).
- 40-seed sweep: 0 unfinished. Report frame time and nav/A* cost before and after.

### CAM6 — Tilt starts twice as early 👁
Today the zoom tilt eases from 4.5° (95% top-down) at the altitude halfway between the air and
orbital layers down to 80° (10° under the horizon) at the closest zoom.
**Change:** the tilt starts changing at **twice the altitude** it does now (so it begins
tilting sooner as you scroll in from space) and reaches **5° under the horizon (85° from
straight down)** at the same closest-zoom point. Keep the ease smooth and the user offset
clamp. Don't move the system-view entry (7 R).

### I3 — Icons smaller, and appear 2.3× later 👁
- Icons are a few pixels smaller: clamp 12–32 px → **9–28 px** (keep the distance scaling).
- Measured from the closest zoom, it takes **2.3× as much zoom-out distance** before icons
  appear as it does now. Keep the hysteresis band.

### I4 — Health bar under each strategic icon 👁
In the icon view (and with "Icons at all times"), draw a small health bar under each unit's and
building's icon, so the player can judge at a glance who is winning. The bar is **hidden at full
health**. Team-colored or green→red; readable at the 9 px minimum icon size; cheap at 500 units.

### W1 — "Medium" world is today's Large
In the game setup screen, Medium becomes today's Large (frequency 64). Rescale Small and Large
around it (for example Small 45, Medium 64, Large 80; check T2's final cell count and the
frame/sim cost at Large). Medium is the default.

### M3 — Metal comes in clumps
Metal spots are grouped into clusters. Bigger planets get **fewer clusters with more spots in
each**, so metal is scarcer to find but richer when found. Starts must still be fair (each start
area gets comparable metal; reuse the existing start scoring). 40-seed sweep: 0 unfinished.

### G12 — Landing phase: pick your spawn 🔒
Before the game starts, each player is offered a random spawn zone around a metal cluster (no
two players share a zone) and clicks a spot inside it to land the commander. The AI picks
automatically. A short timer (e.g. 30 s) lands anyone who hasn't chosen at the zone's center.
Additive protocol: a pre-game phase in the snapshot and a "choose landing spot" command. Depends
on M3. The sim stays deterministic (zones from the seed; choices are commands).

### G13 — Start on your commander
When a game starts (after G12's landing, once it exists), the camera is centered on the player's
commander and the commander is selected. Always.

### G14 — Patrol 🔒
- Units and factory rally points get a **Patrol** order. Hotkey **P** with units selected.
  P is currently the Energy Storage build hotkey: move storage to another free letter and say
  which.
- A command panel on the right side of the screen holds **Move, Attack (attack-move) and
  Patrol** buttons (with their hotkeys shown).
- Patrol input: press and drag; the start point is the center and the drag length is the
  radius, drawn as a circle (terrain-following decal) while dragging. Selected units then
  wander randomly inside that circle (seeded, deterministic) and engage enemies like
  attack-move.
- Additive protocol: a patrol order (center, radius) for units and rally points.

### AL1 — Alerts
A notification at the top of the screen and a soft sound for: an enemy **sighted for the first
time**, a friendly unit **taking damage**, a friendly unit **lost**, and the **enemy commander
sighted**. Rate-limit per type (no spam in big fights); quiet sounds via the AU1 audio system and
its volume settings. Optional: clicking an alert jumps the camera there.

### G15 — Draw a formation line
With units selected, **hold right-click and drag** to draw a line along the mouse path; on
release the units spread out **evenly along that line** (each gets its own move target, nearest
assignment so paths don't cross much). A short right-click still issues the normal order. Draw
the line on the terrain while dragging. Client-side (one move command per unit) unless a
protocol change is clearly better.

### V9 — Vision outline for selected units 👁
Selected units show their vision (fog-of-war sight) range as a **light blue outline** on the
terrain. With several units selected, the circles **merge into one crisp outline** (the outer
boundary of the union), not a pile of overlapping rings. Cheap at 100+ selected units.

### Suggested order for the overnight run
1. In parallel: **SC1** (docs), **CAM6 + I3** (camera/icons; one agent), **AL1** (client alerts).
2. **I4**, **G13**, **V9** (client) while **W1 → M3 → T2** run one at a time (sim/terrain).
3. **G14** then **G15** (both touch selection input), then **G12** (needs M3).
