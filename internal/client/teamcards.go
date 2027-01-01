package client

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// Who plays with whom, as cards: one for each team, with its players in it, like the
// armies in the lobby of Titans. The setup screen (skirmish.go) and the host's lobby
// (onlinemenu.go) have the same ones, where players and teams are added, moved and taken
// away with a click; a guest sees them and can take a free place.

// seatKind is who a player's place is for.
type seatKind uint8

const (
	seatNone     seatKind = iota
	seatYou               // the setup screen's first: the player, or a computer to watch
	seatHost              // the lobby's first
	seatPerson            // somebody who joined
	seatOpen              // for somebody to join
	seatComputer          // a computer player
)

// manyPlayers is from how many players on a match is hard work for a computer: 32 on two teams
// have 4,800 units after a quarter of an hour, and a step of the game takes 24 ms of the 50
// that there are on a cloud computer with four cores (docs/measure/MEASURE.md, "More players").
const manyPlayers = 16

// seats are all of a match's, by slot.
type seats [MaxSlots]seatKind

// playing reports whether slot i will have a player when the match starts.
func (s *seats) playing(i int) bool { return s[i] != seatNone && s[i] != seatOpen }

// count is how many places there are, the open ones included.
func (s *seats) count() int {
	n := 0
	for _, k := range s {
		if k != seatNone {
			n++
		}
	}
	return n
}

// free is the first slot that nobody has, or -1.
func (s *seats) free() int { return slices.Index(s[:], seatNone) }

// setupSeats are the setup screen's.
func setupSeats(st *GameSetup) (s seats) {
	for i, k := range st.Slots {
		switch {
		case k == SlotEmpty:
		case i == 0:
			s[i] = seatYou
		default:
			s[i] = seatComputer
		}
	}
	return s
}

// lobbySeats are a lobby's.
func lobbySeats(l *netplay.Lobby) (s seats) {
	for i, sl := range l.Slots {
		switch {
		case i == 0:
			s[i] = seatHost
		case sl.Kind == netplay.SlotPlayer:
			s[i] = seatPerson
		case sl.Kind == netplay.SlotOpen:
			s[i] = seatOpen
		case sl.Kind == netplay.SlotAI:
			s[i] = seatComputer
		}
	}
	return s
}

// members are the slots on team t.
func (st *GameSetup) members(s *seats, t int) (out []int) {
	for i, k := range s {
		if k != seatNone && int(st.Teams[i]) == t {
			out = append(out, i)
		}
	}
	return out
}

// settle gives everybody a team of those there are: whoever has none gets one of their
// own. A slot without a player has none.
func (st *GameSetup) settle(s *seats) {
	st.TeamCount = min(max(st.TeamCount, 0), maxTeams)
	for i, k := range s {
		if k == seatNone {
			st.Teams[i] = 0
		} else if t := int(st.Teams[i]); t <= maxTeams {
			st.TeamCount = max(st.TeamCount, t)
		}
	}
	for i, k := range s {
		if k == seatNone || st.Teams[i] > 0 && st.Teams[i] <= maxTeams {
			continue
		}
		t := 1
		for t <= st.TeamCount && len(st.members(s, t)) > 0 {
			t++
		}
		st.Teams[i] = uint8(min(t, maxTeams))
		st.TeamCount = max(st.TeamCount, int(st.Teams[i]))
	}
	for t := 1; t <= maxTeams; t++ { // shared.go
		if st.shares(t) && (t > st.TeamCount || !st.canShare(s, t)) {
			st.Shared &^= 1 << t
		}
		st.sameRate(s, t, -1)
	}
}

// everyoneAlone gives each player a team, two teams one half of them each. There are
// no others.
func (st *GameSetup) everyoneAlone(s *seats) {
	st.TeamCount, st.Shared = 0, 0
	for i, k := range s {
		if k != seatNone {
			st.TeamCount++
			st.Teams[i] = uint8(st.TeamCount)
		}
	}
}

func (st *GameSetup) twoTeams(s *seats) {
	half, n := (s.count()+1)/2, 0
	for i, k := range s {
		if k == seatNone {
			continue
		}
		st.Teams[i] = 1
		if n >= half {
			st.Teams[i] = 2
		}
		n++
	}
	st.TeamCount = 2
}

