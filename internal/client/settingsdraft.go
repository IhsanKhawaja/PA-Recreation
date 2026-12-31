package client

import (
	"maps"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Nothing in Settings takes effect until Apply changes is pressed, which applies what was
// changed on every tab at once. Until then the changes are in a draft, and leaving
// with some asks what to do with them.

// settingsDraft is the settings as the open panel shows them.
type settingsDraft struct {
	s       Settings
	keys    ActionMap     // of s.Keys
	tabs    [numTabs]bool // which have changes waiting
	changed bool          // any does
	asking  bool          // on the way out, with changes waiting
}

func newDraft(cur *Settings) settingsDraft {
	return settingsDraft{s: *cur, keys: ActionMapFrom(cur.Keys)} // edits never write into the maps: they put new ones there
}

// edit changes the draft; cur is what is in use.
func (d *settingsDraft) edit(cur *Settings, f func(*Settings)) {
	f(&d.s)
	d.s.normalize()
	d.keys = ActionMapFrom(d.s.Keys)
	d.compare(cur)
}

func (d *settingsDraft) compare(cur *Settings) {
	s := &d.s
	d.tabs = [numTabs]bool{
		tabGeneral:  s.General != cur.General,
		tabGraphics: s.Graphics != cur.Graphics,
		tabAudio:    s.Audio != cur.Audio,
		tabControls: d.keys != ActionMapFrom(cur.Keys),
		tabGameplay: s.Gameplay != cur.Gameplay,
	}
	for _, i := range effectInfos {
		if s.Effects[i.key] != cur.Effects[i.key] {
			d.tabs[i.tab] = true
		}
	}
	d.changed = slices.Contains(d.tabs[:], true)
}

// follow keeps up with a change that came from elsewhere while the panel is open: the
// first launch picks the quality (firstquality.go).
func (d *settingsDraft) follow(old, cur *Settings) {
	if d.s.Graphics.Quality == old.Graphics.Quality {
		d.s.Graphics.Quality = cur.Graphics.Quality
	}
	d.edit(cur, func(*Settings) {})
}

// into puts what the panel can change into s.
func (d *settingsDraft) into(s *Settings) {
	online, lessons := s.Online, s.Tutorial
	*s = d.s
	s.Keys, s.Effects = maps.Clone(d.s.Keys), maps.Clone(d.s.Effects)
	s.Online, s.Tutorial = online, lessons
}

// ---------------------------------------------------------------- the panel

func (a *App) openSettings() {
	a.pause.screen, a.pause.status, a.pause.capture, a.pause.slider = menuSettings, "", ActNone, -1
	a.pause.draft = newDraft(&a.settings)
}

// closeSettings goes back, or asks first when changes are waiting.
func (a *App) closeSettings() {
	a.pause.capture, a.pause.slider = ActNone, -1
	if a.pause.draft.changed {
		a.pause.draft.asking = true
		return
	}
	a.pause.screen = menuPause
}

func (a *App) editSettings(f func(*Settings)) { a.pause.draft.edit(&a.settings, f) }

// applyDraft puts the waiting changes to use and saves them.
func (a *App) applyDraft() {
	d := &a.pause.draft
	if !d.changed {
		return
	}
	a.pause.status = "Changes applied" // or what went wrong with them
	a.changeSettings(d.into)
	*d = newDraft(&a.settings)
}

// draftQuality is the quality whose rows the panel shows.
func (a *App) draftQuality() Quality {
	if d := a.pause.draft.s.Graphics.Quality; d != a.settings.Graphics.Quality {
		if q, err := ParseQuality(d); err == nil {
			return q
		}
	}
	return a.quality
}

// ---------------------------------------------------------------- leaving with changes

// askChoice is an answer to what should become of the changes.
type askChoice int

const (
	askApply askChoice = iota
	askDiscard
	askStay
	numAsk
)

var askLabels = [numAsk]string{"Apply changes", "Discard", "Keep editing"}

// layoutAsk places the question and its answers in the middle of the screen.
func layoutAsk(sw, sh float64) (box screenRect, answers [numAsk]screenRect) {
	const gap, w, h = 12, 3*setBtnW + 2*12 + 2*28, 136
	box = boxAt(math.Round(sw/2-w/2), math.Round(sh/2-h/2), w, h)
	for i := range answers {
		answers[i] = boxAt(box.Min.X+28+float64(i)*(setBtnW+gap), box.Max.Y-24-setBtnH, setBtnW, setBtnH)
	}
	return box, answers
}

func (a *App) answerAsk(c askChoice) {
	a.pause.draft.asking = false
	switch c {
	case askApply:
		a.applyDraft()
		a.pause.screen = menuPause
	case askDiscard:
		a.pause.draft = newDraft(&a.settings)
		a.pause.screen = menuPause
	}
}

func (a *App) drawAsk(sw, sh float64) {
	fillBox(0, 0, int32(sw)+1, int32(sh)+1, rl.NewColor(0, 0, 0, 130))
	touched.on = false
	box, answers := layoutAsk(sw, sh)
	uiPanel(box)
	drawCentered(boxAt(box.Min.X, box.Min.Y+20, box.Max.X-box.Min.X, 36), faceBold, "Changes not applied", 26, rl.White)
	for i, r := range answers {
		uiButton(r, askLabels[i], 18, keyState{hot: r.contains(mousePt()), on: askChoice(i) == askApply})
	}
}

// warmSettings gets one of the fonts of the settings ready, so that opening them has
// none to make. The menus before them call it every frame.
func warmSettings() {
	if !ui.on {
		return
	}
	need := []struct {
		f    face
		size int32
	}{{faceBody, 18}, {faceBody, 16}, {faceBold, 28}, {faceBold, 26}}
	if inMenus {
		need[2].f, need[2].size = faceWide, 24
	}
	for tab := range numTabs {
		need = append(need, struct {
			f    face
			size int32
		}{faceBody, rowText(layoutSettings(0, 0, tabRows[tab]))})
	}
	for _, n := range need {
		size := fitSize(n.f, n.size)
		if _, ok := ui.fonts[fontKey{n.f, size}]; !ok {
			fontFor(n.f, size)
			return
		}
	}
}

// tabRows is how many rows each tab has, whatever the quality.
var tabRows = func() (n [numTabs]int) {
	for tab := range numTabs {
		n[tab] = len(settingItems(tab, QualityHigh))
	}
	return n
}()

// rowText is the size of the text in a tab's rows: smaller in a long one.
func rowText(l settingsLayout) int32 {
	if len(l.rows) < 2 {
		return 18
	}
	return min(18, int32(l.rows[1].Min.Y-l.rows[0].Min.Y)-2)
}
