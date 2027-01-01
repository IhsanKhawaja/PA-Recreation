package client

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// The solar systems there are to play on: those made here and the premade ones, as
// a list with a map of the one that is picked. As in Titans it is where the main menu's
// System creator begins, and where a host loads a system for a match. New system and
// Edit go on to the designer (designer.go).

// savedPlanet is a system's file.
type savedPlanet struct {
	path string
	sys  planetspec.System
}

// savedSystems are the systems saved in dir, the newest first, and how many files
// there couldn't be read.
func savedSystems(dir string) (out []savedPlanet, bad int) {
	if dir == "" {
		return nil, 0
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	when := map[string]time.Time{}
	for _, p := range names {
		s, err := planetspec.Load(p)
		if err != nil {
			bad++
			continue
		}
		if st, err := os.Stat(p); err == nil {
			when[p] = st.ModTime()
		}
		out = append(out, savedPlanet{p, s})
	}
	slices.SortStableFunc(out, func(a, b savedPlanet) int { return when[b.path].Compare(when[a.path]) })
	return out, bad
}

// systemRow is a system in the list.
type systemRow struct {
	sys   planetspec.System
	path  string // its file, "" = none
	draft bool   // the designer has it with changes that aren't saved
}

// Tab order of the list. What isn't there now (has) is passed over.
const (
	syYours = iota
	syPremade
	syList
	syBack
	syNew
	syPaste
	syRename
	syDelete
	syCopy
	syEdit
	syUse
	syCount
)

const (
	sysRowStep = 46
	sysRowH    = 40
	maxSysRows = 16 // more never fit
)

// systemsUI is the list's state and widgets.
type systemsUI struct {
	dir  string
	own  []systemRow
	pre  []systemRow
	bad  int    // files that couldn't be read
	tab  int    // 0 = own, 1 = premade
	sel  [2]int // the one picked on each
	top  [2]int // the first one shown
	rows int    // how many are

	focus  focusRing
	tabs   [2]Button
	list   wRect
	back   Button
	fresh  Button
	paste  Button
	remove Button
	rename Button
	copy   Button
	edit   Button
	use    Button
	field  wRect

	ask    bool // Delete was clicked once
	left   float64
	naming bool
	name   string
	given  givenName
	note   string  // what couldn't be done
	copied float64 // seconds for which it says that the code is on the clipboard
	chart  chart   // systemchart.go
	shown  planetspec.System
}

func newSystemsUI() systemsUI {
	u := systemsUI{focus: newFocusRing(syCount), rows: 1,
		tabs: [2]Button{{Label: "Yours"}, {Label: "Premade"}}, back: Button{Label: "Back"}, fresh: Button{Label: "New system"},
		paste: Button{Label: "Paste code"}, copy: Button{Label: "Copy code"}, rename: Button{Label: "Rename"}, edit: Button{Label: "Edit"}, use: Button{Label: "Play"}}
	for _, s := range planetspec.Premade() {
		u.pre = append(u.pre, systemRow{sys: s})
	}
	return u
}

// all is the list that is shown.
func (u *systemsUI) all() []systemRow {
	if u.tab == 0 {
		return u.own
	}
	return u.pre
}

// picked is the system that is picked, or nil.
func (u *systemsUI) picked() *systemRow {
	if l := u.all(); u.sel[u.tab] < len(l) {
		return &l[u.sel[u.tab]]
	}
	return nil
}

// pick picks row i and brings it into sight.
func (u *systemsUI) pick(i int) {
	i = max(min(i, len(u.all())-1), 0)
	if i != u.sel[u.tab] {
		u.settle()
	}
	u.sel[u.tab] = i
	u.scroll(max(min(u.top[u.tab], i), i-u.rows+1))
}

func (u *systemsUI) scroll(top int) { u.top[u.tab] = max(min(top, len(u.all())-u.rows), 0) }

// find picks the row that is, and reports whether there is one.
func (u *systemsUI) find(is func(systemRow) bool) bool {
	for t, l := range [2][]systemRow{u.own, u.pre} {
		if i := slices.IndexFunc(l, is); i >= 0 {
			u.tab = t
			u.pick(i)
			return true
		}
	}
	return false
}

// settle takes back a Delete that waits for the second click, and a name being typed.
func (u *systemsUI) settle() { u.ask, u.naming, u.note = false, false, "" }

// stop is Esc or Back: it reports whether there was something else to end than the screen.
func (u *systemsUI) stop() bool {
	was := u.naming || u.ask
	u.settle()
	return was
}

// load reads the saved systems again. d is the designer, which may have one that isn't.
func (u *systemsUI) load(dir string, d *designer) {
	saved, bad := savedSystems(dir)
	u.dir, u.bad, u.own = dir, bad, nil
	for _, f := range saved {
		r := systemRow{sys: f.sys, path: f.path}
		if d.unsaved() && d.path == f.path {
			r.sys, r.draft = d.sys, true
		}
		u.own = append(u.own, r)
	}
	if d.unsaved() && !slices.ContainsFunc(u.own, func(r systemRow) bool { return r.draft }) {
		u.own = slices.Insert(u.own, 0, systemRow{sys: d.sys, draft: true})
	}
	u.sel[0] = max(min(u.sel[0], len(u.own)-1), 0)
}

// has reports whether widget f does anything now.
func (u *systemsUI) has(f int) bool {
	r := u.picked()
	switch f {
	case syList, syEdit:
		return r != nil
	case syUse, syCopy:
		return r != nil && r.sys.Check() == nil
	case syDelete:
		return r != nil && u.tab == 0
	case syRename:
		return r != nil && r.path != "" && !r.draft
	}
	return true
}

// update runs one frame of input. frame is how long it is, d the designer.
func (u *systemsUI) update(in wInput, frame float64, d *designer) menuAction {
	if u.left -= frame; u.left <= 0 {
		u.ask = false
	}
	u.copied -= frame
	if u.naming {
		away := in.Pressed && !u.field.contains(in.MouseX, in.MouseY)
		if away || in.key(wkEnter) {
			u.setName(d)
		}
		if u.naming || !away { // the key is used up, and so is the click if the name can't be
			return maNone
		}
	}
	u.focus.Update(in)
	for range u.focus.N {
		if (in.key(wkTab) || in.key(wkBackTab)) && !u.has(u.focus.Cur) {
			u.focus.Update(in)
		}
	}
	if in.Pressed {
		u.focus.Cur = -1
	}
	for i := range u.tabs {
		if u.tabs[i].Update(in, u.focus.Cur == syYours+i).Fired && u.tab != i {
			u.settle()
			u.tab = i
			u.pick(u.sel[i])
		}
	}
	if u.list.contains(in.MouseX, in.MouseY) {
		if in.Wheel != 0 {
			u.scroll(u.top[u.tab] - int(math.Copysign(1, float64(in.Wheel))))
		}
		for i := range u.all() {
			if r := u.row(i); in.Pressed && r.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = syList
				u.pick(i)
				break
			}
		}
	}
	if in.key(wkUp) {
		u.pick(u.sel[u.tab] - 1)
	}
	if in.key(wkDown) {
		u.pick(u.sel[u.tab] + 1)
	}
	fired := func(b *Button, f int) bool { return u.has(f) && b.Update(in, u.focus.Cur == f).Fired }
	switch {
	case fired(&u.back, syBack):
		return maBack
	case fired(&u.fresh, syNew):
		return maSysNew
	case fired(&u.paste, syPaste):
		u.settle()
		return maSysPaste
	case fired(&u.copy, syCopy):
		u.settle()
		return maSysCopy
	case fired(&u.edit, syEdit):
		return maSysEdit
	case fired(&u.use, syUse), u.focus.Cur == syList && in.key(wkEnter) && u.has(syUse):
		return maSysUse
	case fired(&u.rename, syRename):
		u.settle()
		u.naming, u.name = true, u.picked().sys.Home.Name
		u.given = givenName{}
		u.given.look(1, 1, u.name, u.name)
	case fired(&u.remove, syDelete):
		if !u.ask {
			u.settle()
			u.ask, u.left = true, askTime
			break
		}
		u.erase(d)
	}
	return maNone
}

