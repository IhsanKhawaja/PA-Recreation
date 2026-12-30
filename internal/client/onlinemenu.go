package client

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// The screens before a match with other people (NET-3): Multiplayer, where one
// is created or joined, and the lobby, where the host sets it up. The lobby
// looks like the setup screen (skirmish.go), whose widgets the host has there.

// Tab order of the Multiplayer screen.
const (
	ouName = iota
	ouCreate
	ouWhere
	ouJoin
	ouBack
	ouCount
)

// onlineUI is both screens' widgets.
type onlineUI struct {
	where string // the join code or address, as typed
	focus focusRing
	given givenName // the player's name

	create, join, back Button
	nameR, whereR      wRect

	lobby lobbyUI
}

// lobbyUI is what the lobby has beyond the setup screen's widgets.
type lobbyUI struct {
	slots    [MaxSlots]Dropdown // the host's, from the second on
	kinds    [MaxSlots]netplay.SlotKind
	copy     Button
	copied   float64 // seconds that it still says so
	address  string
	focus    focusRing // a guest's two buttons
	leave    Button
	ready    Button
	setSlot  int // the slot changed this frame, 0 = none
	setSlotK netplay.SlotKind
	setLevel uint8 // of an AI
}

func newOnlineUI() onlineUI {
	return onlineUI{focus: newFocusRing(ouCount), create: Button{Label: "Create match"}, join: Button{Label: "Join"}, back: Button{Label: "Back"},
		lobby: lobbyUI{copy: Button{Label: "Copy"}, leave: Button{Label: "Leave"}, ready: Button{Label: "Ready"}, focus: newFocusRing(2), address: homeAddress()}}
}

// typing reports whether a text field has the keys.
func (u *onlineUI) typing() bool { return u.focus.Cur == ouName || u.focus.Cur == ouWhere }

// update runs one frame of the Multiplayer screen's input. While the game is
// connecting only Back works.
func (u *onlineUI) update(in wInput, busy bool) menuAction {
	act := maNone
	if !busy {
		if u.typing() { // the space bar is text there
			keys := in.Keys[:0:0]
			for _, k := range in.Keys {
				if k != wkLeft && k != wkRight {
					keys = append(keys, k)
				}
			}
			in.Keys = keys
		}
		u.focus.Update(in)
		if in.Pressed {
			u.focus.Cur = -1
			if u.nameR.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = ouName
			}
			if u.whereR.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = ouWhere
			}
		}
		if u.create.Update(in, u.focus.Cur == ouCreate).Fired {
			act = maCreate
		}
		if u.join.Update(in, u.focus.Cur == ouJoin).Fired {
			act = maJoin
		}
	}
	if u.back.Update(in, u.focus.Cur == ouBack).Fired {
		act = maBack
	}
	return act
}

// layout places the Multiplayer screen's widgets.
func (u *onlineUI) layout(sw, sh int32) (panel wRect) {
	cx := float32(sw / 2)
	panel = wRect{cx - 460, float32(sh/5) + 104, 920, 330}
	u.nameR = wRect{cx - 180, panel.Y + 24, 360, setupRowH}
	top := panel.Y + 146
	u.create.R = wRect{panel.X + 24, top, 412, setupRowH}
	u.whereR = wRect{cx + 24, top, 292, setupRowH}
	u.join.R = wRect{cx + 326, top, 110, setupRowH}
	u.back.R = wRect{cx - 140, panel.Y + panel.H - setupRowH - 24, 280, setupRowH}
	return panel
}

