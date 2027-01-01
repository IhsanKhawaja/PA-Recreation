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
| First planet of a new system for 9 to 32 players | radius 700 + 18 for each player (Medium; up to 1,130), three metal clusters of four spots for each | Titans leaves it to who makes the map: "up to 32 FFA on custom designed systems", without sizes. This leaves everybody about the room that eight have, with starts at least 300 apart | https://planetaryannihilation.com/?p=1939 |
| Colors of players 9 to 32 | mine: the ones farthest from each other and from the first eight | Titans lets everybody pick from a palette; I found no list of it | In game |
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
| Icon distance | 260 from the camera for everything; Settings 0.5x to 3x, always or never | Titans has "Show Unit Icons" (always, range dependent, never) and "Icon Display Distance" (0.5 to 4, usually 1.5), no number for the distance itself. In Ihsan's recording icons are on in every view, the closest about 300 of our units from a commander, so 260 is a guess just under that | https://github.com/planetary-annihilation/pa-ui |
| Icon size | one size at every zoom, in a window 1200 high: 18 pixels and 1.1 for each unit of radius, times 1.2 in the air, 1.3 at sea, 1.4 in orbit; commander 40; at most 62. Settings 0.75x to 2x | Ihsan: "give icons no max size by the way, just always overlay on your screen at a certain size", instead of growing with the camera's height. Titans' pictures: small bot 16 x 14, tank 26 x 14, extractor 22, factory 26, commander 34, titans 30 to 48, orbital 42 to 48, drawn pixel for pixel in Ihsan's recording (1440 high). Ours keep these proportions at 1.3 times the size, since our white marks are a smudge below that | https://github.com/planetary-annihilation/pa-ui |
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
| Equal parts of a planet | 2, 3, 4, 6 or 12, turned onto each other | Titans mirrors a planet or repeats it around its axis, as players describe it. Turns are the only way that leaves our mesh of cells exactly the same, and these are the numbers it allows; 5 would fit too, but around an axis beside the poles | In game |
| The creator's map: when a planet dropped beside another circles it | closer than a third of the other's orbit, 6,000 at most; one that circles it already keeps to it 1.3 times as far | No source. In Titans dropping near a planet does it too, without a number | In game |
| A computer's enemies that count as equally far | walks within 5% of each other; it takes the next player after itself | Mine: a commander moves about that much around its base. Otherwise everybody attacks player 1 on a planet of equal parts | In game |
| Water depth | half to twice as deep as before, in the middle as before | Titans has the slider, no source says what its ends mean | In game |
| The countdown once all have chosen, and the commanders' fall | 5 s, then 4 s | No source with Titans' numbers found: long enough to see where the team lands, short enough for every match | In game |
| How teams start | allies as close as good ground allows, and the closest enemies as far apart as the planet allows; a score gap of 0.75 at most as before | Titans' maps have places made by hand and hand them out down the lobby's list. Ihsan: "only teams spawn nearby and enemies spawn far" | In game |
| Starts on several planets: how many fit on one | a player for each 300,000 of land, 8 at most, two starts at least 300 apart, 3 metal clusters each | Titans gives each army the same number of zones on each planet; no source has the numbers | In game |
| Starts on several planets: time to choose | 120 s, over as soon as all have | Titans waits two minutes | https://planetaryannihilation.wiki.gg/wiki/Gameplay_Basics |
| Starts on several planets: where computers land | anywhere, those of a person's team and easy ones with that person | Titans' lobby has the same three choices; that easy ones follow is ours, since they never leave their planet | In game |
| A computer alone on its planet | launcher from 7 extractors on, 4 landers at once, 85% of the army through the teleporter, enough army at 12,000 metal, a silo from 90 metal a second | Mine, from computer matches: they have to end | In game |
| Daylight at the start of a match | the night side as bright as the day for 3 minutes, night by minute 6 | No source has numbers from Titans, where a start can be in the dark. Long enough for the first base | In game |
| How long a match waits for a player whose connection broke | 3 minutes in all for one player, unless somebody presses Play on; the place is kept for 10 | Titans: 180 seconds in ranked matches, then they lose; elsewhere the army blew up after 10 minutes. Orbitfall has one kind of match, so it has both | https://steamcommunity.com/app/233250/discussions/0/624076027467650413 , https://planetaryannihilation.com/category/news/page/4 |
| How many can watch a match | 3, in the lobby or later; players don't hear them | Titans' public servers allow 3, and its watchers have a chat of their own unless the host changes that. There one can also begin to watch in the middle | https://wiki.palobby.com/wiki/Planetary_Annihilation_Custom_/_Dedicated_/_LAN_/_Local_Servers |
| How far behind the match watchers are | 3 minutes; the host can choose none, 1 or 5 | Nothing found that Titans has a delay. League of Legends has 3 minutes, players of Age of Empires II name the same, Beyond All Reason asks its tournament casters for 2 | https://wiki.leagueoflegends.com/en-us/Spectator_Mode |
| How far apart the commanders of a shared army come down if nobody chooses | 45 units, in the same zone | Nothing found; each player can pick a spot anywhere in the zone | In game |
| The metal on the home planet with shared armies | as much as if each of the people had an army of their own | Nothing found. Titans gives everybody the spawn places of the whole team | In game |
| What an army of several begins with | the starting metal and storage once for each commander | Nothing found about the metal; that each player brings a commander, and with it its storage and income, is in Titans' own text | https://planetaryannihilation.com/?p=1531 |
| When everybody who is left is allied | the match is over and they have all won | Titans' guide says only that alliances are for free-for-alls, that ending one ends it for both, and that nobody sees the others' | https://planetaryannihilation.com/?p=1531 |
| What allies by an alliance share | what a team does: sight, radar, teleporters, helping and healing, chat and pings; no metal or energy | The guide doesn't say | In game |
| The galactic war: whether a lost battle ends it | yes, unless the player chooses otherwise before it begins | Titans has both, and its gentler one is chosen at first. Ihsan asked for a roguelike, so here it is the other way round | In game |
| The galactic war: incomes of the enemies | 0.4, 0.5, 0.5, 0.7 and 0.8 of the player's, 0.005 to 0.02 more with each star; leaders 15% more; each commander beside the first 70% of it | The first two are Titans' (`gw_balance.js` and its guide); leaders have more there too, by other means | In game |
| The galactic war: how often each technology is offered | basic factories near the start, complete ones far out, another place mostly when all are taken; the rest as in `galaxy.Techs` | The pattern is Titans' (its cards' `chance`), the numbers are mine | In game |
| The galactic war: what technologies do | 50% more health, 30% more damage, 30% faster, 25% cheaper; heavy guns 75% and towers 50% cheaper | Titans: 50%, 25%, 50% (aircraft 25%), 25%; 75% and 50%. Faster by less, since our armies stay together | In game |
| The galactic war: neutral stars, several planets, more than one commander | nobody next to the start, and one star in ten; 20 to 50% of systems with more planets; another commander in 10 to 60% of stars from the third on | Mine | In game |
| Asteroid belt: how many, when and how large | 3, 5 or 8; the first after 10 minutes, then one every 3; radius 150, 6 metal spots | Titans' belts send one asteroid after the other; I found no times for a usual system | In game |
| Asteroid belt: where | the free orbit nearest to 1.6 times planet 1's, 1,500 clear of every planet | Mine | In game |
| Asteroid belt: how an asteroid comes | 14 s out of the belt to its place, seen by everybody | Mine; not copied from anything | In game |
| The galactic war: which systems have a belt | from the third step on, every third one with several planets: 3 asteroids, 5 at a leader's | Mine | In game |
| Two planets on one path: when they hit | as the creator says, 14:57 in Collision Course | Ihsan: "15 minutes ish" | In game |
| Planet Engine: cost and health | 40,000 metal, 20,000 health, advanced fabricators | Titans' Halley (palobby.com/units/json) | In game |
| Planet Engine: how many a body takes | 3 for an asteroid; for a moon 5 below radius 200, 6 below 250 and 7 above, all moons with ground in made-up systems; as the creator says elsewhere; none for planets | Ihsan: "3 for asteroids and 5 - 7 for moons depending on size"; the sizes are mine | In game |
| A body on its way: how long it takes | 12 s for a close moon onto its own planet, about 25 s to the next planet, 52 s across the sun, never more than 55; it sets off slowly and is two and a half times as fast when it hits as on average | Two launches in Titans were measured at 8.7 s and about 25 s (github.com/Quitch/ai-chat, issue 30), and a player of 2014 says that none takes a minute; how ours fits in between is mine | In game |
| A body on its way: how it speeds up | slowly at first, then faster until it hits, never slower in between | Ihsan. In Titans it has its speed at once and then follows its orbit, as players tell | In game |
| A body on its way: how it is turned | it swings its engines behind it in 2.5 to 6.6 s and keeps them there | Ihsan. Titans' makers wrote in 2013 that theirs often push another way, and would have liked to change that | In game |
| A body on its way: where it can hit | up to 63 degrees around from the side that it comes from | Mine: farther around it would have to turn back at full speed | In game |
| A body on its way: until when it can be stopped | until 5 s before it hits | Mine, as with the Worldbreaker | In game |
| The landing phase before two planets meet | they stand still, so the 15 minutes begin with the match | Mine | In game |
| Drone Burner: price | 9,000 metal | Ihsan: "slightly more expensive than the manhattan", which costs 8,000 | In game |
| Drone Burner: blast | 40,000 to 150, in 0.45 s (the speed is Ihsan's: "thrice as fast") | Ihsan: "more damage" than the Manhattan's 33,000; as far, since 150 is already a third of a small planet's radius | In game |
| Drone Burner: radiation | 1,000 every half second for 10 s are Ihsan's ("500 damage every half second for 10 seconds", then "up the damage double"), and so is the sphere; mine is that it reaches 150, the same up to the edge, aircraft in it too, and starts when the blast has run over all of it | One second kills a Warhammer, all ten take 20,000 from a titan | In game |
| Drone Burner: when it goes off on an attack-move | what it would take is worth more than its price and its own side's losses, or a commander is there | Mine: otherwise the first scout would set off 9,000 metal | In game |

## The camera (2026-12-31)

What Titans' camera does, from its own UI files (read), from footage (measured) or mine (a guess).
Footage: Ihsan's recording (a planet of 450 units) and a streamed match with the settings of whoever played it
(a planet of 733, https://www.twitch.tv/videos/2969973480). A short recording of Titans can settle the guesses.

| What | Ours | How sure | From |
|---|---|---|---|
| Field of view | 45 degrees up and down | measured, within 3 | Stream 30:14 to 30:57: 46, 46 and 48 from three sets of points |
| Where the lean begins | 400 units over the ground, on every planet | measured on both planets | Ihsan 0:41 to 9:21 in 32 pictures, stream 30:50 to 30:57 |
| The lean | 43 degrees x (1 - height / 400)^1.3: 6 at 300, 10 at 260, 25 at 136, 32 at 80 | measured from 80 up, within 2 to 4; below that a guess | same |
| A notch of the wheel | height x 1.15 | measured; which settings the player had isn't known | Stream 10:47, 30:50 |
| Lag of wheel and drag | two thirds done every 55 ms | measured | Stream 10:47, 47:31 |
| Zooming in | the ground under the mouse stays; out: the middle | measured; "under the cursor location" in the tutorial's text | Stream 47:31, pa-ui `gw_tutorial_star1.js` |
| Middle-drag | the ground goes 1.3 times as far as the mouse | measured in three drags: 1.2, 1.3, 1.3 | Stream 10:45, 47:31, 47:36 |
| Friction | 0 to 50, 25 at first; at 50 it stops dead | read | pa-ui `settings.js`; a developer: https://forums.planetaryannihilation.com/goto/post?id=835915 |
| ... and how long a flick spins on | at 25 as long as the lag, at 3 about a second | guess; no flick seen | |
| Arrow keys | 1.2 heights a second, at most 1.6 radians | guess; not seen | |
| Closest zoom | 0.12 of the planet's radius over the ground | guess; nobody went closer than 80 units on 733 | Stream 30:56 |
| Planet to solar system | one zoom, without a turn or a cut | seen | Ihsan 0:33 |
| Alerts | a fight on the planet in view: a flight; anything else: a cut | read; the flight's half a second is a guess | pa-ui `live_game.js` |
| A group's number twice | the camera goes there and along | read | pa-ui `live_game_control_group_bar.js` |
| Turning and zooming by key | Ctrl + arrows | players say so; Command as well is ours, for Macs | https://forums.planetaryannihilation.com/posts/837060 |
| Height after an alert or a jump | as before | Ihsan's rule; Titans goes to a height of its own | |
| Poles | free | Ihsan's rule; Titans has a lock, off at first | |