// typing is a frame's typing into the name.
func (u *systemsUI) typing(change func(s string, most int, ok func(rune) bool) string) {
	if u.naming {
		u.name = u.given.change(u.name, change(u.name, planetspec.MaxName, nameRune))
	}
}

// setName gives the picked system the name that was typed, and its file too. A name that
// is taken is refused.
func (u *systemsUI) setName(d *designer) {
	r := u.picked()
	name := strings.TrimSpace(u.name)
	if r == nil || name == "" || name == r.sys.Home.Name {
		u.settle()
		return
	}
	s, path := r.sys, filepath.Join(u.dir, planetFile(name))
	s.Home.Name = name
	if path != r.path {
		if _, err := os.Stat(path); err == nil {
			u.note = name + " is already saved"
			return
		}
	}
	if err := s.Save(path); err != nil {
		u.note = "It couldn't be renamed: " + err.Error()
		return
	}
	if path != r.path {
		if st, err := os.Stat(r.path); err == nil { // it keeps its place in the list
			os.Chtimes(path, st.ModTime(), st.ModTime())
		}
		os.Remove(r.path)
	}
	if d.path == r.path {
		d.set(s, path)
	}
	u.settle()
	u.load(u.dir, d)
	u.find(func(r systemRow) bool { return r.path == path })
}