// dropTeam closes the gap that team t leaves.
func (st *GameSetup) dropTeam(t int) {
	for i := range st.Teams {
		if int(st.Teams[i]) > t {
			st.Teams[i]--
		}
	}
	low := uint64(1)<<t - 1
	st.Shared = st.Shared&low | st.Shared>>1&^low
	st.TeamCount--
}

// addAI puts a computer player on team t, as good as the last one there is.
func (st *GameSetup) addAI(i, t int) {
	level := uint8(0)
	for j := i - 1; j > 0; j-- {
		if st.Slots[j] == SlotAI {
			level = st.Levels[j]
			break
		}
	}
	st.Slots[i], st.Teams[i], st.Levels[i], st.Styles[i], st.Rates[i] = SlotAI, uint8(t), level, 0, 0
}

// removePlayer takes the player out of slot i of the setup screen. The ones after move
// up: there are no gaps in a match's players.
func (st *GameSetup) removePlayer(i int) {
	if i < 1 || i >= MaxSlots {
		return
	}
	copy(st.Slots[i:], st.Slots[i+1:])
	copy(st.Teams[i:], st.Teams[i+1:])
	copy(st.Levels[i:], st.Levels[i+1:])
	copy(st.Styles[i:], st.Styles[i+1:])
	copy(st.Rates[i:], st.Rates[i+1:])
	const last = MaxSlots - 1
	st.Slots[last], st.Teams[last], st.Levels[last], st.Styles[last], st.Rates[last] = SlotEmpty, 0, 0, 0, 0
}

// ---------------------------------------------------------------- widgets

// The widgets of a player's row and of a team's card, in tab order.
const (
	rowLevel = iota
	rowStyle
	rowRate
	rowMove
	rowRemove
	rowWidgets

	cardAI      = 0
	cardPerson  = 1
	cardShare   = 2 // one army for all in it (shared.go)
	cardRemove  = 3
	cardWidgets = 4
)

func suRow(i, w int) int  { return suRows + i*rowWidgets + w }
func suCard(t, w int) int { return suCards + (t-1)*cardWidgets + w }

// teamCard is where a team is on the screen.
type teamCard struct {
	r    wRect
	team int
	rows []int // the slots in it
}

// teamUI is the cards' widgets.
type teamUI struct {
	seats seats
	cards []teamCard // this frame's

	levels, styles [MaxSlots]Dropdown
	rates          [MaxSlots]Stepper // what each player makes (levels.go)
	move, remove   [MaxSlots]Button
	rowR           [MaxSlots]wRect

	ai, person, drop [maxTeams + 1]Button // by team
	share            [maxTeams + 1]Button
	add, alone, two  Button

	count   Stepper // how many players there are
	area    wRect   // where the cards show; more of them than fit scroll
	scroll  float32
	most    float32 // how far they can
	bar     wRect   // the part of the scroll bar that says where, empty without one
	barHeld float32 // while it is dragged: where on it the mouse is, plus 1; 0 = it isn't

	held int // the slot that is being dragged to another card, 0 = none
	heat struct{ x, y float32 }
}

func newTeamUI() (u teamUI) {
	u.add, u.alone, u.two = Button{Label: "Add team"}, Button{Label: "Free for all"}, Button{Label: "Two teams"}
	for i := range u.levels {
		if i == 0 {
			u.levels[0].Options, u.levels[0].Says = []string{"You"}, []string{"You"}
		}
		for _, l := range levelOrder {
			u.levels[i].Options = append(u.levels[i].Options, aiLevels[l].name)
			if i == 0 {
				u.levels[0].Says = append(u.levels[0].Says, "Watch: "+aiLevels[l].name)
			}
		}
		for _, s := range aiStyles {
			u.styles[i].Options = append(u.styles[i].Options, s.name)
		}
		u.levels[i].ListW, u.styles[i].ListW = 210, 180
		u.levels[i].Px, u.styles[i].Px = cardPx, cardPx
		u.styles[i].Most = 8
	}
	for t := range u.ai {
		u.ai[t].Label, u.person[t].Label, u.share[t].Label = "+ AI", "+ Player", "Share army"
	}
	return u
}

