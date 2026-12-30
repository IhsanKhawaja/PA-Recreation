package client

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How fast a match against the computer goes: held, so that the player can look
// around and give orders in peace, or at another speed. The pause menu holds the match
// too, but covers it. Nothing here reaches the simulation, which only gets its ticks
// earlier or later, so a saved match is the same whatever its tempo was.
//
// Orders given while the match is held are carried out at once: each frame that gives
// some plays one tick, a twentieth of a second, so that their lines, buildings and
// queues show, and so that Save Game has them.

// tempos are the speeds a match can be played at, the usual one among them.
var tempos = [...]float64{0.5, 1, 2, 4}

var tempoNames = [len(tempos)]string{"0.5x", "1x", "2x", "4x"}

const usualTempo = 1 // its index

// tempo is what the player chose. The zero value is the usual speed.
type tempo struct {
	held bool
	off  int          // steps along tempos from the usual one
	bar  screenRect   // where the bar was drawn last, while it is there
	keys []screenRect // its buttons: go on or hold, then the tempos
}

func (t *tempo) at() int { return usualTempo + t.off }

// faster goes d steps along tempos.
func (t *tempo) faster(d int) { t.off = min(max(t.at()+d, 0), len(tempos)-1) - usualTempo }

// calm ends a faster tempo when something can lose the match, which at four times the
// speed would be over before it is read. It reports whether it did.
func (t *tempo) calm(k alertKind) bool {
	switch k {
	case alertOwnCommander, alertArmy, alertFleet, alertNuke:
		if t.off > 0 {
			t.off = 0
			return true
		}
	}
	return false
}

// shown reports whether the bar is there: not in a match that simply goes on.
func (t *tempo) shown() bool { return t.held || t.off != 0 }

// ownTempo reports whether the player sets the tempo. Others in the match, a lesson and a
// match being watched, which has its own bar, don't let them; an end is seen as it happens.
func (a *App) ownTempo() bool {
	return !a.menuOn() && a.net == nil && a.replay == nil && !a.tut.on && !a.curr.GameOver && !a.curr.Landing.On
}

// held reports whether the match stands still under the player's eyes, without a menu.
func (a *App) held() bool { return a.tempo.held && (a.ownTempo() || a.replay != nil) }

// tempoKey handles the keys that hold the match or change its speed.
func (a *App) tempoKey(k int32, acts []Action) bool {
	hold := slices.Contains(acts, ActHoldMatch) || k == rl.KeyPause
	if slices.ContainsFunc(acts, func(o Action) bool { return o != ActHoldMatch && o != ActSlower && o != ActFaster }) {
		return false // whatever else a player has put on the key comes first
	}
	d := 0
	if slices.Contains(acts, ActFaster) {
		d++
	}
	if slices.Contains(acts, ActSlower) {
		d--
	}
	if !hold && d == 0 || a.menuOn() || a.pause.open() || a.tut.on || a.curr.GameOver || a.curr.Landing.On {
		return false
	}
	if a.net != nil {
		m := &a.marks
		m.note, m.bad, m.end = "Others are playing too: "+keyName(a.keys.Key(ActMenu))+", then Pause Match", true, rl.GetTime()+markNoteLife
		return true
	}
	a.play(sfxClick, 1)
	if p := a.replay; p != nil {
		if hold {
			a.tempo.held = !a.tempo.held
		} else {
			i := slices.Index(replayRates[:], p.rate) + d
			p.rate = replayRates[min(max(i, 0), len(replayRates)-1)]
		}
		return true
	}
	if hold {
		a.tempo.held = !a.tempo.held
	} else {
		a.tempo.faster(d)
	}
	return true
}

// tempoText is the bar's text.
func tempoText(held bool, key string) string {
	if !held {
		return "Speed"
	}
	return "PAUSED   You can still give orders.   " + key + " : go on"
}

const tempoBarY, tempoBarH = 112, 58 // as the bar of a match being watched

// layoutTempo places the bar and its buttons for this frame's input.
func (a *App) layoutTempo() {
	t := &a.tempo
	t.keys = t.keys[:0]
	if t.bar = (screenRect{}); !t.shown() || !a.ownTempo() {
		return
	}
	bw, gap, size := px(66), px(9), armorSize(27)
	tw := float64(measureText(tempoText(t.held, keyName(a.keys.Key(ActHoldMatch))), size))
	w := tw + px(33) + float64(len(tempos))*(bw+gap)
	x, y := float64(rl.GetScreenWidth())/2-w/2, px(tempoBarY*1.5)
	t.bar = boxAt(x-px(27), y, w+px(45), px(tempoBarH*1.2))
	x += tw + px(33)
	for range tempos {
		t.keys = append(t.keys, boxAt(x, y+px(12), bw, px(tempoBarH*1.2-24)))
		x += bw + gap
	}
}

// tempoInput places the bar and takes clicks on it. The panels are laid out later, and
// not at all while the whole system is on the screen.
func (a *App) tempoInput() {
	a.layoutTempo()
	if i := hitRow(a.tempo.keys, mousePt()); i >= 0 && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		a.tempo.off = i - usualTempo
		a.play(sfxClick, 1)
	}
}

// drawTempo draws the bar.
func (a *App) drawTempo() {
	t := &a.tempo
	if len(t.keys) != len(tempos) || a.pause.open() || !a.ownTempo() {
		return
	}
	armorPlate(t.bar, shapeCut, paintDark, 16, 14, rl.White)
	size := armorSize(27)
	text := tempoText(t.held, keyName(a.keys.Key(ActHoldMatch)))
	col := armorText
	if t.held {
		col = armorAmber
	}
	drawText(text, int32(t.bar.Min.X+px(27)), int32((t.bar.Min.Y+t.bar.Max.Y)/2)-size*47/100, size, col)
	mouse := mousePt()
	for i, r := range t.keys {
		uiButton(r, tempoNames[i], armorSize(24), keyState{hot: r.contains(mouse), on: i == t.at()})
	}
}