// drawOnlineScreen updates and draws the Multiplayer screen.
func (a *App) drawOnlineScreen(sw, sh int32) {
	u := &a.menu.online
	busy := a.net != nil
	in := readWInput()
	panel := u.layout(sw, sh)
	if in.Pressed || len(in.Keys) > 0 {
		a.menu.notice = ""
	}
	u.back.Label = "Back"
	if busy {
		u.back.Label = "Cancel"
	}
	if act := u.update(in, busy); act != maNone {
		a.menu.action = act
	}

	drawMenuPanel(panel)
	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }
	small := func(s string, x, y float32) { drawText(s, int32(x), int32(y), 18, lightDim) }
	text("Your name", u.nameR.X-130, u.nameR.Y+13, lightDim)
	drawField(u.nameR, a.settings.Online.Name, "", u.focus.Cur == ouName, a.frameNo)
	if u.given.fresh && u.focus.Cur == ouName {
		drawPicked(u.nameR, a.settings.Online.Name)
	}
	softLine([]rl.Vector2{{X: panel.X + 24, Y: panel.Y + 92}, {X: panel.X + panel.W - 24, Y: panel.Y + 92}}, 1.2, rl.Fade(lightCol, 0.35), nil)
	drawHead("Create a match", u.create.R.X, u.create.R.Y-34)
	drawHead("Join a match", u.whereR.X, u.whereR.Y-34)
	drawButtonW(&u.create, u.focus.Cur == ouCreate)
	drawField(u.whereR, u.where, "Join code or address", u.focus.Cur == ouWhere, a.frameNo)
	drawButtonW(&u.join, u.focus.Cur == ouJoin)
	under := u.create.R.Y + setupRowH + 10
	if o := a.onlineOptions(); !o.Codes() {
		small("Up to 4 players. Join codes are switched off.", u.create.R.X, under)
		small("The host's address, like 192.168.1.5", u.whereR.X, under)
	} else {
		small("Up to 4 players. You get a join code for them.", u.create.R.X, under)
		small("The host has the code.", u.whereR.X, under)
	}
	drawButtonW(&u.back, u.focus.Cur == ouBack)
	if busy {
		note := "Connecting to " + prettyWhere(a.net.where)
		note += strings.Repeat(".", a.frameNo/30%4)
		a.drawNotice(panel, note, lightText, "Connecting to "+prettyWhere(a.net.where)+"...")
	} else if a.menu.notice != "" {
		a.drawNotice(panel, a.menu.notice, designBad, "")
	}
}

// onlineTyping gives this frame's keys to the field that has the focus.
func (a *App) onlineTyping() {
	u := &a.menu.online
	if a.net != nil {
		return
	}
	u.given.look(u.focus.Cur, ouName, a.settings.Online.Name, defaultSettings.Online.Name)
	switch u.focus.Cur {
	case ouName:
		name := typed(a.settings.Online.Name, netplay.MaxName, func(r rune) bool { return r >= ' ' && r <= 'ÿ' && r != 127 })
		if name != a.settings.Online.Name {
			a.settings.Online.Name = u.given.change(a.settings.Online.Name, name) // saved, and made one that can be, when it is used
		}
	case ouWhere:
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			a.menu.action = maJoin
		}
		u.where = typed(u.where, 60, addressRune)
		if pastePressed() {
			var b strings.Builder
			for _, r := range rl.GetClipboardText() {
				if addressRune(r) && b.Len() < 60 {
					b.WriteRune(r)
				}
			}
			u.where = b.String()
		}
	}
}

// pastePressed is Ctrl+V, or Cmd+V on a Mac.
func pastePressed() bool {
	hold := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) || rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper)
	return hold && rl.IsKeyPressed(rl.KeyV)
}