// show makes the lists show st.
func (u *teamUI) show(st *GameSetup) {
	u.levels[0].Sel = 0
	if st.Spectate() {
		u.levels[0].Sel = 1 + max(slices.Index(levelOrder, st.Levels[0]), 0)
	}
	for i := range u.styles {
		u.styles[i].Sel = int(st.Styles[i])
		if i > 0 {
			u.levels[i].Sel = max(slices.Index(levelOrder, st.Levels[i]), 0)
		}
	}
}

// has reports whether focus f is a widget that is there now, for the host or the
// player alone.
func (u *setupUI) has(st *GameSetup, f int) bool {
	c, online := &u.teams, u.lobby != nil
	switch {
	case f == suPlanets, f == suBelt, f == suSize:
		return st.New && !st.Designed
	case f == suStarts:
		s := st.System()
		return s != nil && s.Bodies() > 1 && u.chart.H > mapLeastH
	case f == suLand:
		s := st.System()
		return s != nil && s.Starts() > 1 && u.chart.H > mapLeastH && slices.Contains(c.seats[:], seatComputer)
	case f == suWatch:
		return online
	case f == suAddTeam:
		return st.TeamCount < maxTeams
	case f >= suRows && f < suCards:
		i, w := (f-suRows)/rowWidgets, (f-suRows)%rowWidgets
		switch k := c.seats[i]; w {
		case rowLevel:
			return k == seatComputer || k == seatYou
		case rowStyle:
			return k == seatComputer
		case rowRate:
			return c.seats.playing(i)
		case rowMove:
			return k != seatNone && st.TeamCount > 1
		default:
			return k != seatNone && i > 0
		}
	case f >= suCards && f < suAddTeam:
		t, w := (f-suCards)/cardWidgets+1, (f-suCards)%cardWidgets
		switch {
		case t > st.TeamCount:
			return false
		case w == cardRemove:
			return int(st.Teams[0]) != t && st.TeamCount > 1
		case w == cardPerson && !online:
			return false
		case w == cardShare:
			return online && st.canShare(&c.seats, t) && len(st.members(&c.seats, t)) > 0
		case w == cardAI && st.shares(t):
			return false
		}
		return c.seats.free() >= 0
	}
	return true
}

// lobbyChange is something the host did to a slot of the lobby.
type lobbyChange struct {
	slot int
	kind netplay.SlotKind
}

// fill gives a free place on team t to a computer or, online, to whoever joins.
func (u *setupUI) fill(st *GameSetup, t int, person bool) {
	i := u.teams.seats.free()
	if i < 0 {
		return
	}
	if u.lobby == nil {
		st.addAI(i, t)
	} else if st.Teams[i] = uint8(t); person {
		u.lobby.set = append(u.lobby.set, lobbyChange{i, netplay.SlotOpen})
	} else {
		st.addAI(i, t)
		u.lobby.set = append(u.lobby.set, lobbyChange{i, netplay.SlotAI})
	}
	u.look(st)
}

// clear takes whoever is in slot i out of the match.
func (u *setupUI) clear(st *GameSetup, i int) {
	if u.lobby == nil {
		st.removePlayer(i)
	} else {
		st.Slots[i], st.Teams[i] = SlotEmpty, 0
		u.lobby.set = append(u.lobby.set, lobbyChange{i, netplay.SlotClosed}) // so that they don't come straight back
	}
	u.look(st)
}

// look finds out who is there.
func (u *setupUI) look(st *GameSetup) {
	c := &u.teams
	if u.lobby == nil {
		c.seats = setupSeats(st)
	} else {
		c.seats = lobbySeats(&u.lobby.now)
		for _, s := range u.lobby.set { // what the lobby doesn't know yet
			c.seats[s.slot] = map[netplay.SlotKind]seatKind{netplay.SlotOpen: seatOpen, netplay.SlotAI: seatComputer}[s.kind]
		}
		for i, k := range c.seats { // the system has room for everybody who may come
			if st.Slots[i] = SlotAI; k == seatNone {
				st.Slots[i] = SlotEmpty
			} else if i == 0 {
				st.Slots[i] = SlotYou
			}
		}
	}
	st.settle(&c.seats)
}

