package client

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// The skirmish setup screen (G11, MN-2): the solar system and the rules on the left, the
// teams and their players on the right (teamcards.go).

// MaxSlots is the number of player slots (one team color each): all that a match can have.
const MaxSlots = netplay.MaxPlayers

// SlotKind is who plays a slot.
type SlotKind uint8

const (
	SlotEmpty SlotKind = iota
	SlotYou
	SlotAI
)

func (k SlotKind) String() string {
	return [...]string{"Empty", "You", "AI"}[k]
}

// GameSetup is what the setup screen asks for. cmd/game turns it into a
// sim.Config.
type GameSetup struct {
	Seed    uint64
	Size    int // of the first planet: 0 small, 1 medium, 2 large
	Planets int // 1 to MaxPlanets
	Belt    int // index into beltChoices: how many asteroids come in a new system

	// New is a solar system made up for the match, of that many planets. Without it (the
	// matches saved before there were any) Planets are the usual ones, and cmd/game maps
	// Size to Config.Freq.
	New  bool
	Made *planetspec.System // it, as a host or a saved match says; nil = made here

	// Slots[i] plays as player i+1, in that player's team color. The filled
	// slots are always the first ones (SetSlot keeps it so), because player
	// IDs have no gaps. Only slot 0 can be You: the window controls player 1.
	Slots  [MaxSlots]SlotKind
	Teams  [MaxSlots]uint8 // each slot's team, 0 = none (teams.go)
	Levels [MaxSlots]uint8 // how good the computer in it is (levels.go)
	Styles [MaxSlots]uint8 // and how it plays (styles.go)
	Rates  [MaxSlots]int8  // how much each player makes: tenths more or less than the usual (levels.go)
	Attack int             // index into FirstAttackChoices: when the computers may first attack
	Rules  int             // index into matchRules: bounties, sudden death (rules.go)
	Limit  int             // index into defs.Limits: what nobody can build

	Shared uint64 // the teams that have one army together, a bit for each: bit 1 is team 1's (shared.go); only with other people

	TeamCount int // how many teams the setup screen shows, those without players too

	Design   *planetspec.System // a system from the designer or a premade one, or nil (PD-2); never changed once it is here
	Designed bool               // play in Design instead of on a planet of Size

	Starts uint16 // the planets that players can start on, where that isn't as the system says: bit n-1 for planet n (starts.go)
	Land   uint8  // on which of them the computers do: an index into landChoices

	Metal    int // index into StartMetals
	seedText string

	War    *war.Plan      // a match of the seven (war.go), which everything else here follows from; nil = none
	Battle *galaxy.Battle // the same for a battle of the galactic war (galaxy.go)
}

// ofWar reports whether st is a match of a war, which has no setup of its own.
func (st GameSetup) ofWar() bool { return st.War != nil || st.Battle != nil }

// StartMetal is one choice of starting metal, the same for every player.
type StartMetal struct {
	Name   string
	Amount float64
}

// StartMetals are the choices, normal first: what the commander stores (the
// game's usual start), twice that, and what one full Metal Storage holds.
// Metal above a player's capacity can be spent but not refilled.
// A test compares them with the unit table.
func StartMetals() []StartMetal {
	return []StartMetal{{"Normal", 1500}, {"Double", 3000}, {"Full storage", 20000}}
}

// MaxPlanets is the most planets and moons a match can have.
const MaxPlanets = planetspec.MaxBodies

// SizeNames labels GameSetup.Size.
var SizeNames = [3]string{"Small", "Medium", "Large"}

func defaultSetup() GameSetup {
	return GameSetup{Seed: 1, Size: 1, Planets: 2, New: true, Slots: [MaxSlots]SlotKind{SlotYou, SlotAI}, Teams: [MaxSlots]uint8{1, 2}, TeamCount: 2, seedText: "1"}
}

// System is the system to play in, a designed one or one made for the match, or nil for
// the usual planets.
func (st GameSetup) System() *planetspec.System {
	base := st.system()
	if base != nil && !leavesPlanets(st.Limit) {
		return withStarts(base, startBits(base)) // nobody could get to the others
	}
	return withStarts(base, st.Starts)
}