// onlineAction runs a button of these screens.
func (a *App) onlineAction(act menuAction) {
	switch act {
	case maOnline:
		if a.cfg.OnlineGame == nil {
			return
		}
		where := a.menu.online.where
		a.menu.online = newOnlineUI()
		a.menu.online.where = where
		a.menu.notice = ""
		a.menu.push(mmOnline)
	case maCreate:
		a.changeSettings(func(*Settings) {}) // the name
		if err := a.hostMatch(); err != nil {
			a.menu.notice = said(err)
			return
		}
		a.openLobby()
	case maJoin:
		a.changeSettings(func(*Settings) {})
		a.joinMatch(a.menu.online.where)
	case maReady:
		if a.net != nil && a.net.net != nil {
			l := a.net.net.Lobby()
			a.net.net.Ready(!l.Slots[l.You].Ready)
		}
	case maCopy:
		if a.net != nil && a.net.listen != nil {
			if code, _ := a.net.listen.Code(); code != "" {
				rl.SetClipboardText(meet.Pretty(code))
				a.menu.online.lobby.copied = 2
			}
		}
	case maStart: // in the lobby
		if a.net == nil || a.net.host == nil {
			return
		}
		st := a.menu.setup.parsed().withPlayers(players(a.net.net.Lobby()))
		l := a.net.net.Lobby()
		_, err := st.teamsOf(func(i int) bool { return l.Slots[i].Kind == netplay.SlotAI || l.Slots[i].Kind == netplay.SlotPlayer })
		if err == nil {
			st.Teams = [MaxSlots]uint8{} // looked at just now, by slot
			err = a.checkMatch(st)
		}
		if err == nil {
			err = a.net.host.Start()
		}
		if err != nil {
			a.menu.notice = said(err)
		}
	}
}

// said is err for the player. Those from the network are whole sentences already.
func said(err error) string {
	if s := err.Error(); strings.HasSuffix(s, ".") {
		return s
	}
	return sentence(err)
}

func (a *App) openLobby() {
	a.menu.ui = newSetupUI()
	a.menu.ui.systems = a.systems()
	a.menu.ui.lobby = &a.menu.online.lobby
	a.menu.ui.size.Most = 6 // the panel is lower here
	a.menu.ui.back.Label, a.menu.ui.start.Label = "Leave", "Start match"
	a.menu.notice, a.menu.seedFocus = "", false
	a.menu.online.focus.Cur = -1
	a.menu.push(mmLobby)
}

// onlineFrame takes what came in from the network, and starts the match when
// the host has.
func (a *App) onlineFrame() {
	s := a.net
	if s == nil || s.began {
		return
	}
	waiting := s.net == nil
	begin, started, err := s.poll()
	switch {
	case err != nil:
		a.leaveOnline()
		a.menu.reset(mmMain)
		a.menu.push(mmOnline)
		a.menu.notice = said(err)
	case started:
		a.beginOnline(begin)
	case waiting && s.net != nil:
		a.openLobby()
	case s.host != nil:
		if raw, err := encodeMatch(a.menu.setup); err == nil && string(raw) != s.raw {
			s.raw = string(raw)
			s.host.SetSettings(raw)
		}
	}
}

// nameOthers names the players of a match with other people; nil is one without.
func nameOthers(players []netplay.Player) {
	playerNames = nil
	n := 0
	for _, p := range players {
		if playerNames == nil {
			playerNames = map[protocol.PlayerID]string{}
		}
		playerNames[p.ID] = p.Name
		if p.AI {
			n++
			playerNames[p.ID] = fmt.Sprintf("AI %d", n)
		}
	}
}

// beginOnline makes the match and shows it.
func (a *App) beginOnline(begin netplay.Start) {
	s := a.net
	s.began = true
	if s.listen != nil {
		s.listen.Close() // nobody can come any more
	}
	drawLoading("Loading...")
	o, td := a.cfg.OnlineGame(s.net, begin, s.setup)
	localPlayer = begin.You
	nameOthers(begin.Players)
	a.loadGame(a.notedOnline(o, s.setup, begin.Players), td)
	a.menu.reset(mmOff)
	a.resetMenuView()
	a.startView(true)
}

// ---------------------------------------------------------------- the lobby

// slotOptions is what the host can do with a slot, and which of it is so.
// level is an AI's.
func slotOptions(s netplay.Slot, level uint8) (options []string, sel int) {
	if s.Kind == netplay.SlotPlayer {
		return []string{slotState(s, 0), "Remove"}, 0
	}
	options, sel = []string{"Open", "Closed"}, int(s.Kind)
	for i, l := range levelOrder {
		options = append(options, aiLevels[l].name)
		if s.Kind == netplay.SlotAI && l == level {
			sel = 2 + i
		}
	}
	return options, sel
}