// updateTeams runs one frame of the cards' input.
// cards is the input for what scrolls with them (scrolled).
func (u *setupUI) updateTeams(st *GameSetup, in, cards wInput) {
	c := &u.teams
	n := c.seats.count()
	c.count.Value, c.count.Min, c.count.Max = n, min(n, 2), MaxSlots
	r := c.count.Update(in, u.focus.Cur == suPlayers)
	if r.Clicked {
		u.focus.Cur = suPlayers
	}
	if r.Changed {
		if c.count.Value > n {
			u.more(st)
		} else {
			u.fewer(st)
		}
		return
	}
	fired := func(b *Button, f int) bool {
		if !u.has(st, f) || !b.Update(in, u.focus.Cur == f).Fired {
			return false
		}
		u.focus.Cur = f
		return true
	}
	switch {
	case fired(&c.add, suAddTeam):
		st.TeamCount++
		u.fill(st, st.TeamCount, u.lobby != nil)
		return
	case fired(&c.alone, suAlone):
		st.everyoneAlone(&c.seats)
		return
	case fired(&c.two, suTwo):
		st.twoTeams(&c.seats)
		return
	}
	in = cards
	for t := 1; t <= st.TeamCount; t++ {
		switch {
		case fired(&c.ai[t], suCard(t, cardAI)):
			u.fill(st, t, false)
			return
		case fired(&c.person[t], suCard(t, cardPerson)):
			u.fill(st, t, true)
			return
		case fired(&c.share[t], suCard(t, cardShare)):
			st.share(&c.seats, t)
			return
		case fired(&c.drop[t], suCard(t, cardRemove)):
			out := st.members(&c.seats, t)
			for _, i := range slices.Backward(out) {
				u.clear(st, i)
			}
			st.dropTeam(t)
			return
		}
	}
	for i := range c.seats {
		switch {
		case fired(&c.move[i], suRow(i, rowMove)):
			st.Teams[i] = uint8(int(st.Teams[i])%st.TeamCount + 1)
			return
		case fired(&c.remove[i], suRow(i, rowRemove)):
			u.clear(st, i)
			return
		}
		s := &c.rates[i]
		if s.Value, s.Min, s.Max = int(st.Rates[i]), lowRate, highRate; !u.has(st, suRow(i, rowRate)) {
			continue
		}
		r := s.Update(in, u.focus.Cur == suRow(i, rowRate))
		if st.Rates[i] != int8(s.Value) {
			st.Rates[i] = int8(s.Value)
			st.sameRate(&c.seats, int(st.Teams[i]), i)
		}
		if r.Clicked {
			u.focus.Cur = suRow(i, rowRate)
		}
	}
	u.dragTeams(st, in)
}

// dragTeams moves a player to the card that their row is dragged to.
func (u *setupUI) dragTeams(st *GameSetup, in wInput) {
	c := &u.teams
	if c.heat.x, c.heat.y = in.MouseX, in.MouseY; c.held > 0 && in.MouseX >= 0 { // on to the cards out of sight
		const edge = 30
		if in.MouseY < c.area.Y+edge {
			c.scroll -= 8
		} else if in.MouseY > c.area.Y+c.area.H-edge {
			c.scroll += 8
		}
	}
	if in.Pressed {
		c.held = 0
		for i, k := range c.seats {
			if r := c.rowR[i]; k != seatNone && r.contains(in.MouseX, in.MouseY) && !u.onRowWidget(st, i, in) {
				c.held = i + 1
			}
		}
		return
	}
	if c.held == 0 {
		return
	}
	if i := c.held - 1; !in.Down {
		c.held = 0
		if t := c.over(in.MouseX, in.MouseY); t > 0 && c.seats[i] != seatNone {
			st.Teams[i] = uint8(t)
		}
	}
}

// onRowWidget reports whether the cursor is on something of slot i's row that does
// something itself.
func (u *setupUI) onRowWidget(st *GameSetup, i int, in wInput) bool {
	c := &u.teams
	for w, r := range []wRect{c.levels[i].R, c.styles[i].R, c.rates[i].R, c.move[i].R, c.remove[i].R} {
		if u.has(st, suRow(i, w)) && r.contains(in.MouseX, in.MouseY) {
			return true
		}
	}
	return false
}

// more puts a computer on the team with the fewest players, or on a new one where everybody
// is alone.
func (u *setupUI) more(st *GameSetup) {
	c := &u.teams
	least, most, at := MaxSlots, 0, 1
	for t := 1; t <= st.TeamCount; t++ {
		n := len(st.members(&c.seats, t))
		if most = max(most, n); n < least {
			least, at = n, t
		}
	}
	if least == 1 && most == 1 && st.TeamCount < maxTeams {
		st.TeamCount++
		at = st.TeamCount
	}
	u.fill(st, at, false)
}

