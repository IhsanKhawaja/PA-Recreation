package client

import (
	"fmt"
	"slices"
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
	ouSee
	ouWatch
	ouBack
	ouCount
)

// onlineUI is both screens' widgets.
type onlineUI struct {
	where string // the join code or address, as typed
	see   string // the same of a match to watch
	focus focusRing
	given givenName // the player's name

	create, join, watch, back Button
	nameR, whereR, seeR       wRect

	lobby lobbyUI
}

// lobbyUI is what the lobby has beyond the setup screen's widgets.
type lobbyUI struct {
	now     netplay.Lobby    // who is there
	set     []lobbyChange    // what the host did this frame
	take    [MaxSlots]Button // a guest's, on the open places
	taken   int              // the one that was pressed this frame, 0 = none
	copy    Button
	copied  float64 // seconds that it still says so
	address string
	focus   focusRing // a guest's two buttons
	leave   Button
	ready   Button
	look    watchUI // who watches (watchers.go)
}

func newOnlineUI() onlineUI {
	return onlineUI{focus: newFocusRing(ouCount), create: Button{Label: "Create match"}, join: Button{Label: "Join"}, watch: Button{Label: "Watch"}, back: Button{Label: "Back"},
		lobby: lobbyUI{take: takeButtons(), copy: Button{Label: "Copy"}, leave: Button{Label: "Leave"}, ready: Button{Label: "Ready"}, look: newWatchUI(), focus: newFocusRing(2), address: homeAddress()}}
}

func takeButtons() (b [MaxSlots]Button) {
	for i := range b {
		b[i].Label = "Take place"
	}
	return b
}