// slotState is the words for a slot that can't be changed here.
func slotState(s netplay.Slot, level uint8) string {
	switch {
	case s.Kind == netplay.SlotOpen:
		return "Open"
	case s.Kind == netplay.SlotClosed:
		return "Closed"
	case s.Kind == netplay.SlotAI:
		return aiLevels[level].name
	case s.Ready:
		return "Ready"
	}
	return "Not ready"
}

// show makes the host's lists show l, with levels for the computer players.
func (u *lobbyUI) show(l netplay.Lobby, levels [MaxSlots]uint8) {
	for i := 1; i < MaxSlots; i++ {
		d := &u.slots[i]
		if l.Slots[i].Kind != u.kinds[i] && (d.Open || l.Slots[i].Kind == netplay.SlotPlayer) {
			d.Open = false // somebody came or went under it
		}
		u.kinds[i] = l.Slots[i].Kind
		d.Options, d.Sel = slotOptions(l.Slots[i], levels[i])
	}
}

// pick is option o of slot i's list picked. It reports whether that is an AI,
// of setLevel.
func (u *lobbyUI) pick(i, o int) (ai bool) {
	u.setSlot, u.setSlotK = i, netplay.SlotKind(min(o, int(netplay.SlotAI)))
	if u.kinds[i] == netplay.SlotPlayer {
		u.setSlotK = netplay.SlotClosed // so that they don't come straight back
		return false
	}
	if u.setSlotK == netplay.SlotAI {
		u.setLevel = levelOrder[o-int(netplay.SlotAI)]
		return true
	}
	return false
}

// updateGuest runs one frame of a guest's two buttons.
func (u *lobbyUI) updateGuest(in wInput) menuAction {
	u.focus.Update(in)
	if in.Pressed {
		u.focus.Cur = -1
	}
	if u.leave.Update(in, u.focus.Cur == 0).Fired {
		return maBack
	}
	if u.ready.Update(in, u.focus.Cur == 1).Fired {
		return maReady
	}
	return maNone
}