// take saves the system that code is for among the player's own ones, and picks it. One that is
// there already is only picked.
func (u *systemsUI) take(code string, d *designer) {
	s, err := planetspec.FromCode(code)
	if err != nil {
		u.note = sentence(err)
		return
	}
	same := func(r systemRow) bool { return r.sys == s }
	if u.find(same) {
		return
	}
	if u.dir == "" {
		u.note = "No settings folder to save in"
		return
	}
	s.Home.Name = freeName(s.Home.Name, u.own)
	if err := s.Save(filepath.Join(u.dir, planetFile(s.Home.Name))); err != nil {
		u.note = "It couldn't be saved: " + err.Error()
		return
	}
	u.load(u.dir, d)
	u.find(same)
}

// erase deletes the picked system, and what the designer has made of it.
func (u *systemsUI) erase(d *designer) {
	r := *u.picked()
	u.settle()
	if r.path != "" {
		if err := os.Remove(r.path); err != nil && !os.IsNotExist(err) {
			u.note = "It couldn't be deleted: " + err.Error()
			return
		}
	}
	if r.draft || d.path == r.path && r.path != "" {
		d.set(planetspec.System{}, "")
	}
	u.load(u.dir, d)
	u.pick(u.sel[0])
}

// ---------------------------------------------------------------- the menu's side

// openSystems shows the list, on the system that the match has now.
func (a *App) openSystems() {
	a.menu.systems = newSystemsUI()
	u := &a.menu.systems
	if a.matchScreen() >= 0 {
		u.use.Label = "Use it"
	}
	u.load(a.planetDir(), &a.menu.design)
	a.menu.notice, a.menu.seedFocus = "", false
	a.menu.push(mmSystems)
	if st := &a.menu.setup; st.Designed && st.Design != nil && u.find(func(r systemRow) bool { return r.sys == *st.Design }) {
		return
	}
	if len(u.own) == 0 {
		u.tab = 1
	}
}

// listSystems is after the designer: the list has what came of it, picked.
func (a *App) listSystems() {
	u, d := &a.menu.systems, &a.menu.design
	u.load(a.planetDir(), d)
	u.settle()
	u.find(func(r systemRow) bool { return r.draft || d.path != "" && r.path == d.path })
}

