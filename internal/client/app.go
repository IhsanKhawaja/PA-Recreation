// Package client renders the game and turns input into protocol.Commands.
// It is the only package that imports raylib, and it never imports the sim:
// it sees the world only through protocol.Snapshot and protocol.TerrainData.
package client

import (
	"errors"
	"fmt"
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Sim is what the client needs from a simulation (a local World now, a network proxy later).
type Sim interface {
	Step(cmds []protocol.Command)
	Snapshot() protocol.Snapshot
}

// Config holds client settings.
type Config struct {
	Width, Height int32
	Title         string
	TickRate      int // sim ticks per second

	// ScreenshotPath, if set, renders ScreenshotFrames frames, saves a PNG
	// there, and exits. Used for headless-ish visual self-checks.
	ScreenshotPath   string
	ScreenshotFrames int
	// Audio opens the audio device for sound and music (AU1). Off for
	// screenshots, tests and -mute.
	Audio            bool
	CamYaw, CamPitch float64 // initial camera angles when non-zero
	CamDist          float64 // initial camera distance in planet radii when non-zero
	CamTilt          float64 // initial camera tilt in degrees when non-zero (CAM2)
	DemoCam          string  // with SystemView: 'pan' or 'focus' stage the CAM3 free camera
	// SystemView (-demo-system, S1) frames the whole home orbit around the
	// sun, with orbit rings, instead of the focused body.
	SystemView bool
	// DemoSunAngle (-demo-sun, L1/S2) is set to degrees >= 0 to put the sun
	// that far from the zenith of player 1's commander (0 overhead, ~85 at
	// the terminator, 120 night), for screenshots. Negative = the real sun.
	DemoSunAngle float64
	// Focus is the body the camera starts on (0 = the local player's start body).
	Focus protocol.BodyID

	// FakeUnits, if positive, appends that many client-only fake units of
	// every chassis to each snapshot (rendering stress test; see fake.go).
	FakeUnits int

	// DemoPlace and DemoTarget script a screenshot: with DemoPlace set the
	// local units are selected and DemoPlace is being placed; DemoTarget
	// ("metal", "water" or "land") moves the cursor onto such a spot.
	DemoPlace  protocol.DefID
	DemoTarget string
	// DemoTooltip puts the cursor on the build or factory tile of this def (U6 screenshots).
	DemoTooltip protocol.DefID
	// DemoFactory selects only the local player's finished factories, so the
	// capture shows the factory panel (cmd/game builds one first).
	DemoFactory bool
	// DemoOrbital selects only the local player's orbital units (cmd/game
	// builds an orbital launcher and some orbital units first).
	DemoOrbital bool
	// DemoBuilders selects only the local player's mobile units (cmd/game
	// has a factory build a fabricator first), so the build menu shows one
	// tab per builder type.
	DemoBuilders bool
	DemoSelect   protocol.DefID // selects only units of this def (cmd/game -demo-fab)
	// DemoOrders selects only the local player's units that have orders
	// (V2 order lines; cmd/game -demo-orders gives some units orders first).
	DemoOrders bool
	// DemoBox selects the local mobile units as a drag box would (G10):
	// "before" keeps every one, "after" applies the combat/support majority.
	DemoBox string
	// DemoPause, in screenshot mode, opens the pause menu ("menu") or a
	// Settings tab ("general", "graphics", "audio", "controls", "gameplay")
	// after a few frames (U1).
	DemoPause string
	// DemoDelete, in screenshot mode, opens the delete-structures dialog for
	// the selection's own structures (G9; cmd/game -demo-delete).
	DemoDelete bool
	// DemoGraphs opens the page of graphs of a match that is over (graphs.go).
	DemoGraphs bool

	// FakeDetailed makes the fake units light tanks and vehicle factories only.
	FakeDetailed bool
	// Look, when set, overrides the Quality setting: "classic", "low" or
	// "high" (graphics.go).
	Look string
	// DemoQuality, in screenshot mode, switches through these qualities, one
	// every 10 frames, and prints how long each took to load (graphics.go).
	DemoQuality []string
	// Perf times every frame of a run and then quits (perf.go); nil = off.
	Perf *PerfConfig
	// DemoMatch lets the camera follow the fighting (lookdirector.go).
	DemoMatch bool
	// Effects are the animations and effects of this run instead of the settings'
	// (effects.go); nil = as the settings have them.
	Effects map[string]string
	// LookScale is how many scene pixels High draws per window pixel, each way.
	LookScale float64
	// LookShot stages a camera for look pictures (lookstage.go): "", "tank",
	// "factory", "base" or "rts"; "clip" moves through them.
	LookShot string
	// Clean hides every panel, ring and label, for pictures of the world.
	Clean bool
	// RecordDir saves every frame there as a numbered PNG, with the game
	// advancing exactly 1/60 s per frame, so a clip is smooth however slowly
	// it was drawn.
	RecordDir string
	// DemoTour goes from the main menu into a match by itself (tour.go).
	DemoTour bool
	Film     *FilmConfig // film.go
	// DemoAlert is the frame in which the pointer clicks the newest alert, 0 = never (tour.go).
	DemoAlert int
	// DemoCamera moves the camera about by itself, with RecordDir (camhand.go).
	DemoCamera bool
	// DemoPings has allies ping, and with RecordDir a hand that clicks them (demopings.go).
	DemoPings bool
	// RecordFrom: with RecordDir or ScreenshotPath, run this many frames of
	// 1/60 s first without drawing them.
	RecordFrom int
	// RecordEvery: with RecordDir, draw and save only every so many frames.
	RecordEvery int

	// SettingsPath is the settings file (U1, settings.go), loaded at startup
	// and saved on every change. "" = defaults, never saved (screenshots).
	SettingsPath string
	// SettingsTour goes through the settings by itself and times it (settingstour.go).
	SettingsTour bool
	// DemoLineup shows every catalog model side by side on a flat plane
	// instead of the game (lineup.go). Works with or without ScreenshotPath.
	DemoLineup bool
	// LineupSheet: with DemoLineup, save a close-up of every model in this folder and quit.
	LineupSheet string
	// DemoIconLegend shows every strategic icon with its name (iconlegend.go).
	DemoIconLegend bool
	// DemoAnim animates the lineup (A4): every model walks, drives, banks,
	// builds and fires in place (lineupPose). With ScreenshotPath the clock
	// is the frame number / 60, so -frames picks a repeatable moment.
	DemoAnim bool

	// Restart, if set, builds a fresh game (same seed, so the same terrain
	// and catalog) for Enter on the game-over screen. nil = no restart.
	Restart func() Sim

	// MainMenu (G11) starts on the main menu; the Sim passed to New is the
	// menu's background battle. NewGame builds the real game from the setup
	// screen; MenuBackground builds a fresh background battle for the
	// game-over "Return to menu" button (nil = no button).
	MainMenu bool
	// DemoMenu, with MainMenu in screenshot mode, opens the setup screen; see
	// mainMenu.demoSetup for the values.
	DemoMenu string
	NewGame  func(GameSetup) (Sim, []protocol.TerrainData)
	// Replay is NewGame's or OnlineGame's match as it began, with nothing
	// hidden, to watch it again (saves.go). players is nil for one against the
	// computer.
	Replay func(st GameSetup, players []netplay.Player) (Sim, []protocol.TerrainData)
	// PreviewPlanet is a planet NewGame would make, quickly: body 1 is the home
	// planet, with why a match on it wouldn't work, and the others are its moons
	// (planet designer, PD-2). It only prepares the work; what it returns does
	// it, on any goroutine.
	PreviewPlanet func(GameSetup, protocol.BodyID) func() (protocol.TerrainData, error)
	// PlanetPicture is a planet as it looks from far away, body 1 of its system if home, and
	// where on its orbit a match finds it, in degrees, for the system creator's map. Any
	// goroutine can call it. nil = the map shows plain dots.
	PlanetPicture  func(s planetspec.Spec, home bool) (protocol.TerrainData, float64)
	MenuBackground func() (Sim, []protocol.TerrainData)

	// Lesson makes the match of a tutorial lesson (tutorial.go), by its ID.
	// nil = no tutorial.
	Lesson func(id string) LessonMatch

	// Matches with other people (online.go). OnlineGame makes this computer's
	// copy of one, OnlineCheck is the same for two copies of the game that play
	// alike. MeetingPoint, if set, goes before the one in the settings, and
	// OnlineInterval is how long a tick takes in a match hosted here (0 = the
	// game's speed; for recordings).
	OnlineGame     OnlineGame
	OnlineCheck    func() string
	MeetingPoint   string
	OnlineDemo     string // demoonline.go
	OnlineLeave    uint64 // the tick at which it leaves the match
	OnlineInterval time.Duration
	// RecordTicks: with RecordDir, a match with other people is saved only
	// while its tick is in one of these ranges, as m000001.png and so on, and
	// the menus before it with the cursor in them. FilmFrom is the tick from
	// which the camera follows the fighting (0 = never).
	RecordTicks [][2]uint64
	FilmFrom    uint64
}

// App owns the window, camera and render state.
type App struct {
	sky         skybox // skyboxdraw.go (SK1)
	cfg         Config
	menu        mainMenu    // mainmenu.go (G11)
	tut         tutorial    // tutorialrun.go
	sand        sandState   // sandbox.go
	follow      camFollow   // camfollow.go
	war         warState    // war.go
	galaxy      galaxyState // galaxy.go
	net         *session    // a match with other people, or on the way into one (online.go); nil = none
	tip         *pendingTip // tooltip drawn on top of the HUD this frame (tooltipdraw.go, U6)
	sim         Sim
	terrain     []protocol.TerrainData
	planets     []*planetMesh
	broken      []*brokenBody // planets that are breaking or have broken (planetbreak.go)
	rough       *roughShader  // planetchunks.go
	belts       beltDrawer    // beltdraw.go
	burn        burnFX        // engineburn.go
	ram         ramAim        // ramdraw.go
	home, frame bodyFrame     // bodyturn.go: that of what the camera is over, and the one that is drawn in right now
	frameAlpha  float64
	jolt        mathx.Vec3 // how far the camera is shaken off its place this frame
	podSky      mathx.Vec3 // the side of the sky the commanders' pods come from (drop.go)
	podAt       uint64     // the tick the own one landed, 0 = it hasn't
	cam         OrbitCamera
	sys         systemCam // free system camera (CAM1, systemcam.go)
	glide       camGlide  // what the camera still has to do (camglide.go)
	flight      camFlight
	wheel       wheelSense
	zoomOn      planetGrab      // the ground that zooming in goes to
	zoomAt      screenPt        // and where the mouse was then
	slide       float64         // middle-drag in the system view: how far away what it holds is; 0 = nothing yet
	focus       protocol.BodyID // body the camera orbits; picking and selection see only it (focus.go)
	prev        protocol.Snapshot
	curr        protocol.Snapshot
	acc         float64 // seconds of sim time not yet stepped
	pending     []protocol.Command
	step        stepper // runs the sim's ticks (stepper.go)
	cellInfo    string
	hudIn       float64 // how far the match screen's top plate has come in, 0..1
	hudLow      float64 // the plates at the bottom, which come once the commander has landed; to 1.2
	demoPicked  bool    // demoSetup has chosen what is selected
	hover       hoverInfo

	catalog    map[protocol.DefID]protocol.DefInfo // static, from the sim at startup
	usual      map[protocol.DefID]protocol.DefInfo // in a match of the war: what everybody else's units are like (war.go)
	defOrder   []protocol.DefInfo                  // the same catalog in table order (no fakes)
	units      []unitView                          // this frame's interpolated units
	rockets    liftoffs                            // rockets (liftoff.go)
	leavers    []leaver                            // units on their way out of a factory (assembly.go)
	liftHint   int32                               // liftLocal
	doors      doorList                            // what others can disappear into, in the newest snapshot (combat.go)
	loadings   []loading                           // and down the hatch of a unit cannon
	hoverUnit  int                                 // index into units under the cursor, -1 if none
	blipPos    []mathx.Vec3                        // scratch: this frame's radar blips (blips.go, R5)
	ghosts     []ghostView                         // this frame's ghosts of enemy structures (ghosts.go, G8)
	wrecks     wreckScene                          // wreckage (wrecks.go, R6)
	hoverWreck *wreckView                          // the wreck under the cursor when nothing else is, for this frame
	hoverGhost int                                 // index into ghosts under the cursor (no unit hovered), -1 if none
	fakeTerr   fakeTerrain                         // ground + water lookup for fake units
	fakeHomes  []mathx.Vec3                        // fake units' home directions (fakeSlots)
	fakeBody   protocol.BodyID                     // body the fake units live on
	quality    Quality                             // what loadGraphics loaded
	director   *director
	film       *film          // film.go
	look       *lookRenderer  // Low and High (look.go); nil = Classic
	tourStop   int            // -look-shot tour: the stop it is at, from 1
	biomeAt    *[2]mathx.Vec3 // -look-shot biome:...: the place and the way to look
	across     acrossCam      // staged missile shot (acrossstage.go)
	lookCam    *rl.Camera3D   // overrides the camera in staged look shots
	lift       camLift        // camground.go
	low        lowAir         // lowair.go
	lookStage  *lookStage
	frameNo    int
	perf       *perfMeter
	frameDt    float64       // seconds the game moved on this frame; 0 while paused
	quit       bool          // Quit to Desktop in the pause menu
	restartReq bool          // Enter on the game-over screen, or Restart Match
	alerts     alertTracker  // AL1 (alerts.go)
	trial      speedTrial    // first launch: which quality (firstquality.go)
	pulses     []clickPulse  // where the orders just given landed (clickpulse.go)
	rec        *recording    // the match as it is noted, nil if it is not (saves.go)
	replay     *replaySim    // the saved match being watched (playagain.go)
	points     []pointed     // places allies show (ping.go)
	ping       pingState     // the own next one
	players    playerRow     // who plays, at the top left (playerlist.go)
	tipSpot    tipPlace      // tooltipdraw.go
	demoNext   time.Time     // demoonline.go
	idle       idleNote      // the line about builders and factories without work (hudraw.go)
	alertBoxes []alertBox    // the banners on screen, to click on (alertsdraw.go)
	landingAt  []zoneButton  // what went to a landing zone when it was drawn last (landingdraw.go)
	banner     screenRect    // the landing's, or the bar of a match being watched, last frame
	audio      audio         // AU1 sound (audio.go)
	settings   Settings      // player preferences (settings.go)
	keys       ActionMap     // keyboard bindings, from settings.Keys (actionmap.go)
	keeping    chan struct{} // closed when the last copy of the match under way is on disk (saves.go)
	tempo      tempo         // held, slower or faster (tempo.go)
	pause      pauseState    // pause menu / Settings panel (pausemenu.go); open = sim paused
	setTour    settingsTour  // settingstour.go
	pressed    []int32       // keys pressed this frame, not yet consumed
	light      *lighting
	atmo       *atmoRenderer // atmospheredraw.go (AT1); nil if the shader failed
	unitR      *unitRenderer
	icons      *iconSet     // cached 3D model renders, one per def: tooltips only (selectionpaneldraw.go, U4)
	overlay    overlayBatch // icons and health bars over the units (overlaybatch.go)
	trips      tripPaint    // tripsdraw.go
	stratIcons *stratIcons  // I1: 2D strategic icons (strategicicondraw.go): menus and zoomed-out view
	icon       farIcons     // which units have icons (icondistance.go)
	input      inputState   // selection, drag box, attack-move mode
	overFor    float64      // seconds since the match ended, or did for this player (gameover.go)
	overAt     uint64       // the tick it was decided at, 0 while it goes on
	graphsOn   bool         // the page of graphs after the match is open (graphs.go)
	outAt      uint64       // the tick the local player was out at, or the match was won: 0 before
	marks      bookmarks    // unit groups and camera spots (bookmarks.go)
	decals     markWork     // what is painted on the ground for the selection (marks.go)
	mini       miniMap      // the map in the corner (minimap.go)
	mapPaint   mapPainter   // and its picture (minimapdraw.go)
	pics       planetPics   // of designed planets (planetpics.go)
	orderPics  orderPainter // the order buttons' pictures (commandpaneldraw.go)
	kept       keptHeight   // bookmarks.go
	north      northTurn    // the view on its way to north up (north.go)
	combat     combatView   // projectiles, death/impact flashes (combatdraw.go)
	beams      []beam       // this frame's build beams (buildbeam.go); reused
	beamMats   []rl.Matrix  // their instance transforms; reused
	anim       animState    // unit animation state (anim.go)
	culled     cullKey      // what cullUnits last worked for

	// Fog of war shading (fog.go, G7).
	fogDone   bool   // the fog masks were built at least once
	fogBucket uint64 // Tick / vision.Interval of the last fog rebuild
	fogOff    bool   // the last rebuild saw an unfiltered snapshot (everything visible)
}

// hoverInfo is the terrain point under the mouse cursor this frame.
type hoverInfo struct {
	ok     bool
	planet *planetMesh
	local  mathx.Vec3 // planet-local hit point
	cell   int32
}

// maxStepsPerFrame bounds catch-up after a stall so the loop can't spiral.
const maxStepsPerFrame = 5

// New creates an App. terrain (every body's terrain) and catalog (every
// unit/structure definition) are static and sent once.
func New(cfg Config, sim Sim, terrain []protocol.TerrainData, catalog []protocol.DefInfo) *App {
	fakeDetailed = cfg.FakeDetailed
	a := &App{cfg: cfg, sim: sim, terrain: terrain, hoverUnit: -1, hoverGhost: -1, settings: DefaultSettings(), pause: pauseState{slider: -1}, menu: newMainMenu(cfg.MainMenu, cfg.DemoMenu)}
	if cfg.SettingsPath != "" {
		a.trial.on = firstLaunch(cfg.SettingsPath) // and more, once the quality is known (Run)
		s, err := LoadSettings(cfg.SettingsPath)
		if err != nil {
			fmt.Println("settings:", err)
		}
		s.Tutorial.Offer = s.Tutorial.Offer || a.trial.on // nobody has played here yet
		a.settings = s
	}
	a.keys = ActionMapFrom(a.settings.Keys)
	teamColors = teamColorSet(a.settings.Gameplay.PlayerColors)
	a.catalog = make(map[protocol.DefID]protocol.DefInfo, len(catalog))
	a.defOrder, a.graphsOn = catalog, cfg.DemoGraphs
	for _, d := range catalog {
		a.catalog[d.ID] = d
	}
	a.takeWar(sim)          // war.go
	a.demoWar(cfg.DemoMenu) // warscreen.go
	a.demoGalaxy(cfg.DemoMenu)
	a.demoLobby(cfg.DemoMenu) // demolobby.go
	a.demoLists(cfg.DemoMenu) // tutorialmenu.go
	first := a.sim.Snapshot()
	a.focus = initialFocus(cfg.Focus, first, localPlayer)
	if td, ok := a.terrainOf(a.focus); ok && cfg.FakeUnits > 0 {
		for _, d := range fakeDefs() {
			a.catalog[d.ID] = d
		}
		a.fakeBody = td.Body
		loc := geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)
		surf := make([]float64, len(td.Heights))
		for i, h := range td.Heights {
			surf[i] = math.Max(h, td.SeaLevel)
		}
		a.fakeTerr = func(d mathx.Vec3) (float64, bool) {
			return loc.Interpolate(d, surf), td.Water[loc.Nearest(d)]
		}
		a.fakeHomes = fakeSlots(cfg.FakeUnits, a.fakeTerr)
	}
	a.curr = a.snapshot()
	learnTeams(&a.curr)
	a.prev = a.curr
	radius := a.bodyRadius(a.focus)
	a.cam = NewOrbitCamera(radius)
	if cfg.CamTilt != 0 {
		a.cam.Tilt = clampTilt(cfg.CamTilt * math.Pi / 180)
	}
	if cfg.CamDist != 0 {
		a.cam.Dist = mathx.Clamp(cfg.CamDist*radius, a.cam.MinDist, a.cam.MaxDist)
	}
	a.setFocus(a.focus)
	if !a.menuOn() && cfg.Focus == 0 {
		a.startView(true) // G13
	} else if z, ok := zoneOn(landingZones(a.curr.Landing, localPlayer), cfg.Focus); ok && z.Body == cfg.Focus && !a.menuOn() {
		a.lookAtZone(z)
	}
	if cfg.CamYaw != 0 || cfg.CamPitch != 0 { // after the focus, which turns the camera too
		a.cam.SetYawPitch(cfg.CamYaw, cfg.CamPitch)
	}
	return a
}