// drawLobby updates and draws the lobby.
func (a *App) drawLobby(sw, sh int32) {
	s := a.net
	if s == nil || s.net == nil {
		return
	}
	u, lu := &a.menu.ui, &a.menu.online.lobby
	l := s.net.Lobby()
	host := s.host != nil
	lay := u.layout(sw, sh)
	in := readWInput()
	if in.Pressed || len(in.Keys) > 0 {
		a.menu.notice = ""
	}
	st := &s.setup
	act := maNone
	strip := wRect{lay.panel.X, lay.panel.Y - 62, lay.panel.W, 50}
	code, problem := "", error(nil)
	if s.listen != nil {
		code, problem = s.listen.Code()
	}
	lu.copy.R = wRect{strip.X + 420, strip.Y + 7, 90, 36}
	if host {
		st = &a.menu.setup
		lu.show(l, st.Levels)
		if code != "" && u.openDropdown() == nil && lu.copy.Update(in, false).Fired {
			act = maCopy
		}
		if x := u.update(st, lay.seed, in); x != maNone {
			act = x
		}
		if lu.setSlot > 0 {
			s.host.SetSlot(lu.setSlot, lu.setSlotK)
			lu.setSlot = 0
		}
		a.menu.seedFocus = u.focus.Cur == suSeed
	} else {
		lu.leave.R, lu.ready.R = u.back.R, u.start.R
		if lu.ready.Label = "Ready"; l.Slots[l.You].Ready {
			lu.ready.Label = "Not ready"
		}
		act = lu.updateGuest(in)
	}
	if act != maNone {
		a.menu.action = act
	}

	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }
	plain := func(r wRect, txt string, col rl.Color) {
		text(txt, r.X+r.W/2-float32(measureText(txt, wFontPx))/2, r.Y+13, col)
	}

	// How others get in, or how this player did.
	drawMenuPanel(strip)
	at, o := lu.address, a.onlineOptions()
	switch {
	case !host:
		way := map[connect.Way]string{connect.Direct: "Connected directly", connect.Relayed: "Connected through the meeting point", connect.Address: "Connected by address"}[s.way]
		text(fmt.Sprintf("%s's match", l.Slots[0].Name), strip.X+24, strip.Y+14, lightText)
		w := measureText(way, wFontPx)
		text(way, strip.X+strip.W-24-float32(w), strip.Y+14, lightDim)
	case !o.Codes():
		text("Join codes are switched off. In your network others join by address:", strip.X+24, strip.Y+14, lightDim)
	case problem != nil && code == "":
		text(problem.Error(), strip.X+24, strip.Y+14, rl.NewColor(255, 214, 120, 255))
	case code == "":
		text("Getting a join code...", strip.X+24, strip.Y+14, lightDim)
	default:
		text("Join code", strip.X+24, strip.Y+14, lightDim)
		glowText(faceBold, meet.Pretty(code), int32(strip.X)+170, int32(strip.Y)+8, 36, rl.White, rl.Fade(lightCol, 0.45), 6)
		if lu.copied > 0 {
			lu.copied -= float64(rl.GetFrameTime())
			lu.copy.Label = "Copied"
		} else {
			lu.copy.Label = "Copy"
		}
		drawButtonW(&lu.copy, false)
	}
	if host && at != "" && s.listen.Listening() {
		if o.Codes() {
			at = "In your network: " + at
		}
		text(at, strip.X+strip.W-24-float32(measureText(at, wFontPx)), strip.Y+14, lightDim)
	}

	drawMenuPanel(lay.panel)
	a.drawMatchColumn(u, lay, st, !host)

	// The players, each in the color they will have.
	drawHead("Players", lay.right, lay.headY)
	id := 0
	for i, sl := range l.Slots {
		y := lay.rowY[i]
		col, name, nameCol := rl.Fade(rl.Gray, 0.3), "Free", rl.Fade(lightDim, 0.7)
		if sl.Kind == netplay.SlotAI || sl.Kind == netplay.SlotPlayer {
			id++
			col, name, nameCol = teamColors[id], sl.Name, lightText
			if sl.Kind == netplay.SlotAI {
				name = "Computer"
			}
		} else if sl.Kind == netplay.SlotClosed {
			name = "Closed"
		}
		rl.DrawRectangleRec(wRect{lay.right, y + 12, 24, 24}.rl(), col)
		if i == l.You {
			rl.DrawRectangleLinesEx(wRect{lay.right - 4, y + 8, 32, 32}.rl(), 2, lightText)
		}
		r, tr := u.slots[i].R, u.teams[i].R
		text(fitText(name, wFontPx, int32(tr.X-lay.right)-110), lay.right+40, y+13, nameCol)
		if host && u.computer(st, i) {
			drawDropdown(&u.styles[i], u.focus.Cur == suStyle1+i)
		} else if sl.Kind == netplay.SlotAI {
			plain(u.styles[i].R, aiStyles[st.Styles[i]].name, lightDim)
		}
		if i > 0 && sl.Kind == netplay.SlotPlayer {
			ping := fmt.Sprintf("%d ms", sl.Ping)
			drawText(ping, int32(tr.X)-10-measureText(ping, 18), int32(y)+15, 18, lightDim)
		}
		switch {
		case sl.Kind != netplay.SlotAI && sl.Kind != netplay.SlotPlayer:
		case host:
			drawButtonW(&u.teams[i], u.focus.Cur == suTeam1+i)
		default:
			plain(tr, teamLabels[st.Teams[i]], lightDim)
		}
		switch {
		case i == 0:
			plain(r, "Host", lightDim)
		case host:
			drawDropdown(&lu.slots[i], u.focus.Cur == lobbyFocus(i))
		default:
			plain(r, slotState(sl, st.Levels[i]), lightDim)
		}
	}
	if host {
		drawButtonW(&u.back, u.focus.Cur == suBack)
		drawButtonW(&u.start, u.focus.Cur == suStart)
	} else {
		drawButtonW(&lu.leave, lu.focus.Cur == 0)
		drawButtonW(&lu.ready, lu.focus.Cur == 1)
	}
	if n := a.menu.notice; n != "" {
		a.drawNotice(lay.panel, n, designBad, "")
	} else if who := a.net.otherVersion(); who != "" && players(l) < 2 {
		a.drawNotice(lay.panel, who+" can't join with another version of the game. You both need the newest one.", designBad, "")
	} else {
		a.drawNotice(lay.panel, lobbyHint(l, host), lightDim, "")
	}
	if host {
		for _, w := range u.dropdowns() {
			drawDropdownList(w.d)
		}
	}
}

