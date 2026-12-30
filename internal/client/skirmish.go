package client

import (
	"fmt"
	"math/rand/v2"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// The skirmish setup screen (G11, MN-2): seed, world size, planets and starting
// metal on the left, four player slots on the right.

// MaxSlots is the number of player slots (one team color each).
const MaxSlots = 4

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
	Size    int // 0 small, 1 medium, 2 large (cmd/game maps it to Config.Freq)
	Planets int // 1 to MaxPlanets (2 = the moon, then the farther worlds)

	// Slots[i] plays as player i+1, in that player's team color. The filled
	// slots are always the first ones (SetSlot keeps it so), because player
	// IDs have no gaps. Only slot 0 can be You: the window controls player 1.
	Slots  [MaxSlots]SlotKind
	Teams  [MaxSlots]uint8 // each slot's team, 0 = none (teams.go)
	Levels [MaxSlots]uint8 // how good the computer in it is (levels.go)
	Styles [MaxSlots]uint8 // and how it plays (styles.go)
	Attack int             // index into FirstAttackChoices: when the computers may first attack

	Design   *planetspec.System // a system from the designer or a premade one, or nil (PD-2); never changed once it is here
	Designed bool               // play in Design instead of on a planet of Size

	Metal    int // index into StartMetals
	seedText string

	War *war.Plan // a match of the war (war.go), which everything else here follows from; nil = none
}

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

// MaxPlanets is the most planets and moons a match can have (sim.UsualBodies).
const MaxPlanets = 4

// SizeNames labels GameSetup.Size.
var SizeNames = [3]string{"Small", "Medium", "Large"}

func defaultSetup() GameSetup {
	return GameSetup{Seed: 1, Size: 1, Planets: 2, Slots: [MaxSlots]SlotKind{SlotYou, SlotAI}, seedText: "1"}
}

// System is the designed system to play in, or nil for the usual one.
func (st GameSetup) System() *planetspec.System {
	if !st.Designed {
		return nil
	}
	return st.Design
}

// parsed is st with the seed that is typed in, if it is one.
func (st GameSetup) parsed() GameSetup {
	if v, err := strconv.ParseUint(st.seedText, 10, 64); err == nil {
		st.Seed = v
	}
	return st
}