// terrainOf returns the static terrain of body id.
func (a *App) terrainOf(id protocol.BodyID) (protocol.TerrainData, bool) {
	for _, td := range a.terrain {
		if td.Body == id {
			return td, true
		}
	}
	return protocol.TerrainData{}, false
}

// setFocus points the camera at body id, keeping the zoom relative to the
// body's size, and updates the terrain readout.
func (a *App) setFocus(id protocol.BodyID) {
	old := a.bodyRadius(a.focus)
	a.focus = id
	a.setFrame(a.frameAlpha)
	a.cam.Reframe(old, a.bodyRadius(id))
	a.cellInfo = bodyLabel(id, a.curr)
	if td, ok := a.terrainOf(id); ok {
		a.cellInfo += "  " + terrainSummary(td)
	}
}

// ErrNoWindow is why Run gave up before the first frame.
var ErrNoWindow = errors.New("Orbitfall couldn't open its window. It needs a screen and a graphics driver with OpenGL 3.3. Restarting the computer or updating the graphics driver may help.")

// Run opens the window and runs the frame loop until it is closed.
// It must be called from the main OS thread.
func (a *App) Run() error {
	g := a.settings.Graphics
	flags := uint32(rl.FlagWindowResizable)
	if g.MSAA {
		flags |= rl.FlagMsaa4xHint // MSAA can only be chosen before the window opens
	}
	if g.VSync {
		flags |= rl.FlagVsyncHint
	}
	rl.SetConfigFlags(flags)
	w, h := a.cfg.Width, a.cfg.Height
	if rw, rh, ok := resolutionSize(g.Resolution); ok && a.cfg.SettingsPath != "" {
		w, h = int32(rw), int32(rh)
	}
	rl.InitWindow(w, h, a.cfg.Title)
	if !rl.IsWindowReady() { // raylib only logs it, and the first call that draws would crash
		return ErrNoWindow
	}
	rl.SetExitKey(rl.KeyNull) // Esc opens the pause menu (U1); only Quit to Desktop quits
	defer rl.CloseWindow()
	uiOpen() // ui.go
	defer uiClose()
	if a.cfg.Audio { // AU1: real play only; no device = silence
		a.initAudio()
		defer a.closeAudio()
	}
	rl.SetTargetFPS(int32(g.FPSCap))
	setWindowMode(windowed, g.WindowMode) // windowmode.go
	rl.SetClipPlanes(1, 20000)

	q := a.startQuality()
	if a.cfg.DemoLineup {
		if err := a.tryGraphics(q); err != nil {
			panic(err)
		}
		a.quality = q
		defer a.unloadGraphics()
		a.runLineup()
		return nil
	}
	a.stratIcons = newStratIcons(a.defOrder)
	defer a.stratIcons.unload()
	defer a.overlay.unload()
	if q != QualityClassic {
		drawLoading("Loading...")
	}
	if got, err := a.loadGraphics(q); err != nil {
		fmt.Println("graphics:", err)
		a.settings.Graphics.Quality = got.String()
	}
	defer a.unloadGraphics()
	defer a.mapPaint.unload()
	defer a.orderPics.unload()
	a.trial.on = wantsTrial(&a.cfg, a.trial.on, a.menuOn(), a.quality)
	rl.SetTraceLogLevel(rl.LogWarning) // from here on raylib would note every frame's mipmaps
	if a.cfg.DemoIconLegend {
		a.runIconLegend()
		return nil
	}

	if a.cfg.SystemView {
		a.setupSystemView() // sundraw.go
		a.setupCamDemo()    // democam.go
	}
	demoSunAngle = a.cfg.DemoSunAngle
	dt := 1.0 / float64(a.cfg.TickRate)
	if a.cfg.ScreenshotPath != "" {
		// Put the cursor over the planet so the hover readout shows up in the shot.
		rl.SetMousePosition(int(a.cfg.Width)/2, int(a.cfg.Height)/2)
	}
	if a.cfg.Perf.timed() {
		now := time.Now()
		a.perf = &perfMeter{from: now, last: now}
		defer a.perfReport()
	}
	var timed, timedSum float64 // screenshot mode: frame-time stats after warm-up
	defer func() { a.keepMatch(); a.leaveOnline(); finishOnline() }()
	if a.menuOn() {
		a.menu.back = a.lostMatch() // rejoin.go
	}
	a.startFilm()
	for frameNo := 1; !rl.WindowShouldClose() && !a.quit; frameNo++ {
		a.frameNo = frameNo
		a.trialVerdict() // firstquality.go
		a.trial.begin(time.Now())
		frame := float64(rl.GetFrameTime())
		if frameNo > 10 {
			timed++
			timedSum += frame
		}
		if a.cfg.RecordDir != "" || a.cfg.RecordFrom > 0 {
			frame = 1.0 / 60
		}
		if a.filmFrame() {
			return nil
		}
		a.perfCamera()
		a.menuFrame() // mainmenu.go (G11): last frame's button
		a.pollKeys()
		a.demoPause(frameNo)
		a.demoTour(frameNo) // tour.go
		a.demoAlert(frameNo)
		a.demoCamera(frameNo)
		a.demoPings(frameNo)
		a.demoQuality(frameNo)
		a.tourSettings(frameNo)
		a.menuKeys() // Esc, Tab and key capture (pausemenudraw.go)
		a.demoWatch()
		a.jumpFrame() // replayjump.go
		modal := a.pause.open()
		online, isOnline := a.onlineSim()
		paused := modal && !isOnline || a.replay.over(a.curr.Tick) || a.replay.away() // the others don't wait for a menu
		pace := 1.0
		if isOnline {
			a.hostFrame()
			a.onlineDemo()
			a.keepTicket()
			if c := a.net.net; c.Rewound() { // what this computer has played isn't the match any more
				if begin, ok := c.Started(); ok {
					a.replayOnline(begin)
				}
			} else if a.net.replay == nil && online.Ready() > hurryFrom {
				a.hurry(online)
			}
			a.net.matchFrame(frame, a.curr.GameOver)
			a.chatFrame() // chat.go
			if pace = a.net.clock.speed(online.Ready()); a.exactTiming() {
				pace = 1 // turnThere waits instead
			}
		}
		if a.replay != nil {
			pace = float64(a.replay.rate)
		} else if a.ownTempo() {
			pace = tempos[a.tempo.at()]
		}
		held := !paused && a.held() // it stands still, but for the orders given (tempo.go)
		if !paused && !held {       // pausing = not calling Sim.Step; the tick counter stops (U1)
			a.acc += frame * pace
		}
		steps := 0
		a.perf.lap(perfRest)
		for !paused && (!held && a.acc >= dt || held && len(a.pending) > 0) && steps < maxStepsPerFrame {
			if !a.turnThere() { // online.go: hold still until it is
				a.acc = dt
				a.net.stalled += frame
				break
			}
			if !held && !a.exactTiming() && a.step.slows(dt, steps) { // the game, not the picture
				a.acc = math.Min(a.acc, dt)
				break
			}
			r, used := a.step.next(a.sim, a.pending)
			if used {
				a.pending = a.pending[:0]
			}
			if isOnline {
				a.net.clock.stepped(online.Ready())
				a.net.stalled = 0
			}
			a.perf.tick(r)
			a.perf.lap(perfSim)
			a.prev, a.curr = a.curr, a.withFakes(r.snap)
			learnTeams(&a.curr)
			a.noteSnapshot()
			a.noteLeaving(a.prev, a.curr) // assembly.go
			a.noteLoading(a.prev, a.curr)
			a.noteLiftoffs(a.prev, a.curr) // liftoff.go
			a.audioSnapshot(a.prev, a.curr)
			a.noteAlerts(a.prev, a.curr)
			a.noteLanding(a.prev, a.curr) // G12
			a.anim.shooters = findShooters(a.prev, a.curr, a.anim.shooters)
			if !held {
				a.acc -= dt
			}
			steps++
			a.keepAlong() // saves.go
			a.perf.lap(perfNote)
		}
		if a.perf != nil {
			a.perf.cur.steps = steps
		}
		if steps == maxStepsPerFrame {
			a.acc = math.Min(a.acc, dt) // drop the backlog after a long stall
		}
		if !paused && !held && !a.exactTiming() && a.turnThere() && a.step.ahead(a.sim, a.pending, (dt-a.acc)/max(pace, 0.1), frame) {
			a.pending = a.pending[:0]
		}
		alpha := a.acc / dt
		if !paused {
			a.noteOver(frame)
			a.noteWar() // war.go
		}

		a.setFrame(alpha)            // bodyturn.go
		a.followBreaks(frame, alpha) // planetbreak.go
		a.trackMap(frame)            // minimapdraw.go: before anything reads the mouse
		if a.menuOn() {
			a.updateSystemCam(frame, alpha, camControls{drag: 1, rotate: 1, zoom: 1, friction: frictionUsed})
			a.turnMenuPlanet(frame) // the background battle slowly turns (designer.go)
		} else {
			a.updateSystemCam(frame, alpha, a.camControls(modal || a.graphsUp() || a.net != nil && a.net.chat.on))
			a.north.frame(a.viewCam(), frame)
		}
		a.stepRam(frame)                        // ramdraw.go
		a.rightDragInput(modal || a.graphsUp()) // CAM3
		a.perf.lap(perfInput)
		a.units = a.interpolateUnits(alpha, a.units[:0])
		if !a.menuOn() {
			a.followFrame(alpha, frame, a.camControls(modal || a.graphsUp() || a.net != nil && a.net.chat.on))
		}
		a.ghosts = a.ghostViews(alpha, a.ghosts[:0])
		a.hudIn = min(1, a.hudIn+frame/hudInTime)
		if !a.curr.Landing.On {
			a.hudLow = min(1.2, a.hudLow+frame/hudInTime)
		}
		a.frameDt = animStep(frame, paused || held || isOnline && a.net.stalled > late)
		a.culled = cullKey{}
		a.cullUnits(alpha) // nobody sees the poses of the rest
		a.markIcons(frame)
		a.markTinyModels()
		a.anim.ground, a.anim.cam = a.groundNear, a.camView().Pos
		a.anim.update(a.units, a.frameDt)
		a.perf.lap(perfUnits)
		a.demoMouse(alpha)
		a.updateHover(alpha)
		if a.iconsOn() || !a.sys.on && !a.menuOn() {
			a.projectShown(alpha)
		}
		a.updateAudio(frame)
		if modal {
			from := time.Now()
			zoomed(a.pauseInput) // the menu is modal: no selection or orders
			a.settingsTime(from)
		} else if a.menuOn() || a.graphsUp() {
			a.pressed = a.pressed[:0] // neither the main menu nor the graphs take game input
		} else {
			n := len(a.pending)
			a.tempoInput()
			a.layoutPlayers()
			if !a.playersInput() && !a.pingInput() { // playerlist.go, ping.go
				a.mapInput()                           // minimapdraw.go
				if !a.lessonInput() && !a.warInput() { // tutorialrun.go: a click on its panel is no order
					a.handleInput(alpha)
				}
			}
			a.lessonFrame(frame, a.pending[n:])
			if len(a.pending) > n {
				if !touched.on { // an order's button clicks already
					a.play(sfxAck, 1) // unit acknowledgement
				}
				a.addPulses(a.pending[n:])
			}
		}
		if o, ok := a.onlineSim(); ok && len(a.pending) > 0 { // to the host at once, not with the next tick
			o.Send(a.pending)
			a.pending = a.pending[:0]
		}
		if a.restartReq {
			a.restart()
			alpha = 0
			a.anim.reset()
			a.units = a.interpolateUnits(alpha, a.units[:0])
			a.ghosts = a.ghostViews(alpha, a.ghosts[:0])
		}
		a.perf.lap(perfInput)
		a.stageLook(alpha)       // lookstage.go
		a.direct(alpha)          // lookdirector.go
		a.stepBurn(alpha, frame) // engineburn.go
		a.filmCam(alpha)
		if (frameNo <= a.cfg.RecordFrom || a.cfg.RecordEvery > 1 && frameNo%a.cfg.RecordEvery != 0 || a.offFilm() || a.film.skips()) && a.lookOn() {
			a.look.skip(a, alpha)
			if a.film != nil {
				rl.PollInputEvents()
			}
			continue
		}
		a.draw(alpha)
		if a.recordFrame() {
			return nil
		}
		if a.perfFrame() {
			if a.cfg.ScreenshotPath != "" {
				img := rl.LoadImageFromScreen()
				rl.ExportImage(*img, a.cfg.ScreenshotPath)
				rl.UnloadImage(img)
			}
			return nil
		}

		if a.cfg.ScreenshotPath != "" && a.perf == nil && frameNo >= max(a.cfg.ScreenshotFrames, 2) {
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, a.cfg.ScreenshotPath)
			rl.UnloadImage(img)
			if a.lookOn() {
				timedSum -= a.look.waited // play makes that detail in the background
			}
			if timed > 0 {
				avg := timedSum / timed
				fmt.Printf("frames %d  avg frame %.2f ms (%.1f FPS)  units %d\n", int(timed), avg*1000, 1/avg, len(a.curr.Units))
			}
			return nil
		}
	}
	return nil
}