// otherVersion is who couldn't join the host's match with another version of
// the game, or "".
func (s *session) otherVersion() string {
	if s == nil || s.host == nil {
		return ""
	}
	return s.host.OtherVersion()
}

// lobbyHint is what this player can wait for or do.
func lobbyHint(l netplay.Lobby, host bool) string {
	var not []string
	for i, s := range l.Slots {
		if i > 0 && s.Kind == netplay.SlotPlayer && !s.Ready {
			not = append(not, s.Name)
		}
	}
	switch {
	case !host && l.Slots[l.You].Ready:
		return "The match begins when " + l.Slots[0].Name + " starts it."
	case !host:
		return "Press Ready when you are. A change of the match asks you again."
	case players(l) < 2:
		return "Waiting for another player. You can also give a place to the AI."
	case len(not) > 0:
		return "Waiting for " + listed(not) + " to be ready."
	}
	return "Everybody is ready."
}

// ---------------------------------------------------------------- drawing

func drawMenuPanel(r wRect) { uiPanel(r.screen()) }

// drawHead draws a heading on a menu's panel.
func drawHead(s string, x, y float32) { faceText(faceWide, s, int32(x), int32(y)+2, 19, lightCol) }

// drawField draws a text field, with hint in it while it is empty.
func drawField(r wRect, s, hint string, focused bool, frameNo int) {
	uiWell(r.screen(), focused)
	x, y := int32(r.X)+14, int32(r.Y+r.H/2)-wFontPx*47/100
	if s == "" && !focused {
		drawText(hint, x, y, wFontPx, rl.Fade(uiText(true), 0.7))
		return
	}
	for measureText(s, wFontPx) > int32(r.W)-30 { // the end is what is being typed
		s = string([]rune(s)[1:])
	}
	drawText(s, x, y, wFontPx, uiText(false))
	if focused && frameNo/30%2 == 0 {
		rl.DrawRectangle(x+measureText(s, wFontPx)+3, int32(r.Y+r.H/2)-12, 2, 24, rl.White)
	}
}

// drawPicked marks s in a text field as picked: typing replaces it.
func drawPicked(r wRect, s string) {
	rl.DrawRectangleRounded(rl.NewRectangle(r.X+10, r.Y+r.H/2-14, float32(measureText(s, wFontPx))+8, 28), 0.2, 4, rl.Fade(lightCol, 0.28))
}

// drawNotice draws a line under a panel. as, if not empty, is what to center
// it by, for a text that changes.
func (a *App) drawNotice(panel wRect, s string, col rl.Color, as string) {
	if as == "" {
		as = s
	}
	w := float32(measureText(as, wFontPx))
	x, y := panel.X+panel.W/2-w/2, panel.Y+panel.H+18
	lightPlate(boxAt(float64(x)-22, float64(y)-9, float64(w)+44, float64(wFontPx)+20), 10, 214, 90, false)
	drawText(s, int32(x), int32(y), wFontPx, col)
}
