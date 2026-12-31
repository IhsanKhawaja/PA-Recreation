package client

import (
	"fmt"
	"os"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The list of saved matches in the main menu: go on with one, watch it, or
// delete it.

const (
	savesRows = 6   // on a page
	rowKeys   = 3   // buttons in a row: go on, watch, delete
	askTime   = 4.0 // seconds Delete waits for the second click
)

// savesList is the list's state and widgets.
type savesList struct {
	all  []savedMatch
	page int
	note string

	focus focusRing
	rows  [savesRows]wRect
	keys  [savesRows * rowKeys]Button
	older Button
	newer Button
	back  Button
	ask   int     // the match whose Delete was clicked once, -1 = none
	left  float64 // for the second click

	busy *catchUp // one being played up to where it was left
	of   uint64   // its ticks
	file string   // and where it is
}

// openSaves shows the list.
func (a *App) openSaves() {
	if a.cfg.Replay == nil || !a.menuOn() {
		return
	}
	if a.menu.top() != mmSaves {
		a.menu.push(mmSaves)
	}
	all := savedMatches(a.matchesDir())
	for i := range all {
		all[i].old = a.otherVersion(&all[i])
	}
	a.menu.saves = savesList{all: all, focus: newFocusRing(savesRows*rowKeys + 3), ask: -1,
		older: Button{Label: "Older"}, newer: Button{Label: "Newer"}, back: Button{Label: "Back"}}
}

// otherVersion reports whether another version of the game made m.
func (a *App) otherVersion(m *savedMatch) bool {
	return a.cfg.OnlineCheck != nil && m.Check != a.cfg.OnlineCheck()
}

// leaveSaves is Esc or Back there: it stops a match that is being played up
// first, and reports whether there was one.
func (a *App) leaveSaves() bool {
	b := a.menu.saves.busy
	if b != nil {
		b.stop.Store(true)
		a.menu.saves.busy = nil
	}
	return b != nil
}

// at is match i of the page, or nil.
func (l *savesList) at(i int) *savedMatch {
	if n := l.page*savesRows + i; n < len(l.all) {
		return &l.all[n]
	}
	return nil
}

func (l *savesList) pages() int { return max(1, (len(l.all)+savesRows-1)/savesRows) }

// can reports whether button k of row i does anything.
func (l *savesList) can(i, k int) bool {
	m := l.at(i)
	return m != nil && (k != 0 || m.canGoOn())
}

// usable reports whether widget w of the focus ring does.
func (l *savesList) usable(w int) bool {
	switch w -= savesRows * rowKeys; {
	case w < 0:
		w += savesRows * rowKeys
		return l.can(w/rowKeys, w%rowKeys)
	case w == 0:
		return l.page+1 < l.pages()
	case w == 1:
		return l.page > 0
	}
	return true
}

// update runs one frame of input: the button pressed in a row, or Back.
func (l *savesList) update(in wInput, frame float64) (row, key int, back bool) {
	row, key = -1, -1
	if l.left -= frame; l.left <= 0 {
		l.ask = -1
	}
	if l.busy != nil {
		return row, key, l.back.Update(in, true).Fired
	}
	l.focus.Update(in)
	for range l.focus.N {
		if (in.key(wkTab) || in.key(wkBackTab)) && !l.usable(l.focus.Cur) {
			l.focus.Update(in)
		}
	}
	first := savesRows * rowKeys
	for i := range l.keys {
		if l.usable(i) && l.keys[i].Update(in, l.focus.Cur == i).Fired {
			row, key = i/rowKeys, i%rowKeys
		}
	}
	if l.usable(first) && l.older.Update(in, l.focus.Cur == first).Fired {
		l.page++
	} else if l.usable(first+1) && l.newer.Update(in, l.focus.Cur == first+1).Fired {
		l.page--
	}
	return row, key, l.back.Update(in, l.focus.Cur == first+2).Fired
}

// layout places it all on a sw × sh screen.
func (l *savesList) layout(sw, sh int32) (panel wRect) {
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	w, h, gap, pad := 1500*k, 94*k, 10*k, 26*k
	panel = wRect{float32(sw)/2 - w/2, float32(sh)/5 + 84*k, w, 2*pad + savesRows*(h+gap) - gap}
	bw := [rowKeys]float32{150 * k, 150 * k, 150 * k}
	for i := range l.rows {
		r := wRect{panel.X + pad, panel.Y + pad + float32(i)*(h+gap), w - 2*pad, h}
		l.rows[i] = r
		x := r.X + r.W - 20*k
		for j := rowKeys - 1; j >= 0; j-- {
			x -= bw[j]
			l.keys[i*rowKeys+j].R = wRect{x, r.Y + 18*k, bw[j], h - 36*k}
			x -= 12 * k
		}
	}
	y, bh := panel.Y+panel.H+20*k, max(56*k, 40)
	l.back.R = wRect{float32(sw)/2 - 140, y, 280, bh}
	l.older.R = wRect{panel.X + panel.W - 160, y, 160, bh}
	l.newer.R = wRect{panel.X, y, 160, bh}
	return panel
}

// savesFrame takes the match that has been played up, once it is.
func (a *App) savesFrame() {
	l := &a.menu.saves
	if l.busy == nil {
		return
	}
	select {
	case err := <-l.busy.done:
		c := l.busy
		l.busy = nil
		if err != nil {
			l.note = sentence(err)
			if c.setup.War != nil {
				a.warMatchOff(l.file)
			}
			return
		}
		a.loadGame(c.sim, c.terrain)
		noteKinds(c.setup, nil)
		if c.setup.War == nil {
			a.menu.setup = c.setup.forMenu()
		}
		a.menu.reset(mmOff)
		a.resetMenuView()
		a.startView(true)
	default:
	}
}

// useSaved is button key of match m pressed.
func (a *App) useSaved(m *savedMatch, key int) {
	l := &a.menu.saves
	l.note = ""
	r, err := readMatch(m.file)
	var st GameSetup
	if err == nil {
		st, err = r.about.setup()
	}
	if err != nil {
		l.note = sentence(errNoMatch)
		return
	}
	other := a.otherVersion(&r.about)
	if key == 0 && other { // no need to play it up to see that
		l.note = sentence(errOtherVersion)
		return
	}
	if key == 0 {
		s, td := a.cfg.NewGame(st)
		l.busy, l.of, l.file = goOn(s, td, st, r), m.Ticks, m.file
		return
	}
	a.watch(r, st, m, other)
}

// watch begins to show m, which is r and began as st.
func (a *App) watch(r *recording, st GameSetup, m *savedMatch, other bool) {
	s, td := a.cfg.Replay(st, m.Players)
	localPlayer = m.You
	nameOthers(m.Players)
	p := newReplay(s, r)
	p.setup, p.players = st, m.Players
	if other {
		p.off.Store(1)
	}
	a.loadGame(p, td)
	noteKinds(st, m.Players)
	a.menu.reset(mmOff)
	a.resetMenuView()
	a.startView(false)
}

// draw updates and draws the list.
func (a *App) drawSaves(sw, sh int32) {
	l := &a.menu.saves
	panel := l.layout(sw, sh)
	row, key, back := l.update(readWInput(), float64(rl.GetFrameTime()))
	if back {
		a.menu.action = maBack
	}
	drawMenuPanel(panel)
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	if len(l.all) == 0 {
		textMid(faceBody, "Every match you play is kept here, and those you save from the pause menu.", int32(panel.X+panel.W/2), int32(panel.Y+panel.H/2)-20, max(int32(26*k), 15), lightDim)
	}
	big, small := max(int32(27*k), 15), max(int32(23*k), 14)
	for i, r := range l.rows {
		m := l.at(i)
		if m == nil {
			break
		}
		uiKey(r.screen(), keyState{})
		mid := r.Y + r.H/2
		title, about, result := m.words(time.Now())
		x := int32(r.X + 26*k)
		faceText(faceWide, title, x, int32(mid-30*k), big, lightText)
		faceText(faceBody, about, x, int32(mid+9*k), small, lightDim)
		col := lightDim
		if m.Won {
			col = lightCol
		}
		textRight(faceBody, result, int32(l.keys[i*rowKeys].R.X-26*k), int32(mid)-small*47/100, small, col)
		for j := range rowKeys {
			b := &l.keys[i*rowKeys+j]
			b.Label = [rowKeys]string{"Go on", "Watch", "Delete"}[j]
			if j == 2 && l.ask == l.page*savesRows+i {
				b.Label = "Sure?"
			}
			if l.can(i, j) {
				drawButtonW(b, l.busy == nil && l.focus.Cur == i*rowKeys+j)
			}
		}
	}
	if l.busy != nil {
		l.back.Label = "Cancel"
	} else {
		l.back.Label = "Back"
		if l.usable(savesRows * rowKeys) {
			drawButtonW(&l.older, l.focus.Cur == savesRows*rowKeys)
		}
		if l.usable(savesRows*rowKeys + 1) {
			drawButtonW(&l.newer, l.focus.Cur == savesRows*rowKeys+1)
		}
	}
	drawButtonW(&l.back, l.busy != nil || l.focus.Cur == savesRows*rowKeys+2)
	switch {
	case l.busy != nil:
		a.drawCatchUp(sw, sh, k)
	case row >= 0:
		l.note = ""
		m := l.at(row)
		if key < 2 {
			a.useSaved(m, key)
			break
		}
		if n := l.page*savesRows + row; l.ask != n {
			l.ask, l.left = n, askTime
			break
		}
		if err := os.Remove(m.file); err != nil {
			l.note = "It couldn't be deleted."
		}
		page := l.page
		a.openSaves()
		a.menu.saves.page = min(page, a.menu.saves.pages()-1)
	case l.note != "":
		p := panel
		p.H += 80 * k
		a.drawNotice(p, l.note, designBad, "")
	}
}

// drawCatchUp shows how far the match has been played up.
func (a *App) drawCatchUp(sw, sh int32, k float32) {
	l := &a.menu.saves
	at := l.busy.at.Load()
	r := wRect{float32(sw)/2 - 330*k, float32(sh)/2 - 90*k, 660 * k, 180 * k}
	fillBox(0, 0, sw, int32(l.back.R.Y)-8, rl.NewColor(0, 6, 9, 170))
	drawMenuPanel(r)
	size := max(int32(28*k), 16)
	textMid(faceBody, "Playing it up to "+clockText(l.of)+" again", int32(r.X+r.W/2), int32(r.Y+36*k), size, lightText)
	bar := wRect{r.X + 40*k, r.Y + 104*k, r.W - 80*k, 22 * k}
	uiWell(bar.screen(), false)
	bar.W *= float32(at) / float32(max(l.of, 1))
	fillRect(rl.NewRectangle(bar.X, bar.Y, bar.W, bar.H), rl.Fade(lightCol, 0.8))
}

// words are what the list says about m.
func (m *savedMatch) words(now time.Time) (title, about, result string) {
	at := m.Saved.Local()
	title = at.Format("Jan 2, 3:04 PM")
	if at.Year() != now.Year() {
		title = at.Format("Jan 2 2006, 3:04 PM")
	}
	if !m.own {
		title += "  (saved)"
	}
	st, _ := m.setup()
	if w := st.War; w != nil {
		about = fmt.Sprintf("The war, match %d: %s", w.Mission+1, w.Match().Title)
	}
	place := SizeNames[st.Size]
	if s := st.System(); s != nil {
		place = s.Home.Name
	}
	if about != "" {
		place = ""
	} else if len(m.Players) > 0 {
		var names []string
		for _, p := range m.Players {
			switch {
			case p.ID == m.You:
			case p.AI:
				names = append(names, "AI")
			default:
				names = append(names, p.Name)
			}
		}
		about = "With " + listed(names)
	} else if n := st.Players(); st.Spectate() {
		about = fmt.Sprintf("%d AIs among themselves", n)
	} else if about = "Against the AI"; n > 2 {
		about = fmt.Sprintf("With %d AIs", n-1)
	}
	if place != "" {
		about += " on " + place
	}
	switch {
	case m.Over && len(m.Players) == 0 && st.Spectate():
		result = "Over"
	case m.Over && m.Won:
		result = "Won"
	case m.Over:
		result = "Lost"
	default:
		result = "Left"
	}
	result += " after " + clockText(m.Ticks)
	if m.old {
		result += ", another version"
	}
	return title, strings.TrimSpace(about), result
}