// exactTiming reports whether this run must give the same pictures every
// time (recordings and screenshots), so every tick waits for its frame.
func (a *App) exactTiming() bool {
	return a.cfg.RecordDir != "" || a.cfg.RecordFrom > 0 || a.cfg.ScreenshotPath != "" && !a.cfg.Perf.timed()
}

// snapshot reads the sim's snapshot, plus fake units when stress testing.
func (a *App) snapshot() protocol.Snapshot { return a.withFakes(a.sim.Snapshot()) }

func (a *App) withFakes(s protocol.Snapshot) protocol.Snapshot {
	if a.fakeTerr != nil {
		s.Units = fakeUnits(a.defOrder, a.fakeHomes, s.Tick, a.fakeBody, a.fakeTerr, s.Units)
	}
	return s
}

// restart swaps in a fresh game from Config.Restart and resets every piece
// of per-game client state. Terrain meshes, the catalog and the camera are
// kept: the restart uses the same seed, so the planet is identical.
func (a *App) restart() {
	if a.tut.on {
		a.restartReq = false
		a.startLesson(a.tut.run.n, true)
		return
	}
	rec := a.rec
	a.keepMatch()
	s := a.cfg.Restart()
	a.takeWar(s)
	if a.rec = nil; rec != nil {
		if again, err := decodeMatch(rec.about.Match); err == nil {
			again.Slots = rec.about.Slots
			s = a.noted(s, again)
		}
	}
	a.begin(s)
	a.startView(true) // G13
}