// fewer takes the last computer or open place away, and its team where it was alone among
// people who all are.
func (u *setupUI) fewer(st *GameSetup) {
	c := &u.teams
	i := len(c.seats) - 1
	for i > 0 && c.seats[i] != seatComputer && c.seats[i] != seatOpen {
		i--
	}
	if i == 0 {
		return
	}
	t, alone := int(st.Teams[i]), true
	for o := 1; o <= st.TeamCount; o++ {
		alone = alone && len(st.members(&c.seats, o)) == 1
	}
	if u.clear(st, i); alone && st.TeamCount > 2 {
		st.dropTeam(t)
		u.look(st)
	}
}

// scrolled moves the cards with the wheel and the bar beside them, and returns what of in is
// for them: no mouse where they don't show. in keeps the rest.
func (u *teamUI) scrolled(in *wInput) (cards wInput) {
	if u.most <= 0 {
		u.barHeld = 0
		return *in
	}
	here := u.area.contains(in.MouseX, in.MouseY)
	if here && in.Wheel != 0 {
		u.scroll -= in.Wheel * 2 * cardRow
	}
	if here {
		in.Wheel = 0 // not for the numbers it passes
	}
	wide := wRect{u.bar.X - 4, u.area.Y, u.bar.W + 8, u.area.H}
	switch {
	case in.Pressed && wide.contains(in.MouseX, in.MouseY):
		if u.barHeld = in.MouseY - u.bar.Y + 1; !u.bar.contains(u.bar.X, in.MouseY) { // beside the handle: it jumps there
			u.barHeld = u.bar.H/2 + 1
		}
	case !in.Down:
		u.barHeld = 0
	}
	if cards = *in; u.barHeld > 0 {
		u.scroll = (in.MouseY - u.barHeld + 1 - u.area.Y) / max(u.area.H-u.bar.H, 1) * u.most
		cards = in.noMouse()
	} else if !here && u.held == 0 {
		cards = in.noMouse()
	}
	u.scroll = min(max(u.scroll, 0), u.most)
	return cards
}

// reveal scrolls to the widget that the keys are at.
func (u *teamUI) reveal(f int) {
	var r wRect
	switch {
	case f >= suRows && f < suCards:
		r = u.rowR[(f-suRows)/rowWidgets]
	case f >= suCards && f < suAddTeam:
		r = u.drop[(f-suCards)/cardWidgets+1].R
	default:
		return
	}
	if d := u.area.Y + 6 - r.Y; d > 0 {
		u.scroll -= d
	} else if d := r.Y + r.H + 6 - u.area.Y - u.area.H; d > 0 {
		u.scroll += d
	}
}

// hot reports whether the cursor is on r where it shows.
func (u *teamUI) hot(r wRect) bool { return wHot(r) && (u.most == 0 || wHot(u.area)) }

// over is the team whose card is at x, y, 0 for none.
func (u *teamUI) over(x, y float32) int {
	if !u.area.contains(x, y) {
		return 0
	}
	for _, k := range u.cards {
		if k.r.contains(x, y) {
			return k.team
		}
	}
	return 0
}

// ---------------------------------------------------------------- layout and drawing

const (
	cardPx   = 18 // text
	cardHead = 34
	cardRow  = 36
	cardGap  = 8
	cardPad  = 10
	rateW    = 76 // a player's rate
	barW     = 9  // the scroll bar
)

// cardColumns is the column, 0 or 1, of each card so high: the one with more room, one card
// after the other, or if they don't fit into room like that, the way they are lowest.
func cardColumns(high []float32, room float32) []int {
	var end [2]float32
	out := make([]int, len(high))
	for i, h := range high {
		if end[1] < end[0] {
			out[i] = 1
		}
		end[out[i]] += h + cardGap
	}
	least := max(end[0], end[1])
	if least-cardGap <= room || len(high) > 10 { // more than that scroll anyway
		return out
	}
	for way := range 1 << len(high) {
		end = [2]float32{}
		for i, h := range high {
			end[way>>i&1] += h + cardGap
		}
		if m := max(end[0], end[1]); m < least {
			least = m
			for i := range out {
				out[i] = way >> i & 1
			}
		}
	}
	return out
}