// system is System as it was designed or made, without what the setup says of the starts.
func (st GameSetup) system() *planetspec.System {
	switch {
	case st.Designed:
		return st.Design
	case !st.New:
		return nil
	case st.Made != nil:
		return st.Made
	}
	return newSystem(systemKey{st.parsed().Seed, st.Planets, st.Size, st.Players(), beltChoices[st.Belt].count})
}

// systemKey is what a new system is made from.
type systemKey struct {
	seed                   uint64
	planets, size, players int
	asteroids              int
}

// beltChoices are how many asteroids a new system can have. None is the usual match.
var beltChoices = [...]struct {
	name  string
	count int
}{{"No asteroids", 0}, {"3 asteroids", 3}, {"5 asteroids", 5}, {"8 asteroids", 8}}

// asteroidsOf is how many come in s, in words.
func asteroidsOf(s *planetspec.System) string {
	switch n := s.Belt.Count; n {
	case 0:
		return beltChoices[0].name
	case 1:
		return "1 asteroid"
	default:
		return fmt.Sprintf("%d asteroids", n)
	}
}

// lastSystem is the last one made: the screens ask for it every frame.
var lastSystem struct {
	sync.Mutex
	key systemKey
	is  *planetspec.System
}

func newSystem(k systemKey) *planetspec.System {
	l := &lastSystem
	l.Lock()
	defer l.Unlock()
	if l.is == nil || l.key != k {
		s := planetspec.Generate(k.seed, k.planets, k.size, k.players)
		if k.asteroids > 0 {
			s.AddBelt(k.asteroids, k.seed)
		}
		l.key, l.is = k, &s
	}
	return l.is
}

// forMenu is st, from a match that has been played, for the setup screen: with a system
// that follows from what is chosen there.
func (st GameSetup) forMenu() GameSetup {
	if st.New && st.Made != nil && !st.Designed {
		st.Starts = startBits(st.System())
	}
	st.New, st.Made = true, nil
	return st
}

// parsed is st with the seed that is typed in, if it is one.
func (st GameSetup) parsed() GameSetup {
	if v, err := strconv.ParseUint(st.seedText, 10, 64); err == nil {
		st.Seed = v
	}
	return st
}

// chosen is st as a match starts from it: a designed system has the bodies of its
// design. Older saved matches may say more Planets than a design without moons has,
// and did have them, so this is only for setups from the screen.
func (st GameSetup) chosen() GameSetup {
	st = st.parsed()
	if st.Designed && st.Design != nil {
		st.Planets = st.Design.Bodies()
	}
	return st
}

// Players is the number of filled slots.
func (st GameSetup) Players() int {
	n := 0
	for _, k := range st.Slots {
		if k != SlotEmpty {
			n++
		}
	}
	return n
}

// Spectate reports whether no slot is You: the AI plays every side.
func (st GameSetup) Spectate() bool { return st.Slots[0] != SlotYou }

// slotChoices is what slot i can be set to. A match needs two players, so
// slot 1 (player 2) is always an AI and has a single choice.
func slotChoices(i int) []SlotKind {
	switch i {
	case 0:
		return []SlotKind{SlotYou, SlotAI}
	case 1:
		return []SlotKind{SlotAI}
	}
	return []SlotKind{SlotAI, SlotEmpty}
}

// SetSlot sets slot i to k and keeps the filled slots together: emptying a
// slot empties the ones after it, and filling one fills the ones before it
// with AIs. A kind the slot can't have is ignored.
func (st *GameSetup) SetSlot(i int, k SlotKind) {
	ok := false
	for _, c := range slotChoices(i) {
		ok = ok || c == k
	}
	if !ok {
		return
	}
	st.Slots[i] = k
	if k == SlotEmpty {
		for j := i + 1; j < MaxSlots; j++ {
			st.Slots[j] = SlotEmpty
		}
		return
	}
	for j := 1; j < i; j++ {
		if st.Slots[j] == SlotEmpty {
			st.Slots[j] = SlotAI
		}
	}
}

// ---------------------------------------------------------------- widgets

