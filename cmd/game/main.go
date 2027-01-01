// Command game runs Orbitfall: a local sim glued to the raylib client.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/notice"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

func init() {
	// Raylib/OpenGL must stay on the main thread (macOS crashes otherwise).
	runtime.LockOSThread()
}

func main() {
	seed := flag.Uint64("seed", 1, "world seed")
	shot := flag.String("screenshot", "", "render a few frames, save a PNG to this path, and exit")
	yaw := flag.Float64("yaw", 0, "initial camera yaw in radians (0 = default)")
	pitch := flag.Float64("pitch", 0, "initial camera pitch in radians (0 = default)")
	dist := flag.Float64("dist", 0, "initial camera distance in planet radii (0 = default)")
	tilt := flag.Float64("tilt", 0, "least camera tilt off straight down in degrees (0 = by its height, as in Titans)")
	frames := flag.Int("frames", 30, "with -screenshot: frames to render before saving")
	demoPlace := flag.String("demo-place", "", "with -screenshot: select own units and place this structure def")
	demoTarget := flag.String("demo-target", "", "with -screenshot: put the cursor on a 'metal' spot, 'water' or 'land'")
	demoTip := flag.String("demo-tooltip", "", "with -screenshot: put the cursor on the build or factory tile of this def ID to show its tooltip (U6)")
	demoFac := flag.Bool("demo-factory", false, "with -screenshot: commander builds a bot factory, it queues units, and it is shown selected")
	demoFacN := flag.Int("demo-factories", 1, "with -demo-factory: how many bot factories to build (2+ shows the multi-factory panel)")
	demoFacU := flag.Bool("demo-factory-unfinished", false, "with -screenshot: commander half-builds a bot factory, 3 raiders are queued on it, and it is shown selected (G3)")
	demoBuild := flag.Bool("demo-builders", false, "with -screenshot: a bot factory builds a fabricator, then every own mobile unit is selected (build menu with a tab per builder type)")
	demoBeam := flag.String("demo-beams", "", "with -screenshot: commander, two assisting fabricators and a factory all building (V4 build beams): 'full' (100% efficiency) or 'low' (metal stalled, below 60%)")
	demoHolo := flag.Bool("demo-holograms", false, "with -screenshot: commander queues 5 energy plants, the first is under construction, commander selected (V3 build-queue holograms)")
	demoBattle := flag.Bool("demo-battle", false, "with -screenshot: AI plays both sides, the game's biggest fight is replayed, camera aimed at it")
	demoShot := flag.Bool("demo-shots", false, "with -screenshot -ai=false: a turret, tank, heavy bot and the commander fire a volley at unarmed targets, camera side-on so the shots show leaving the barrels (C1)")
	demoAirF := flag.Bool("demo-air", false, "with -screenshot: raiders and air units gather at one rally point, camera tilted so the air altitude shows (G4)")
	demoBoxF := flag.String("demo-box", "", "with -screenshot: tanks and fabricators by the commander, selected as a drag box would (G10): 'before' (every mobile unit) or 'after' (combat/support majority), 'drag' (a drag box held over units and a factory, with the live preview, U7)")
	demoOrd := flag.Int("demo-orders", 0, "with -screenshot: spawn units with order queues next to the commander and select them (V2 order lines): a raider with 4 waypoints, a group of this many tanks, an attack and an attack-move; above 6 every tank also queues 2 more waypoints (stress test)")
	demoOrb := flag.Bool("demo-orbital", false, "with -screenshot: commander builds an orbital launcher, orbital units are spawned over it and shown selected")
	demoOver := flag.String("demo-gameover", "", "with -screenshot: end the game before the window opens: 'victory', 'defeat' or 'draw' for player 1")
	demoXfer := flag.String("demo-transfer", "", "with -screenshot: a lander flies to the moon: 'transit' (halfway, home view) , 'landed' (fabricator building on the moon; add -focus 2) or 'ready' (lander built, not sent: with -focus 2 -demo-target water|land shows the landing preview)")
	lineup := flag.Bool("demo-lineup", false, "show every unit and structure model side by side instead of the game (works with -screenshot)")
	demoLegend := flag.Bool("demo-iconlegend", false, "show every strategic icon with its name in both team colors (I2; works with -screenshot)")
	demoAimF := flag.Bool("demo-aim", false, "with -screenshot: three tanks drive past two enemy bots while their turrets and a defense turret track them (A2)")
	demoAnim := flag.Bool("demo-anim", false, "the model lineup, animated: units walk, drive, bank, build and fire in place (A4; works with -screenshot, -frames picks the moment)")
	fake := flag.Int("fakeunits", 0, "client-only stress test: draw this many fake units of every chassis")
	mute := flag.Bool("mute", false, "no sound or music (AU1)")
	useAI := flag.Bool("ai", true, "the other players are controlled by the computer opponent")
	moon := flag.Bool("moon", true, "add the second body (moon, body 2) orbiting the home planet")
	sun := flag.Bool("sun", true, "the home planet orbits the sun at the system origin (S1); -sun=false keeps it still")
	focus := flag.Int("focus", 0, "body the camera starts on (0 = the home planet; Tab cycles in game)")
	demoSel := flag.Int("demo-selection", 0, "with -screenshot: spawn this many combat units (tanks, raiders, heavies, scouts) plus 2 bot fabricators, an air fabricator and a bot factory next to the commander, and select every own unit (U4 selection panel)")
	demoDel := flag.Bool("demo-delete", false, "with -screenshot: open the delete-structures confirmation for the selection's own structures (combine with -demo-factory) (G9)")
	demoPause := flag.String("demo-pause", "", "with -screenshot: open the pause menu ('menu') or a Settings tab ('general', 'graphics', 'animation', 'effects', 'audio', 'controls', 'gameplay')")
	demoGhost := flag.String("demo-ghosts", "", "with -screenshot: a scout sees a cluster of enemy structures ('seen'), then walks away so they become ghosts ('ghost'); 'before' is 'ghost' with ghosts hidden, as before G8 (use -ai=false)")
	fog := flag.Bool("fog", true, "fog of war: show only what player 1's team sees (false = reveal the whole map)")
	settingsPath := flag.String("settings", "", "settings file (default: <user config dir>/orbitfall/settings.json; screenshots use defaults unless this is set)")
	demoSys := flag.Bool("demo-system", false, "frame the whole home orbit around the sun, with orbit rings (S1; works with -screenshot)")
	demoSunF := flag.Float64("demo-sun", -1, "with -screenshot: put the sun this many degrees from the zenith of player 1's commander (0 overhead, 85 terminator, 120 night; L1/S2)")
	demoEcl := flag.Bool("demo-eclipse", false, "with -screenshot: run (commands only) to the next tick the moon's shadow falls on the home planet and aim the camera at it from the sun's side (S1; use -ai=false)")
	demoCam := flag.String("demo-cam3", "", "with -demo-system -screenshot: 'pan' (target moved off the sun) or 'focus' (free camera zoomed onto the moon, which takes focus) (CAM3)")
	flag.Parse()

	// Settings (U1) are client-only. Screenshots use the defaults so they
	// don't depend on the machine, unless -settings names a file.
	if *settingsPath == "" && *shot == "" {
		if p, err := client.DefaultSettingsPath(); err == nil {
			*settingsPath = p
		} else {
			fmt.Println("settings: no user config dir, using defaults:", err)
		}
	}

	if err := loadFlagPlanet(*seed); err != nil {
		fmt.Fprintf(os.Stderr, "-planet %s: %v\n", *planetFile, err)
		os.Exit(2)
	}
	if err := cmp.Or(makeFlagPlanets(*seed), markStarts()); err != nil { // demoplanets.go, demostarts.go
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	world, game, terrain := newGame(*seed, *useAI, *moon, *sun)

	// -demo-factory runs the game forward (commands only) before the window
	// opens, then aims the camera at the finished factory unless -yaw/-pitch say otherwise.
	if *demoFac && *shot != "" {
		if dir, ok := demoFactory(world, game, *demoFacN); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-factory-unfinished (G3) stops while the factory is half built,
	// with 3 raiders queued on it.
	if *demoFacU && *shot != "" {
		if dir, ok := demoUnfinishedFactory(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-builders does the same, then waits for a fabricator, so the
	// capture shows the build menu with a Commander and a Bot Fabricator tab.
	if *demoBuild && *shot != "" {
		if dir, ok := demoBuilders(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-beams runs the game forward (commands only) until every builder
	// is beaming at the asked-for efficiency, then aims the camera at the base.
	if *demoBeam != "" && *shot != "" {
		if dir, ok := demoBeams(world, game, *demoBeam); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-holograms queues 5 energy plants on the commander (commands
	// only) and runs until the first is under construction.
	if *demoHolo && *shot != "" {
		if dir, ok := demoHolograms(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-battle plays AI vs AI (commands only), finds the game's biggest
	// fight, replays a fresh world to it, and aims the camera at it unless
	// -yaw/-pitch say otherwise. If it finds no fight it exits non-zero
	// (runDemoBattle prints why) rather than saving an unaimed capture.
	if home, found := homeTerrain(terrain); *demoBattle && *shot != "" && found {
		newWorld := func() (*sim.World, client.Sim) {
			w, g, _ := newGame(*seed, *useAI, *moon, *sun)
			return w, g
		}
		w, g, dir, ok := runDemoBattle(newWorld, home, demoBattleMinShots)
		if !ok {
			fmt.Fprintln(os.Stderr, "demo-battle: failed, no screenshot saved")
			os.Exit(1)
		}
		world, game = w, g
		if *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
			if *dist == 0 {
				*dist = 1.3
			}
		}
	}

	// -demo-colors plays every side until all players' units are near one
	// spot, then aims the camera at it (demoplayers.go).
	if *demoColors && *shot != "" {
		g, dir, ok := runDemoColors(world, terrain)
		if game = g; ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-shots spawns shooters and targets beside the commander and runs
	// until a volley has just been fired, then looks along the row.
	if *demoShot && *shot != "" {
		if dir, ok := demoShots(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-air runs the game forward (commands only) until raiders and air
	// units have gathered at one point, then aims the camera so that point
	// sits near the planet's limb at the default zoom.
	if *demoAirF && *shot != "" {
		if dir, ok := demoAir(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-aim spawns tanks, a defense turret and enemy bots next to each
	// other and starts the tanks driving past the bots (A2 turret aim).
	if *demoAimF && *shot != "" {
		if dir, ok := demoAim(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
			if *dist == 0 {
				*dist = 1.3
			}
		}
	}

	if *demoBoxF != "" && *shot != "" {
		if dir, ok := demoBox(world, game, *demoBoxF == "drag"); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
			if *dist == 0 {
				*dist = 1.3
			}
		}
	}

	// -demo-orders spawns units next to the commander and gives them orders
	// (commands), then aims the camera at them.
	if *demoOrd > 0 && *shot != "" {
		if dir, ok := demoOrders(world, game, *demoOrd); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-orbital builds a launcher (a command), spawns orbital units over
	// it, then aims the camera past them so their altitude shows.
	if *demoOrb && *shot != "" {
		if dir, ok := demoOrbital(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
			if *dist == 0 {
				*dist = 2.2
			}
		}
	}

	// -demo-transfer runs the game forward (commands only) until player 1's
	// lander is halfway to the moon ("transit") or has landed there ("landed").
	if *demoXfer != "" && *shot != "" {
		if dir, ok := demoTransfer(world, game, *demoXfer); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
			if *dist == 0 && *demoXfer == "transit" {
				*dist = 10
			}
		}
	}

	// -demo-selection spawns a mixed army next to the commander (U4); the
	// client selects every own unit.
	if *demoSel > 0 && *shot != "" {
		if dir, ok := demoSelection(world, game, *demoSel); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	if *demoEngine != "" { // demoengine.go
		stageEngine(world, game, focus)
	}

	if home, found := homeTerrain(terrain); found { // -demo-stage (demostage.go)
		stageDemo(world, game, home)
		game = laterOrders(game) // demoburner.go
		if stageView != nil && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(stageView.Z, stageView.X), math.Asin(stageView.Y)
		}
	}

	if *tripsFlag > 0 { // demotrips.go
		g, dir := stageTrips(world, game)
		if game = g; *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-gameover kills commanders directly (screenshot only) so the
	// overlay can be captured, and aims the camera at player 1's start.
	if *demoOver != "" && *shot != "" {
		if dir, ok := demoGameOver(world, game, *demoOver); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	if *demoFab != "" && *shot != "" { // demofab.go
		if dir, ok := stageFab(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	if *demoArea != "" && *shot != "" { // demoarea.go
		if dir, ok := stageArea(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-eclipse steps to the next solar eclipse and looks at it from the sun's side.
	if *demoEcl && *shot != "" {
		if dir, ok := demoEclipse(world, game); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
	}

	// -demo-ghosts spawns enemy structures and a scout beside them, then
	// walks the scout away so they become ghosts (G8).
	view := playerView(game, *fog)
	if *demoGhost != "" && *shot != "" {
		if dir, ok := demoGhosts(world, game, *demoGhost); ok && *yaw == 0 && *pitch == 0 {
			*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
		}
		if *demoGhost == "before" {
			view = noGhosts{view}
		}
	}

	view = stageRules(world, view) // demorules.go
	landLater(world)               // demolanding.go

	// G11: a plain `go run ./cmd/game` starts on the main menu, over an
	// AI-vs-AI battle; demo and screenshot runs skip it.
	match, spectate := gameConfig(*seed, *moon, *sun), false
	var warOne client.GameSetup // the match, if it is one of a war (ofWar)
	menuBattle := func() (client.Sim, []protocol.TerrainData) {
		w, _, td := newGame(*seed, false, *moon, *sun)
		return bothAI(w, td), td
	}
	menu := !menuSkipped() || *demoMenu != "" || *demoTour // demomenu.go, demotour.go
	if menu {
		view, terrain = menuBattle()
	}

	if *lookScene != "" {
		if stageLook(world, game); laterCmds != nil { // demolook.go
			view = &later{Sim: view}
		}
	}
	if *lookMatch > 0 {
		view = stageMatch(world, terrain)
		lookAtStyle(world, yaw, pitch) // demostyles.go
	}
	if *demoWar > 0 {
		view, terrain = demoWarMatch(*fog) // war.go
	} else if *demoFight > 0 {
		view, terrain = demoFightMatch(*fog)
	}
	if *demoGraphs != "" {
		view = playedOut(world, terrain) // demographs.go
	}
	if *hordeKind != "" {
		view = stageHorde(world, terrain, *fog) // demohorde.go
	}
	if *tightFlag != "" {
		view = stageTight(world, terrain, *fog) // demotight.go
	}
	winW, winH := openSize() // demosize.go
	cfg := client.Config{
		Width: winW, Height: winH, Title: "Orbitfall", TickRate: sim.TickRate,
		ScreenshotPath: *shot, ScreenshotFrames: *frames, Audio: *shot == "" && !*mute, CamYaw: *yaw, CamPitch: *pitch, CamDist: *dist, CamTilt: *tilt, FakeUnits: *fake,
		Focus:      protocol.BodyID(*focus),
		SystemView: *demoSys, DemoCam: *demoCam, DemoSunAngle: *demoSunF,
		DemoTooltip: protocol.DefID(*demoTip),
		DemoPlace:   protocol.DefID(*demoPlace), DemoTarget: *demoTarget, DemoFactory: *demoFac || *demoFacU, DemoOrbital: *demoOrb,
		DemoBuilders:   *demoBuild,
		DemoSelect:     protocol.DefID(*demoFab),
		DemoOrders:     *demoOrd > 0,
		DemoBox:        *demoBoxF,
		DemoPause:      *demoPause,
		DemoDelete:     *demoDel,
		DemoGraphs:     *demoGraphs == "page",
		SettingsPath:   *settingsPath,
		SettingsTour:   *settingsTour,
		DemoLineup:     *lineup || *demoAnim,
		DemoIconLegend: *demoLegend,
		DemoAnim:       *demoAnim,
		// Enter on the game-over screen: a fresh world with the same setup.
		Restart: func() client.Sim {
			if s, _, ok := ofWar(warOne, *fog); ok { // war.go
				return s
			}
			w, g, td := newMatch(match, *useAI)
			if spectate {
				g = bothAI(w, td)
			}
			return withOwn(playerView(g, *fog && !spectate), w)
		},
		MainMenu: menu,
		DemoMenu: *demoMenu,
		NewGame: func(st client.GameSetup) (client.Sim, []protocol.TerrainData) {
			warOne = st
			if s, td, ok := ofWar(st, *fog); ok {
				return s, td
			}
			match, spectate = setupConfig(st, *sun), st.Spectate()
			*seed, *moon, *bodies = match.Seed, match.Moon, match.Bodies // the menu battle after this match uses the same world
			w, g, td := newMatch(match, *useAI)
			if spectate {
				g = bothAI(w, td)
			}
			return withOwn(playerView(g, *fog && !spectate), w), td
		},
		MenuBackground: menuBattle,
		Replay: func(st client.GameSetup, players []netplay.Player) (client.Sim, []protocol.TerrainData) {
			return matchAgain(st, players, *useAI, *sun) // online.go
		},
		Lesson: func(id string) client.LessonMatch { return lessonMatch(id, *fog) }, // tutorial.go
		PreviewPlanet: func(st client.GameSetup, body protocol.BodyID) func() (protocol.TerrainData, error) {
			cfg := setupConfig(st, *sun) // reads flags that NewGame changes
			if body > 1 {
				return func() (protocol.TerrainData, error) { td, _ := sim.PreviewMoon(cfg, body); return td, nil }
			}
			return func() (protocol.TerrainData, error) { return sim.Preview(cfg) }
		},
	}
	cfg.PlanetPicture = sim.Picture
	setupOnline(&cfg) // online.go
	setupLook(&cfg)   // demolook.go
	lookAtTight(&cfg) // demotight.go
	setupFilm(&cfg)   // demofilm.go
	defer setupPerf(&cfg)()
	app := client.New(cfg, view, terrain, hordeCatalog(world.DefCatalog()))
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if !menuSkipped() { // a click on the game, not a script: nobody reads what it prints
			notice.Show("Orbitfall", err.Error())
		}
		os.Exit(1)
	}
}

// menuSkipped reports whether any flag other than -seed/-ai/-moon/-sun/-fog/-settings
// was set (a demo, screenshot or camera flag): those runs skip the main menu (G11).
func menuSkipped() bool {
	skip := false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "seed", "ai", "moon", "bodies", "sun", "fog", "settings", "look", "look-scale", "fast", "mute", "window", "meeting-point", "online-interval", "online-autoplay", "settings-tour":
		default:
			skip = true
		}
	})
	return skip
}

// bothAI is a game where the AI plays every side of w (spectating, G11).
func bothAI(w *sim.World, terrain []protocol.TerrainData) client.Sim {
	home, ok := homeTerrain(terrain)
	if !ok {
		return w
	}
	var ais []*ai.Player
	cfg := w.Config()
	for _, p := range w.Players {
		ais = append(ais, ai.New(p.ID, home).At(cfg.Levels).Playing(cfg.Styles, cfg.FirstAttacks).Landing(cfg.Land).Without(cfg.LockedFor(p.ID)))
	}
	return ai.NewDriver(w, ais...)
}

// homeTerrain is the terrain of body 1, where every player starts.
func homeTerrain(terrain []protocol.TerrainData) (protocol.TerrainData, bool) {
	for _, td := range terrain {
		if td.Body == 1 {
			return td, true
		}
	}
	return protocol.TerrainData{}, false
}

// localPlayer is the player the window controls, except in a match that somebody
// else hosts.
const localPlayer protocol.PlayerID = 1

// fogView is the client's view of the game under fog of war (G7): Snapshot
// returns what you's team sees (sim.World.SnapshotFor), so hidden
// enemies never reach the client. Once the local player can no longer play
// (eliminated with all allies, or the game is over) it reveals the whole map, as a spectator.
type fogView struct {
	client.Sim
	view ai.ViewSource
	you  protocol.PlayerID
	all  *bool              // lifted for good, in a sandbox
	own  []protocol.DefInfo // what the player's things are like in this match, nil = the usual
}

// Own is the player's own catalog.
func (f fogView) Own() []protocol.DefInfo { return f.own }

// SeeAll lifts the fog, or brings it back.
func (f fogView) SeeAll(on bool) { *f.all = on }

// playerView wraps game in a fogView when fog is on and game can filter
// (sim.World and ai.Driver both can); otherwise it returns game unchanged.
func playerView(game client.Sim, fog bool) client.Sim {
	vs, ok := game.(ai.ViewSource)
	if !fog || !ok {
		return game
	}
	return fogView{game, vs, localPlayer, new(bool), nil}
}

// withOwn is view, telling the client what can be built in w.
func withOwn(view client.Sim, w *sim.World) client.Sim {
	if f, ok := view.(fogView); ok {
		f.own = w.CatalogFor(localPlayer)
		return f
	}
	return view
}

// Hash is the state of the world, whoever sees how much of it.
func (f fogView) Hash() uint64 {
	if h, ok := f.view.(interface{ Hash() uint64 }); ok {
		return h.Hash()
	}
	return 0
}

// sideAlive reports whether you, or an ally, are still in the match. Who sees
// everything could tell an ally who still plays.
func sideAlive(s protocol.Snapshot, you protocol.PlayerID) bool {
	i := slices.IndexFunc(s.Players, func(p protocol.PlayerState) bool { return p.ID == you })
	return i >= 0 && slices.ContainsFunc(s.Players, func(p protocol.PlayerState) bool {
		return p.Alive && (p.ID == you || p.Team != 0 && p.Team == s.Players[i].Team)
	})
}

func (f fogView) Snapshot() protocol.Snapshot {
	if *f.all {
		return f.Sim.Snapshot()
	}
	s := f.view.SnapshotFor(f.you)
	if s.GameOver || !sideAlive(s, f.you) {
		return f.Sim.Snapshot()
	}
	return s
}