// layoutTeams places the cards of st's teams in r, in two columns, each in the one with
// more room. What doesn't fit scrolls.
func (u *setupUI) layoutTeams(st *GameSetup, r wRect) {
	c := &u.teams
	c.cards, c.area = c.cards[:0], r
	var high [maxTeams + 1]float32
	for t := 1; t <= st.TeamCount; t++ {
		if high[t] = cardHead + 6; len(st.members(&c.seats, t)) > 0 {
			high[t] = cardHead + 5 + float32(len(st.members(&c.seats, t))*cardRow)
		}
	}
	cols := cardColumns(high[1:st.TeamCount+1], r.H)
	var full [2]float32
	for i, col := range cols {
		full[col] += high[i+1] + cardGap
	}
	c.most = max(full[0], full[1]) - cardGap - r.H
	if c.bar = (wRect{}); c.most <= 0 {
		c.most, c.scroll = 0, 0
	} else {
		c.scroll = min(max(c.scroll, 0), c.most)
		r.W -= barW + 5
		long := max(r.H*r.H/(r.H+c.most), 30)
		c.bar = wRect{r.X + r.W + 5, r.Y + (r.H-long)*c.scroll/c.most, barW, long}
	}
	w := (r.W - cardGap) / 2
	end := [2]float32{r.Y - c.scroll, r.Y - c.scroll}
	for t := 1; t <= st.TeamCount; t++ {
		k := teamCard{team: t, rows: st.members(&c.seats, t)}
		col, h := cols[t-1], high[t]
		k.r = wRect{r.X + float32(col)*(w+cardGap), end[col], w, h}
		end[col] += h + cardGap
		const small = 28
		y := k.r.Y + 5
		c.drop[t].R = wRect{k.r.X + w - 6 - small, y, small, small}
		x := k.r.X + 68 // after its name, and what is over the rates stays free
		if len(k.rows) == 0 {
			x += 58
		}
		if c.ai[t].R = (wRect{x, y, 58, small}); u.lobby != nil {
			c.person[t].R = wRect{x, y, 78, small}
			c.ai[t].R.X += 78 + 4
			c.share[t].R = wRect{c.ai[t].R.X, y, 100, small}
			if !st.shares(t) {
				c.share[t].R.X += 58 + 4 // a computer could still join
			}
		}
		for n, i := range k.rows {
			rr := wRect{k.r.X + 5, k.r.Y + cardHead + float32(n*cardRow), w - 10, cardRow}
			c.rowR[i] = rr
			const h, sign, gap = cardRow - 4, 28, 3
			x := rr.X + rr.W
			x -= sign
			c.remove[i].R = wRect{x, rr.Y + 2, sign, h}
			x -= sign + gap
			c.move[i].R = wRect{x, rr.Y + 2, sign, h}
			x -= rateW + gap
			c.rates[i].R = wRect{x, rr.Y + 2, rateW, h}
			x -= gap
			from := rr.X + 30
			room := x - from
			c.levels[i].R = wRect{from, rr.Y + 2, float32(int(room*0.53)) - gap, h}
			if u.lobby != nil {
				u.lobby.take[i].R = wRect{rr.X + rr.W - 112, rr.Y + 2, 106, h}
			}
			c.styles[i].R = wRect{from + float32(int(room*0.53)), rr.Y + 2, room - float32(int(room*0.53)), h}
		}
		c.cards = append(c.cards, k)
	}
}

// seatID is the player that slot i becomes, which is their color, or 0 for a place
// that is still open. Those who share an army are one player.
func (u *teamUI) seatID(st *GameSetup, i int) int {
	if !u.seats.playing(i) {
		return 0
	}
	army := func(j int) int { // the first slot of its army
		for k := range j {
			if u.seats.playing(k) && st.Teams[k] == st.Teams[j] && st.shares(int(st.Teams[j])) {
				return k
			}
		}
		return j
	}
	id, first := 1, army(i)
	for j := range first {
		if u.seats.playing(j) && army(j) == j {
			id++
		}
	}
	return id
}