// The setup screen's widgets, for the focus. setupUI.order has the order in which Tab
// goes through those that are there.
const (
	suSystem = iota
	suDesign
	suPlanets
	suBelt
	suSize
	suSeed
	suRandom
	suMetal
	suAttack
	suRules
	suLimit
	suStarts // the map (starts.go)
	suLand
	suWatch // in a lobby: who may watch (watchers.go)
	suBack
	suStart
	suAlone
	suTwo
	suPlayers                                // how many there are (teamcards.go)
	suRows                                   // the players', rowWidgets each (teamcards.go)
	suCards   = suRows + MaxSlots*rowWidgets // the teams', cardWidgets each
	suAddTeam = suCards + maxTeams*cardWidgets
	suCount   = suAddTeam + 1
)

// setupUI is the widgets of the setup screen.
type setupUI struct {
	systems             []planetspec.System // after "New system" in the first list: those made here, then the premade ones
	focus               focusRing
	random, back, start Button
	design              Button // to the list of systems (systemsmenu.go)
	system, size, metal Dropdown
	belt                Dropdown // how many asteroids a new system has
	attack              Dropdown // when the computers may first attack (styles.go)
	rules               Dropdown // rules.go
	rulesRow            wRect    // its whole line, with the name
	limit               Dropdown // what can be built (defs/limits.go)
	limitRow            wRect
	planets             Stepper
	teams               teamUI   // teamcards.go
	orbits              designer // shows the system's map, no more
	chart               wRect    // where (starts.go)
	mapAt               int      // the planet on it that the keys are at
	land                Button   // how the computers choose one
	says, why           string   // what the mouse or the keys are at there, and why something can't be

	lobby *lobbyUI // the host's lobby of a match with other people (onlinemenu.go): its slots instead
}

func newSetupUI() setupUI {
	u := setupUI{
		focus:   newFocusRing(suCount),
		random:  Button{Label: "Random"},
		back:    Button{Label: "Back"},
		start:   Button{Label: "Start"},
		design:  Button{Label: "Load"},
		systems: planetspec.Premade(),
		system:  Dropdown{Most: 9},
		size:    Dropdown{Options: SizeNames[:]},
		planets: Stepper{Min: 1, Max: MaxPlanets},
		teams:   newTeamUI(),
	}
	for _, m := range StartMetals() {
		u.metal.Options = append(u.metal.Options, fmt.Sprintf("%s (%s)", m.Name, thousands(m.Amount)))
	}
	for _, c := range attackChoices {
		u.attack.Options = append(u.attack.Options, c.name)
	}
	for _, c := range beltChoices {
		u.belt.Options = append(u.belt.Options, c.name)
	}
	u.rules.Options = ruleNames(false)
	u.belt.Px = cardPx
	u.rules.Px, u.limit.Px = cardPx, cardPx // two on a line
	for _, l := range defs.Limits {
		u.limit.Options = append(u.limit.Options, l.Name)
	}
	return u
}