// typing reports whether a text field has the keys.
func (u *onlineUI) typing() bool {
	return u.focus.Cur == ouName || u.focus.Cur == ouWhere || u.focus.Cur == ouSee
}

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
			if u.seeR.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = ouSee
			}
		}
		if u.create.Update(in, u.focus.Cur == ouCreate).Fired {
			act = maCreate
		}
		if u.join.Update(in, u.focus.Cur == ouJoin).Fired {
			act = maJoin
		}
		if u.watch.Update(in, u.focus.Cur == ouWatch).Fired {
			act = maSpectate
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
	const col, apart, btn = 272, 28, 82
	u.create.R = wRect{panel.X + 24, top, col, setupRowH}
	for i, r := range []*wRect{&u.whereR, &u.seeR} {
		*r = wRect{u.create.R.X + float32(i+1)*(col+apart), top, col - btn - 8, setupRowH}
	}
	u.join.R = wRect{u.whereR.X + col - btn, top, btn, setupRowH}
	u.watch.R = wRect{u.seeR.X + col - btn, top, btn, setupRowH}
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
	drawHead("Spectate a match", u.seeR.X, u.seeR.Y-34)
	drawButtonW(&u.create, u.focus.Cur == ouCreate)
	drawField(u.whereR, u.where, "Join code or address", u.focus.Cur == ouWhere, a.frameNo)
	drawButtonW(&u.join, u.focus.Cur == ouJoin)
	drawField(u.seeR, u.see, "Join code or address", u.focus.Cur == ouSee, a.frameNo)
	drawButtonW(&u.watch, u.focus.Cur == ouWatch)
	under := u.create.R.Y + setupRowH + 10
	if o := a.onlineOptions(); !o.Codes() {
		small("Join codes are switched off.", u.create.R.X, under)
		small("The host's address, like 192.168.1.5", u.whereR.X, under)
	} else {
		small("You get a join code for the others.", u.create.R.X, under)
		small("The host has the code.", u.whereR.X, under)
	}
	small("Also one that has begun.", u.seeR.X, under)
	drawButtonW(&u.back, u.focus.Cur == ouBack)
	if busy {
		note := "Connecting to " + prettyWhere(a.net.where)
		if a.net.back {
			note = "Looking for your match"
		}
		if a.net.replay != nil {
			n, _ := a.net.percent()
			note = fmt.Sprintf("Playing up to where the others are: %d%%", n)
		}
		a.drawNotice(panel, note+strings.Repeat(".", a.frameNo/30%4), lightText, note+"...")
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
	case ouWhere, ouSee:
		at, act := &u.where, maJoin
		if u.focus.Cur == ouSee {
			at, act = &u.see, maSpectate
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			a.menu.action = act
		}
		*at = typed(*at, 60, addressRune)
		if pastePressed() {
			var b strings.Builder
			for _, r := range rl.GetClipboardText() {
				if addressRune(r) && b.Len() < 60 {
					b.WriteRune(r)
				}
			}
			*at = b.String()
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
		where, see := a.menu.online.where, a.menu.online.see
		a.menu.online = newOnlineUI()
		a.menu.online.where, a.menu.online.see = where, see
		a.menu.notice = ""
		a.menu.push(mmOnline)
	case maCreate:
		a.freshSeed()
		a.changeSettings(func(*Settings) {}) // the name
		if err := a.hostMatch(); err != nil {
			a.menu.notice = said(err)
			return
		}
		a.openLobby()
	case maJoin:
		a.changeSettings(func(*Settings) {})
		if t := a.lostMatch(); t != nil && t.Code != "" && meet.Normalize(a.menu.online.where) == meet.Normalize(t.Code) {
			a.rejoinMatch(t) // it is the one this player was in
			return
		}
		a.joinMatch(a.menu.online.where, false)
	case maSpectate:
		a.changeSettings(func(*Settings) {})
		a.joinMatch(a.menu.online.see, true)
	case maRejoin:
		if t := a.lostMatch(); t != nil {
			a.menu.online = newOnlineUI()
			a.menu.notice = ""
			a.menu.push(mmOnline)
			a.rejoinMatch(t)
		} else {
			a.menu.back = nil
		}
	case maLetGo:
		a.forgetMatch()
	case maReady:
		if a.net != nil && a.net.net != nil {
			l := a.net.net.Lobby()
			if _, watches := l.Me(); !watches {
				a.net.net.Ready(!l.Slots[l.You].Ready)
			}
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
		st, l := a.menu.setup.chosen(), a.net.host.Lobby()
		if st.New && !st.Designed {
			st.Made, st.Starts = st.System(), 0 // with room for those who didn't come too
		}
		st = st.withPlayers(players(l))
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
	a.menu.ui.back.Label, a.menu.ui.start.Label = "Leave", "Start match"
	a.menu.notice, a.menu.seedFocus = "", false
	a.menu.online.focus.Cur = -1
	a.menu.push(mmLobby)
}

// onlineFrame takes what came in from the network, and starts the match when
// the host has.
func (a *App) onlineFrame() {
	s := a.net
	if a.replayFrame(); s == nil || s.began {
		return
	}
	waiting := s.net == nil
	comes := s.back
	begin, started, err := s.poll()
	switch {
	case err != nil:
		if comes && !s.back {
			a.forgetMatch()
		}
		a.leaveOnline()
		a.menu.reset(mmMain)
		a.menu.push(mmOnline)
		a.menu.notice = said(err)
	case started:
		a.beginOnline(begin)
	case waiting && s.net != nil && !s.back:
		a.openLobby()
	}
	if s = a.net; s == nil || s.began || s.net == nil {
		return
	}
	a.hostFrame()
	s.lobbyNews(1.0 / 60)
	if s.host != nil {
		if s.listen != nil {
			code, _ := s.listen.Code()
			s.host.SetCode(code)
		}
		s.sendMatch(a.menu.setup)
	}
}

// sendMatch tells the others what the host has chosen, if it is something else now.
func (s *session) sendMatch(st GameSetup) {
	if raw, err := encodeMatch(st.chosen()); err == nil && string(raw) != s.raw {
		s.raw = string(raw)
		s.host.SetSettings(raw)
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
	others := len(begin.Watchers)
	for _, p := range begin.Players {
		if !p.AI && p.ID != begin.You {
			others++
		}
	}
	if s.listen != nil && others == 0 && begin.Seats == 0 { // or whoever loses the connection finds the match by it, and who wants to watch
		s.listen.Close()
		s.listen = nil
	}
	if _, _, behind := s.net.Behind(); behind {
		a.replayOnline(begin)
		return
	}
	drawLoading("Loading...")
	o, td := a.cfg.OnlineGame(s.net, begin, s.setup)
	a.showOnline(a.notedOnline(o, s.setup, begin.Players), td, begin)
}

// showOnline puts begin's match on the screen.
func (a *App) showOnline(o Sim, td []protocol.TerrainData, begin netplay.Start) {
	s := a.net
	localPlayer = max(begin.You, 1)
	nameOthers(begin.Players)
	a.loadGame(o, td)
	watching = begin.You == 0
	onlooker = watching
	noteKinds(s.setup, begin.Players)
	a.menu.reset(mmOff)
	a.menu.action = maNone // a second click on Start would begin a match against the computer
	a.resetMenuView()
	a.startView(!watching)
	for _, w := range begin.Watchers {
		if watching {
			break // they know
		}
		s.tell(newsLine{text: w.Name + " is watching.", left: 2 * newsTime})
	}
}

// ---------------------------------------------------------------- the lobby

// updateGuest runs one frame of a guest's buttons.
func (u *lobbyUI) updateGuest(in wInput) menuAction {
	u.focus.Update(in)
	if in.Pressed {
		u.focus.Cur = -1
	}
	for i := range u.take {
		if u.now.Slots[i].Kind == netplay.SlotOpen && u.take[i].Update(in, false).Fired {
			u.taken = i
		}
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
	host := s.host != nil
	guest := s.setup // a copy: the cards are laid out in it, and only the host's word changes the match
	st := &guest
	if lu.now = s.net.Lobby(); host {
		st, lu.now = &a.menu.setup, s.host.Lobby()
	}
	lay := u.layout(st, sw, sh)
	in := readWInput()
	if in.Pressed || len(in.Keys) > 0 {
		a.menu.notice = ""
	}
	act := maNone
	strip := wRect{lay.panel.X, lay.panel.Y - 62, lay.panel.W, 50}
	code, problem := s.demoCode, error(nil)
	if s.listen != nil {
		code, problem = s.listen.Code()
	}
	lu.copy.R = wRect{strip.X + 420, strip.Y + 7, 90, 36}
	if host {
		if code != "" && u.openDropdown() == nil && lu.copy.Update(in, false).Fired {
			act = maCopy
		}
		if x := u.update(st, lay.seed, in); x != maNone {
			act = x
		}
		if len(lu.set) > 0 {
			s.sendMatch(*st) // first, so that nobody sees a player without a team
			for _, c := range lu.set {
				s.host.SetSlot(c.slot, c.kind)
			}
			lu.set, lu.now = lu.set[:0], s.host.Lobby()
		}
		a.menu.seedFocus = u.focus.Cur == suSeed
	} else {
		lu.leave.R, lu.ready.R = u.back.R, u.start.R
		_, watches := lu.now.Me()
		if lu.ready.Label = "Ready"; !watches && lu.now.Slots[lu.now.You].Ready {
			lu.ready.Label = "Not ready"
		}
		if act = lu.updateGuest(in); lu.taken > 0 {
			s.net.Take(lu.taken)
			lu.taken = 0
		}
	}
	if host {
		c := watchChoices[lu.look.delay.Sel]
		s.host.SetWatching(c.seats, watchTicks(c.minutes))
	}
	lu.look.layout(&lu.now, host)
	if u.openDropdown() == nil {
		if lu.look.update(&lu.now, in, host); lu.look.wants {
			s.net.Take(netplay.MaxPlayers)
		} else if lu.look.sent > 0 {
			s.host.SendAway(lu.look.sent)
		}
	}
	l := lu.now
	lay = u.layout(st, sw, sh) // somebody may have come or gone
	if act != maNone {
		a.menu.action = act
	}

	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }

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
	if host && at != "" && s.listen != nil && s.listen.Listening() {
		if o.Codes() {
			at = "In your network: " + at
		}
		text(at, strip.X+strip.W-24-float32(measureText(at, wFontPx)), strip.Y+14, lightDim)
	}

	drawMenuPanel(lay.panel)
	a.drawMatchColumn(u, lay, st, !host)

	a.drawTeamColumn(u, lay, st, &l, host)
	if host {
		drawButtonW(&u.back, u.focus.Cur == suBack)
		drawButtonW(&u.start, u.focus.Cur == suStart)
	} else {
		drawButtonW(&lu.leave, lu.focus.Cur == 0)
		if _, watches := l.Me(); !watches {
			drawButtonW(&lu.ready, lu.focus.Cur == 1)
		}
	}
	lu.look.draw(&l, host, u.focus.Cur == suWatch)
	if n := a.menu.notice; n != "" {
		a.drawNotice(lay.panel, n, designBad, "")
	} else if t, ok := s.net.Trouble(); ok {
		a.drawNotice(lay.panel, troubleLine(t), designBad, "")
	} else if s.note != "" {
		a.drawNotice(lay.panel, s.note, lightText, "")
	} else if who := a.net.otherVersion(); who != "" && players(l) < 2 {
		a.drawNotice(lay.panel, who+" can't join with another version of the game. You both need the newest one.", designBad, "")
	} else if u.says != "" && host {
		a.drawNotice(lay.panel, u.says, lightDim, "")
	} else if hint := u.teamHint(st); hint != "" && host {
		a.drawNotice(lay.panel, hint, lightDim, "")
	} else if s := u.rulesSay(st); s != "" {
		a.drawNotice(lay.panel, s, lightDim, "")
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
	_, watches := l.Me()
	switch {
	case watches && slices.ContainsFunc(l.Slots[:], func(s netplay.Slot) bool { return s.Kind == netplay.SlotOpen }):
		return "You are watching this match. Take an open place if you would rather play."
	case watches:
		return "You are watching this match. It begins when " + l.Slots[0].Name + " starts it."
	case !host && l.Slots[l.You].Ready:
		return "The match begins when " + l.Slots[0].Name + " starts it."
	case !host:
		return "Press Ready when you are. When the host changes something, you are asked again."
	case players(l) < 2:
		return "Waiting for another player. You can also add a computer with + AI."
	case len(not) > 0:
		return "Waiting for " + listed(not) + " to be ready."
	}
	for _, s := range l.Slots {
		if s.Kind == netplay.SlotOpen {
			return "Ready to start. A place that nobody has taken by then stays empty."
		}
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
		fillBox(x+measureText(s, wFontPx)+3, int32(r.Y+r.H/2)-12, 2, 24, rl.White)
	}
}

// drawPicked marks s in a text field as picked: typing replaces it.
func drawPicked(r wRect, s string) {
	fillRound(rl.NewRectangle(r.X+10, r.Y+r.H/2-14, float32(measureText(s, wFontPx))+8, 28), 0.2, 4, rl.Fade(lightCol, 0.28))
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