// drawTeams draws the cards. l is the lobby, nil on the setup screen; change says that
// the player can change them.
func (a *App) drawTeams(u *setupUI, st *GameSetup, l *netplay.Lobby, change bool) {
	c := &u.teams
	over := 0
	if c.held > 0 {
		over = c.over(c.heat.x, c.heat.y)
	}
	if c.most > 0 {
		fillRound(wRect{c.bar.X + c.bar.W/2 - 1, c.area.Y, 2, c.area.H}.rl(), 1, 4, rl.Fade(lightDim, 0.25))
		col := lightDim
		if c.barHeld > 0 || wHot(c.bar) {
			col = rl.White
		}
		fillRound(c.bar.rl(), 1, 4, rl.Fade(col, 0.8))
		rl.BeginScissorMode(scissorPx(c.area.X)-2, scissorPx(c.area.Y), scissorPx(c.area.W)+2, scissorPx(c.area.H))
	}
	small := func(b *Button, f int) {
		if change && u.has(st, f) {
			uiButton(b.R.screen(), b.Label, cardPx, keyState{hot: c.hot(b.R), focus: u.focus.Cur == f})
		}
	}
	sign := func(b *Button, f int, draw func(x, y float32, col rl.Color)) {
		if !change || !u.has(st, f) {
			return
		}
		hot := c.hot(b.R)
		uiKey(b.R.screen(), keyState{hot: hot, focus: u.focus.Cur == f})
		col := lightDim
		if hot {
			col = rl.White
		}
		draw(b.R.X+b.R.W/2, b.R.Y+b.R.H/2, col)
	}
	for _, k := range c.cards {
		if k.r.Y+k.r.H < c.area.Y || k.r.Y > c.area.Y+c.area.H {
			continue // scrolled out of sight
		}
		edge := uint8(95)
		if over == k.team {
			edge = 255
		}
		lightPlate(k.r.screen(), 9, 150, edge, over == k.team)
		name := teamLabel(k.team)
		if len(k.rows) == 0 {
			name += " (empty)"
		}
		drawText(name, int32(k.r.X)+12, int32(k.r.Y)+10, cardPx, lightCol)
		small(&c.ai[k.team], suCard(k.team, cardAI))
		small(&c.person[k.team], suCard(k.team, cardPerson))
		if f := suCard(k.team, cardShare); change && u.has(st, f) {
			b := &c.share[k.team]
			uiButton(b.R.screen(), b.Label, cardPx, keyState{hot: wHot(b.R), focus: u.focus.Cur == f, on: st.shares(k.team)})
		} else if st.shares(k.team) {
			drawText("Shared army", int32(k.r.X)+84, int32(k.r.Y)+10, cardPx, rateColor)
		}
		sign(&c.drop[k.team], suCard(k.team, cardRemove), drawCross)
		if len(k.rows) > 0 {
			word := "Income"
			w, r := measureText(word, 16), c.rates[k.rows[0]].R
			x := int32(r.X+r.W/2) - w/2
			if !change { // there they are at the end of the rows
				x = int32(k.r.X+k.r.W) - 11 - w
			}
			if b := &c.share[k.team]; change && u.has(st, suCard(k.team, cardShare)) && float32(x) < b.R.X+b.R.W+6 {
				word = "" // a narrow window
			}
			drawText(word, x, int32(k.r.Y)+12, 16, lightDim)
		}
		for _, i := range k.rows {
			if r := c.rowR[i]; r.Y+r.H < c.area.Y || r.Y > c.area.Y+c.area.H {
				continue
			}
			a.drawSeat(u, st, l, i, change)
			sign(&c.move[i], suRow(i, rowMove), drawMove)
			sign(&c.remove[i], suRow(i, rowRemove), drawCross)
		}
	}
	if c.most > 0 {
		rl.EndScissorMode()
	}
	if i := c.held - 1; i >= 0 {
		r := wRect{c.heat.x - 12, c.heat.y - 12, 24, 24}
		fillRect(r.rl(), teamColors[c.seatID(st, i)])
		strokeRect(r.rl(), 2, rl.White)
	}
}