// thousands writes v as a whole number with commas: 21500 is "21,500".
func thousands(v float64) string {
	s := strconv.FormatInt(int64(v), 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// setupDropdown is a dropdown and its place among the widgets.
type setupDropdown struct {
	d     *Dropdown
	focus int
}

// dropdowns lists the dropdowns, the match's first.
func (u *setupUI) dropdowns() []setupDropdown {
	out := []setupDropdown{{&u.system, suSystem}, {&u.belt, suBelt}, {&u.size, suSize}, {&u.metal, suMetal}, {&u.attack, suAttack}, {&u.rules, suRules}, {&u.limit, suLimit}}
	for i := range MaxSlots {
		out = append(out, setupDropdown{&u.teams.levels[i], suRow(i, rowLevel)}, setupDropdown{&u.teams.styles[i], suRow(i, rowStyle)})
	}
	if u.lobby != nil {
		out = append(out, setupDropdown{&u.lobby.look.delay, suWatch})
	}
	return out
}

// matchDropdowns is how many of them are the match's, in the left column.
const matchDropdowns = 7

// order is the widgets that are there, as Tab goes through them: the left column, then
// the teams one after the other.
func (u *setupUI) order(st *GameSetup) []int {
	all := []int{suSystem, suDesign, suPlanets, suBelt, suSize, suSeed, suRandom, suMetal, suAttack, suRules, suLimit, suStarts, suLand, suPlayers, suAlone, suTwo, suAddTeam}
	for t := 1; t <= st.TeamCount; t++ {
		all = append(all, suCard(t, cardPerson), suCard(t, cardAI), suCard(t, cardShare), suCard(t, cardRemove))
		for _, i := range st.members(&u.teams.seats, t) {
			for w := range rowWidgets {
				all = append(all, suRow(i, w))
			}
		}
	}
	return slices.DeleteFunc(append(all, suWatch, suBack, suStart), func(f int) bool { return !u.has(st, f) })
}

// tab moves the focus along them.
func (u *setupUI) tab(st *GameSetup, in wInput) {
	step := 0
	if in.key(wkTab) {
		step = 1
	} else if in.key(wkBackTab) {
		step = -1
	}
	all := u.order(st)
	at := slices.Index(all, u.focus.Cur)
	if at < 0 {
		u.focus.Cur = -1 // it has gone
	}
	if step == 0 {
		return
	}
	if at < 0 && step < 0 {
		at = 0
	}
	u.focus.Cur = all[(at+step+len(all))%len(all)]
	u.teams.reveal(u.focus.Cur)
}

// openDropdown is the open dropdown, or nil.
func (u *setupUI) openDropdown() *Dropdown {
	for _, w := range u.dropdowns() {
		if w.d.Open {
			return w.d
		}
	}
	return nil
}

// closeDropdowns cancels any open dropdown.
func (u *setupUI) closeDropdowns() {
	for _, w := range u.dropdowns() {
		w.d.Open = false
	}
}

// show makes the widgets show st.
func (u *setupUI) show(st *GameSetup) {
	showSystems(&u.system, u.systems, st)
	u.size.Sel, u.planets.Value, u.belt.Sel = st.Size, st.Planets, st.Belt
	u.metal.Sel = st.Metal
	u.rules.Options = ruleNames(u.lobby != nil)
	if u.lobby == nil && st.Alliances() {
		st.Rules = 0 // from a lobby before
	}
	u.attack.Sel, u.rules.Sel, u.limit.Sel = st.Attack, st.Rules, st.Limit
	u.look(st)
	u.teams.show(st)
}

// newSystems is how many lines the list of systems has before those that somebody made.
const newSystems = 1

// showSystems makes d list a new system and then systems, with what st plays on
// selected. A design that isn't in the list comes last.
func showSystems(d *Dropdown, systems []planetspec.System, st *GameSetup) {
	d.Options, d.Sel = append(d.Options[:0:0], "New system"), 0
	listed := false
	for i := range systems {
		d.Options = append(d.Options, systems[i].Home.Name)
		if st.Design != nil && systems[i] == *st.Design && !listed {
			listed = true
			if st.Designed {
				d.Sel = newSystems + i
			}
		}
	}
	if st.Design != nil && !listed {
		d.Options = append(d.Options, st.Design.Home.Name)
		if st.Designed {
			d.Sel = len(d.Options) - 1
		}
	}
}

// pickSystem is option i of that list picked.
func (st *GameSetup) pickSystem(i int, systems []planetspec.System) {
	switch j := i - newSystems; {
	case j < 0:
		if st.Designed {
			st.Starts = 0
		}
		st.New, st.Designed = true, false
	case j < len(systems):
		s := systems[j]
		st.Design, st.Designed, st.Starts = &s, true, 0
		if s.Starts() > 1 && collideText(&s) != "" {
			st.Land = 2 // one side on each planet: away from people
		}
	default: // the one that isn't in it
		if !st.Designed {
			st.Starts = 0
		}
		st.Designed = st.Design != nil
	}
}

// update runs one frame of input: st changes with the widgets, and the
// returned action is maBack or maStart when that button fired.
func (u *setupUI) update(st *GameSetup, seedR wRect, in wInput) menuAction {
	u.show(st)
	act := maNone

	// An open dropdown owns the mouse and the keys; the others see nothing.
	modal := u.openDropdown()
	rest := in
	if modal != nil {
		rest = in.noMouse()
		rest.Keys = nil
	} else {
		u.tab(st, in)
		if in.Pressed {
			u.focus.Cur = -1 // a click on a widget focuses it below
			if seedR.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = suSeed
			}
		}
	}
	cards := u.teams.scrolled(&rest)
	for _, w := range u.dropdowns() {
		if !u.has(st, w.focus) {
			w.d.Open = false
			continue
		}
		win := rest
		if w.focus >= suRows {
			win = cards
		}
		if w.d == modal {
			win = in
		}
		r := w.d.Update(win, u.focus.Cur == w.focus)
		if r.Clicked {
			u.focus.Cur = w.focus
		}
		if !r.Changed {
			continue
		}
		switch f := w.focus; {
		case f == suSystem:
			st.pickSystem(w.d.Sel, u.systems)
		case f == suBelt:
			st.Belt = w.d.Sel
		case f == suSize:
			st.Size = w.d.Sel
		case f == suMetal:
			st.Metal = w.d.Sel
		case f == suAttack:
			st.Attack = w.d.Sel
		case f == suRules:
			st.Rules = w.d.Sel
		case f == suLimit:
			st.Limit = w.d.Sel
		case f == suWatch: // drawLobby tells the host
		default:
			i := (f - suRows) / rowWidgets
			switch {
			case (f-suRows)%rowWidgets == rowStyle:
				st.Styles[i] = uint8(w.d.Sel)
			case i > 0:
				st.Levels[i] = levelOrder[w.d.Sel]
			case w.d.Sel == 0:
				st.Slots[0] = SlotYou
			default: // to watch
				st.Slots[0], st.Levels[0] = SlotAI, levelOrder[w.d.Sel-1]
			}
		}
	}
	if u.has(st, suPlanets) {
		r := u.planets.Update(rest, u.focus.Cur == suPlanets)
		if r.Clicked {
			u.focus.Cur = suPlanets
		}
		if r.Changed {
			st.Planets = u.planets.Value
		}
	}
	if u.random.Update(rest, u.focus.Cur == suRandom).Fired {
		st.seedText = strconv.FormatUint(rand.Uint64N(1_000_000), 10)
		u.focus.Cur = suRandom
	}
	if u.design.Update(rest, u.focus.Cur == suDesign).Fired {
		act = maSystems
	}
	if u.back.Update(rest, u.focus.Cur == suBack).Fired {
		act = maBack
	}
	if u.start.Update(rest, u.focus.Cur == suStart).Fired {
		act = maStart
	}
	u.updateStarts(st, rest)
	u.updateTeams(st, rest, cards)
	u.show(st) // a player more or less can make another system, and other teams
	return act
}

// ---------------------------------------------------------------- layout and drawing

const (
	setupRowH    = 40
	setupRowStep = setupRowH + 7
	setupRows    = 7
	setupHead    = 46 // from the panel's top to the first row
	setupLeftW   = 410
	setupLabelW  = 108
	setupButtonH = 44
	setupMinY    = 92 // the title is above
	landW        = 206
	mapLeastH    = 80 // no map in less
)

// setupLayout is where the parts of the setup screen go.
type setupLayout struct {
	panel       wRect
	left, right float32 // x of the two columns
	headY       float32
	rowY        [setupRows]float32
	rowH        float32 // less than setupRowH in the lobby of a small window
	seed        wRect
	orbits      wRect // the map of the system
	cards       wRect // the teams
}

// setupPanel is where the panel is on a sw × sh screen: as high as eight players on
// eight teams need, and as wide as is useful. The lobby has a strip above it.
func setupPanel(sw, sh int32, lobby bool) wRect {
	top := float32(setupMinY)
	if lobby {
		top += 58
	}
	w, h := min(float32(sw)-40, 1500), min(float32(sh)-top-60, 660)
	return wRect{(float32(sw) - w) / 2, top + max(0, (float32(sh)-top-60-h)*0.35), w, h}
}

// layout places the widgets for st on a sw × sh screen.
func (u *setupUI) layout(st *GameSetup, sw, sh int32) setupLayout {
	u.look(st)
	var l setupLayout
	l.panel = setupPanel(sw, sh, u.lobby != nil)
	l.headY = l.panel.Y + 13
	l.left, l.right = l.panel.X+22, l.panel.X+22+setupLeftW+26
	by := l.panel.Y + l.panel.H - setupButtonH - 14
	first := l.panel.Y + setupHead
	step := min(setupRowStep, float32(math.Floor(float64(by-10-first)/setupRows)))
	l.rowH = step - (setupRowStep - setupRowH)
	for i := range l.rowY {
		l.rowY[i] = first + float32(i)*step
	}
	x, w := l.left+setupLabelW, float32(setupLeftW-setupLabelW)
	const side = 92
	u.system.R = wRect{x, l.rowY[0], w - side - 7, l.rowH}
	u.design.R = wRect{x + w - side, l.rowY[0], side, l.rowH}
	half := float32(math.Floor(float64(w-7) / 2))
	u.planets.R = wRect{x, l.rowY[1], half, l.rowH}
	u.belt.R = wRect{x + w - half, l.rowY[1], half, l.rowH}
	u.size.R = wRect{x, l.rowY[2], w, l.rowH}
	l.seed = wRect{x, l.rowY[3], w - side - 7, l.rowH}
	u.random.R = wRect{x + w - side, l.rowY[3], side, l.rowH}
	u.metal.R = wRect{x, l.rowY[4], w, l.rowH}
	u.attack.R = wRect{x, l.rowY[5], w, l.rowH}
	u.rules.R = wRect{x, l.rowY[6], half, l.rowH}
	u.rulesRow = wRect{l.left, l.rowY[6], setupLabelW + half, l.rowH}
	u.limit.R = wRect{x + w - half, l.rowY[6], half, l.rowH}
	u.limitRow = u.limit.R
	mid := l.panel.X + l.panel.W/2
	u.back.R = wRect{mid - 270, by, 260, setupButtonH}
	u.start.R = wRect{mid + 10, by, 260, setupButtonH}
	if u.lobby != nil { // under the teams
		u.start.R.X = l.panel.X + l.panel.W - 22 - 260
		u.back.R.X = u.start.R.X - 270
	}
	top := l.rowY[setupRows-1] + l.rowH + 9
	l.orbits = wRect{l.left, top, setupLeftW, by - 12 - top}
	u.chart = l.orbits
	u.land.R = wRect{l.left + setupLeftW - landW - 7, l.orbits.Y + 6, landW, 27} // in the map's corner

	right := l.panel.X + l.panel.W - 22
	l.cards = wRect{l.right, l.panel.Y + setupHead, right - l.right, by - 10 - l.panel.Y - setupHead}
	if u.lobby != nil { // who watches
		l.cards.H -= watchRowH + cardGap
		u.lobby.look.place(wRect{l.cards.X, l.cards.Y + l.cards.H + cardGap, l.cards.W, watchRowH})
	}
	const bh = 30
	bx := right
	for _, b := range []*Button{&u.teams.add, &u.teams.two, &u.teams.alone} {
		bx -= 116
		b.R = wRect{bx, l.panel.Y + 9, 110, bh}
	}
	u.teams.count.R = wRect{l.right, l.panel.Y + 9, 168, bh}
	u.layoutTeams(st, l.cards)
	for _, d := range u.dropdowns() {
		d.d.Bottom = float32(sh)
	}
	return l
}

// drawSetup updates the setup screen from this frame's input and draws it
// (open dropdown lists last).
func (a *App) drawSetup(sw, sh int32) {
	st := &a.menu.setup
	u := &a.menu.ui
	if u.focus.N == 0 {
		*u = newSetupUI()
	}
	l := u.layout(st, sw, sh)
	in := readWInput()
	if in.Pressed || len(in.Keys) > 0 {
		a.menu.notice = ""
	}
	if act := u.update(st, l.seed, in); act != maNone {
		a.menu.action = act
	}
	l = u.layout(st, sw, sh) // somebody may have come or gone
	a.menu.seedFocus = u.focus.Cur == suSeed

	drawMenuPanel(l.panel)
	a.drawMatchColumn(u, l, st, false)
	a.drawTeamColumn(u, l, st, nil, true)
	drawButtonW(&u.back, u.focus.Cur == suBack)
	drawButtonW(&u.start, u.focus.Cur == suStart)
	if s := a.menu.notice; s != "" {
		a.drawNotice(l.panel, s, designBad, "")
	} else if u.says != "" {
		a.drawNotice(l.panel, u.says, lightDim, "")
	} else if s := u.teamHint(st); s != "" {
		a.drawNotice(l.panel, s, lightDim, "")
	} else if s := u.rulesSay(st); s != "" {
		a.drawNotice(l.panel, s, lightDim, "")
	}
	for _, w := range u.dropdowns() {
		drawDropdownList(w.d)
	}
}

// drawTeamColumn draws the right column: the teams, and the buttons for all of them.
func (a *App) drawTeamColumn(u *setupUI, l setupLayout, st *GameSetup, lobby *netplay.Lobby, change bool) {
	if n := u.teams.seats.count(); !change {
		drawHead(fmt.Sprintf("Players: %d", n), l.right, l.headY)
	} else {
		drawStepper(&u.teams.count, u.focus.Cur == suPlayers, fmt.Sprintf("%d players", n), cardPx, n > manyPlayers)
		for _, b := range []struct {
			b *Button
			f int
		}{{&u.teams.add, suAddTeam}, {&u.teams.two, suTwo}, {&u.teams.alone, suAlone}} {
			uiButton(b.b.R.screen(), b.b.Label, cardPx, keyState{hot: wHot(b.b.R), focus: u.focus.Cur == b.f, off: !u.has(st, b.f)})
		}
	}
	a.drawTeams(u, st, lobby, change)
}

// drawMatchColumn draws the left column, which the lobby has too: as widgets,
// or with fixed as plain text.
func (a *App) drawMatchColumn(u *setupUI, l setupLayout, st *GameSetup, fixed bool) {
	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }
	down := (l.rowH - float32(wFontPx)) / 2
	drawHead("Match", l.left, l.headY)
	for i, s := range []string{"Solar system", "Planets", "Start planet", "Seed", "Start metal", "First attack", "Rules"} {
		text(s, l.left, l.rowY[i]+down, lightDim)
	}
	name, planets, size := "New system", fmt.Sprint(st.Planets), SizeNames[st.Size]
	if s := st.System(); s != nil && st.Designed {
		name, planets, size = s.Home.Name, fmt.Sprint(s.Bodies()), "As designed"
	}
	asteroids := beltChoices[0].name
	if s := st.System(); s != nil {
		asteroids = asteroidsOf(s)
	}
	x := l.seed.X
	if fixed {
		for i, s := range []string{name, planets, size, st.seedText, u.metal.Options[st.Metal], u.attack.Options[st.Attack], u.rules.Options[st.Rules]} {
			switch i {
			case 1:
				text(asteroids, u.belt.R.X, l.rowY[i]+down, lightText)
			case setupRows - 1:
				text(u.limit.Options[st.Limit], u.limit.R.X, l.rowY[i]+down, lightText)
			}
			text(fitText(s, wFontPx, setupLeftW-setupLabelW), x, l.rowY[i]+down, lightText)
		}
	} else {
		drawField(l.seed, st.seedText, "", a.menu.seedFocus, a.frameNo)
		drawButtonW(&u.random, u.focus.Cur == suRandom)
		drawButtonW(&u.design, u.focus.Cur == suDesign)
		for _, w := range u.dropdowns()[:matchDropdowns] {
			if u.has(st, w.focus) {
				drawDropdown(w.d, u.focus.Cur == w.focus)
			} else if w.focus == suBelt {
				text(asteroids, w.d.R.X+14, w.d.R.Y+down, lightDim)
			} else {
				text(size, x+14, w.d.R.Y+down, lightDim)
			}
		}
		if u.has(st, suPlanets) {
			drawStepper(&u.planets, u.focus.Cur == suPlanets, fmt.Sprint(st.Planets), wFontPx, false)
		} else {
			text(planets, x+14, l.rowY[1]+down, lightDim)
		}
	}
	if s := st.System(); s != nil && l.orbits.H > mapLeastH {
		u.drawStartsMap(l.orbits, s, st, fixed)
	}
}