// matchScreen is where in the stack the setup screen or the lobby is that the system is
// for, -1 = nowhere.
func (a *App) matchScreen() int {
	return slices.IndexFunc(a.menu.stack, func(s mainMenuScreen) bool { return s == mmSetup || s == mmLobby })
}

// useSystem has the match played on s: the one that is being set up, or a new one.
func (a *App) useSystem(s planetspec.System) {
	a.menu.setup.Design, a.menu.setup.Designed, a.menu.setup.Starts = &s, true, 0
	if i := a.matchScreen(); i >= 0 {
		a.menu.stack = a.menu.stack[:i+1]
		a.menuCame()
		return
	}
	a.menu.stack = a.menu.stack[:1]
	a.openSetup()
}

// freshSystem is what a new system begins as: the one made up for the match, if one is
// being set up, or another.
func (a *App) freshSystem() planetspec.System {
	if st := &a.menu.setup; a.matchScreen() >= 0 && st.New && !st.Designed {
		return *st.System()
	}
	return newPlanet()
}

// freeName is name, with a number behind it if one of rows has it already.
func freeName(name string, rows []systemRow) string {
	taken := func(s string) bool {
		return slices.ContainsFunc(rows, func(r systemRow) bool { return planetFile(r.sys.Home.Name) == planetFile(s) })
	}
	out := name
	for i := 2; taken(out); i++ {
		end := " " + strconv.Itoa(i)
		base := []rune(name)
		out = strings.TrimSpace(string(base[:min(len(base), planetspec.MaxName-len(end))])) + end
	}
	return out
}

// systemAction runs a button of the list.
func (a *App) systemAction(act menuAction) {
	u, d := &a.menu.systems, &a.menu.design
	r := u.picked()
	if a.menu.top() != mmSystems || r == nil && act != maSysNew && act != maSysPaste {
		return
	}
	switch act {
	case maSysUse:
		a.useSystem(r.sys)
	case maSysCopy:
		if code, err := r.sys.Code(); err != nil {
			u.note = sentence(err)
		} else {
			rl.SetClipboardText(code)
			u.copied = 2.5
		}
	case maSysPaste:
		u.take(rl.GetClipboardText(), d)
	case maSysNew:
		s := a.freshSystem()
		s.Home.Name = freeName(s.Home.Name, u.own)
		a.openDesigner()
		d.begin(s)
	case maSysEdit:
		row := *r
		a.openDesigner()
		switch {
		case row.draft: // it is what the designer has
		case row.path != "":
			d.openSaved(row.path)
		default: // a premade one stays as it is
			row.sys.Home.Name = freeName(row.sys.Home.Name, append(slices.Clone(u.own), u.pre...))
			d.begin(row.sys)
		}
	}
}

// ---------------------------------------------------------------- layout and drawing

// systemsLayout is where the parts of the list go that aren't widgets.
type systemsLayout struct {
	panel  wRect
	right  float32 // x of the right column
	orbits wRect
	facts  wRect // the planets, under the map
}

const sysFactH = 30

