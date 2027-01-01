# Orbitfall

A 3D real-time strategy game where armies fight over small round planets, inspired by *Planetary Annihilation*. Build up
from one commander on bots, tanks, aircraft, ships and satellites to titans and nuclear missiles, against up to seven
computer opponents or your friends over the internet. It is written in Go with
[raylib-go](https://github.com/gen2brain/raylib-go), and runs on Mac, Windows and Linux.

![A battle around a lake: blue tanks and their commander hold the near shore against a red army on the other side, smoke and burn marks between them, with alerts on the left, the build menu and the selection below, and the round map of the solar system with the small order buttons in the bottom right corner](docs/screenshots/readme-battle.jpg)

<p>
  <img src="docs/screenshots/readme-menu.jpg" width="32%" alt="The main menu: a planet with a map of light running over it, and Play, Multiplayer, Tutorial, Settings and Quit on its orbits">
  <img src="docs/screenshots/readme-colossus.jpg" width="32%" alt="The Colossus, a titan on six legs, towering over the trees">
  <img src="docs/screenshots/readme-nuke.jpg" width="32%" alt="A mushroom cloud over the horizon, its dust running outward, and the silo in front">
  <img src="docs/screenshots/readme-sea.jpg" width="32%" alt="A sea battle with missile ships and a battleship">
  <img src="docs/screenshots/readme-orbit.jpg" width="32%" alt="A planet from orbit, with an ice cap, deserts, lava fields, forests and seas">
  <img src="docs/screenshots/readme-designer.jpg" width="32%" alt="The solar system designer: a panel with its pages and the tools of the Place page, beside a planet with metal platforms, seas and an ice cap">
</p>

## Download

Version 0.7.0, ready to play, with nothing to install:

| System | File | Needs |
|---|---|---|
| Mac, Apple silicon and Intel | [Orbitfall-0.7.0-mac.zip](https://github.com/IhsanKhawaja/PA-Recreation/releases/download/v0.7.0/Orbitfall-0.7.0-mac.zip) (51 MB) | macOS 13 or newer |
| Windows | [Orbitfall-0.7.0-windows.zip](https://github.com/IhsanKhawaja/PA-Recreation/releases/download/v0.7.0/Orbitfall-0.7.0-windows.zip) (25 MB) | 64-bit Windows 10 or 11 |
| Linux | [Orbitfall-0.7.0-linux.tar.gz](https://github.com/IhsanKhawaja/PA-Recreation/releases/download/v0.7.0/Orbitfall-0.7.0-linux.tar.gz) (25 MB) | 64-bit Intel or AMD, glibc 2.35 or newer |

All of them need a graphics card and driver with OpenGL 3.3. The downloads aren't signed, so Mac and Windows warn you the
first time: [how to open them](https://github.com/IhsanKhawaja/PA-Recreation/releases/tag/v0.7.0). Everybody in a match needs
the same version. The code here, and so this page, can be ahead of the download.

## Quick start

To build the newest code yourself:

```sh
git clone https://github.com/IhsanKhawaja/PA-Recreation.git
cd PA-Recreation
go run ./cmd/game        # opens the main menu: Play, set up a match, Start
```

This needs Go 1.27.1 or newer and a C compiler ([what exactly, on each system](#building-it)). The first build takes a
few minutes, because raylib's C code compiles too.

On: [the game](#the-game) · [controls](#controls) · [playing with others](#playing-with-others) ·
[building it](#building-it) · [for developers](#for-developers) · [how it was built](#how-it-was-built) ·
[status](#status)

## The game

- **Round worlds.** Matches are played on whole planets with seas, plateaus and ravines, up to sixteen of them in a system, which all
  circle a sun, so there is day and night. Nine biomes from ice cap to jungle and lava fields run into each other.
  Buildings clear the trees and rocks off their site.
- **An economy that flows.** Metal comes from extractors on metal spots and energy from plants, and both are spent
  while things are built. If you spend more than comes in, everything slows down by the same factor. Wrecks can be
  reclaimed for their metal. Costs, health, damage, ranges and speeds are Planetary Annihilation's, one to one
  ([docs/PA_UNITS.md](docs/PA_UNITS.md)).
- **71 units and 39 buildings** on land, at sea, in the air and in orbit, in two tiers:

  | From | Basic | Advanced |
  |---|---|---|
  | Bot factory | Rigger (builder), Scrapper, Lobber (artillery), Arclight (lightning), Needler (anti-air), Firecracker (blows itself up), Welder (heals) | Foreman (builder), Mauler, Longshot (sniper), Trebuchet (missiles), Overhauler (heals), Hive (a swarm that hovers), Drone Burner (two bots with a nuke, hard to find by radar), Adjutant (fights like a small titan and builds) |
  | Vehicle factory | Wrench (builder), Bulwark (tank), Ripper, Kiln (flamethrower), Skyhook (anti-air), Skiff (hover tank), Skimmer (scout) | Gantry (builder), Warhammer (heavy tank), Siegebreaker (mortar), Juggernaut (flamethrower), Thresher (flak), Shroud (hides the army from radar), Reckoner (a nuke on tracks), Warden (hovers, shoots down nukes) |
  | Air factory | Hoverwright (builder), Kite (fighter), Anvil (bomber), Gnat (scout), Stork (carries a land unit), Sunwing (flying power plant) | Skywright (builder), Vulture (gunship), Falcon (fighter), Stormcrow (bomber), Shrike (attack plane), Harrier (missiles), Guardian (heals from the air) |
  | Naval factory | Shipwright (builder), Sentinel, Cutlass, Minnow (patrol boat), Moray (submarine), Bosun (heals) | Dockmaster (builder), Tempest (missiles), Dreadnought (battleship), Aerie (carrier, launches drones), Abyss (missile submarine), Corsair (hovers up the beach) |
  | Orbital launcher | Orbital Fighter, Laser Satellite, Orbital Lander (settles other planets), Orbital Transport, Orbital Probe, Radar Satellite, Orbital Fabricator | |
  | Orbital factory | everything the launcher sends up, and the Solar Array | Advanced Radar Satellite, Railgun Satellite, Orbital Battleship |

- **Titans.** Advanced builders put them together on the spot: the Colossus on six legs, whose stomps flatten what
  stands near it, the Behemoth, a rolling fortress, and the Thunderhead, which strikes with lightning from the air.
  An orbital fabricator puts together the Corona: what walks into a teleporter linked with it comes out on the ground below it.
  The last one, the Worldbreaker, ends a planet: everybody sees it being built and has three minutes to stop it, then the planet
  breaks apart with all that is on it.
- **Planets into planets.** Asteroids drift out of a belt one after the other. Land on one, or on a small moon, build Planet Engines
  there and send it into the enemy's planet: both are gone. Everybody sees it coming and can still stop the engines. Two planets can also
  share a path in opposite directions, as in the system Collision Course: 15 minutes to win before they meet, or it is a tie.
- **The big guns.** Siege Cannons reach a third of the planet, with radar to aim by. The Doomsday Silo builds ICBMs for its
  own planet and IPBMs for the others, and the Aegis Battery shoots them down.
- **Under water.** Submarines hunt ships and shell coasts. Only torpedoes hit them, and only ships and torpedo launchers find them.
- **Bases in orbit.** An Orbital Fabricator builds factories and defense platforms up there, solar arrays power everything
  below, gas rigs live on gas giants, and satellites with radar see over half the planet. Every satellite can fly to another one: right-click it.
- **Other planets.** Landers settle the moons, transports carry units over, and linked teleporters let whole armies walk
  from one world to the next.
- **Your commander** builds, fights, and fires the Uber Cannon. If it dies you are out, in an explosion that takes
  everything near it along.
- **Fog of war and radar.** You see what your units see. Radar shows what is beyond that as blips.
- **Match setup:** 2 to 32 players on as many teams as you like, each a person or the computer, a new solar system of 1 to 16 planets, one of eight
  premade solar systems or your own, and how much metal everybody starts with. Two rules from Titans can be added: a bounty (whoever destroys
  a commander makes 25% more for the rest of the match) and sudden death (a team is out with its first commander). A sandbox match is for trying things out: while nothing is selected, the menu puts any unit or
  building on the ground, for any side and for nothing. A match can also do without titans, missiles, aircraft or everything in orbit. Then you have 30 seconds to choose where your commander
  comes down. With only computer players you watch.
- **Starts on several planets, as in Titans:** click planets on the setup's map to let players start there, and each picks a planet and a
  landing spot on it. Computers land anywhere, with people or away from them, settle a planet that they have to themselves and then come over.
- **A war across a galaxy** (**War** in the main menu), after Titans' Galactic War: every war has a map of its own, of 18 to 78 stars. Go from star to star. A free one offers three
  technologies, a held one is a battle first, and you have room for only a few, so choose what to keep. You begin with one kind of factory. Three sides hold the galaxy, and each falls with its
  leader. A lost battle ends the war, unless you choose otherwise. Every leader brings another way to begin the next war. The war is kept, a battle under way too.
  The seven linked matches of the older war are still there, under **Seven matches**.
- **A tutorial** in six short lessons, from the camera to a first win, that you play with the real controls (**Tutorial** in the main menu).
- **A system creator** (**System creator** in the main menu) for solar systems of up to sixteen planets of nine types, from forest and ocean to volcanoes, metal worlds and gas giants.
  Drag the planets to where they belong on a map of the whole system and add more from a gallery. Press New landscape until you like one, and shape it
  with sliders for mountains, ravines, craters, water, climate and metal, in equal parts if every start should be as good as the others.
  Then place hills, metal platforms with ramps, trees, metal spots and starts on it with the mouse, and pick them up again to move or change them.
  It shows where everybody would start. Your systems are in a list, where **Copy code** makes one into a line of text for a friend and **Paste code** takes it, and
  **Load** in the setup or in the lobby of a match you host opens the same list. The other players need no file.
- **Multiplayer** for up to 32, on as many teams as you like, by join code ([more below](#playing-with-others)).
- **A computer opponent** that plays by your rules, fog included. It expands to other planets, gathers its waves before they attack,
  retreats when it is losing, brings artillery against turrets and anti-air against bombers, and builds advanced
  factories and titans once it is rich. You choose how good it is, how it plays (eleven styles, from rusher and turtle to artillery, swarm and bomber strike, or one of
  them at random) and when it may first attack.
- **Everything you see is made in code:** models, textures and planets are generated in Go when the game starts. The only
  files in it are two free fonts and the sound.
- **Real sound:** real guns, rockets and explosions, several takes of each so that no shot comes twice in a row, and
  orchestras that play quietly while you build and louder in battle. [Who recorded them](internal/client/sounds/SOURCES.md).
- **Two looks.** High has soft shadows, glow and tall grass, Low is for weaker computers, and the first launch picks the
  one that fits yours. On an M5 Pro MacBook, battles of 1,000 units stay above 60 frames a second on both.

## Controls

| Input | Action |
|---|---|
| Left click / left drag | Select / box select (Shift adds to the selection; a double click takes every unit of that kind on the screen) |
| Right click | Move, all at the pace of the slowest (with Ctrl or Command each as fast as it can); on an enemy: attack; on your unfinished structure or factory with builders selected: assist |
| Right-drag with units selected | Draw a line: on release the units spread out evenly along it, in several rows if they are too many for one. With A pressed first they attack-move there, with Shift it is queued. Left click or Esc takes the line back |
| Right click with only factories selected | Their rally point: finished units go there. With Shift: then there, and so on. A and a click: they fight their way there. On an own unit they follow it, on another factory or a building site new builders help there and the others wait beside it. On a selected factory: clear it all |
| Scroll in with the cursor on a planet or moon | Go there and orbit it, from the solar-system view and from another planet. In the solar-system view with the cursor on nothing: the body nearest the middle (Ctrl + Tab also cycles bodies) |
| Right-drag in the solar-system view | Rotate the camera (trackball, no pole limit) |
| Middle-drag | Pull the planet: the ground stays under the cursor, over the poles too; beside the planet it goes on turning. Let go while pulling and the planet turns on for a moment, as in Titans. In the solar-system view it pulls the view along |
| Right click a teleporter with another one selected | Link the two (on itself: take the link away) |
| Right click a teleporter, or another body, with land units selected | Send them through; an ally's teleporter works too. An enemy's takes them with Q, then a click on it |
| Right click a land unit, the ground or another body with transports selected | Pick it up, set it down, fly there and set it down |
| Right click on another planet, on its ground or on the small map, with satellites, landers or Falcons selected | Send them there. With Shift, what you order over there next waits until they arrive. Everybody sees who is on the way to which planet, and when they are there |
| A, then left or right click | Attack-move: the army keeps together, its front waits for the rest until it meets somebody (with Ctrl or Command each as fast as it can) |
| A, then left-press and drag | Destroy everything in the circle that you know of, each unit starting with what is closest to it |
| Left click or drag on the map in the corner | The camera goes there and stays as high above the ground as it was. The map shows the whole solar system; the white line around part of a planet is what is on the screen |
| Right click on the map | The same order as a right click there in the big view: move, attack, go to that planet. After A, P, Q and the other orders a click or a drag on the map gives them too |
| Scroll with the mouse over the map | In on one planet, then closer; back out to the whole system. The two small round buttons above the map do that too, and turn it to the far side |
| Buttons beside the map | Orders for what is selected. The name and the key of each show while the mouse is on it |
| Q, then left or right click | Move |
| P, then left-press and drag | Patrol: the press is the center, the drag length the radius; units wander inside the circle and attack-move what they meet. A click gives a 40-unit circle. With Shift several of them are a route: they go from one to the next, and from the last back to the first. With factories selected their finished units do it |
| Any circle dragged past the planet's edge | The whole planet: patrol, reclaim, repair, assist, load, unload or clear all of it |
| B (a fabricator selected) | Its advanced factory, the way to the second tier |
| W (an advanced fabricator selected) | Its titan |
| C, then left-press and drag | Builders: reclaim the metal of every wreck in the circle (a click: 40 units). Right click on a wreck reclaims that one. A click on a unit or a building, their own or an enemy's, has them take that apart for half its metal |
| Comma, then left-press and drag | Builders: heal every damaged unit and building in the circle, for the metal and energy that building that much would cost. Right click on a damaged building heals that one |
| [, then a click or left-press and drag | Assist. Click a factory, a building site or a builder and your builders help it. With a circle they share out everything in it, go on to the other building sites, and stay with a factory at the end |
| ], then a click or left-press and drag | Transports: unload what they carry, or load when they are empty; ] again changes between the two. A click is for one unit or one place. With a circle each empty transport picks up the closest unit that is left in it, and loads come down spread over it, never on water |
| Right click a unit with builders selected | They follow it, heal it and help it build |
| P with builders selected | On patrol they heal, finish and reclaim whatever they pass |
| D, then left or right click | Commander: Uber Cannon, one shot at an enemy or a spot (10,000 energy) |
| D with a Planet Engine selected | Send the moon or asteroid off, once enough engines stand on it: the view of the system opens, and a click on a planet is where it hits. Right click or Esc takes it back. With one of them selected, S stops the engines on the way, until five seconds before the hit |
| D with Drone Burners selected | Set them off at once, without asking. With the commander or a builder selected too, D keeps its other meaning, and Backspace or Delete does it. With a building selected too, only the button does |
| Period, or the fire button | Fire at will, return fire (only for a while after a hit), or hold fire. What they are ordered to attack they attack anyway |
| Semicolon, or the power button | Switch fabricators, factories, radars, jammers and teleporters off, so that they use no metal or energy, and on again |
| S | Stop. With only factories selected: clear their queues but for what is being built, and stop them repeating; again: that too |
| H | Hold position: they stay where they are and shoot only what comes within reach, until their next order. For everything that has no H of its own in the build menu or a factory's panel |
| Backspace or Delete | Delete the selected buildings (it asks first); with Drone Burners and no building, set them off at once |
| Select a builder | The build menu opens by itself (one tab per builder type, and all selected builders who can build it go there; press the letter shown next to a structure or click it; left click places, Shift keeps placing) |
| Left-press and drag with a structure picked | Turn it: its front follows the mouse. Drag farther than one building and it becomes a line of them toward the mouse, built one after the other. Spots where one can't stand show red and are left out; With an extractor it is a circle: one on every free metal spot inside, the nearest first, and past the planet's edge on all of them. Right click or Esc takes the drag back |
| Letter keys with a factory selected | Queue units (shown in the factory panel; C is its fabricator); with Shift five |
| Ctrl or Command + click or letter, with factories selected | That unit is next, and doesn't go round when the queue repeats |
| W, or the Repeat button, with factories selected | Repeat: what a factory finishes goes to the back of its queue again, until it is switched off |
| Ctrl or Command + 1 to 0 | Save the selected units and buildings as that group. Who dies drops out of it. On a Mac use Command: macOS keeps Control + number for its desktops |
| Ctrl + Shift + 1 to 0 | Add the selection to that group (Control on a Mac too, where Command + Shift + 3 to 5 take screenshots; Windows may keep Ctrl + Shift + 0 for switching languages) |
| 1 to 0 | Select that group. Twice in a row: the camera goes there too, to where most of it is |
| F | Select the idle fabricators on the screen, whatever is selected. With none there: all of them, and the camera goes to the first |
| Tab, with units of several kinds selected | Go on to the next kind: its picture lights up, and its build menu or factory panel opens. Shift + Tab goes back |
| Tab otherwise, or Ctrl or Command + Tab | Go to the next planet or moon |
| Click a unit's picture at the bottom | Select only that kind; with one kind selected the camera goes there |
| Alt + C (Option on a Mac) | Select your commander; once more goes there, and the camera goes along |
| Shift + F1, F2 | Select all factories, or the idle ones |
| F2 | Select your whole army, as in StarCraft II (fn + F2 on a MacBook unless the F keys are set to be F keys) |
| Shift + F3, F4, F5, F6 | Select your whole army, or only what fights on land, in the air, on water. With Ctrl or Command as well: only what is on the screen |
| Shift + 1 to 0 | Save the view as that camera spot: the planet or moon (or the solar-system view), the place, the zoom and the direction |
| Alt + 1 to 0 (Option on a Mac) | Go back to that camera spot |
| F1 | Camera back to your commander, north up, as at the start of a match. With nothing selected it selects the commander too. MacBooks need fn + F1 unless the F keys are set to be F keys |
| ` (left of 1, under Esc), or a click on the compass at the small map | Turn the view once so that north is up, over the same place. Nothing holds it there: the camera stays free, over the poles too. The red end of the needle points north |
| The house above the small map | The same as F1: back to your commander |
| Arrow keys, or the mouse at the edge of the screen | Move the view, at the edge half as fast and with a gentle start: right shows what is on the right, up what is at the top. The camera is free: it goes over the poles, it never turns by itself, and `, F1 or a saved spot brings it back |
| Hold the middle button and drag | Pull the planet around, a little farther than the mouse goes. In Esc > Settings > General, Mouse pan speed says how far, and Camera friction how long it spins on when you let go of it on the move: 25 is Titans' setting, less spins longer, 50 stops dead. Pressing again or an arrow key stops it |
| ' (apostrophe) with units selected | The camera goes along with them, as it does after a group's number is pressed twice, at the height and tilt you have. Again, or moving the camera yourself, ends it; zooming doesn't |
| Ctrl or Command + left or right, or Alt (Option) + middle-drag | Turn the view about its middle. On a Mac, use Command: Control with an arrow belongs to the system |
| Ctrl or Command + up or down | Zoom without a wheel |
| Scroll wheel, or two fingers on a trackpad | Zoom: in on the ground under the mouse, which stays there, and straight back out (the camera looks straight down until it is close, and then leans a little, as in Titans; units away from the camera have icons on them, always the same size; Settings > Gameplay > Show unit icons keeps them on at every zoom) |
| Space | Go to the last alert. Again within five seconds: to the one before it, and so on |
| Left-click an alert banner | Turn the camera to where it happened, as Space does. The camera stays as high above the ground as it was, and the selection stays |
| Backslash, or the Pause key (against the computer) | Pause without a menu: look around and give orders as usual, and press it again to go on. Each order moves the match on by a twentieth of a second, so that it shows. Also while watching a saved match |
| Minus, equals (against the computer) | Slower or faster: half the usual speed, twice or four times. The bar at the top does it too. A missile, an army or warships near your base, or an attack on your commander bring a faster match back to the usual speed |
| Enter, in a match with others | Write to your allies, or to everybody when you have none; Tab switches between the two, Enter sends it, Esc takes it back |
| G, then a left-click, or the pin over the small map | Ping, in a match with others: the people on your team see a pin in your color there, an arrow at the edge of the screen while it is out of view, a ring on the small map and an alert to click. The click can be on the small map too; with Shift you can place more than one. While a build menu is open G builds what has that letter |
| Slash | Ping the place under the mouse at once, also while a build menu is open |
| Left-click a colored box at the top left | Fly to that player's commander: an enemy's where your side sees it, or saw it last. The box under the cursor says who it is, your team comes first, and who is out is crossed out |
| Tab or arrows, Enter | Main menu: choose and press a button |
| On the system creator's Place page | Q and E turn what is picked or in hand, A and D change its size, S and W its height, with Shift three times as fast. Delete or Backspace removes what is picked, and Ctrl or Command + C and V copy and paste it. Under the mouse, M places a metal spot, B an area without metal and G a start, and J removes the start there. On the creator's map, Delete removes the chosen planet |
| Esc | Cancel placement / move / attack-move / patrol, then deselect; with nothing selected open the pause menu (pauses the game; Resume, Settings, Restart Match, Main Menu, Quit to Desktop; in a lesson: Restart Lesson, Leave Lesson) |
| Enter (after game over) | Restart with the same seed |
| G, or the Graphs button (after game over) | How the match went: metal and energy income, army and losses of every player over time, and in a line what decided it. Hold the mouse over a graph to read a moment. G, Esc or Back closes it |

Letter keys are hotkeys only; WASD never moves the camera. Every fixed key above (Esc, S, A, Q, P, C, comma, period, semicolon, slash, apostrophe, [, ], G for the ping, D, H, Backspace,
Delete, Enter, Tab, F1, `, Space, arrows, W for Repeat, F, backslash, minus, equals; not the number keys, Alt + C, Shift + F1 to F6 and the system creator's) can be rebound in Esc > Settings > Controls. Changes take effect with Apply changes, on every tab at once. Settings are saved to
`orbitfall/settings.json` in `~/Library/Application Support` (Mac), `%AppData%` (Windows) or `~/.config` (Linux).
The first launch, before there is a settings file, times itself for two seconds on the main menu and starts on Low
instead of High when this computer needs it. Settings > Gameplay > Player colors has a set without green for people
who can't tell red from green.

## Saved matches

**Save Game** in the pause menu keeps a match as it stands. The game also keeps your last ten matches by itself, also ones
you leave or lose, and the one you are in every two minutes, in case the computer goes off. **Saved matches** on the main menu lists them all: **Go on** continues one against the computer where
it was left, and **Watch** shows any match from its start, without fog of war, at up to eight times the speed. A click on the line in its bar goes to that time, forward or back. At its end there are the same graphs as after playing it,
also where you left it early.

A file holds the setup and your orders, not the state: the game plays the match up to that point again, which takes a few
seconds for each ten minutes of it. So a match can only go on in the version of the game that made it. The files are in the folder
`matches` beside `settings.json`.

## Playing with others

Up to 32 play in one match, people and computers mixed; with more than eight the first planet of a new system grows with them. A computer player can be Easy, Normal, Hard, Relentless or Absurd.
All of them make as much metal and energy as you do; the better ones react faster, spread faster and stop less. To help or hinder somebody, yourself too, change the number under **Income**: it goes from nothing to five times the usual.
Beside its level you choose how it plays: a rusher comes early with small groups, a builder digs in and comes late with a big army, a flyer sends bombers. A turtle
sits in a fortress, an artillery player's guns and a creeper's towers come closer step by step, a swarm floods you with cheap units, an orbital player sends laser satellites, a
bomber strike comes all at once, and an expander goes for metal first. 
Every team has a card in the lobby: **+ AI** adds a computer to it, **+ Player** a place for somebody to join, the arrows (or dragging) move a player to another
team, and the cross takes them out. **Add team** makes another one; **Two teams** and **Free for all** sort everybody at once, and **− players +** above the cards adds or takes computers one by one. Guests can take any open place.
The same cards are there for a match against the computer alone. Allies share what they see, don't shoot at each other and win
together, but each has their own units, metal and energy. Builders heal and help build an ally's things with the same clicks as your own, on your metal. The explosions of nukes and dying commanders hurt allies too.

1. One player: **Multiplayer > Create match**. The lobby shows a join code, and the address for players in the same network.
2. The others: **Multiplayer**, type the code or the address, **Join**, then **Ready**.
3. The first player presses **Start match**.

Everybody's game has to be the same version; it says so if one isn't. Join codes go by free public relays, without a server
or an account of the game's own; the match itself then runs directly between the players' computers. Some networks don't allow that, like
many at schools and offices. Then there is the address: in one network that works as it is, over the internet the host has to open TCP
port 27911 in their router. Or somebody runs [a meeting point](docs/MEETING-POINT.md), which passes such matches on. macOS may ask whether Orbitfall may accept connections
or find devices in the network: say yes, or nobody can join.

Esc opens a menu, but the match goes on; **Pause Match** there stops it for everybody. Whoever leaves gives up, and the others play on. That goes for the
host too: another player's computer takes over at once, or ten seconds after the host's was last heard from, and in the lobby the next player gets
the host's place with the same join code. To try it alone, open two copies of the game and join `127.0.0.1`.

**A lost connection** doesn't cost you the match. Your game looks for it by itself, and if the game was closed or crashed, the main menu has **Rejoin match** when you
start it again: it plays the match up to where the others are, which takes seconds. Your place is kept for ten minutes and your army stays where it is. The match waits for
you for up to three minutes, unless one of the others presses **Play on now**. That works for the host as well, and when somebody else has become the host meanwhile.

**Watching:** up to five can look on. Join with the code like the players and press **Watch** in the lobby; whoever joins once the match has begun watches it. Whoever watches sees the whole
map and everybody's metal and energy (a click on a player's box goes to that player), can't give orders or pause, and talks only with others who watch. So that nobody can help a player, they are 3 minutes behind the match;
the host can choose 1 or 5 minutes, no delay, or that nobody watches.

## Building it

You need **Go 1.27.1** or newer and a **C compiler**, because raylib is written in C. `go` fetches everything else.

- **Mac** (macOS 13 or newer): `xcode-select --install`
- **Linux:** gcc and the headers of OpenGL, X11 and Wayland. On Ubuntu and Debian:

  ```sh
  sudo apt install gcc libgl1-mesa-dev libegl1-mesa-dev libgbm-dev libdrm-dev libx11-dev libxcursor-dev \
    libxrandr-dev libxinerama-dev libxi-dev libxext-dev libwayland-dev libxkbcommon-dev
  ```

- **Windows** (64-bit): gcc from [MinGW-w64](https://www.mingw-w64.org/), on the `PATH`

```sh
go run ./cmd/game            # play; add -mute to start without sound
go build ./...               # build everything
go test ./...                # run all tests
```

## For developers

### Mac app (`scripts/macapp.sh`)

```sh
scripts/macapp.sh               # build dist/Orbitfall.app and install it to ~/Applications
scripts/macapp.sh --no-install  # only build dist/Orbitfall.app
open ~/Applications/Orbitfall.app
```

Builds `./cmd/game` for this Mac's architecture into `dist/Orbitfall.app` with an `Info.plist`
(name Orbitfall, bundle ID `io.github.ihsankhawaja.orbitfall`, high-resolution display on,
version `0.1.<commit count>`, the commit hash under `OrbitfallCommit`), signs it ad hoc
(`codesign --sign -`; on other Macs people have to allow the app first) and copies it to
`~/Applications`, replacing any older copy, so Launchpad, Spotlight and `open` list it. Uses only
Go and tools that ship with macOS. The app behaves like `go run ./cmd/game`: it opens on the main
menu and uses the same settings file. Flags pass through `open`, e.g.
`open ~/Applications/Orbitfall.app --args -mute`. Rerun the script after pulling to update the
installed app. `--universal` builds for Apple silicon and Intel in one, as the downloads are.

### Releases (`.github/workflows/release.yml`)

**Actions > Release > Run workflow**, with a version like `0.3.0`, builds the downloads for Mac, Windows and Linux on
GitHub's machines, starts each of them, checks that all systems play the same match to the bit, and puts them on a
**draft** release. Publishing that draft on the Releases page is a person's click, and makes the version's tag. Then
put the new version into the table under [Download](#download).

```sh
scripts/release.sh 0.3.0                                          # only the download for this system, into dist/
scripts/release/try.sh dist/Orbitfall-0.3.0-linux.tar.gz pictures # does it start?
```

### Flags (`cmd/game`)

`go run ./cmd/game -h` lists them all.

| Flag | What it does |
|---|---|
| `-seed N` | World seed (terrain, spots, starts). Default 1. |
| `-ai=false` | No computer opponents. |
| `-mute` | Start with audio off. |
| `-look low\|high\|classic` | Graphics quality for this run, whatever Settings say. Classic is the simple look from before the graphics upgrade. |
| `-window 1920x1200` | The window's size. |
| `-fog=false` | Show the whole map. |
| `-bodies N` | The usual planets and moons, 1 to 4. |
| `-planets N` | A new solar system of 1 to 16 planets and moons, made from the seed. |
| `-planet FILE` | Play in a designed solar system: a saved file, `docs/planets/highlands.json`, or a premade one by name, like `"Four Worlds"`. |
| `-meeting-point URL` | How join codes work; see [docs/MEETING-POINT.md](docs/MEETING-POINT.md). |

With `-planet`, and with nearly every flag below, the game skips the main menu and starts at once.

<details>
<summary>Flags for pictures, clips and speed tests</summary>

| Flag | What it does |
|---|---|
| `-screenshot out.png` | Render a few frames (`-frames`, default 30), save a PNG and exit. |
| `-yaw -pitch -dist` | Initial camera angles (radians) and distance (planet radii). |
| `-demo-menu NAME` | With `-screenshot`: show the main menu (`main`), Multiplayer (`online`), match setup (`setup`, `setup-eight` and others), the lobby (`lobby`, `lobby-guest`) the list of solar systems (`systems`, `systems-premade`) or their designer (`designer`, `designer-map`, `designer-gallery`, `designer-select` and others). |
| `-starts 1,3` | With `-planets` or `-planet`: the planets to start on, or `all`. `-landing` lets you choose one, `-start-on 3,1` says who starts where. |
| `-landing` | Without the menu: start with the landing phase, as after Play. |
| `-teams 1122` | With `-demo-players`: the players' teams, a digit each, or `1,1,12` or `4x8` (four teams of eight). |
| `-demo-land-at SEC` | With `-landing`: player 1 takes the marked spot after this many seconds and the allies a little before, for a clip of the drop. |
| `-demo-players N` | Players when the game starts without the setup screen, 2 to 32. |
| `-demo-colors` | With `-screenshot -demo-players 4 -fog=false`: AI plays every side until all players' units are near one spot, camera aimed at it. |
| `-demo-stage NAME` | With `-ai=false -fog=false`: a staged scene, such as `titans`, `seabattle`, `nuke`, `storm`, `airlift` or `gate` (`-h` has the whole list). |
| `-demo-match MIN` | Watch the AI play every side, from this many minutes in; the camera follows the fighting. |
| `-record DIR` | Save `-frames` frames as PNGs, 60 for each second of the game, for a clip. |
| `-horde tiny\|large\|titans` | Speed test: a battle of 1,000 small units, 200 large ones or 1,000 titan-size ones. With `-perf SECONDS` it times every frame, says where the time went and quits ([docs/measure/MEASURE.md](docs/measure/MEASURE.md)). |
| `-demo-battle` | With `-screenshot`: AI plays both sides, then the game's biggest fight is replayed and the camera aimed at it. |
| `-demo-factory` | With `-screenshot`: build a bot factory, queue units, show it selected. |
| `-demo-builders` | With `-screenshot`: a bot factory builds a fabricator, then all own mobile units are selected (build menu with Commander and Bot Fabricator tabs). |
| `-demo-fab def` | With `-screenshot`: put this def by player 1's commander and select only it, for its build menu, such as `fab_bot_adv`. |
| `-demo-holograms` | With `-screenshot`: the commander queues 5 energy plants in a row and is shown selected while building the first. |
| `-demo-beams full\|low` | With `-screenshot`: commander, two assisting fabricators and a factory all building, at 100% or below 60% efficiency. |
| `-demo-aim` | With `-screenshot`: three tanks drive past an enemy factory and heavy bot while their turrets and a defense turret track them. |
| `-demo-selection N` | With `-screenshot`: N combat units (tanks, raiders, heavies, scouts) plus 2 bot fabricators, an air fabricator and a bot factory next to the commander, every own unit selected. Try `-dist 1.7`. |
| `-demo-orders N` | With `-screenshot`: units with orders next to the commander, selected: a raider with 4 queued waypoints, a group of N tanks, an attack and an attack-move. Above 6, every tank queues 2 more waypoints (stress test). Try `-dist 1.75`. |
| `-demo-patrol on` | With `-screenshot`: the commander patrols a circle around itself and a second patrol circle is held mid-drag beside it, with the order buttons shown. |
| `-demo-place DEF -demo-target metal\|water\|land` | With `-screenshot`: show the placement ghost for a structure. |
| `-demo-gameover victory\|defeat\|draw` | With `-screenshot`: capture the game-over overlay. |
| `-demo-orbital` | With `-screenshot`: build a launcher, then 3 orbital fighters and a laser satellite are spawned in orbit over it. |
| `-demo-shots` | With `-screenshot -ai=false -dist 1.35`: a turret, a tank, a heavy bot and the commander fire a volley at unarmed targets, so the shots show leaving the barrels. |
| `-demo-lineup` | Show every unit and structure model side by side (orbit/zoom to inspect; works with `-screenshot`). |
| `-demo-transfer transit\|landed\|ready` | With `-screenshot`: show a lander in flight, landed, or ready. |
| `-demo-pause menu\|general\|graphics\|audio\|controls\|gameplay` | With `-screenshot`: open the pause menu or a Settings tab. |
| `-demo-graphs end\|page` | The computer plays every side to the end first (some ten seconds), then: how it ended, or the page of graphs. With `-demo-players 2` to `4` and `-fog=false`. |
| `-settings-tour` | Go through the settings by itself, print the slowest frame at each stop and quit. On the main menu, or in a match with `-horde` or `-demo-match`. |
| `-settings PATH` | Use this settings file. Screenshots use the defaults unless this is set. |
| `-moon=false` | One-planet world (the moon is on by default). |
| `-focus N` | Start with the camera on body N. |
| `-fakeunits N` | Client-only stress test: draw N fake units of every chassis. |

</details>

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
go run ./cmd/simbench -seeds 1-20 -ticks 40000 -styles rusher,balanced -quiet 0,5 # styles, and minutes before the first attack
go run ./cmd/simbench -players 4 -teams 1122 -seeds 1-10 -ticks 48000 -bounty 0.25 -sudden # with bounties and sudden death
go run ./cmd/simbench -seeds 1-10 -limit 1           # without titans (2: without missiles, up to 6)
go run ./cmd/simbench -planet docs/planets/highlands.json -ai 1,2 # on a designed planet
go run ./cmd/simbench -players 4 -seeds 1-20 -ticks 40000 # the same with 4 AIs in each game
```

Other flags: `-seed N`, `-freq N` (geodesic frequency, 10·N²+2 cells; default 45), `-subdiv N` (old icosphere level instead), `-moon=false`.

### Headless matches over the network (`cmd/netbench`)

`netbench` plays a match between separate processes, on one computer or several. Every copy must print the same states.

```sh
go run ./cmd/netbench -host 127.0.0.1:7777 -interval 1ms     # hosts, faster than real time
go run ./cmd/netbench -join 127.0.0.1:7777 -lag 40ms         # in another terminal; -cut 3000 breaks its connection, -watch only watches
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
| `cmd/game/` | The game: window and loop, simulation and client glued together |
| `cmd/simbench/` | The simulation without a window: stats, state hash, AI against AI |
| `cmd/netbench/`, `cmd/meetpoint/` | Whole matches between processes; the optional server for join codes |
| `cmd/appicon/` | Draws the Mac app's icon |
| `internal/protocol/` | The contract: `Command` and `Snapshot`, plain data shared by simulation and client |
| `internal/sim/` | The deterministic simulation (never imports raylib): units, movement, economy, building, combat |
| `internal/sim/defs`, `econ`, `nav`, `planet`, `mathx` | The table of units and buildings, the economy's math, A* pathfinding, terrain, vectors |
| `internal/geo/`, `placement/`, `vision/` | Rules that simulation, client and AI share: finding places on a planet, where one can build, who sees what |
| `internal/planetspec/` | Designed solar systems |
| `internal/ai/` | The computer opponent: snapshot in, commands out |
| `internal/client/` | Rendering, camera, input, interface and sound (the only package that imports raylib) |
| `internal/lessons/` | The matches the tutorial is played in |
| `internal/client/lookgen/` | Makes the models, textures and ground |
| `internal/netplay/`, `netmatch/`, `connect/`, `nostr/`, `meet/` | Multiplayer: the shared clock and orders, the match, connections and join codes |
| `internal/horde/` | The big battles of the speed test |
| `scripts/` | The Mac app and the downloads |
| `docs/` | Architecture, task list, development log, workflow, pictures |

Data flow: client sends `[]protocol.Command` to `sim.Step()`, which produces a
`protocol.Snapshot` for the client to render. The sim never calls the client. It runs at 20 ticks a second and gives
the same match for the same seed and orders on every computer, which is what multiplayer rests on: only orders are sent.
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) describes the design as built.

## How it was built

Orbitfall is an honors project. It began as a 36-hour sprint in early December 2026 with
[Claude Code](https://claude.com/claude-code) as the main developer and Ihsan as architect, reviewer and integrator, and
has kept growing since. Claude wrote almost all of the code; Ihsan sets the direction and the rules ([CLAUDE.md](CLAUDE.md)),
plays, and decides. Every task runs in its own session and branch and ends with a pull request to `main`, after
`gofmt`, `go vet`, `go test` and repeated runs of the simulation that must give the same result.

The process and its lessons are in [docs/WORKFLOW.md](docs/WORKFLOW.md), and [docs/DEVLOG.md](docs/DEVLOG.md) is the
honest log of every task: what worked, what went wrong, and how the human steered.

## Status

The game is complete enough to play from the menu to the victory screen, alone or with others, and still changes every
few days. What it doesn't have yet:

- In multiplayer: players whose networks don't allow a
  direct connection can't use join codes without [a meeting point](docs/MEETING-POINT.md).
- Only a long or rich match gives the computer opponent the income for missiles.
- Low quality has not been tried on a weak computer yet.

The full list, with every open follow-up, is [docs/TASKS.md](docs/TASKS.md). Numbers that had to be guessed are in
[ASKS.md](ASKS.md).