// begin is a fresh game on the same planets.
func (a *App) begin(s Sim) {
	a.restartReq = false
	a.pause.screen, a.pause.capture = menuClosed, ActNone
	a.step.drop()
	a.sim = s
	a.curr = a.snapshot()
	learnTeams(&a.curr)
	a.prev = a.curr
	a.acc = 0
	a.pending = a.pending[:0]
	a.input, a.sand = inputState{}, sandState{}
	a.marks = bookmarks{}
	a.tempo.held = false
	a.graphsOn = false
	a.decals.line = linePlan{}
	a.mini = miniMap{}
	a.hoverUnit = -1
	a.hoverGhost = -1
	a.combat.fx = a.combat.fx[:0]
	if a.lookOn() {
		a.look.fx.reset()
	}
	a.combat.shots = a.combat.shots[:0]
	a.leavers, a.loadings, a.rockets = a.leavers[:0], a.loadings[:0], liftoffs{}
	a.podAt = 0
	a.belts.ring = beltRing{}
	a.mendPlanets() // planetbreak.go
	a.resetAlerts()
	a.updateFog(true)
	if a.curr.Landing.On {
		a.hudLow = 0
	}
}

// systemPos is where body id is in the system, between the last two snapshots.
func (a *App) systemPos(id protocol.BodyID, alpha float64) mathx.Vec3 {
	cur, ok := findBody(a.curr, id)
	if !ok {
		return mathx.Vec3{}
	}
	prev, ok := findBody(a.prev, id)
	at := cur.Pos
	if ok {
		at = prev.Pos.Lerp(cur.Pos, alpha)
	}
	if a.comesIn(&cur, alpha) > 0 { // arrive.go
		at = at.Add(a.drift(&cur, at, alpha))
	}
	return at
}