// drawSeat draws slot i's row but for the two signs at its end.
func (a *App) drawSeat(u *setupUI, st *GameSetup, l *netplay.Lobby, i int, change bool) {
	c := &u.teams
	r := c.rowR[i]
	y := int32(r.Y) + 9
	at := wRect{r.X + 6, r.Y + 9, 18, 18}
	id := c.seatID(st, i)
	if id > 0 {
		fillRect(at.rl(), teamColors[id])
	} else {
		strokeRect(at.rl(), 1.5, rl.Fade(lightDim, 0.6))
	}
	x := int32(c.levels[i].R.X)
	end := int32(c.styles[i].R.X + c.styles[i].R.W) // where the signs begin
	if !change {
		end = int32(r.X+r.W) - 6
	}
	right := func(s string, col rl.Color) {
		end -= measureText(s, cardPx)
		drawText(s, end, y, cardPx, col)
		end -= 12
	}
	if u.has(st, suRow(i, rowRate)) {
		if s, col := rateText(st.Rates[i]), lightDim; change {
			drawStepper(&c.rates[i], u.focus.Cur == suRow(i, rowRate), s, cardPx, st.Rates[i] != 0)
		} else {
			if st.Rates[i] != 0 {
				col = rateColor
			}
			right(s, col)
		}
	}
	name := func(s string, col rl.Color) { drawText(fitText(s, cardPx, end-x), x, y, cardPx, col) }
	switch c.seats[i] {
	case seatYou:
		drawDropdown(&c.levels[0], u.focus.Cur == suRow(0, rowLevel))
	case seatComputer:
		if change {
			drawDropdown(&c.levels[i], u.focus.Cur == suRow(i, rowLevel))
			drawDropdown(&c.styles[i], u.focus.Cur == suRow(i, rowStyle))
			break
		}
		right(aiStyles[st.Styles[i]].name, lightDim)
		name(aiLevels[st.Levels[i]].name, lightText)
	case seatOpen:
		if !change {
			b := &u.lobby.take[i]
			uiButton(b.R.screen(), b.Label, cardPx, keyState{hot: c.hot(b.R)})
		}
		name("Open place", rl.Fade(lightDim, 0.8))
	case seatHost, seatPerson:
		if l == nil {
			break
		}
		sl := l.Slots[i]
		switch {
		case i == 0:
			right("Host", lightDim)
		case sl.Ready:
			right("Ready", designGood)
		default:
			right("Not ready", rl.NewColor(255, 214, 120, 255))
		}
		if i > 0 && sl.Ping > 0 {
			right(fmt.Sprintf("%d ms", sl.Ping), rl.Fade(lightDim, 0.8))
		}
		col := lightText
		if i == l.You {
			col = rl.White
			strokeRect(wRect{at.X - 3, at.Y - 3, at.W + 6, at.H + 6}.rl(), 2, rl.White)
		}
		name(sl.Name, col)
	}
}

// drawCross and drawMove are the signs for taking away and for another team, around x, y.
func drawCross(x, y float32, col rl.Color) {
	const k = 5
	softLine([]rl.Vector2{{X: x - k, Y: y - k}, {X: x + k, Y: y + k}}, 2, col, nil)
	softLine([]rl.Vector2{{X: x - k, Y: y + k}, {X: x + k, Y: y - k}}, 2, col, nil)
}

func drawMove(x, y float32, col rl.Color) {
	for _, s := range []float32{-1, 1} { // one arrow there, one back
		dy := y + s*4
		softLine([]rl.Vector2{{X: x - s*8, Y: dy}, {X: x + s*8, Y: dy}}, 2, col, nil)
		softLine([]rl.Vector2{{X: x + s*4, Y: dy - 4}, {X: x + s*8, Y: dy}, {X: x + s*4, Y: dy + 4}}, 2, col, nil)
	}
}

// teamHint says what the sign under the cursor does, or "".
func (u *setupUI) teamHint(st *GameSetup) string {
	c := &u.teams
	for i, k := range c.seats {
		switch {
		case k == seatNone:
		case u.has(st, suRow(i, rowRate)) && c.hot(c.rates[i].R):
			return "Metal and energy income"
		case u.has(st, suRow(i, rowMove)) && c.hot(c.move[i].R):
			return "Move to the next team"
		case u.has(st, suRow(i, rowRemove)) && c.hot(c.remove[i].R):
			return "Remove player"
		}
	}
	for t := 1; t <= st.TeamCount; t++ {
		switch {
		case u.has(st, suCard(t, cardRemove)) && c.hot(c.drop[t].R):
			return "Remove team"
		case u.has(st, suCard(t, cardShare)) && wHot(c.share[t].R):
			return "One army for the whole team, with a commander for each player"
		}
	}
	return ""
}