// demoSetup opens the setup screen for a screenshot (Config.DemoMenu):
// "setup", "setup-open" (Solar system list open), "setup-players" (four players on two
// teams, double metal), "setup-starts" (the same with three planets to start on), "setup-eight" (eight players and ten planets), "setup-alone" (eight
// players on eight teams), "setup-many" (32 players on two teams and 16 planets), "setup-many-alone" (the same, each alone), "online" (Multiplayer), "setup-slot" (a computer's levels open) or
// "setup-metal" (the Starting metal list open), "setup-style", "setup-attack" "setup-rules" or "setup-units" (those lists open). Anything else stays on the
// main menu. The lobby's are in demolobby.go.
func (m *mainMenu) demoSetup(demo string) {
	m.demoDesign(demo)
	if demo == "online" {
		m.online = newOnlineUI()
		m.push(mmOnline)
	}
	switch demo {
	case "setup", "setup-open", "setup-players", "setup-starts", "setup-eight", "setup-alone", "setup-many", "setup-many-alone", "setup-slot", "setup-metal", "setup-style", "setup-attack", "setup-rules", "setup-units":
		m.push(mmSetup)
	}
	st := &m.setup
	switch demo {
	case "setup-players", "setup-starts", "setup-slot", "setup-style", "setup-rules":
		st.SetSlot(3, SlotAI)
		st.Metal, st.Planets = 1, 4
		if demo == "setup-starts" {
			st.Planets, st.seedText, st.Land = 6, "12", 2
			st.flipStart(3)
			st.flipStart(4)
			st.flipStart(5)
		}
		st.Teams, st.TeamCount = [MaxSlots]uint8{1, 1, 2, 2}, 2
		st.Levels, st.Styles = [MaxSlots]uint8{0, 1, 0, 2}, [MaxSlots]uint8{0, 2, 1, uint8(len(aiStyles) - 1)}
	case "setup-eight", "setup-alone":
		st.SetSlot(7, SlotAI)
		st.Planets, st.seedText = 10, "12"
		st.Teams, st.TeamCount = [MaxSlots]uint8{1, 1, 1, 2, 2, 3, 3, 3}, 3
		st.Levels, st.Styles = [MaxSlots]uint8{0, 1, 0, 2, 4, 3, 0, 1}, [MaxSlots]uint8{0, 2, 1, uint8(len(aiStyles) - 1), 3, 0, 1, 2}
		st.Rates = [MaxSlots]int8{5, 0, 0, 0, -2}
		if demo == "setup-alone" {
			st.Teams = [MaxSlots]uint8{1, 2, 3, 4, 5, 6, 7, 8}
		}
	}
	if strings.HasPrefix(demo, "setup-many") {
		st.SetSlot(MaxSlots-1, SlotAI)
		st.Planets, st.seedText = MaxPlanets, "12"
		for i := range MaxSlots {
			st.Levels[i], st.Styles[i] = uint8(i*3%len(aiLevels)), uint8(i*5%len(aiStyles))
		}
		s := setupSeats(st)
		if st.everyoneAlone(&s); demo == "setup-many" {
			st.twoTeams(&s)
		}
	}
	m.ui.show(st)
	switch demo {
	case "setup-open", "setup-systems":
		m.ui.system.open()
	case "setup-slot":
		m.ui.teams.levels[3].open()
	case "setup-metal":
		m.ui.metal.open()
	case "setup-attack":
		m.ui.attack.open()
	case "setup-units":
		m.ui.limit.open()
		m.ui.limit.Cursor = 4
	case "setup-rules":
		m.ui.rules.open()
		m.ui.rules.Cursor = len(ruleNames(false)) - 1
	case "setup-style":
		m.ui.teams.styles[1].open()
	}
}