func (a *App) bodyRadius(id protocol.BodyID) float64 {
	if b, ok := findBody(a.curr, id); ok {
		return b.Radius
	}
	return 500
}

func findBody(s protocol.Snapshot, id protocol.BodyID) (protocol.BodyState, bool) {
	for _, b := range s.Bodies {
		if b.ID == id {
			return b, true
		}
	}
	return protocol.BodyState{}, false
}

// hoverPicks reports whether the cursor picks terrain and units this frame:
// not in system view (CAM1: nothing to pick) and not on the main menu, which
// takes no game input, so no hover marker shows under the menu.
func hoverPicks(systemView, menu bool) bool { return !systemView && !menu }

// updateHover picks the terrain under the mouse cursor. Only the focused
// body is picked, so ground orders and placement always target it.
func (a *App) updateHover(alpha float64) {
	a.hover = hoverInfo{}
	a.hoverUnit, a.hoverGhost, a.hoverWreck = -1, -1, nil
	if !hoverPicks(a.sys.on, a.menuOn()) {
		return
	}
	if a.mini.over { // orders can be given on the map
		a.hover = a.mapHover()
		return
	}
	ray := rl.GetScreenToWorldRay(rl.GetMousePosition(), a.camera3D())
	origin, dir := mvec(ray.Position), mvec(ray.Direction)
	bestDist := math.Inf(1)
	for _, pm := range a.planets {
		if pm.body != a.focus {
			continue
		}
		center := a.bodyPos(pm.body, alpha)
		local, cell, ok := pm.pick(origin, dir, center)
		if d := local.Add(center).Dist(origin); ok && d < bestDist {
			bestDist = d
			a.hover = hoverInfo{ok: true, planet: pm, local: local, cell: cell}
		}
	}
	// A unit in front of the terrain hit takes precedence.
	a.hoverUnit = -1
	nd := dir.Norm()
	a.hoverGhost = -1
	if i := a.iconPick(origin, nd); i >= 0 {
		a.hoverUnit = a.upgradeOf(i)
	} else if i, t := a.pickUnit(origin, nd); i >= 0 && t < bestDist {
		a.hoverUnit = i
	} else if i, t := a.pickGhost(origin, nd); i >= 0 && t < bestDist {
		a.hoverGhost = i // ghosts.go (G8): hover info only
	} else if a.hover.ok {
		a.hoverWreck = a.pickWreck(a.hover.planet.body, a.bodyPos(a.focus, alpha), a.hover.local)
	}
}

