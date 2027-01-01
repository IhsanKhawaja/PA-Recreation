# Planetary Annihilation: TITANS — Unit Reference

**Purpose:** a reference for re-implementing PA-style units in our game. It records what
each unit *is*, its role, its key numbers, and any mechanics it needs that we don't have yet.
This is **not** a spec. Specs go in `FEEDBACK.md` / GitHub issues once Ihsan picks which
units to build.

**Status (2026-12-04):** the first roster has been implemented (R2a). **PA values are used
1:1, with no scaling factors** (Ihsan's decision). Where PA had no data, or our engine works
differently, our own values are recorded in [section 10](#10-our-implemented-values-r2a).

**Source:** the PA Lobby unit database (https://palobby.com/units/), which tracks current
TITANS balance. Collected 2026-12-03. Descriptions are paraphrased. Numbers are copied as
listed.

**Caveats**
- The database shares pages with the Legion Expansion mod. Only vanilla TITANS units are
  listed here.
- A few per-weapon numbers on the source pages don't add up (noted where it matters). Treat
  every number as **a balance ratio to copy, not a fixed truth.**
- Rows marked *(not captured)* exist in the game but weren't collected. Check the database
  before implementing them.
- PA has many commander skins. In vanilla they share the same stats, so only one commander
  is listed.

---

## 1. How PA's numbers work (read this before copying stats)

| Concept | How PA does it | What it means for us |
|---|---|---|
| **Build rate** | A builder's build rate = **metal per second** it can put into construction. Build time ≈ `cost ÷ build rate`. A Dox (45 metal) from a bot factory (rate 15) takes ~3 s. | **Implemented (R2a):** build time = `metal ÷ build rate`. Energy flows alongside at the item's energy-to-metal ratio. (Before R2a, the sim used `(metal + energy) ÷ build rate`, which would have made PA build rates give ~4× PA build times.) |
| **Energy per metal** | Each builder also drains energy while building, at its own ratio: fab bot 75 E per metal, fab vehicle ~64, fab aircraft ~89, commander ~58. | **Implemented (R2a):** mobile builders have `EnergyPerMetal`. A builder working on a structure drains `metal rate × EPM` energy/s (a Rigger at full speed: 7 metal/s, 525 E/s). Factories, and fabs assisting unit production, use the unit's own energy cost instead (see section 10). |
| **Tiers** | T1 (basic factories/fabs) → T2 (advanced factories, built by advanced fabs). Basic units can also come out of T2 factories, faster. (PA also has T3 "Titan" super-units, left out of this doc on purpose.) | We have T1 only. T2 = new factories + advanced fabs, a later phase. |
| **Movement classes** | Land, Amphibious (walks on the sea floor), Hover (crosses land, water, and lava), Naval surface, Submarine, Air, Orbital. | We have Land / Naval / Air (+ Orbital reserved). **Amphibious, Hover, and Underwater are new classes.** See questions. |
| **Weapon target layers** | Every weapon lists what it can hit: land, water surface, sea floor, underwater, air, orbital. AA weapons hit *only* air. Most ground guns can't hit air. | **Implemented (R2a):** `protocol.LayerMask` (bit `1<<Layer`, with `MaskOf` / `Has` / `Layers` helpers) replaced the old `Targets []Layer`. This one field drives most of the rock-paper-scissors. |
| **Energy-per-shot weapons** | Some weapons spend energy per shot: commander Uber Cannon (10,000 E), Spark (200 E), Pelter (1,000 E), Holkins (37,500 E). | Optional mechanic. Ties combat to the economy. |
| **Death explosions** | The commander and the Manhattan explode on death and damage everything nearby, allies included. | Simple to add: a weapon that fires on death. |
| **Auto-repair / reclaim** | Support units repair nearby friendlies and "reclaim" wreckage back into metal automatically. | Reclaim needs a wreckage system first. See questions. |
| **Scale** | Typical ranges: 75–150 for T1 combat, 240–600 for artillery. Speeds: tanks 10, bots 12–20, air 30–90. | **Decided 2026-12-04: copy PA 1:1** (econ, HP, DPS, ranges, speeds). *"No reason to re-invent balance."* Our planet radius (500) is close to a small PA planet. |

---

## 2. Commander

| Stat | Value |
|---|---|
| Cost / HP | not buildable (25,000 nominal) / **12,500 HP** |
| Speed | 8 (slow), **amphibious** |
| Weapons | main gun 160 DPS (80 every 0.5 s), range 100 · **Uber Cannon**: 700 damage every 4 s, range 100, costs 10,000 energy per shot · anti-air 400 DPS (200 every 0.5 s), range 150 · torpedoes 250 DPS, range 160 |
| Death explosion | 3,000 damage, radius 130 |
| Build arm | rate 30, range 45 (30 metal/s, 1,750 E/s) |
| Economy | **produces 20 metal/s + 2,000 energy/s**, stores 1,500 metal / 45,000 energy |
| Vision | 150 |

**Role:** your king and best early builder. It can fight off small raids but dies to a
committed attack. Losing it loses the game. Its built-in income is what lets a match start
from nothing.

**For us:** we already have a commander. Its economy numbers set the starting pace: 20
metal/s ≈ 3 metal extractors' worth.

**Decided:** main gun, Uber Cannon and, since 2026-12-28, the anti-air missiles; no torpedoes, because
nothing of ours was under water then. See tasks R3 and TT-12. The main gun is PA's as it is now: 80 damage twice a second,
**160 DPS, range 100** (the table above had the damage of one shot as its DPS).

---

## 3. Bots (Bot Factory)

**Bot Factory:** 600 metal, 6,000 HP, build rate 15.
**Advanced Bot Factory:** 4,800 metal, 30,000 HP, build rate 45 (builds all T1 bots plus the T2 bots).

Bots are generally **faster and cheaper** than vehicles, but more fragile.

### T1 bots

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Dox** | 45 | 40 | 20 | 18 DPS, range 75 | Cheap, fast, disposable raider. Amphibious. The early-game workhorse. |
| **Boom** | 45 | 20 | **40** | Self-destructs: 600 damage + 600 splash (radius 15) | Suicide bomber. Very fast. Kills clumps and fabricators. |
| **Grenadier** | 100 | 80 | 12 | ~60 DPS, range 140, arcing shells | Light artillery. Shells arc over walls. Hits ships and the sea floor. |
| **Stinger** | 110 | 55 | 18 | 30 DPS, range 75, **air only** | Light mobile anti-air. Homing missiles. |
| **Spark** | 105 | 130 | 14 | 80 DPS, range 67.5, splash | Short-range tesla bot. **Uses 200 energy per shot.** Ground only. |
| **Fabrication Bot** | 150 | 50 | 16 | — | Basic builder. Build rate 7, range 45 (75 E per metal). Cheap but slow-building. |
| **Stitch** | 250 | 50 | 12 | — | Combat fabricator. Build rate 30, range 60. **Repairs units**, lays mines, builds teleporters. Can't assist structure construction. |

### T2 bots

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Slammer** | 500 | 360 | 14 | Cannon 360 DPS, range 110 + torpedoes 187.5 DPS, range 160 | Fast, hard-hitting amphibious assault bot. |
| **Bluehawk** | 700 | 800 | 12 | Missiles ~105 DPS, range 160 (ground) + anti-orbital + anti-air missiles | Mobile tactical missile launcher. Hits ground, air, and orbit. |
| **Gil-E** | 800 | 150 | 12 | Sniper 600 damage every 5 s, range 200 + missile-interceptor beam | Long-range sniper. Very fragile. Shoots down tactical missiles. Vision 200. |
| **Locusts** | 500 | 160 | **30** | 200 DPS beam, range 30 | Fast nanobot swarm. Very short range, very high damage. (The source tags its damage as "metal" damage. In game they devour targets. Check before implementing.) |
| **Advanced Fabrication Bot** | 1,800 | 150 | 16 | — | Builds T2 structures. Build rate 45, range 45. |
| **Mend** | 1,000 | 350 | 12 | — | Advanced combat fab. Build rate 60, range 75. Auto-repairs and auto-reclaims. Builds defenses, mines, and teleporters. |
| **Colonel** | 6,000 | 8,000 | 12 | 400 DPS, range 100 (everything except orbital) | "Support commander": a tanky, amphibious combat builder. Build rate 80. |

---

## 4. Vehicles (Vehicle Factory)

**Vehicle Factory:** 600 metal, 6,000 HP, build rate 15.
**Advanced Vehicle Factory:** *(not captured)*.

Vehicles are generally **slower, tougher, and more expensive per unit** than bots.

### T1 vehicles

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Skitter** | 75 | 10 | 25 | none | Unarmed scout. Vision 200. **Detects mines.** |
| **Stryker** | 55 | 60 | 14 | 30 DPS, range 80, **hits ground and air** | Cheap, fast skirmisher. Rare T1 unit that can shoot aircraft. |
| **Ant** | 150 | 250 | 10 | ~46 DPS, range 100 | Reliable all-round light tank. The vehicle line unit. |
| **Spinner** | 150 | 160 | 10 | 60 DPS, range 130, **air only** | Mobile anti-air. Outranges the Stinger. |
| **Inferno** | 225 | **1,000** | 10 | **400 DPS, range 20** (flamethrower beam) | Very tough, very short-range brawler. Melts anything that gets close. |
| **Drifter** | 210 | 250 | 14 | 50 DPS, range 110 | **Hover tank**: crosses land, water, and lava. |
| **Fabrication Vehicle** | 200 | 150 | 12 | — | Builder. Build rate 11, range 45 (~64 E per metal). The sturdiest T1 fab. |

### T2 vehicles

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Leveler** | 800 | 1,300 | 10 | 500 DPS, range 120, splash | Heavy main-battle tank. Weak when flanked. |
| **Sheller** | 1,200 | **125** | 10 | 100 DPS (400 damage every 4 s), **range 260**, splash 300 (radius 15) | Long-range mortar. Glass cannon. Prioritizes commanders and defenses. |
| **Vanguard** | 1,500 | **5,000** | 10 | 1,000 DPS, range 50, splash | Super-heavy short-range tank. |
| **Storm** | 750 | 400 | 10 | 60 DPS flak, range 100, **wide splash (radius 80)**, air only | Anti-air against swarms of aircraft. |
| **Nyx** | 500 | 1,000 | 10 | none | Mobile **radar (radius 260) + radar jammer (radius 75)**. |
| **Manhattan** | 8,000 | 15,000 | 10 | Nuclear explosion on death: 33,000 damage, radius 150 (allies too). Can self-destruct on command. | Mobile nuke. Drive it into the enemy base and blow it up. |
| **Ward** | 8,000 | 3,000 | 10 | Anti-nuke interceptor, range 300. Each interceptor costs 7,500 metal, ~100 s recharge. | Mobile anti-nuke. Hovers. Radar 310. |
| **Advanced Fabrication Vehicle** | *(not captured)* | | | | T2 builder. |

---

## 5. Aircraft (Air Factory)

**Air Factory:** 600 metal, 6,000 HP, build rate 15.
**Advanced Air Factory:** *(not captured)*.

Aircraft are **fast and fragile**. Their counters are AA units, AA turrets, and fighters.

### T1 air

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Firefly** | 100 | 85 | 90 | none | Air scout. Vision 250. |
| **Pelican** | 140 | 120 | 70 | none | **Transport.** Carries a land unit (capacity not listed; one unit in game). |
| **Hummingbird** | 220 | 120 | 90 | 80 DPS, range 100, **air only** | Fighter. Wins air superiority and protects against bombers. |
| **Bumblebee** | 320 | 100 | 75 | Carpet bombs: 75 damage + 50 splash (radius 12) per bomb, 7.5 bombs/s | Bomber. Devastating on clumps and bases. Fragile. Also hits naval and underwater targets. |
| **Fabrication Aircraft** | 225 | 100 | 30 | — | Flying builder. Build rate 9, range 45 (~89 E per metal). Reaches anywhere, but the weakest fab. |
| **Icarus** | 150 | 50 | 50 | Chain lightning 200 DPS, range 105, up to 4 targets (source lists air-only targets) | Flying **solar drone: produces 175 energy/s.** Economy on wings. |

### T2 air

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Kestrel** | 800 | 300 | 60 | 160 DPS, range 60, ground/naval | Gunship. Sturdy close-support air. |
| **Phoenix** | 820 | 240 | 80 | 450 DPS, range 120, air only | Advanced fighter. **Can fly between planets.** |
| **Hornet** | 3,200 | 600 | 30 | Missile: 1,000 damage every 2.5 s, range 190 | Long-range missile bomber. **Prioritizes commanders**, then AA. Ignores shields. |
| **Horsefly** | 1,800 | 1,250 | 70 | 240 DPS, range 150, **ground + naval + air** | Heavy strafing gunship. Tough, and hits everything. |
| **Wyrm** | 3,300 | 3,000 | 30 | Bombs: 2,500 damage, splash radius 20 | Siege bomber. Slow and tough. Flattens bases. |
| **Angel** | 4,000 | 1,200 | 40 | Missile interceptor, range 160 | Support aircraft: **auto-repairs** nearby units and auto-reclaims wreckage. No ground attack. |
| **Advanced Fab Aircraft** | *(not captured)* | | | | T2 builder. |

---

## 6. Naval (Naval Factory)

**Naval Factory:** 600 metal, 6,000 HP, **build rate 20** (faster than the other T1 factories).
**Advanced Naval Factory:** *(not captured)*.

### T1 naval

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Piranha** | 150 | 150 | 18 | 40 DPS, range 105 | Cheap, fast gunboat. Water-hover. Raids shorelines. |
| **Narwhal** | 450 | 750 | 12 | Cannon (range 150) + AA (range 120) + torpedoes (range 150), ~217 DPS total | Frigate. All-rounder: hits ground, air, and sea. |
| **Orca** | 600 | 1,500 | 12 | 120 DPS, range 180 | Destroyer. Tough, and outranges T1 land units. |
| **Barracuda** | 500 | 550 | 14 | 150 DPS torpedoes, range 150 | **Submarine.** Underwater, so immune to normal cannons. Hunts ships. |
| **Fabrication Ship** | 200 | 150 | 12 | — | Naval builder. Build rate 14, range 45. |
| **Barnacle** | 550 | 500 | 14 | — | Support barge. Build rate 45, range 65. Auto-repairs ships, auto-reclaims, lays mines. Can't assist unit production. |

### T2 naval

| Unit | Cost | HP | Speed | Weapon | Role |
|---|---|---|---|---|---|
| **Stingray** | 3,200 | 3,000 | 11 | Tactical missiles (range 260, hits ground/sea/air/orbit) + AA + anti-orbital missiles. Listed at ~1,130 DPS total (looks high, verify). | Missile cruiser. Strong anti-air. Has radar. |
| **Leviathan** | 4,800 | 6,000 | 11 | 4 artillery guns, 480 DPS total, **range 400** | Battleship. Shells the coast from very far away. |
| **Kraken** | 1,800 | 2,100 | 12 | ~1,150 DPS total, range 150 (torpedoes + guns) | Advanced sub. **Invisible to radar.** Hits land, surface, and underwater. |
| **Kaiju** | 1,500 | 2,000 | 11 | 600 DPS total, ranges 180 / 110 | **Hover destroyer**: can drive onto land and lava. |
| **Typhoon** | 5,200 | 5,000 | 11 | Launches missile drones, range 250. Bursts of 20, then a 10 s recharge. Each drone costs 30 metal. | Drone carrier. Hits everything. |
| **Advanced Fabrication Ship** | *(not captured)* | | | | T2 naval builder. |

---

## 7. Orbital (Orbital Launcher → Orbital Factory)

**Orbital Launcher** (built on the ground by T1 fabs): 900 metal, 6,000 HP. Builds basic orbital units.
**Orbital Factory** (built **in orbit** by the Orbital Fabrication Bot): 4,200 metal, 9,000 HP. Builds basic + advanced orbital units.

Orbital units sit in a layer above air. **Most ground weapons can't hit them**, and most of
them can't hit the ground. Dedicated anti-orbital (Umbrella, Bluehawk, Catapult, Stingray)
is the counter.

| Unit | Tier | Cost | HP | Speed | Weapon / ability | Role |
|---|---|---|---|---|---|---|
| **Astraeus** | T1 | 200 | 150 | 50 | — | **Lander: carries one unit to another planet.** The basic way to expand. *Ours: the Orbital Transport (TP-2) and the one-way Orbital Lander.* |
| **Avenger** | T1 | 300 | 50 | 65 | 40 DPS, range 100, orbital only | Orbital fighter. Controls the orbital layer. |
| **Hermes** | T1 | 200 | 50 | 75 | — | Cheap **interplanetary scout probe.** Vision 200 (ground), 600 (orbital). |
| **ARKYD** | T1 | 800 | 600 | 15 | Radar 600, vision 300 | Radar satellite. Reveals a large area. |
| **Orbital Fabrication Bot** | T1 | 1,300 | 100 | 20 | Build rate 45, range 30 | Builds in orbit: Orbital Factory, Anchor, Jig, teleporters, metal extractors (on moons). |
| **Anchor** | T2 | 1,500 | 2,000 | stationary | Ground laser 100 DPS (range 80) + 2 anti-orbital beams (range 150) | Orbital defense platform. |
| **SXX-1304 Laser Platform** | T2 | 4,000 | 1,100 | 25 | Orbital laser: 1,000 damage every 4 s, range 40, hits ground/sea/air | Orbit-to-ground strike platform. |
| **Artemis** | T2 | 2,000 | 350 | 30 | Railgun: 300 damage every 5 s, **range 350**, orbital only, 1,000 E per shot | Long-range anti-orbital sniper. |
| **Omega** | T2 | 14,000 | 4,000 | 15 | ~630 DPS, hits orbital, ground, sea, and air | Orbital battleship. |
| **Solar Array** | T2 | 1,600 | 1,000 | stationary | **Produces 2,800 energy/s** | Orbital power plant. |
| **Jig** | T2 | 4,000 | 3,000 | stationary | **Produces 30 metal/s** | Mining platform. **Only works above gas giants.** |
| **Advanced Radar Satellite** | T2 | *(not captured)* | | | | Bigger radar. |
| **Kessler** | T0 | *(not captured)* | | | | Orbital mine. |

---

## 8. Structures

### Economy

| Structure | Tier | Cost | HP | Effect |
|---|---|---|---|---|
| **Metal Extractor** | T1 | 170 | 1,000 | **+7 metal/s.** Metal spots only. |
| **Energy Plant** | T1 | 400 | 1,000 | **+600 energy/s** |
| **Metal Storage** | T1 | 450 | 3,500 | **+20,000 metal capacity** (palobby economy table) |
| **Energy Storage** | T1 | 450 | 3,500 | **+300,000 energy capacity** (palobby economy table) |
| **Adv. Metal Extractor** | T2 | 1,800 | 3,000 | **+18 metal/s.** Metal spots only. |
| **Adv. Energy Plant** | T2 | 2,800 | 3,000 | **+6,000 energy/s** |

**Useful ratio:** one T1 fab bot building non-stop spends 7 metal/s, exactly one extractor's
output, and 525 E/s, close to one energy plant. PA's economy is tuned around that: each new
builder needs about one extractor + one plant to keep it fed.

### Factories

| Structure | Tier | Cost | HP | Build rate | Builds |
|---|---|---|---|---|---|
| Bot Factory | T1 | 600 | 6,000 | 15 | Dox, Boom, Grenadier, Stinger, Spark, Fab Bot, Stitch |
| Vehicle Factory | T1 | 600 | 6,000 | 15 | Skitter, Stryker, Ant, Spinner, Inferno, Drifter, Fab Vehicle |
| Air Factory | T1 | 600 | 6,000 | 15 | Firefly, Pelican, Hummingbird, Bumblebee, Fab Aircraft, Icarus |
| Naval Factory | T1 | 600 | 6,000 | **20** | Piranha, Narwhal, Orca, Barracuda, Fab Ship, Barnacle |
| Orbital Launcher | T1 | 900 | 6,000 | — | Astraeus, Avenger, Hermes, ARKYD, Orbital Fab Bot |
| Advanced Bot Factory | T2 | 4,800 | 30,000 | 45 | All T1 bots + Slammer, Bluehawk, Gil-E, Locusts, Adv. Fab Bot, Mend, Colonel |
| Adv. Vehicle / Air / Naval Factory | T2 | *(not captured)* | | | Their T1 lines + the T2 units listed above |
| Orbital Factory | T2 | 4,200 | 9,000 | — | (in orbit) T1 orbital + Artemis, Omega, SXX, Solar Array, Adv. Radar Sat |
| **Unit Cannon** | T2 | 5,600 | 18,000 | — | Builds basic land units and **fires batches of up to 16 to anywhere in the system** |

### Defense

| Structure | Tier | Cost | HP | Weapon | Notes |
|---|---|---|---|---|---|
| Single Laser Defense Tower | T1 | 225 | 400 | 120 DPS, range 100 | Cheap point defense |
| Laser Defense Tower | T1 | 350 | 1,500 | 150 DPS, range 110 | Standard T1 turret |
| Advanced Laser Defense Tower | T2 | 900 | 4,000 | 750 DPS, range 120 | |
| **Galata Turret** | T1 | 225 | 1,000 | 100 DPS, range 150, **air only** | Basic AA turret |
| Flak Cannon | T2 | 900 | 2,000 | 192 DPS, range 120, splash, air only | Heavy AA |
| Torpedo Launcher | T1 | 350 | 2,000 | 150 DPS, range 200, naval/underwater | Coastal defense |
| Advanced Torpedo Launcher | T2 | *(not captured)* | | | |
| **Pelter** | T1 | 900 | 1,000 | 300 splash damage every 5 s, **range 240**, 1,000 E per shot | T1 artillery turret |
| **Holkins** | T2 | 10,000 | 5,000 | 5,000 damage every 15 s, **range 600**, 37,500 E per shot | Long-range siege artillery |
| **Umbrella** | T1 | 900 | 900 | ~1,000 DPS, range 300, **orbital** (+ air) | Anti-orbital. Shoots down drop pods. |
| **Catapult** | T2 | 2,000 | 1,500 | 1,000-damage missile every 4 s (range 280) + anti-orbital missile | Tactical missile launcher |
| **Lob** | T1 | 1,200 | 1,000 | Builds Dox and **fires them** up to range 340 | Fun one: a catapult that throws infantry |
| **Nuclear Missile Launcher** | T2 | 14,400 | 1,500 | Each missile costs **30,000 metal** (~5.5 min to build). 33,000 damage, radius 150, **range covers the whole system** | Hits allies too |
| **Anti-Nuke Launcher** | T2 | 12,000 | 3,500 | Interceptor (5,000 metal each), range 300 | |
| Land Mine / Wall | T0/T1 | *(not captured)* | | | Mines are hidden. Walls block movement and shots. |

### Intel & transport

| Structure | Tier | Cost | HP | Effect |
|---|---|---|---|---|
| **Radar** | T1 | 200 | 500 | Radar radius 450 (vision 100). Uses 150 E/s. Shows enemy units as blips without full vision. |
| Advanced Radar | T2 | *(not captured)* | | Bigger radius |
| Radar Jamming Station | T2 | *(not captured)* | | Hides your units from enemy radar |
| **Teleporter** | T1 | 1,000 | 7,000 | Moves units instantly to another **linked** teleporter, even on another planet. Uses 1,000 E/s. *In the game since TP-1, for land units.* |

---

## 9. First roster for our game

Our `CLAUDE.md` scope is **commander + 4 factories, each building 1 fabricator + 2 combat
units**. Here's a set of 12 that covers PA's core rock-paper-scissors: raid, line, artillery,
anti-air, air superiority, bombing, naval.

**Naming rule (decided):** we use **our own display names**, not PA's. Each unit also gets
a generic internal def ID (like PA's own data files) that never changes. Display names are
data and can be renamed freely. The names below are **proposals**. Ihsan can change any of
them before or after R1 lands.

| Factory | Role | Def ID | Proposed name | Based on (PA) |
|---|---|---|---|---|
| — | Commander | `commander` | Commander | Commander |
| Bot | Fabricator | `fab_bot` | **Rigger** | Fabrication Bot |
| Bot | Fast raider | `assault_bot` | **Scrapper** | Dox |
| Bot | Light artillery | `artillery_bot` | **Lobber** | Grenadier |
| Vehicle | Fabricator | `fab_vehicle` | **Wrench** | Fabrication Vehicle |
| Vehicle | Line tank | `light_tank` | **Bulwark** | Ant |
| Vehicle | Mobile AA | `aa_vehicle` | **Skyhook** | Spinner |
| Air | Fabricator | `fab_air` | **Hoverwright** | Fabrication Aircraft |
| Air | Fighter | `fighter` | **Kite** | Hummingbird |
| Air | Bomber | `bomber` | **Anvil** | Bumblebee |
| Naval | Fabricator | `fab_ship` | **Shipwright** | Fabrication Ship |
| Naval | Destroyer | `destroyer` | **Cutlass** | Orca |
| Naval | Frigate (guns + AA + torpedoes) | `frigate` | **Sentinel** | Narwhal |

**Structures:** Metal Extractor (`metal_extractor`), Energy Plant (`energy_plant`), Laser
Tower (`laser_tower`, based on the Laser Defense Tower), AA Turret (`aa_turret`, based on the
Galata), plus the 4 factories. Generic names are fine for structures.

**Mechanics this roster needs:**
- `TargetLayers` on weapons (AA-only vs ground-only). This creates the counters.
- Splash damage (Lobber, Anvil).
- Arcing (ballistic) projectiles for artillery (Lobber). Direct fire for the rest.

**Good next additions, in rough order** (each needs our own name when picked):
1. **Boom, Stryker, Skitter, Firefly:** cheap units with distinct roles; scouting matters once fog of war (G7) lands.
2. **Inferno, Stinger, Piranha:** fill out each factory to 3 combat units.
3. **Pelter + Radar:** artillery defense and intel (Radar comes with R5).
4. **Orbital Launcher + Astraeus + Avenger:** the start of interplanetary play (stretch goal).
5. **T2 factories:** a big chunk of work. Treat it as its own phase.

---

## 10. Our implemented values (R2a)

What's actually in the game as of the R2a PR (2026-12-04). It follows the PA tables above 1:1
except where noted. Update this section when stats change, so it stays the record of
**our** balance. Sections 2–8 stay the record of **PA's**.

### Units and structures

| Unit / structure | Def ID | Cost | HP | DPS | Range | Speed | Build rate | Hits |
|---|---|---|---|---|---|---|---|---|
| Commander | `commander` | — | 12,500 | 160, 400 against aircraft, and the Uber Cannon | 100, 150 against aircraft | 8 | 30 (range 45) | main gun: land, naval; missiles: air; Uber Cannon: all three |
| Rigger (Fab Bot) | `fab_bot` | 150 | 50 | — | — | 16 | 7 | — |
| Wrench (Fab Vehicle) | `fab_vehicle` | 200 | 150 | — | — | 12 | 11 | — |
| Hoverwright (Fab Aircraft) | `fab_air` | 225 | 100 | — | — | 30 | 9 | — |
| Shipwright (Fab Ship) | `fab_ship` | 200 | 150 | — | — | 12 | 14 | — |
| Scrapper (Dox) | `assault_bot` | 45 | 40 | 18 | 75 | 20 | | Land, Naval |
| Lobber (Grenadier) | `artillery_bot` | 100 | 80 | 60, arcing, splash 15 (radius 2) | 140 | 12 | | Land, Naval |
| Skyhook (Spinner) | `aa_vehicle` | 150 | 160 | 60 | 130 | 10 | | **Air only** |
| Bulwark (Ant) | `light_tank` | 150 | 250 | 46 | 100 | 10 | | Land, Naval |
| Kite (Hummingbird) | `fighter` | 220 | 120 | 80 | 100 | 90 | | **Air only** |
| Anvil (Bumblebee) | `bomber` | 320 | 100 | 6 bombs of 75, splash 50 (radius 12), then 4.25 s | 50 | 75 | | Land, Naval |
| Sentinel (Narwhal) | `frigate` | 450 | 750 | 100 | 130 | 12 | | everything (one gun) |
| Cutlass (Orca) | `destroyer` | 600 | 1,500 | 120 | 180 | 12 | | Land, Naval |
| Laser Tower | `laser_tower` | 350 | 1,500 | 150 | 110 | — | | Land, Naval |
| AA Turret (Galata) · hotkey **G** | `aa_turret` | 225 | 1,000 | 100 | 150 | — | | **Air only** |
| Bot / Vehicle / Air Factory | | 600 | 6,000 | | | | 15 | |
| Naval Factory | | 600 | 6,000 | | | | 20 | |
| Metal Extractor | `metal_extractor` | 170 | 1,000 | +7 metal/s | | | | |
| Energy Plant | `energy_plant` | 400 | 1,000 | +600 E/s | | | | |
| Metal / Energy Storage | | 450 | 3,500 | +20,000 metal / +300,000 E capacity | | | | |

**Commander economy:** produces 20 metal/s + 2,000 E/s. Storage 1,500 metal / 45,000 energy.

**Orbital (pre-roster units, kept):** Orbital Launcher 900 / 6,000 HP, build rate 30 (PA, BAL-1) ·
orbital fighter 300 / 50 HP / 40 DPS / speed 65 · laser satellite 4,000 / 1,100 HP / 250 DPS /
speed 25 (since 2026-12-29: 1,000 every 4 s, range 40) · lander 200 / 150 HP / speed 50. Costs and HP follow PA (Avenger, SXX-1304, Astraeus).
Orbital weapon **ranges are ours**, because our orbit-to-ground geometry differs from PA's.

### Builder energy per metal
| Builder | EPM | Source |
|---|---|---|
| Commander | 58 | PA |
| Rigger | 75 | PA |
| Wrench | 64 | PA |
| Hoverwright | 89 | PA |
| Shipwright | **57.1** | PA, from palobby (800 E/s at build rate 14). E2 |
| Bot / Vehicle / Air Factory | **45** | PA, 675 E/s at build rate 15. E2 |
| Naval Factory | **40** | PA, 800 E/s at build rate 20. E2 |
| Orbital Launcher | 33.3 | PA's Orbital Factory ratio (2000 E/s at rate 60) |

**E2 (2026-12-04):** every unit and structure now costs **metal only** (`Cost.Energy` is 0).
Energy is drained by whoever builds it: `metal rate x builder EPM` per second, for the
commander, fabricators, factories and assisting fabricators alike (each at its own EPM). The
efficiency throttle (`min(1, supply/demand)` per resource) is unchanged. Sources:
https://palobby.com/units/unit/bot_factory, `/vehicle_factory`, `/air_factory`,
`/naval_factory`, `/fabrication_ship`.

### Our values where PA had no data
| Item | Our value | Note |
|---|---|---|
| Sight (vision) range | 1.3 x weapon range (commander 130, Kite 150 as in PA) | This is how far a unit engages (`SightRange`), never farther than it sees. Fog-of-war vision is PA's since R5 (below). |

**BAL-1 (2026-12-27): former guesses, now PA values** (Ihsan picked them; the rows left
`ASKS.md`):

| Item | Old | Now | Source |
|---|---|---|---|
| Metal Storage capacity | +1,000 | **+20,000 metal** | https://palobby.com/units/table/economy |
| Energy Storage capacity | +3,000 | **+300,000 energy** | same |
| Energy Plant built-in storage | 300 E | **0** (PA plants store nothing) | same |
| Orbital Launcher build rate | 20 | **30** | https://palobby.com/units/table/factories |
| Commander vision radius | 130 (1.3 x range) | **150** (x `VisionScale`) | section 2 |

**PA vision radii** (palobby): Scrapper/Dox 105; Grenadier, Ant, all four fabricators, AA bot,
factories and storages 100; Kite/Fighter 150; Anvil/Bomber 200; Sentinel/Frigate and
Cutlass/Destroyer 180; Laser Tower 130; Metal Extractor 75; commander 150 (section 2, applied in BAL-1).
Example: https://palobby.com/units/unit/fighter.

### Deliberate deviations from PA
| Unit | PA | Ours | Why |
|---|---|---|---|
| **Anvil** (Bumblebee) | 6 bombs in 0.8 s during a pass, range 10, 75 energy per bomb | The same 6 bombs and reload (R2b), dropped on passes over the target: range 50, bombs land up to 6 units off | It drops from 50 away, not from right above. |
| **Sentinel** (Narwhal) | 3 weapons: cannon (range 150) + AA (range 120) + torpedoes (range 150), ~217 DPS total | **One gun that hits everything**, 100 DPS, range 130 | Our units have one weapon slot. 100 DPS ≈ the cannon's share. |
| **Skyhook** | — | Replaces our old `vehicle_scout` | The vehicle factory builds exactly 3 units |

### Placeholder models
- **Skyhook:** scout wedge + twin-pod launcher.
- **AA Turret:** laser tower base + twin missile pods.

Proper V5 models for both are a follow-up.

### Splash, arcs and bursts (R2b, 2026-12-28)
From palobby: https://palobby.com/units/unit/bot_grenadier, https://palobby.com/units/unit/bomber.

| Unit | Shot | Splash | Speed | Timing |
|---|---|---|---|---|
| Lobber (Grenadier) | 60 | 15 within 2 (PA's area damage for its shells) | 80, arcing | 1 shell a second (PA: two barrels, 2 s each) |
| Anvil (Bumblebee) | 75 | 50 within 12, full within 1 | 80 (ours) | 6 bombs, 0.15 s apart (PA 0.13), then 4.25 s |

Ours, not PA's: splash falls off in a straight line between the two radii, runs to the edge of a unit, never
hurts friends, and does not add to the damage of the unit that was hit. A shell peaks at a quarter of the
distance it flies.

### Advanced (T2) land tier (2026-12-28)
PA's numbers from palobby.com unit pages (`https://palobby.com/units/unit/<id>`, read 2026-12-28).

| Ours | PA (page id) | Metal | HP | Speed | Weapon | Notes |
|---|---|---|---|---|---|---|
| Advanced Bot Factory | bot_factory_adv | 4800 | 30,000 | | | rate 45, 33.3 energy per metal, vision 110 |
| Advanced Vehicle Factory | vehicle_factory_adv | 4800 | 30,000 | | | rate 45, 33.3, vision 100 |
| Foreman | fabrication_bot_adv | 1800 | 150 | 16 | | rate 45, 40 energy per metal, range 45 |
| Gantry | fabrication_vehicle_adv | 2025 | 400 | 12 | | rate 60, 37.5 |
| Mauler | assault_bot_adv (Slammer) | 500 | 360 | 14 | 360 DPS, range 110 | no torpedoes: nothing is under water |
| Longshot | bot_sniper (Gil-E) | 800 | 150 | 12 | 600 every 5 s, range 200, air too | no missile defence; vision 200 |
| Warhammer | tank_laser_adv (Leveler) | 800 | 1300 | 10 | 500 DPS, range 120, splash 250 in 3 | PA's two shots at once come 0.5 s apart |
| Siegebreaker | tank_heavy_mortar (Sheller) | 1200 | 125 | 10 | 400 every 4 s, range 260, splash 300 in 15 | |
| Juggernaut | tank_heavy_armor (Vanguard) | 1500 | 5000 | 10 | 1000 a second, range 50, splash 1000 in 10 | |
| Advanced Extractor | metal_extractor_adv | 1800 | 3000 | | | +18 metal/s; goes on top of a basic one and replaces it |
| Advanced Energy Plant | energy_plant_adv | 2800 | 3000 | | | +6000 energy/s |
| Advanced Laser Tower | laser_defense_adv | 900 | 4000 | | 750 DPS, range 120 | |

Aircraft, ships and the last two turrets (same day, same source):

| Ours | PA (page id) | Metal | HP | Speed | Weapon | Notes |
|---|---|---|---|---|---|---|
| Advanced Air Factory | air_factory_adv | 4800 | 30,000 | | | rate 45, 33.3 energy per metal |
| Advanced Naval Factory | naval_factory_adv | 4800 | 30,000 | | | rate 60, 29.2 |
| Skywright | fabrication_aircraft_adv | 2200 | 100 | 35 | | rate 54, 41.7 |
| Dockmaster | fabrication_ship_adv | 2400 | 600 | 10 | | rate 80, 31.2 |
| Vulture | gunship (Kestrel) | 800 | 300 | 60 | 160 DPS, range 60 | our sight range, 100 |
| Falcon | fighter_adv (Phoenix) | 820 | 240 | 80 | 450 DPS, range 120 | flies between planets, as in PA |
| Stormcrow | bomber_heavy (Wyrm) | 3300 | 3000 | 30 | six bombs of 2500 a second apart, 750 energy each; it keeps the bombs it has left when its target gets away | flies passes like our other bomber; reload 4 s from the last bomb (PA: 3 s to refill) |
| Tempest | missile_ship (Stingray) | 3200 | 3000 | 11 | 1000 every 4 s, range 260, hits orbit too; missile speed 260 is a guess (PA's home in) | radar 350; second weapon: PA's anti-air rack, 200 four times a second, range 150 |
| Dreadnought | battleship (Leviathan) | 4800 | 6000 | 11 | 480 DPS, range 400, splash 200 in 7 | twelve shots in one burst instead of four turrets |
| Flak Cannon | air_defense_adv | 900 | 2000 | | 192 DPS, range 120, splash in 20 | four 40 damage bursts are one of 160 |
| Siege Cannon | artillery_long (Holkins) | 10,000 | 5000 | | 5000 every 15 s, range 600, 37,500 energy a shot | |

The rest of the basic roster (R7, same day, same source):

| Ours | PA (page id) | Metal | HP | Speed | Weapon | Vision | Notes |
|---|---|---|---|---|---|---|---|
| Arclight | bot_tesla (Spark) | 105 | 130 | 14 | 160 every 2 s, range 67.5, 60 within 10, 200 energy | 120 | |
| Needler | bot_aa (Stinger) | 110 | 55 | 18 | 2 x 30 every 2 s, range 75, air only | 100 | homing missiles |
| Firecracker | bot_bomb (Boom) | 45 | 20 | 40 | blows itself up at 4 (PA: 10): 600 within 15 | 50 (PA 25) | closer than PA's, because our big targets lose damage at 10; full damage within 10 and the distance it goes for enemies (50) are guesses; the 1 energy is left out |
| Ripper | attack_vehicle (Stryker) | 55 | 60 | 14 | 30 DPS, range 80, ground and air | 110 | |
| Kiln | tank_armor (Inferno) | 225 | 1000 | 10 | 400 DPS, range 20 | 100 | |
| Skimmer | land_scout (Skitter) | 75 | 10 | 25 | none | 200 | |
| Gnat | air_scout (Firefly) | 100 | 85 | 90 | none | 250 | |
| Minnow | sea_scout (Piranha) | 150 | 150 | 18 | 40 DPS, range 105 | 150 | PA's hovers over shallows too |
| Advanced Radar | radar_adv | 2400 | 1500 | | radar 900, 4000 energy a second | 300 | |

The titans (same day, same source):

| Ours | PA (page id) | Metal | HP | Speed | Turn | Weapon | Death blast |
|---|---|---|---|---|---|---|---|
| Colossus | titan_bot (Atlas) | 30,000 | 60,000 | 11 | 60°/s | stomp every 5 s: 8000 to all within 80, falling to nothing at 140 | 5000 within 60 |
| Behemoth | titan_vehicle (Ares) | 30,000 | 50,000 | 10 | 30°/s | four shells of 800 every 3.35 s, range 400, splash 15 | 5000 within 70 |
| Thunderhead | titan_air (Zeus) | 30,000 | 12,000 | 30 | 50°/s | 1500 every 1.8 s, range 100, 500 splash within 50, 10,000 energy a bolt | 5000 within 70 |

The advanced fabricator of the class builds its titan in place, as in PA. Where ours differ: the Colossus is a little
bigger and slower (11, not 13) and walks up to 90 before it stomps (PA's range is 135, where the stomp does next to nothing), the Behemoth's three small turrets are left
out (one weapon a unit), and the Thunderhead's bolt flies at 240 instead of striking at once, so that it can be seen.
Helios (orbital) and the Colonel are not in.

### Who is told of a launcher (2026-12-30)

In Titans nobody is told of an Orbital Launcher or an Orbital Factory: their files have no `observable` entry, as the Ragnarok has (`"always_visible": true`,
palobby.com/units/json/orbital_launcher, orbital_factory and titan_structure). What every player there is told of, with the place, is a Halley and a Catalyst
(the guide "User Interface and Controls", steamcommunity.com/sharedfiles/filedetails/?id=970590327). Ours does that for whatever makes satellites, because
Ihsan wants it: an early Laser Satellite beat a computer opponent in half of the matches.

### The Worldbreaker, our Ragnarok (2026-12-30)

| Ours | PA (page id) | Metal | HP | Radius | Built by | What it does |
|---|---|---|---|---|---|---|
| Worldbreaker | titan_structure (Ragnarok) | 60,000 | 15,000 | 25 | every advanced fabricator, the Adjutant | charges for 2:56 once finished, drops its bomb, and 5 seconds later the planet is gone |

In Titans a Ragnarok drills in, and the planet is destroyed with all that is on it. It appears to everybody as soon as it is
begun. Ours works the same way. What nobody has written down, or what we do differently:

- **Everything on the planet, above it and in its orbit is gone**, for every side alike, wrecks and metal too. Whoever has
  the commander there is out, both sides at once if both have; with one planet that is a draw.
- **Units in flight** turn to the planet it circled, or to the closest one that is left.
- **Its moons stay** and go on around the place where it was. Rubble is left there for the rest of the match.
- **It is stopped** by destroying the building at any time until the bomb falls. Its owner can delete it as well.

### The Planet Engine, our Halley (2027-01-01)

| Ours | PA (page id) | Metal | HP | Radius | Built by | What it does |
|---|---|---|---|---|---|---|
| Planet Engine | delta_v_engine (Halley) | 40,000 | 20,000 | 25 | every advanced fabricator, on bodies that engines can move | with as many as the body takes, pushes it into another one: both are gone |

From players' guides and posts of Titans' makers (forums.planetaryannihilation.com, steamcommunity.com/app/386070), since we can't run it:

- **Every body says how many it takes**, 1 to 25, or that nothing moves it. Here an asteroid takes 3 and a moon 5 to 7 by its size (Ihsan). Everybody sees each from its first stone.
- **The order** is given in the view of the system: the body, the place on it, and off it goes. Allies' engines count together.
- **How long it takes:** 8.7 and about 25 seconds in two launches that were measured in Titans (github.com/Quitch/ai-chat, issue 30), under a
  minute everywhere by a player's word (2014). Ours: 12 to 55. It turns its engines behind it first, which Titans' doesn't.
- **Both bodies end**, whatever their sizes, with all that is on them, above them and around them.
- **On its way** nobody new can be sent there, but what is on its way arrives and who is there can leave.
- **It is stopped** by destroying so many engines that too few are left, or by its owner. Then it goes around the sun where it is.
- **What gets in its way is hit instead**, and moons of a body that is gone go around the sun. Those can run into others, too.
- **Asteroids** come out of a belt one after the other, and everybody is told.
- **Planets that meet on their own:** in Titans a system can be made so that orbits cross. Here two planets may share a path
  in opposite directions. Everybody sees the time that is left. Whoever dies in the same tick has tied.

Whether PA's advanced extractor replaces the basic one is unclear (old builds let both stand on one spot,
https://forums.planetaryannihilation.com/goto/post?id=798127); replacing it is our choice. As in PA, the basic
fabricators build only their own class's advanced factory, and an advanced factory also makes the basic units.

### Weight: turning, speeding up and braking (2026-12-29)

Ihsan: "Tanks can turn on a dime fire then turn again, make it more realistic." Every unit used to turn a full circle a
second and to have its full speed, and to stand still, at once.

- **Turning** is PA's rate from palobby where it lists one, but at most half a turn a second for what drives. What drives or
  swims also takes a moment to start and to stop turning (`Def.TurnAccel`, ours: PA has no such number).
- **Speeding up and braking** (`Def.Accel`, `Def.Brake`) are ours and slower than PA's, whose tanks have their speed after a
  tenth of a second, which looks like at once.
- **Legs** turn as before (PA: 720°/s for most bots, ours 360°/s), have their speed after a quarter of a second and stop at once.
- A parked tank turns its turret and leaves its hull as it stands. Ships still turn as well, for the guns that can't fire past the bridge.
- What drives or swims goes where its hull points: only units on legs, and aircraft as before, move one way and face another.

| Unit | Turn, before → now (PA) | Seconds to full speed | Seconds to stop |
|---|---|---|---|
| Bots | 360°/s (720; Marksman, builders 360) | 0.25 | at once |
| Commander | 360 → 180 (180) | 0.5 | at once |
| Adjutant | 180 (180) | 0.4 | at once |
| Bulwark, Shroud | 360 → 120 (Ant 120; Shroud a guess) | 0.8 | 0.4 |
| Skyhook, Kiln, Wrench | 360 → 180 (180, 180, 360) | 0.8 | 0.4 |
| Gantry, Juggernaut | 360 → 180 (360, 180) | 1 | 0.5 |
| Ripper, Skimmer | 360 → 180 (180, 360) | 0.6 | 0.35 |
| Warhammer, Siegebreaker | 360 → 60 (60) | 1 | 0.5 |
| Thresher | 360 → 60 (60) | 0.8 | 0.4 |
| Reckoner, Warden | 360 and 180 → 60 (60; Warden a guess) | 1.25 | 0.6 |
| Colossus | 60 (60) | 1.2 | 0.8 |
| Behemoth | 30 (30) | 2 | 1 |
| Skiff, Corsair | 360 → 90 and 45 (90, 45) | 1 and 2 | 0.8 and 1.6 |
| Minnow | 360 → 180 (180) | 1.2 | 1 |
| Shipwright, Dockmaster | 360 → 120 and 90 (120, 90) | 2 and 2.5 | 1.5 and 2 |
| Sentinel, Cutlass | 360 → 60 and 45 (60, 45) | 2 and 2.5 | 1.5 and 2 |
| Tempest, Dreadnought, Aerie | 360, 360 and 180 → 45 (45, 45; Aerie a guess) | 3 to 3.5 | 2.5 to 3 |
| Moray, Abyss | 360 and 180 → 60 (60) | 2 and 3 | 2 and 2.5 |
| Bosun | 360 → 90 (a guess) | 2 | 1.6 |

Aircraft and satellites are as before.

### Radar, artillery and vision (R5, 2026-12-28)
| Structure | Def ID | Cost | HP | What it does |
|---|---|---|---|---|
| Radar | `radar` | 200 | 500 | radar radius 450, uses 150 energy/s, off below 90% energy supply |
| Artillery Turret (Pelter) | `artillery_turret` | 900 | 1,000 | 300 damage every 5 s, range 240, splash 300 within 12 (full within 2), shell speed 150, 1,000 energy a shell |

Only fabricators build them, as in PA. Sources: https://palobby.com/units/unit/radar,
https://palobby.com/units/unit/artillery_short.

**Vision radii are PA's now** (the list above, times `VisionScale` 1.67). The AA Turret and the orbital units have
no PA number here and keep 1.3 x their weapon range. How far idle units go to meet an enemy is unchanged.

### Wreckage and reclaim (R6, 2026-12-28)
| What | Value | Source |
|---|---|---|
| Metal in a wreck | half the cost, less the killing blow's overkill | PA patch notes, June 2025: https://steamdb.info/patchnotes/18998565; overkill: https://forums.planetaryannihilation.com/posts/1113484 |
| Reclaim speed | 1 metal/s per point of build rate | inferred from https://forums.planetaryannihilation.com/posts/1130563/ |
| Reclaim energy | what building that much would cost | that it costs energy: https://forums.planetaryannihilation.com/goto/post?id=1067788; how much is a guess (ASKS) |
| Decay | none (Ihsan: wreckage stays) | |

### Uber Cannon, energy per shot, death explosion (R3 and R4, 2026-12-28)
From palobby: https://palobby.com/units/unit/imperial_delta, https://palobby.com/units/json/uber_cannon.

| What | Value |
|---|---|
| Uber Cannon | 700 damage, splash 700 within 20 (full within 5), 4 s reload, range 100, shell speed 100, 10,000 energy a shot |
| How it fires | only on command, as in PA (`manual_fire` true, `auto_attack` false) |
| Anvil | 75 energy a bomb |
| Commander's death | a shockwave of 3,000 damage, to 130 (PA: at once, full within 30); hurts both sides |

**Main gun:** 80 damage every 0.5 s (160 DPS), as on palobby.

**Anti-air missiles:** 200 damage every 0.5 s (400 DPS), range 150, splash 10 within 1.5, aircraft only. They are the
commander's second weapon (`Def.Second`, `sim/second.go`): it fires by itself, in every direction, whatever the
commander is doing. They home in at 150, as PA's do (next section).

### What is made against aircraft (2026-12-31, `sim/homing.go`)
From palobby's unit pages. In PA none of it relies on aiming ahead: missiles turn after their target ("Seeking"), and flak
hurts everybody near a burst. Ours flew straight until now and missed whatever turned.

| Ours | PA (page id) | Speed | Turn, degrees a second | Notes |
|---|---|---|---|---|
| AA Turret | air_defense | 200 | 720 | PA: 25 four times a second, ours 50 twice |
| Skyhook | aa_missile_vehicle | 200 | 720 | |
| Needler | bot_aa | 120 | 3600 | |
| Commander | base_commander | 150 | 360 | |
| Sentinel | frigate | 220 (PA 200) | 720 | PA's has a rack for it; ours is the one gun, which chases aircraft only |
| Tempest | missile_ship | 250 (PA 25 to 250) | 360 | PA's rack: 200 four times a second, range 150; `Def.Second` |
| Flak Cannon | air_defense_adv | 400 | 3600 | stands for PA's beam, which hits at once; splash 160 within 5, to 20 |
| Thresher | tank_flak | 250 (PA 100) | none (PA 30) | bursts beside its target: 10 within 40, to 80 |
| Kite, Falcon | fighter, fighter_adv | at once | | PA's are homing missiles (150; 360 and 270), which can't miss at that range either |

A missile lasts 3 s, and half a second once its target is gone.

**Death explosions hurt their own side too** (commander and titans). PA's stopped doing that in 2025
(https://steamdb.info/patchnotes/18998565); Ihsan wants ours to (2026-12-28).

### Verified by tests (`sim/roster_test.go`, at PA values)
- Each factory builds exactly its 3 units. Every section-9 structure is on the build menu.
- AA can't hit ground: Skyhook and AA Turret ignore an adjacent Scrapper.
- **Skyhooks shred Kites:** 3 Skyhooks (450 metal) vs 2 Kites (440). The Kites die and no Skyhook takes damage.
- **Bulwarks beat equal-cost Scrappers:** 3 Bulwarks vs 10 Scrappers (450 metal each).
- **Scrappers outrun Bulwarks** (speed 20 vs 10).
- **Lobbers outrange Laser Towers**: three take one down unscratched. **Kites beat Anvils** of equal cost.
- **Anvils devastate clumps**: two sticks of bombs from one Anvil kill 13 of 16 packed Scrappers, 2 of 16 spread
  out (`sim/splash_test.go`).
- EPM drain follows each builder's ratio. Units cost metal only; a factory and an assisting fabricator each drain at their own EPM (E2).

**Pacing note for playtesting:** at PA values the commander walks at speed 8, an extractor
(170 metal) takes ~6 s from the commander, and a bot factory makes a Scrapper every 3 s.
Flag it if the commander feels too slow.


### Two more defences (R9)

Read on palobby.com, 2026-12-28.

| Ours | ID | PA | Metal | HP | Weapon | Changed |
|---|---|---|---|---|---|---|
| Skylance | `anti_orbital_turret` | Umbrella | 900 | 900 | 100 damage every 0.5 s, range 300, and 400 every 0.5 s, range 180; orbit only | PA's second gun also hits what a unit cannon throws, and its missiles home in; sees 300 around it, where PA's sees 100 on the ground and 500 in orbit |
| Ballista | `missile_tower` | Catapult | 2,000 | 1,500 | 1,000 damage every 4 s, range 280, land, sea and orbit | PA's missile homes at 120, ours flies straight at 260 like the Tempest's; second launcher left out |

The Skylance is basic: the commander and every fabricator build it. The Ballista is advanced. Both are click only: no letters left.

### Orbit (TT-4)

Read on palobby.com, 2026-12-29.

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Orbital Probe | `orbital_probe` | Hermes | 200 | 50 | 75 | sees 200 around it | |
| Radar Satellite | `orbital_radar` | ARKYD | 800 | 600 | 15 | radar 600 on the ground and in orbit, 700 energy a second, sees 300 | what it finds in orbit is a blip; PA shows the unit |
| Advanced Radar Satellite | `orbital_radar_adv` | Advanced Radar Satellite | 4,800 | 5,000 | 10 | radar 1,000, 9,000 energy a second, sees 600 | the same; PA's sees 1,200 in orbit |
| Solar Array | `solar_array` | Solar Array | 1,600 | 1,000 | 10 | 2,800 energy a second | |
| Orbital Fabricator | `fab_orbital` | Orbital Fabrication Bot | 1,300 | 100 | 20 | builds at 45 within 30: Orbital Factory, Orbital Defense Platform, and Gas Rig, and extractors and teleporters on the ground below | no mines or titans |
| Orbital Factory | `orbital_factory` | Orbital Factory | 4,200 | 9,000 | | builds satellites at 60 metal a second | |
| Orbital Defense Platform | `orbital_platform` | Anchor | 1,500 | 2,000 | | 260 a second at orbit, range 150; 150 a second at what is below, range 80 | |
| Railgun Satellite | `orbital_railgun` | Artemis | 2,000 | 350 | 30 | 300 damage every 5 s at orbit, range 350, 1,000 energy a shot | |
| Orbital Battleship | `orbital_battleship` | Omega | 14,000 | 4,000 | 15 | 480 a second at everything, range 130; 300 with splash every 2 s at the ground, range 120 | |

| Gas Rig | `gas_rig` | Jig | 4,000 | 3,000 | | 30 metal and 3,750 energy a second, over gas giants only; blows up for 4,000 within 50, falling to 0 at 250, in orbit | the ground below is left alone |

Their vision is PA's number: the table divides `VisionScale` out. The launcher keeps the Laser Satellite, which PA leaves to
the orbital factory. That satellite has all of the SXX-1304's numbers since 2026-12-29: 1,000 damage every 4 s with splash to 20,
range 40, 12,000 energy a shot, vision 100 (https://palobby.com/units/unit/orbital_laser). Before, it shot from 200 away and for
free, and took a missile silo from beyond the first seconds of a Skylance. The silo is PA's: 14,400 metal, 1,500 HP, two shots. All satellites fly to other planets, as in PA, at the landers' speed of 150.

### Bots that heal (TT-5)

Read on palobby.com, 2026-12-29.

| Ours | ID | PA | Metal | HP | Speed | Builds and heals at | Changed |
|---|---|---|---|---|---|---|---|
| Welder | `fab_bot_combat` | Stitch | 250 | 50 | 12 | 30 metal a second within 60, 13.3 energy per metal; builds teleporters | no mines |
| Overhauler | `fab_bot_combat_adv` | Mend | 1,000 | 350 | 12 | 60 within 75; builds Laser Tower, AA Turret, Skylance, Flak Cannon, radar, teleporter, Aegis Battery | no walls, mines or torpedoes; PA's reclaims by itself too |

Both heal whatever is damaged within reach by themselves, standing or walking (`Def.Tends`).

### More on the ground (TT-6)

Read on palobby.com, 2026-12-29 (Sentry Gun: 2026-12-14).

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Rampart | `wall` | Wall | 50 | 2,000 | | in the way; shot at last | |
| Sentry Gun | `laser_tower_light` | Single Laser Defense Tower | 225 | 400 | | 120 a second, range 100 | |
| Shroud Tower | `radar_jammer` | Radar Jamming Station | 2,000 | 5,000 | | hides what is within 200 from enemy radar, 2,000 energy a second | |
| Shroud | `tank_jammer` | Nyx | 500 | 1,000 | 10 | the same within 75, 700 energy a second; radar 260 | |
| Thresher | `tank_flak` | Storm | 750 | 400 | 10 | 60 a second at aircraft, range 100; splash 10, full within 40, to 80 | shells fly at 250 instead of 100 and burst beside their target |
| Reckoner | `tank_nuke` | Manhattan | 8,000 | 15,000 | 10 | goes off within 40 of an enemy, or when destroyed: a shockwave of 33,000 to 150, friends too; radar 150 | not amphibious |
| Drone Burner | `bot_burner` | not in PA | 9,000 | 1,000 | 12 | goes off on order, at its target, or when destroyed: a shockwave of 40,000 to 150, three times as fast as any other, then a small sun as big as that for 10 s, which does 1,000 every half second to whoever is in it, friends and aircraft too; enemy radar finds it at 20% of its range | Ihsan's own unit, 2027-01-01, see below |
| Adjutant | `support_commander` | Colonel | 6,000 | 8,000 | 12 | 400 a second with splash at land, sea and air, range 100; builds at 80 within 45 | not amphibious; no orbital or titan jobs |

The **Drone Burner** is two bots with one bomb, asked for by Ihsan: like the Manhattan, "but faster, more damage, less health",
"slightly more expensive". His numbers: health ("merge it with 1000 hp"), speed ("Speed 12"), how fast it blows up ("make it's explosion grow thrice as fast") and the radar
("20%, very stealthy"; sight finds it as usual) and the radiation ("500 damage every half second for 10 seconds", then "like a mini blue sun [...] in a sphere" and "up the damage double"). Claude's, next to the Manhattan's 8,000 metal and
33,000 to 150: 9,000 metal and 40,000 to 150. On an attack-move it goes off once what it would take is worth its price
and its own side's losses, or a commander is there. Idle or only moving, it never goes off by itself.

### More in the air, a repair barge and a missile bot (TT-7)

Read on palobby.com, 2026-12-29 (Bluehawk: 2026-12-14).

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Stork | `air_transport` | Pelican | 140 | 120 | 70 | carries one land unit | radius 10 at most, so no titans |
| Sunwing | `solar_drone` | Icarus | 150 | 50 | 50 | 175 energy a second; two hits of 20 every 3 s at aircraft, range 105, 450 energy each | vision 72, not 50 |
| Shrike | `strafer` | Horsefly | 1,800 | 1,250 | 70 | 240 a second at land, sea and air, range 150 | 36 every 0.15 s |
| Harrier | `bomber_missile` | Hornet | 3,200 | 600 | 30 | 1,000 every 2.5 s, range 190 | |
| Guardian | `support_platform` | Angel | 4,000 | 1,200 | 40 | heals at 120 metal a second within 120, 3.3 energy per metal | doesn't shoot down anti-air missiles |
| Bosun | `fab_barge` | Barnacle | 550 | 500 | 14 | heals at 45 within 65; builds Teleporters | stays on the water |
| Trebuchet | `bot_missile` | Bluehawk | 700 | 800 | 12 | 710 every 2 s, range 200 | vision 120, not 100 |

### The carrier (TT-13)

Read on palobby.com, 2026-12-29.

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Aerie | `drone_carrier` | Typhoon | 5,200 | 5,000 | 11 | a drone every 0.5 s, twenty in a row, then 10 s to load; range 250; 30 metal each | |
| Gadfly | `drone` | its drone, Squall | 30 | 40 | 40 | missiles of 50 every 1.25 s at everything but orbit, torpedoes of 75 every 1.25 s, range 100 | lasts 30 s (no source says how long in PA); sees 60 instead of 50 |

### Submarines and torpedoes (TT-12)

Read on palobby.com, 2026-12-29. A submarine can only be hit by torpedoes, nukes and the explosions of commanders and
titans. Enemies see it only within the sonar of a ship, a torpedo launcher or another submarine; no radar and no aircraft
finds it. Torpedoes run along the water at ships and submarines, and stop at the shore.

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Moray | `attack_sub` | Barracuda | 500 | 550 | 14 | torpedoes: 250 every 1.65 s, range 150 | PA: every 1.67 s |
| Abyss | `nuclear_sub` | Kraken | 1,800 | 2,100 | 12 | missiles: 200 five times a second at land and ships, range 150; torpedoes as the Moray | missiles land within 24 of their aim and splash 3 (PA: spread by 30 on average) |
| Torpedo Launcher | `torpedo_launcher` | the same | 350 | 2,000 | | 250 every 1.65 s, range 200, radar and sonar 200 | sees 120 (PA: 100); stands on water only |
| Advanced Torpedo Launcher | `torpedo_launcher_adv` | the same | 1,000 | 4,000 | | 250 twice a second, range 210, radar and sonar 210 | stands on water only |

Two older units got the torpedoes they have in PA: the Sentinel (Narwhal) 200 every 2.5 s, range 150, and the Mauler
(Slammer) 250 every 1.35 s, range 85 instead of 160, as far as it sees here. PA's torpedoes follow their target; ours are aimed ahead of it.

### What hovers (TT-11)

Read on palobby.com, 2026-12-29. They cross land, water and lava, never cliffs. Over water they count as ships for
whoever shoots at them.

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Skiff | `tank_hover` | Drifter | 210 | 250 | 14 | 125 every 2.5 s, range 110 | |
| Corsair | `hover_ship` | Kaiju | 1,500 | 2,000 | 11 | 400 a second in shells of 200 (splash 200 within 5), range 180, and 200 a second within 110 | four shells and four light guns as one weapon each |
| Warden | `tank_anti_nuke` | Ward | 8,000 | 3,000 | 10 | shoots down one enemy nuke within 300, then makes the next missile: 7,500 metal in 100 s; radar 310 | it starts without one |
| Hive | `bot_nanoswarm` | Locusts | 500 | 160 | 30 | 200 a second within 30 | plain damage instead of reclaiming its victim; sees 60 instead of 45 |

### The orbital titan (TT-10)

Read on palobby.com, 2026-12-29 (weapon figures: 2026-12-14).

| Ours | ID | PA | Metal | HP | Speed | What it does | Changed |
|---|---|---|---|---|---|---|---|
| Corona | `titan_orbital` | Helios | 30,000 | 13,000 | 25 | two beams, 165 a second together at everything from the ground to orbit, range 140; linked with a teleporter, what walks in there comes out on the ground below; 1,000 energy a second while linked; blast 1,000 within 75 | one beam of 55 every 0.35 s; opens only over land; built as a frame in orbit |

### Mines and thrown units (TT-9)

Read on palobby.com, 2026-12-29.

| Ours | ID | PA | Metal | HP | What it does | Changed |
|---|---|---|---|---|---|---|
| Mine | `land_mine` | Mine | 20 | 5 | 1,000 within 15 when an enemy comes within 5; seen only by Skimmers (200), Welders and Overhaulers (100), Bosuns (150) | full damage within 8, sees 6 instead of 2; on land only |
| Slinger | `unit_lobber` | Lob | 1,200 | 1,000 | nine Scrappers, one every 0.2 s, then 33 s to reload; range 340; 50 metal each | lands within 12 of its aim |
| Unit Cannon | `unit_cannon` | Unit Cannon | 5,600 | 18,000 | makes bots at 45 metal a second, holds 16, turns its barrel to its rally point on any planet or moon (30° a second, up 15° a second) and throws three a second there | bots only; PA charges 1 metal a throw |

### Missiles (R8)

Read on palobby.com, 2026-12-28.

| Ours | ID | PA | Metal | HP | What it does | Changed |
|---|---|---|---|---|---|---|
| Doomsday Silo | `nuke_launcher` | Nuclear Missile Launcher | 14,400 | 1,500 | Builds either missile at 90 metal a second, holds one, and launches it | PA has one missile for every planet |
| ICBM | `nuke_missile` | its missile | 30,000 | | Anywhere on the silo's own planet, and only there. A shockwave of 33,000 damage to 165, friends too; flies at 75 | PA's does it at once, full to 125 and down to 0 at 150, and leaves burning ground. Ihsan wants ours 10% bigger (2026-12-29) |
| IPBM | `nuke_missile_ip` | its missile | 30,000 | | Anywhere on every other planet and moon, and only there. The same blast. Rises at 75 to orbit, at least 150 up, crosses space at 150 like landers, comes straight down at 75 | ours: Ihsan split PA's missile in two |
| Aegis Battery | `anti_nuke_launcher` | Anti-Nuke Launcher | 12,000 | 3,500 | Holds 3 interceptors, built at 60 metal a second; shoots down every enemy missile that comes within 300; radar 310 | |
| Interceptor | `interceptor` | its interceptor | 5,000 | | One takes out one missile; flies at 1,500 | |

A launcher is a factory whose product stays inside (`Def.Ammo`, `Def.Magazine`). The missile is a shot of its special weapon, so it
is ordered like the Uber Cannon: key D or the Launch button, then a click. Everybody sees a missile in flight and gets a warning,
for an IPBM a second one when it comes down. The silo's panel builds ICBMs (N) and IPBMs (M) and says which one is ready; so does the
button. Batteries stop an IPBM over the planet it leaves and over the one it comes to, not in space. With one planet there are no IPBMs.

---

## 11. Decisions

| Topic | Decision |
|---|---|
| Unit names | **Our own display names** + generic internal def IDs (R1) |
| Hover / amphibious / submarine movement | **Later.** Too ambitious for now. Kept in the backlog, no task yet. |
| Energy-per-shot weapons | **Yes, as a task** (R4) |
| Wreckage + reclaim | **Yes, low priority** (R6) |
| Radar separate from vision | **Yes** (R5, after fog of war G7) |
| Commander weapons | Main gun + Uber Cannon (R3), and since 2026-12-28 PA's **anti-air missiles** |
| Nuclear missiles | Two kinds from one silo, for diversity (Ihsan, 2026-12-28): the **ICBM** stays on its planet, the **IPBM** only goes to others. PA has one that does both |
| Titans (T3) | In since 2026-12-28 (three of six): see "The titans" in section 10. |
| **Balance source** (2026-12-04) | **PA values 1:1** for econ, HP, DPS, ranges, speeds. All scaling factors dropped. |
| Commander main gun (2026-12-28) | PA's value: **160 DPS, range 100** (was 80 since 2026-12-04, PA's damage per shot) |
| Commander's build menu (2026-12-28) | PA's **teleporter** is on it, click only |
| Death explosions (2026-12-28) | They **hurt their own side too**, on purpose unlike PA |
| Radiation (2027-01-01) | The Drone Burner's blast leaves a sphere of light that hurts everybody in it, friends, buildings and aircraft too, by the same amount up to its edge; what flies over it is safe |
| Big explosions (2026-12-29) | Nukes, dying commanders, titans, Reckoners and gas rigs send out a **shockwave** that does the damage as it passes: nearly all of it to 85% of the way, then steeply down to nothing. PA's hurt everybody at once |
| Nukes (2026-12-29) | Both missiles reach **10% farther** than PA's: 165 |
| Landing phase (2026-12-28, 2026-12-31) | Everybody sees their own zones and, as in PA, **their allies'** with where they land. Enemies' zones stay unknown: rivals have to be found |
| Build-time formula (R2a) | `metal ÷ build rate` (PA semantics). Energy flows at the item's E/M ratio. |
| Vehicle factory lineup (R2a) | Skyhook replaces the old Scout |
| AA Turret hotkey (R2a) | **G** |
| Anvil / Sentinel (R2a) | Sustained-damage bomber; single all-target gun (see section 10) |

### Open questions
- **Q1. Unit energy costs: RESOLVED (E2, 2026-12-04).** Ihsan: energy works like PA builders.
  Units and structures cost metal only; factories got `EnergyPerMetal` and drain
  `metal rate x EPM`; assisting fabricators drain at their own EPM. All `Cost.Energy` are 0.
- **Q2. Missing PA data: RESOLVED (E2).** Found: factory EPMs, Fabrication Ship EPM (57.1),
  per-unit vision radii (see section 10). Storage capacities were guesses until BAL-1, now PA's
  (+20,000 metal, +300,000 energy). Vision radii are PA's since R5.

---

## 12. Tasks

IDs continue the FEEDBACK.md style. Reference them in issues, branches, and PRs
(e.g. `R2: first roster`). Stats come from the tables above. Treat them as starting ratios
and tune by playtesting. 🔒 = touches `internal/protocol`, human review.

### R1 — Unit naming: display names + stable def IDs
**Priority:** high (do before or together with R2, so new units arrive named correctly).
- Every unit and structure def has a stable internal `ID` (snake_case, from the table in
  section 9) and a separate `DisplayName`.
- All UI (selection panel, build menu, tooltips) shows `DisplayName`. Logic, saves, and
  tests use `ID` only.
- Rename existing defs to match the table. Remove any PA names from player-facing text.

**Done when:** grepping the UI code for PA unit names (Dox, Ant, Bumblebee...) finds nothing,
and changing a `DisplayName` in the defs table updates every place it shows in game.

### R2 — First roster: 12 units + 4 structures 🔒
**Status: ✅ done.** R2a (2026-12-04): all 12 units + AA Turret, `TargetLayers`, EPM, PA
build-time semantics, PA stats 1:1. R2b (2026-12-28): splash damage, ballistic arcs, and the
three counter tests that need them. Details in section 10.

**Priority:** high. **Depends on:** R1.
- Add or replace the defs to match section 9, using the PA stats from sections 3–8 as
  starting values (cost, HP, speed, weapon DPS/range, build rate, energy per metal).
- Weapons get `TargetLayers` (bitmask: Land, Naval, Air, Orbital). AA weapons hit only Air.
  Ground weapons can't hit Air unless their PA source could.
- Add splash damage (radius + falloff) and ballistic (arcing) projectiles. The Lobber uses arcs.
- Builders get `EnergyPerMetal` (fab bot ~75, fab vehicle ~64, fab aircraft ~89, commander ~58).

**Done when:** sim tests show the counters working: Skyhooks shred Kites, Kites beat Anvils,
Anvils devastate clumped ground units, Lobbers outrange Laser Towers, Bulwarks beat equal-cost
Scrappers in a straight fight, and Scrappers outrun Bulwarks. Each factory builds exactly its
3 units. V5 models exist for all of them (coordinate with the art lane).

### R3 — Commander loadout: main gun + Uber Cannon
**Done** (2026-12-28), with R4. Numbers in section 10. *Changed later that day, on Ihsan's word:
the main gun does 160 a second as in PA, and the commander has a third weapon, automatic
anti-air missiles. The list below is what was asked for at first.*

**Priority:** high. **Depends on:** R4 (the Uber Cannon costs energy per shot).
- The commander has exactly two weapons: **main gun** (~80 DPS, range 100, ground/naval) and
  **Uber Cannon** (700 damage per shot, 4 s reload, range 100, **10,000 energy per shot**).
- The Uber Cannon only fires if the team has enough stored energy. Otherwise it waits.
- No anti-air and no torpedoes for now (planned later).
- Note: after R2a, the commander's gun still hits **everything** (air included). R3 limits it
  to ground/naval.

**Done when:** a test shows the Uber Cannon draining 10,000 energy per shot and refusing to
fire when storage is too low, while the main gun keeps firing.

### R4 — Energy-per-shot weapons
**Done** (2026-12-28).

**Priority:** normal.
- Weapon defs get an optional `EnergyPerShot`. When the weapon fires, that amount comes out of
  the team's **stored** energy. If storage doesn't have enough, the weapon doesn't fire.
- It follows the flow-economy rules (doesn't break efficiency throttling for builders). This
  is an instant draw from storage, not a continuous demand.
- The UI shows it: the weapon tooltip lists the energy cost, and the U3 resource tooltip
  includes energy spent on weapons.

**Done when:** sim tests cover firing with enough energy, not firing without it, and several
weapons competing for the same storage in a deterministic order.

### R5 — Radar (separate from vision) 🔒
**Done** (2026-12-28), without jamming.

**Priority:** normal. **Depends on:** G7 (fog of war).
- New def field `RadarRadius` (structures and some units). Inside a team's radar coverage,
  enemy units and structures that aren't in *vision* appear as **radar blips**: position only,
  a generic marker, no type, no health, no model.
- Add a **Radar** structure (T1: ~200 metal, radar radius ~450, uses ~150 E/s; it turns off
  when energy runs out).
- Blips are computed in the sim per team (deterministic) and sent in the filtered Snapshot,
  the same way as G7's visibility.
- Leave room for later: radar jamming (hides units from enemy radar) and radar-invisible units.

**Done when:** an enemy unit inside your radar but outside your vision shows as a blip with
no type. Moving into vision shows the real unit. Destroying the Radar or running out of energy
removes your radar coverage.

### R6 — Wreckage + reclaim
**Done** (2026-12-28). Wreckage stays until reclaimed.

**Priority:** low (ambitious, do after the core loop is solid).
- Destroyed units and structures leave **wreckage** holding a share of their metal cost
  (start with ~50%, tunable).
- Builders can be ordered to **reclaim** wreckage (and optionally terrain features later),
  which returns metal to the team over time, at the builder's build rate.
- Wreckage decays or stays permanently (decide during implementation, propose in the PR).
- Prepares for later support units with auto-reclaim / auto-repair (PA's Angel, Mend, Barnacle).

**Done when:** killing a unit leaves wreckage. A fab told to reclaim it raises team metal by
the wreckage's value over time, then the wreckage disappears. Reclaim respects the flow-economy rules.

### R8 — Nuclear missiles and the defence against them
**Done** (2026-12-28). Two kinds of missiles since the same day, one for the own planet and one for the others. Numbers in section 10.

### Backlog (not tasks yet)
- **Hover** movement (crosses land + water), **amphibious** (walks on the sea floor),
  **submarines** (underwater layer). Recommended order once picked up: hover first.
- Commander torpedoes (its anti-air is in since 2026-12-28).
- T2 factories and advanced fabricators.
- Orbital layer units (Astraeus, Avenger, Hermes, Orbital Launcher).

### Repair (2026-12-29)

| What | Value | Source |
|---|---|---|
| Cost of a full repair | the metal of a new one, and the energy to build it | https://forums.planetaryannihilation.com/goto/post?id=1114565 |
| Speed | as fast as building it | worked out from the cost: no source gives health per second |
| Commander | 25,000 metal | its listed cost, https://palobby.com/units/unit/imperial_delta |
| Builders on patrol | heal, assist and reclaim what they pass; no wrecks while the metal storage is full | https://planetaryannihilation.com/?p=1531 |
