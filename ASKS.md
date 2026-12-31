# Open asks for Ihsan

Values I had to guess because I couldn't find them in PA's data. Check one against the game or
the PA wiki, fix it in `internal/sim/defs/defs.go` (and `docs/PA_UNITS.md` section 10), and
delete the row. Agents: add a row whenever you guess a number.

| What | Guess | Why | Verify at |
|---|---|---|---|
| Engagement range, all units | 1.3 x weapon range | How far an idle unit walks to meet an enemy; PA's "roam" distance isn't on palobby. Vision radii are PA's since R5 | In game |
| Air cover | an idle fighter helps friends up to 3 x its weapon range away and goes up to 3.5 x from its post, then flies back | PA's fighters guard their place too, but they see and shoot about 150 far, and players spread them with patrols. In the recorded match bombers worked 200 to 300 away from ours | In game |
| Bomb scatter, Anvil | each bomb lands up to 6 from its aim point | PA lists a spread angle for its low bombing passes, which we don't have | https://palobby.com/units/unit/bomber |
| Bomb range, Anvil | 50 | PA's bombers drop from range 10; ours lets go earlier on its pass | same |
| Splash falloff, all weapons | a straight line from full to zero | palobby lists the two radii, not the curve between them | In game |
| Firecracker | full damage within 10, goes for enemies within 50, sees 50 | PA lists only the splash radius (15) and a vision of 25 | https://palobby.com/units/unit/bot_bomb |
| Missile speed, Tempest's big one and Ballista | 260 | PA's missiles home in, these fly straight, so they have to be quicker (PA: 120) | In game |
| Flak | the Flak Cannon's shell flies at 400, turns after its target and bursts at it; the Thresher's flies at 250 and bursts where it was closest, if within 40 | PA's Flak Cannon hits at once, a beam with splash. The Thresher's shell (100) grows a ball of damage around itself, whose rules nobody wrote down | https://palobby.com/units/unit/air_defense_adv, https://palobby.com/units/unit/tank_flak |
| Sentinel against aircraft | its one gun, 100 a second, sends homing missiles at them | PA's has a gun for the surface (75 a second) and a rack against aircraft (62.5, range 120); ours has one place for a second weapon, and that is its torpedoes | https://palobby.com/units/unit/frigate |
| Tempest's missile rack | flies at 250 from the start | PA's speeds up from 25 to 250 | https://palobby.com/units/unit/missile_ship |
| Metal clusters with 3 or 4 players | 3 per player | PA scatters far more metal than we do; three is the fewest that gave fair starts on all 40 seeds | In game |
| Time a teleporter needs per unit | half a tick per unit of its radius (Bulwark 0.15 s) | PA lists none, and a forum post guesses one unit a second; ours is faster so that a big army gets through | In game |
| Energy to reclaim, all builders | the same per metal as building | Forum posts say reclaiming costs energy like building, without a number | In game |
| Platforms: 4 to 44 high, ramps climb 0.45 | mine | PA's metal structures are shapes that a system's maker brings along; there is no list of sizes | In game |
| Farther flights are faster | beyond 15,000 units a flight takes as long as one of 15,000 | PA lists the transit times nowhere; at one speed the farthest world would be a quarter of an hour away | In game |
| A trip between planets: speed | 150 at full speed, for every ship; 3 s until it has it, and the last 280 units slower | Titans publishes no time or speed. "Some units faster than others" (a patch note of 2014) without numbers, so all of ours are equal | https://forums.planetaryannihilation.com/goto/post?id=876039 |
| ... and the way | leaves along the orbit, turns by 1/150 rad per unit flown, comes in along the other orbit | Players describe it: around the planet and "slinged off" into the other orbit. No shape in numbers | https://forums.planetaryannihilation.com/goto/post?id=797559 |
| The time left beside a trip | shown to everybody | Nothing found on whether Titans shows one | In game |
| Look of a ship on its way (engines, line of nine at most for hundreds) | mine | Titans draws a line and the unit's icon; I found nothing on the ship itself | https://steamcommunity.com/app/386070/discussions/0/3300476731142946641 |
| Missile path | climbs to 0.4 of the distance | PA's missile turns in flight, ours flies one curve | In game |
| Interceptor | takes at least 0.2 s, so that it can be seen | PA lists 1,500 a second, which we use beyond that | https://palobby.com/units/unit/anti_nuke_launcher |
| IPBM in space | 150, as fast as landers; rises to and comes down from at least 150 | The missile is ours. The height gives batteries two seconds on small moons, whose orbits are only 25 to 40 up | In game |
| Return fire | for 6 s after the last hit | No source defines it | In game |
| Shockwaves of big explosions | 120 a second; 1 - x^16 of the damage at x of the way (93% at 85%, 81% at 90%, 56% at 95%) | Ihsan: "fairly fast", and about the same to 85%, then dramatically less | In game |
| Icon distance | 620 from the camera; for a commander and larger more, by the root of its size (a titan 1,090) | Titans has a setting "Icon Display Distance", "how far out you must zoom before unit icons are shown"; no number, and nothing on whether size counts, so larger units turning later is ours | https://steamcommunity.com/sharedfiles/filedetails/?id=970590327 |
| Icon size | 16 to 26 pixels in a window 800 high, by the camera's height | Ihsan: "change slightly up to a bigger max as the camera gets further"; Titans' icons "size up and down as you zoom out", no numbers | https://forums.planetaryannihilation.com/goto/post?id=891595 |
| Turrets turn | 3 rad/s, guns against aircraft and guns without a turret 7.5 | PA gives each turret a rate of its own; ours was the rate the client drew them at | In game |
| Speeding up and braking, everything on the ground and at sea | 0.6 to 2 s to full speed on tracks and wheels, 1 to 3.5 s for ships, about half and three quarters of that to stop (table in `docs/PA_UNITS.md`, "Weight") | PA has its units at full speed after about 0.1 s. Ihsan asked for more realistic tanks, so ours are slower on purpose | In game |
| How fast hulls start and stop turning | 0.65 (Behemoth) to 12 radians/s² | PA lists only the turn rate | In game |
| Turn rate of the Shroud, Warden, Aerie and Bosun | 120, 60, 45 and 90°/s | Their palobby pages didn't load or list none; taken from units of their size | palobby.com |
| How far an army strings out before its front waits | twice the radius of the disc it fills standing close; at most 60 s + 0.5 s per unit | In Titans only a plain move keeps a group at the slowest one's speed; on an attack each goes at its own, as here with Ctrl. Ours is different on purpose: Ihsan's armies arrived one by one | In game |
| The Uber Cannon stops for a crowd | 5 armed enemies in range | Ours: Titans' commander walks on into range | In game |
| The computer's levels: how often each decides, and how fast Hard and Relentless spread | every 15, 10, 10, 8 and 1 s; one expansion each 110 and 90 s | Titans' files have the pauses of the factories, and the time between expansions for Easy (900 s) and Normal (120 s); its other numbers (`neural_data_mod`, `metal_demand_check`, fabricators) have nothing here that tells. Mine, tuned so that each beats the one below | https://github.com/planetary-annihilation/pa-ui |
| Easy enemies of the war: waves | half the usual for its income | Only the pause of 8 to 15 s between units is from Titans' files (forum) | https://forums.planetaryannihilation.com/threads/change-the-ai-difficulty-level-names.69485 |
| Easy enemies of the war: size of their attacks and army | 400 metal, +200 each, 2.5 min apart; army 1,500 metal, +150 a minute after the 5th; no satellites or advanced things before minute 25 | Mine, tried against slow hands (`simbench -beginner`), never against a real beginner | In game |
| When the computers may first attack | when they are ready, or after 5, 10 or 15 minutes | Titans has no such setting; ours stays as an extra | In game |
| The styles' numbers | `ai/style.go`, `rush.go`, `wing.go` | Mine: tuned so that each wins about two matches in five or more against Balanced | In game |
| The popular plans' numbers | `turtle.go`, `artillery.go`, `swarm.go`, `orbiter.go`, `striker.go`, `creeper.go`, `expander.go` in `ai/` | Mine: tuned so that each plays its plan and wins now and then against Balanced; the weaker ones are meant to be recognized, not to win half | In game |
| When satellites and the bomber strike may come on the usual income | minute 10 | Ours: they end a match without a battle | In game |
| Speed of the view at the edge of the screen | half of the arrow keys', at most 0.5 rad/s, full after 0.35 s | The playtest found it far too fast; I found no number for PA's | In game |
| What makes an army that is announced | 15 armed units within 130 of each other, 320 or nearer to a building or the commander; news again at 1.6 times as many, or after a minute | Neither game says it; both only tell of attacks that have begun | In game |
| When an armed satellite is announced | once it is 90 or less short of having something of yours in range, at most every 30 s | As above | In game |
| Time before the end panel | 4 s | Mine: the explosion and its shockwave are over by then | In game |
| Upgrades of the war | 30% cheaper vehicles, 50% more metal, 50% faster commander and so on (`Upgrades` in `internal/war/war.go`, `boosts` in `internal/warmatch/tech.go`) | Galactic War's techs are bigger and there are dozens; with only six in a war each should be felt, but not decide a match | In game |
| Enemies of the war | income 0.3 to 0.8 of the usual, first attack after 0 to 12 minutes (`internal/war/missions.go`) | Tried with the computer in the player's place and by hand, not by a beginner | In game |
| Worldbreaker: energy while it charges | none | palobby lists none, and no post says | https://palobby.com/units/unit/titan_structure |
| Worldbreaker: what happens to satellites over the planet | they are gone too | Posts on Titans say everything there dies, none names orbit | In game |
| Worldbreaker: ships on their way there | turn to the planet it circled, or to the closest one left | No source; it seemed unfair to lose them | In game |
| Worldbreaker: the last 5 seconds can't be stopped | from the bomb's fall to the end | Ours, so that the end can be seen coming | In game |
| Worldbreaker: when a computer opponent builds one | after 20 minutes, with 130 metal a second (80 after 30 minutes), only on another planet | Ours: "rarely" | In game |
| Rockets: time up and time to unfold | 5 s and 3 s | No source gives them; long enough to watch, short enough not to hold up a counter | In game |
| Rockets: time between two from one launcher | at least 4 s | Titans waits 3 (`wait_to_rolloff_time`); one more so that the next doesn't stand in the last one's flames | https://palobby.com/units/unit/orbital_launcher |
| Rockets: can be shot down on the way | yes, by whatever hits orbit; the unit sees, shoots and builds only once it is ready | Titans keeps it from orders until the rocket lets go; nothing says whether it sees | In game |
| Rockets: where a spent one lands, and what it does | 4 s after it let go, 45 to 125 from the pad on the closest clear spot; 200 damage within 5, down to nothing at 15, to units of every side on land and sea, never to buildings; burns up where buildings leave no spot | Ihsan's wish. Titans' file for this rocket (`orbital_launcher_deploy.json`, as mods carry it) has damage 0; only players of the 2014 beta report being hurt, without numbers | In game |
| How far aircraft and satellites keep from each other | 0.5 and 1.1 of their radius more than touching, 10 units more at most; 1.25 radii in all while they fight | No source has Titans' numbers. Chosen so that wings (1.2 radii) and solar panels (1.9) keep clear | In game |
| New systems: the orbits | the first 9,000 to 11,000 from the sun, steps from 4,500, the last around 37,500; moons at 3.4 radii, then 1.45 more each | A guide of 2014 to PA's system designer: 13,436 to 37,500 from the sun. No source for the steps and the moons | https://steamcommunity.com/sharedfiles/filedetails/?id=261041765 |
| Starts on several planets: how many fit on one | a player for each 300,000 of land, 8 at most, two starts at least 300 apart, 3 metal clusters each | Titans gives each army the same number of zones on each planet; no source has the numbers | In game |
| Starts on several planets: time to choose | 120 s, over as soon as all have | Titans waits two minutes | https://planetaryannihilation.wiki.gg/wiki/Gameplay_Basics |
| Starts on several planets: where computers land | anywhere, those of a person's team and easy ones with that person | Titans' lobby has the same three choices; that easy ones follow is ours, since they never leave their planet | In game |
| A computer alone on its planet | launcher from 7 extractors on, 4 landers at once, 85% of the army through the teleporter, enough army at 12,000 metal, a silo from 90 metal a second | Mine, from computer matches: they have to end | In game |
| Daylight at the start of a match | the night side as bright as the day for 3 minutes, night by minute 6 | No source has numbers from Titans, where a start can be in the dark. Long enough for the first base | In game |
| How long a match waits for a player whose connection broke | 3 minutes in all for one player, unless somebody presses Play on; the place is kept for 10 | Titans: 180 seconds in ranked matches, then they lose; elsewhere the army blew up after 10 minutes. Orbitfall has one kind of match, so it has both | https://steamcommunity.com/app/233250/discussions/0/624076027467650413 , https://planetaryannihilation.com/category/news/page/4 |
| How many can watch a match | 3, from the lobby only; players don't hear them | Titans' public servers allow 3, and its watchers have a chat of their own unless the host changes that. There one can also begin to watch in the middle | https://wiki.palobby.com/wiki/Planetary_Annihilation_Custom_/_Dedicated_/_LAN_/_Local_Servers |