// drawSky draws the air and the clouds. They are see-through and leave no
// depth, so whatever is drawn after them lies over them: they come after
// everything solid and before smoke, fire and the marks, which stand between
// them and the camera. Only what flies above the clouds comes first.
func (a *App) drawSky(alpha float64) {
	if a.planetHidden() {
		return
	}
	a.drawAtmospheres(alpha) // atmospheredraw.go (AT1): back faces only
	if a.lookOn() {
		if !a.skips("effects") {
			a.look.fx.drawHigh()
		}
		if a.look.q == QualityHigh {
			a.look.drawClouds(a, alpha)
		}
	}
}

func (a *App) draw(alpha float64) {
	a.findBelt() // belt.go
	rl.BeginDrawing()
	ui.frame++
	a.perf.lap(perfRest)
	if tourHand.scene.ID != 0 && a.menuOn() { // toursetup.go
		a.drawTourMenu()
		return
	}
	if a.menu.top() == mmGalaxy { // it covers everything, so nothing under it is drawn
		rl.ClearBackground(rl.Black)
		inMenus, hudK = true, a.hudScale()
		touched.on = false
		a.drawMainMenu()
		a.drawCursor()
		a.touchSounds()
		a.endDrawing()
		return
	}
	if a.film.quick() {
		return
	}
	a.updateMap(alpha) // minimapdraw.go: a texture, so before the frame itself
	a.updateOrders()   // commandpaneldraw.go: the same
	a.perf.lap(perfMap)
	rl.ClearBackground(rl.NewColor(6, 8, 16, 255))

	cam := a.camera3D()
	high := a.lookOn() && a.look.q == QualityHigh
	a.cullUnits(alpha)
	a.markIcons(0) // the camera may have moved since
	a.markTinyModels()
	a.updateWrecks()
	if a.lookOn() {
		a.look.begin(a, alpha) // shadow maps; High then draws into its light buffer
		defer func() { a.unitR.look = nil }()
	}
	a.pickUnits()
	if a.sys.mix < 0.3 && !a.cfg.Clean {
		a.startMarks(alpha) // marks.go
	}
	a.perf.lap(perfRest)
	rl.BeginMode3D(cam)
	if high { // raylib's own shapes write light too
		rl.BeginShaderMode(a.look.overlay)
	}
	a.within(0, alpha, func() { a.drawSkybox(a.camera3D()) }) // SK1
	a.beginScene(alpha)                                       // sundraw.go (S1): sun position and shadow casters
	if !a.planetHidden() {                                    // the creator's map has a sun of its own
		a.drawSun(cam)
	}
	if a.sys.mix > 0 {
		a.drawOrbitRings(alpha) // CAM1: always drawn in system view
	}
	for _, pm := range a.planets {
		if a.planetHidden() { // systemchart.go
			break
		}
		if a.inBelt(pm.body, alpha) { // arrive.go
			continue
		}
		a.within(pm.body, alpha, func() {
			if a.lookOn() {
				a.look.drawGround(a, pm, a.bodyPos(pm.body, alpha))
			} else {
				pm.draw(a.bodyPos(pm.body, alpha), a.unitR)
			}
		})
	}
	a.drawRubble(alpha)                               // planetchunks.go
	a.within(0, alpha, func() { a.drawBelts(alpha) }) // beltdraw.go
	a.perf.lap(perfGround)
	if h := a.hover; h.ok && !a.cfg.Clean && a.lookCam == nil && a.input.placing == "" && !a.mini.over && a.curr.Landing.Stage == protocol.LandingChoice { // a picked structure shows the spot itself
		center := a.bodyPos(h.planet.body, alpha)
		up := h.local.Norm()
		base := h.local.Add(center)
		rl.DrawCylinderEx(vec(base), vec(base.Add(up.Scale(1.5))), 7, 7, 16, rl.NewColor(255, 255, 255, 140))
		rl.DrawLine3D(vec(base), vec(base.Add(up.Scale(25))), rl.White)
	}
	near := a.unitsShown(a.frame)
	if near {                                                       // CAM1: units are hidden in system view; I1 icons overlay the models (AT1), they no longer replace them
		if high {
			a.look.setGain(lightPoolGain)
		}
		a.drawLights(alpha) // lights.go (L2): additive light pools
		if high {
			a.look.setGain(overlayGain)
		}
		if !a.skips("units") {
			a.drawUnits()
			if !a.lookOn() {
				a.drawWrecks(alpha)
			}
		}
		a.perf.lap(perfBodies)
		if a.lookOn() {
			a.look.drawWater(a, alpha)
		}
		a.perf.lap(perfGround)
		a.queueCombat(alpha)
		a.perf.lap(perfCombat)
		a.drawSky(alpha)
		a.perf.lap(perfPost)
		a.drawBuildBeams()
		a.drawCombat(alpha)
		a.perf.lap(perfCombat)
		if !a.cfg.Clean {
			a.drawSelection(alpha)
			a.drawPulses(alpha)       // clickpulse.go
			a.drawLanding(alpha)      // landingdraw.go (G12)
			a.drawLessonGround(alpha) // tutorialdraw.go
			a.drawWarGround(alpha)    // warhud.go
		}
		a.drawPlacementGhost(alpha)
		a.drawGhosts()           // ghosts.go (G8): translucent, no depth writes
		a.drawBuildQueues(alpha) // holograms.go (V3): last, translucent, no depth writes
		a.drawMaking()           // assembly.go
		a.perf.lap(perfMarks)
		if high {
			// shadow maps (look.go) have already done it
		} else {
			a.drawShadows(alpha)
			a.perf.lap(perfShadow)
		} // shadows.go (S3): after everything else, its depth pass would hide ground decals
	}
	if !near {
		a.unitR.draw(a.units) // engines at work
	}
	if !near { // from space: the same seas, air and clouds
		if a.lookOn() {
			a.look.drawWater(a, alpha)
		}
		a.drawAtmospheres(alpha) // atmospheredraw.go (AT1)
		if high {
			a.look.drawClouds(a, alpha)
		}
	}
	a.within(0, alpha, func() { a.drawBeltDust(alpha) }) // beltdraw.go
	a.drawBreaking(alpha)                                // planetchunks.go
	a.drawEngineBurn(alpha)                              // engineburn.go
	if high {
		rl.EndShaderMode()
	}
	rl.EndMode3D()
	if a.lookOn() {
		a.look.end(a)
	}
	a.perf.lap(perfPost)
	a.endScene() // studio light for the selection panel's 3D icons
	if a.cfg.Clean {
		a.endDrawing()
		return
	}
	if a.sys.mix < 0.3 && !a.menuOn() {
		a.drawBars() // of those that aren't only icons, and under them
	}
	if a.iconsOn() {
		a.drawStrategicIcons(alpha) // strategicicondraw.go (I1)
	}
	a.drawBlips(alpha) // blips.go (R5)
	inMenus = a.menuOn()
	touched.on = false
	hudK = a.hudScale()
	if a.menuOn() {
		tourHand.keepScene() // toursetup.go
		a.film.keepScene()
		a.drawMainMenu()        // mainmenu.go (G11)
		zoomed(a.drawTrial)     // firstquality.go
		zoomed(a.drawPauseMenu) // Settings, opened from the menu
		a.drawCursor()
		a.touchSounds() // uisound.go
		a.endDrawing()
		return
	}

	a.seenFrom(0, alpha, func() { a.drawRams(alpha) }) // ramdraw.go: bodies on their way into others
	a.drawTrips(alpha)                                 // tripsdraw.go: what flies between the planets
	panels2D.begin()                                   // panelbatch.go
	a.drawLandingTimes(alpha)                          // nuke.go; this and the next two belong to places on the ground, so the panels lie over them
	a.drawPoints(alpha, false)                         // ping.go
	a.drawWarMarks()                                   // warhud.go
	a.drawInfo()                                       // hudraw.go
	a.drawPlayers()                                    // playerlist.go
	a.drawBodyMarkers(alpha)                           // bodymarkerdraw.go: arrows to off-screen bodies
	a.drawSelectionOverlay()
	a.drawHUD()
	a.drawArrival()             // hudraw.go: the menu's light fades
	zoomed(a.drawDeleteDialog)  // deletedialog.go
	a.drawAlerts()              // alertsdraw.go (AL1)
	a.drawPingTiles()           // pingtiles.go
	a.drawPoints(alpha, true)   // ping.go: the arrows, which keep clear of the panels
	a.drawBreakLines()          // planetbreak.go
	a.drawMarkNote()            // bookmarks.go
	zoomed(a.drawLandingBanner) // landingdraw.go (G12)
	if camHand.on {
		tourHand.draw() // a recording has no pointer of its own
	}
	a.drawLessonMarks()    // tutorialdraw.go
	zoomed(a.drawGameOver) // gameover.go: on top of the game
	if a.graphsUp() {
		zoomed(a.drawGraphs) // graphsdraw.go
	}
	a.drawReturnToMenu() // mainmenu.go (G11)
	a.drawLessonPanel()  // tutorialdraw.go
	a.drawWarPanel()     // warhud.go
	zoomed(a.drawOnline) // onlinehud.go
	zoomed(a.drawReplay) // playagain.go
	a.drawTempo()        // tempo.go
	panels2D.end()
	zoomed(a.drawPauseMenu) // pausemenudraw.go: on top of everything
	a.drawCursor()
	a.touchSounds() // uisound.go
	a.endDrawing()
}