func (u *systemsUI) layout(sw, sh int32) systemsLayout {
	l := systemsLayout{panel: setupPanel(sw, sh, false)}
	left := l.panel.X + 22
	l.right = left + setupLeftW + 26
	by := l.panel.Y + l.panel.H - setupButtonH - 14
	top := l.panel.Y + 16
	const half = (setupLeftW - 8) / 2
	for i := range u.tabs {
		u.tabs[i].R = wRect{left + float32(i)*(half+8), top, half, sysRowH}
	}
	u.list = wRect{left, top + sysRowH + 12, setupLeftW, by - 12 - top - sysRowH - 12}
	u.rows = min(max(int((u.list.H+sysRowStep-sysRowH)/sysRowStep), 1), maxSysRows)
	u.back.R = wRect{left, by, 92, setupButtonH}
	u.fresh.R = wRect{left + 100, by, 166, setupButtonH}
	u.paste.R = wRect{left + 274, by, setupLeftW - 274, setupButtonH}

	end := l.panel.X + l.panel.W - 22
	const least, all = 80, 104 + 98 + 132 + 130 + 200
	k := min((end-l.right-32-5*least)/(all-5*least), 1) // narrower in a small window, the widest most
	wide := func(w float32) float32 { return least + (w-least)*k }
	u.rename.R = wRect{l.right, by, wide(104), setupButtonH}
	u.remove.R = wRect{u.rename.R.X + u.rename.R.W + 8, by, wide(98), setupButtonH}
	u.copy.R = wRect{u.remove.R.X + u.remove.R.W + 8, by, wide(132), setupButtonH}
	u.use.R = wRect{end - wide(200), by, wide(200), setupButtonH}
	u.edit.R = wRect{u.use.R.X - 8 - wide(130), by, wide(130), setupButtonH}
	u.field = wRect{l.right, top, min(end-l.right, 420), sysRowH}

	facts := float32(sysFactH)
	if r := u.picked(); r != nil {
		n := r.sys.Bodies()
		if r.sys.Belt.Is() {
			n++
		}
		facts *= float32((n + 4) / 5)
	}
	l.facts = wRect{l.right, by - 14 - facts, end - l.right, facts}
	l.orbits = wRect{l.right, u.list.Y, end - l.right, l.facts.Y - 10 - u.list.Y}
	return l
}

// row is where row i of the list is, empty if it is scrolled out of sight.
func (u *systemsUI) row(i int) wRect {
	at := i - u.top[u.tab]
	if at < 0 || at >= u.rows {
		return wRect{}
	}
	w := u.list.W
	if len(u.all()) > u.rows {
		w -= 12 // the mark beside them that says where this is
	}
	return wRect{u.list.X, u.list.Y + float32(at)*sysRowStep, w, sysRowH}
}

// planetCount is how many planets s has, for a list.
func planetCount(s *planetspec.System) string {
	if n := s.Bodies(); n > 1 {
		return withBelt(s, fmt.Sprintf("%d planets", n))
	}
	return withBelt(s, "1 planet")
}