// OwnMoons is how many moons the system brings along. With none, Planets says
// how many of the usual ones there are.
func (st GameSetup) OwnMoons() int {
	if s := st.System(); s != nil {
		return s.Moons
	}
	return 0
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

// slotChoice is one line of a slot's list.
type slotChoice struct {
	kind  SlotKind
	level uint8 // of an AI
}

func (c slotChoice) String() string {
	if c.kind == SlotAI {
		return aiLevels[c.level].name
	}
	return c.kind.String()
}

// slotLines are the lines of slot i's list: its choices, with every level of
// the computer. The one the player watches is the usual one.
func slotLines(i int) (out []slotChoice) {
	for _, k := range slotChoices(i) {
		if k != SlotAI || i == 0 {
			out = append(out, slotChoice{kind: k})
			continue
		}
		for _, l := range levelOrder {
			out = append(out, slotChoice{k, l})
		}
	}
	return out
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

// Tab order of the setup screen: the left column, the player slots that have
// a choice, then the buttons.
const (
	suSeed = iota
	suRandom
	suSize
	suDesign
	suPlanets
	suMetal
	suSlot1
	suSlot2
	suSlot3
	suSlot4
	suTeam1
	suTeam2
	suTeam3
	suTeam4
	suBack
	suStart
	suCount
)

// setupUI is the widgets of the setup screen.
type setupUI struct {
	systems              []planetspec.System // after the sizes in the first list
	focus                focusRing
	random, back, start  Button
	design               Button
	size, planets, metal Dropdown
	teams                [MaxSlots]Button
	slots                [MaxSlots]Dropdown

	lobby *lobbyUI // the host's lobby of a match with other people (onlinemenu.go): its slots instead
}

func newSetupUI() setupUI {
	u := setupUI{
		focus:   newFocusRing(suCount),
		random:  Button{Label: "Random"},
		back:    Button{Label: "Back"},
		start:   Button{Label: "Start"},
		design:  Button{Label: "Design"},
		systems: planetspec.Premade(),
		size:    Dropdown{Options: SizeNames[:], Most: 7},
		planets: Dropdown{Options: []string{"1", "2", "3", "4"}},
	}
	for _, m := range StartMetals() {
		u.metal.Options = append(u.metal.Options, fmt.Sprintf("%s (%s)", m.Name, thousands(m.Amount)))
	}
	for i := range u.slots {
		for _, k := range slotLines(i) {
			l := k.String()
			if i == 0 && k.kind == SlotAI {
				l = "AI (you watch)"
			} else if k.kind == SlotAI {
				l = aiLevels[k.level].text()
			}
			u.slots[i].Options = append(u.slots[i].Options, l)
		}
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

// setupDropdown is a dropdown and its place in the tab order.
type setupDropdown struct {
	d     *Dropdown
	focus int
}

// dropdowns lists the dropdowns that have a choice, in tab order.
func (u *setupUI) dropdowns() []setupDropdown {
	if l := u.lobby; l != nil {
		return []setupDropdown{{&u.size, suSize}, {&u.planets, suPlanets}, {&u.metal, suMetal},
			{&l.slots[1], lobbyFocus(1)}, {&l.slots[2], lobbyFocus(2)}, {&l.slots[3], lobbyFocus(3)}}
	}
	return []setupDropdown{
		{&u.size, suSize}, {&u.planets, suPlanets}, {&u.metal, suMetal},
		{&u.slots[0], suSlot1}, {&u.slots[1], suSlot2}, {&u.slots[2], suSlot3}, {&u.slots[3], suSlot4},
	}
}

// taken reports whether slot i has a player, who can be on a team.
func (u *setupUI) taken(st *GameSetup, i int) bool {
	if l := u.lobby; l != nil {
		return i == 0 || l.kinds[i] == netplay.SlotAI || l.kinds[i] == netplay.SlotPlayer
	}
	return st.Slots[i] != SlotEmpty
}

// lobbyFocus is slot i's place in the tab order of the lobby.
func lobbyFocus(i int) int { return suSlot1 + i - 1 }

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
	showSystems(&u.size, u.systems, st)
	u.planets.Sel = st.Planets - 1
	u.metal.Sel = st.Metal
	for i := range u.teams {
		u.teams[i].Label = teamLabels[st.Teams[i]]
	}
	for i := range u.slots {
		for j, k := range slotLines(i) {
			if k.kind == st.Slots[i] && (i == 0 || k.kind != SlotAI || k.level == st.Levels[i]) {
				u.slots[i].Sel = j
			}
		}
	}
}

// showSystems makes d list the sizes of the usual planet and then systems, with
// what st plays on selected. A design that isn't in the list comes last.
func showSystems(d *Dropdown, systems []planetspec.System, st *GameSetup) {
	d.Options, d.Sel = append(d.Options[:0:0], SizeNames[:]...), st.Size
	listed := false
	for i := range systems {
		d.Options = append(d.Options, systems[i].Home.Name)
		if st.Design != nil && systems[i] == *st.Design && !listed {
			listed = true
			if st.Designed {
				d.Sel = len(SizeNames) + i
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
	switch j := i - len(SizeNames); {
	case j < 0:
		st.Size, st.Designed = i, false
	case j < len(systems):
		s := systems[j]
		st.Design, st.Designed = &s, true
	default: // the one that isn't in it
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
		u.focus.Update(in)
		if u.focus.Cur == suPlanets && st.OwnMoons() > 0 { // nothing to choose there
			u.focus.Update(in)
		}
		for range MaxSlots {
			if i := u.focus.Cur - suTeam1; i >= 0 && i < MaxSlots && !u.taken(st, i) { // nor there
				u.focus.Update(in)
			}
		}
		if in.Pressed {
			u.focus.Cur = -1 // a click on a widget focuses it below
			if seedR.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = suSeed
			}
		}
	}
	for _, w := range u.dropdowns() {
		if w.d == &u.planets && st.OwnMoons() > 0 {
			continue // the system says
		}
		win := rest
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
		switch w.focus {
		case suSize:
			st.pickSystem(w.d.Sel, u.systems)
		case suPlanets:
			st.Planets = w.d.Sel + 1
		case suMetal:
			st.Metal = w.d.Sel
		default:
			if u.lobby != nil {
				if i := w.focus - suSlot1 + 1; u.lobby.pick(i, w.d.Sel) {
					st.Levels[i] = u.lobby.setLevel
				}
				break
			}
			for i := range u.slots {
				if w.d == &u.slots[i] {
					pick := slotLines(i)[w.d.Sel]
					st.SetSlot(i, pick.kind)
					st.Levels[i] = pick.level
				}
			}
		}
	}
	if u.random.Update(rest, u.focus.Cur == suRandom).Fired {
		st.seedText = strconv.FormatUint(rand.Uint64N(1_000_000), 10)
		u.focus.Cur = suRandom
	}
	if u.design.Update(rest, u.focus.Cur == suDesign).Fired {
		act = maDesign
	}
	if u.back.Update(rest, u.focus.Cur == suBack).Fired {
		act = maBack
	}
	if u.start.Update(rest, u.focus.Cur == suStart).Fired {
		act = maStart
	}
	for i := range u.teams {
		if u.taken(st, i) && u.teams[i].Update(rest, u.focus.Cur == suTeam1+i).Fired {
			st.nextTeam(i)
			u.focus.Cur = suTeam1 + i
		}
	}
	u.show(st) // one slot's change can fill or empty others
	return act
}

// ---------------------------------------------------------------- layout and drawing

const (
	setupRowH    = 48
	setupRowStep = setupRowH + 14
	setupPanelW  = 1120
)

// setupLayout is where the parts of the setup screen go.
type setupLayout struct {
	panel       wRect
	left, right float32 // x of the two columns' labels
	headY       float32
	rowY        [MaxSlots]float32
	seed        wRect
}

// layout places the widgets for a sw × sh screen.
func (u *setupUI) layout(sw, sh int32) setupLayout {
	cx := float32(sw / 2)
	var l setupLayout
	l.panel = wRect{cx - setupPanelW/2, float32(sh/5) + 104, setupPanelW, 390}
	if u.lobby != nil {
		l.panel.Y += 60 // the join code goes above
	}
	l.headY = l.panel.Y + 16
	l.left, l.right = l.panel.X+24, cx+28
	for i := range l.rowY {
		l.rowY[i] = l.panel.Y + 54 + float32(i)*setupRowStep
	}
	const ctl = 320
	lx, rx := cx-28-ctl, l.panel.X+setupPanelW-24-ctl
	l.seed = wRect{lx, l.rowY[0], 200, setupRowH}
	u.random.R = wRect{lx + 210, l.rowY[0], ctl - 210, setupRowH}
	for i, d := range []*Dropdown{&u.size, &u.planets, &u.metal} {
		d.R = wRect{lx, l.rowY[i+1], ctl, setupRowH}
	}
	u.size.R.W = l.seed.W
	u.design.R = wRect{lx + 210, l.rowY[1], ctl - 210, setupRowH}
	for i := range u.slots {
		u.teams[i].R = wRect{rx - 26, l.rowY[i], 96, setupRowH}
		u.slots[i].R = wRect{rx + 80, l.rowY[i], ctl - 80, setupRowH} // "Extreme AI (2.2x income)"
		if u.lobby != nil {                                           // names take more room than "Player 2"
			u.teams[i].R.X = rx + 72
			u.slots[i].R.X, u.slots[i].R.W = rx+178, ctl-178
			u.lobby.slots[i].R = u.slots[i].R
		}
	}
	for _, d := range u.dropdowns() {
		d.d.Bottom = float32(sh)
	}
	by := l.rowY[MaxSlots-1] + setupRowH + 30
	u.back.R = wRect{cx - 290, by, 280, setupRowH}
	u.start.R = wRect{cx + 10, by, 280, setupRowH}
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
	l := u.layout(sw, sh)
	in := readWInput()
	if in.Pressed || len(in.Keys) > 0 {
		a.menu.notice = ""
	}
	if act := u.update(st, l.seed, in); act != maNone {
		a.menu.action = act
	}
	a.menu.seedFocus = u.focus.Cur == suSeed

	drawMenuPanel(l.panel)
	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }
	drawHead("Players", l.right, l.headY)
	a.drawMatchColumn(u, l, st, false)

	for i := range u.slots {
		col, name := teamColors[i+1], lightDim
		if st.Slots[i] == SlotEmpty {
			col, name = rl.Fade(col, 0.25), rl.Fade(lightDim, 0.6)
		}
		sw := wRect{l.right, l.rowY[i] + 12, 24, 24}
		rl.DrawRectangleRec(sw.rl(), col)
		text(fmt.Sprintf("Player %d", i+1), l.right+38, l.rowY[i]+13, name)
	}
	for _, w := range u.dropdowns()[3:] {
		drawDropdown(w.d, u.focus.Cur == w.focus)
	}
	for i := range u.teams {
		if u.taken(st, i) {
			drawButtonW(&u.teams[i], u.focus.Cur == suTeam1+i)
		}
	}
	drawButtonW(&u.back, u.focus.Cur == suBack)
	drawButtonW(&u.start, u.focus.Cur == suStart)
	if s := a.menu.notice; s != "" {
		a.drawNotice(l.panel, s, designBad, "")
	}
	for _, w := range u.dropdowns() {
		drawDropdownList(w.d)
	}
}

// drawMatchColumn draws the left column, which the lobby has too: as widgets,
// or with fixed as plain text.
func (a *App) drawMatchColumn(u *setupUI, l setupLayout, st *GameSetup, fixed bool) {
	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }
	drawHead("Match", l.left, l.headY)
	for i, s := range []string{"Seed", "Solar system", "Planets", "Starting metal"} {
		text(s, l.left, l.rowY[i]+13, lightDim)
	}
	planets := fmt.Sprint(st.Planets)
	if n := st.OwnMoons(); n > 0 {
		planets = fmt.Sprintf("%d, as designed", n+1)
	}
	if fixed {
		system := SizeNames[st.Size]
		if s := st.System(); s != nil {
			system = s.Home.Name
		}
		for i, s := range []string{st.seedText, system, planets, u.metal.Options[st.Metal]} {
			text(fitText(s, wFontPx, 320), l.seed.X, l.rowY[i]+13, lightText)
		}
		return
	}
	drawField(l.seed, st.seedText, "", a.menu.seedFocus, a.frameNo)
	drawButtonW(&u.random, u.focus.Cur == suRandom)
	drawButtonW(&u.design, u.focus.Cur == suDesign)
	for _, w := range u.dropdowns()[:3] {
		if w.d == &u.planets && st.OwnMoons() > 0 {
			r := w.d.R
			text(planets, r.X+r.W/2-float32(measureText(planets, wFontPx))/2, r.Y+13, lightDim)
			continue
		}
		drawDropdown(w.d, u.focus.Cur == w.focus)
	}
}

// demoSetup opens the setup screen for a screenshot (Config.DemoMenu):
// "setup", "setup-open" (Solar system list open), "setup-players" (four players,
// double metal), "online" (Multiplayer), "setup-slot" (the same with player 4's list open) or
// "setup-metal" (the Starting metal list open). Anything else stays on the
// main menu.
func (m *mainMenu) demoSetup(demo string) {
	m.demoDesign(demo)
	if demo == "online" {
		m.online = newOnlineUI()
		m.push(mmOnline)
	}
	switch demo {
	case "setup", "setup-open", "setup-players", "setup-slot", "setup-metal":
		m.push(mmSetup)
	}
	switch demo {
	case "setup-players", "setup-slot":
		m.setup.SetSlot(3, SlotAI)
		m.setup.Metal = 1
		m.setup.Teams = [MaxSlots]uint8{1, 1, 2, 2}
	}
	m.ui.show(&m.setup)
	switch demo {
	case "setup-open", "setup-systems":
		m.ui.size.open()
	case "setup-slot":
		m.ui.slots[3].open()
	case "setup-metal":
		m.ui.metal.open()
	}
}