// drawSystems updates and draws the list.
func (a *App) drawSystems(sw, sh int32) {
	u := &a.menu.systems
	u.layout(sw, sh)
	in := readWInput()
	if u.naming && rl.IsKeyPressed(rl.KeySpace) { // text there, not Enter
		in.Keys = slices.DeleteFunc(in.Keys, func(k wKey) bool { return k == wkEnter })
	}
	if act := u.update(in, float64(rl.GetFrameTime()), &a.menu.design); act != maNone {
		a.menu.action = act
	}
	l := u.layout(sw, sh)
	key := func(b *Button, f int, on bool) {
		uiButton(b.R.screen(), b.Label, wFontPx, keyState{hot: wHot(b.R), focus: u.focus.Cur == f, on: on, off: !u.has(f)})
	}
	down := func(r wRect, px int32) int32 { return int32(r.Y+r.H/2) - px*47/100 }

	drawMenuPanel(l.panel)
	for i := range u.tabs {
		key(&u.tabs[i], syYours+i, u.tab == i)
	}
	all := u.all()
	for i := range all {
		r, row := u.row(i), &all[i]
		if r.H == 0 {
			continue
		}
		on := i == u.sel[u.tab]
		uiKey(r.screen(), keyState{hot: wHot(r), on: on, focus: on && u.focus.Cur == syList})
		if on {
			fillRound(wRect{r.X + 4, r.Y + 9, 3, r.H - 18}.rl(), 1, 4, rl.White)
		}
		says, col := planetCount(&row.sys), lightDim
		if row.draft {
			says, col = "Not saved", designBad
		}
		w := measureText(says, 18)
		drawText(says, int32(r.X+r.W)-14-w, down(r, 18), 18, col)
		col = lightText
		if on {
			col = rl.White
		}
		drawText(fitText(row.sys.Home.Name, wFontPx, int32(r.W)-w-44), int32(r.X)+14, down(r, wFontPx), wFontPx, col)
	}
	if n := float32(len(all)); len(all) > u.rows {
		h := float32(u.rows)*sysRowStep - (sysRowStep - sysRowH)
		fillRound(wRect{u.list.X + u.list.W - 5, u.list.Y + h*float32(u.top[u.tab])/n, 4, h * float32(u.rows) / n}.rl(), 1, 4, uiText(true))
	}
	if len(all) == 0 {
		textMid(faceBody, "No systems yet", int32(u.list.X+u.list.W/2), int32(u.list.Y)+14, wFontPx, lightDim)
	}
	key(&u.back, syBack, false)
	key(&u.fresh, syNew, false)
	key(&u.paste, syPaste, false)

	if r := u.picked(); r != nil {
		if u.naming {
			drawField(u.field, u.name, "", true, a.frameNo)
			if u.given.fresh {
				drawPicked(u.field, u.name)
			}
		} else {
			faceText(faceWide, r.sys.Home.Name, int32(l.right)+2, down(u.field, 26), 26, lightText)
		}
		if u.shown != r.sys {
			u.shown, u.chart = r.sys, chart{}
		}
		uiPanel(l.orbits.screen())
		u.chart.area = wRect{l.orbits.X + 3, l.orbits.Y + 3, l.orbits.W - 6, l.orbits.H - 6}
		a.findAngles(&u.chart, &r.sys)
		u.chart.frame(&r.sys, a.chartTime())
		a.drawChart(&u.chart, &r.sys, 0)
		drawPlanetFacts(l.facts, &r.sys)
		if u.tab == 0 {
			if u.remove.Label = "Delete"; u.ask {
				u.remove.Label = "Sure?"
			}
			key(&u.rename, syRename, false)
			key(&u.remove, syDelete, false)
		}
		if u.copy.Label = "Copy code"; u.copied > 0 {
			u.copy.Label = "Copied"
		}
		key(&u.copy, syCopy, false)
		key(&u.edit, syEdit, false)
		key(&u.use, syUse, false)
	}
	switch {
	case u.note != "":
		a.drawNotice(l.panel, u.note, designBad, "")
	case u.bad > 0 && u.tab == 0:
		s := "1 file in the planets folder couldn't be read"
		if u.bad > 1 {
			s = fmt.Sprintf("%d files in the planets folder couldn't be read", u.bad)
		}
		a.drawNotice(l.panel, s, designBad, "")
	}
}

// drawPlanetFacts names the planets of s in r, five on a line: the number that each has on
// the map, and its type, and how many asteroids there are. Those to start on have a green ring.
func drawPlanetFacts(r wRect, s *planetspec.System) {
	w := r.W / 5
	place := func(n int) (x, y float32) {
		return r.X + float32((n-1)%5)*w + 14, r.Y + float32((n-1)/5)*sysFactH + sysFactH/2
	}
	if s.Belt.Is() {
		x, y := place(s.Bodies() + 1)
		for i := range int32(5) { // a few stones
			sin, cos := math.Sincos(1.3 * float64(i))
			fillCircle(rl.NewVector2(x+5*float32(cos), y+5*float32(sin)), 1.3+1.4*float32(hash1(i, 34)), mapStone)
		}
		drawText(fitText(asteroidsOf(s), 18, int32(w)-34), int32(x)+18, int32(y)-8, 18, lightText)
	}
	for n := 1; n <= s.Bodies(); n++ {
		x, y := place(n)
		c := rl.NewVector2(x, y)
		fillCircle(c, 6, kindDot(s.Body(n)))
		if s.CanStart(n) {
			softRing(c, 10, 2.5, startMark)
		}
		text := fitText(fmt.Sprintf("%d  %s", n, kindTitles[s.Body(n).Kind]), 18, int32(w)-34)
		drawText(text, int32(x)+18, int32(y)-8, 18, lightText)
	}
}
