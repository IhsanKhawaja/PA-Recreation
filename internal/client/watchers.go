package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Watching a match with other people, as in Titans: the lobby has places beside the
// players' for a few who only look. They see everything, choose whose metal and
// energy they read, and talk among themselves. The host's side is in netplay.

// watchUI is the lobby's row about them, beside its two buttons.
type watchUI struct {
	watch Button                      // a guest's: give up the place and look on
	out   [netplay.MaxWatchers]Button // the host's: send one away
	names [netplay.MaxWatchers]wRect
	from  float32 // the left end of the words
	wants bool    // the first was pressed this frame
	sent  int     // the member whose cross was, 0 = none
}

// layout places it at the left of the buttons: a guest's own one, then who watches.
func (u *watchUI) layout(l *netplay.Lobby, lay setupLayout, back wRect, host bool) {
	u.watch.R = wRect{lay.left, back.Y, watchBtn, back.H}
	if u.from = lay.left; u.canWatch(l, host) {
		u.from += watchBtn + 16
	}
	x := u.from + watchWord
	each, after := (back.X-14-x)/netplay.MaxWatchers, float32(watchGap)
	if host {
		after = watchCross
	}
	for i := range u.names {
		u.names[i], u.out[i].R = wRect{}, wRect{}
		if i >= len(l.Watchers) {
			continue
		}
		w := min(float32(measureText(l.Watchers[i].Name, cardPx)), max(each-after, 12))
		u.names[i] = wRect{x, back.Y, w, back.H}
		u.out[i].R = wRect{x + w + 5, back.Y + back.H/2 - 12, 24, 24}
		x += w + after
	}
}

const (
	watchWord  = 88 // before the names
	watchCross = 40 // after each, for the host
	watchGap   = 14 // and for the others
	watchBtn   = 150
)

// canWatch reports whether the reader could give up their place and look on.
func (u *watchUI) canWatch(l *netplay.Lobby, host bool) bool {
	_, watches := l.Me()
	return !host && !watches && len(l.Watchers) < l.Seats
}

// update runs one frame of input.
func (u *watchUI) update(l *netplay.Lobby, in wInput, host bool) {
	u.wants, u.sent = false, 0
	if u.canWatch(l, host) {
		u.wants = u.watch.Update(in, false).Fired
	}
	for i, w := range l.Watchers {
		if host && u.out[i].Update(in, false).Fired {
			u.sent = w.Member
		}
	}
}

func (u *watchUI) draw(l *netplay.Lobby, host bool) {
	if l.Seats == 0 {
		return
	}
	member, _ := l.Me()
	y := int32(u.watch.R.Y+u.watch.R.H/2) - 9
	if len(l.Watchers) == 0 {
		drawText(fmt.Sprintf("%d more can watch.", l.Seats), int32(u.from), y, cardPx, lightDim)
	} else {
		drawText("Watching:", int32(u.from), y, cardPx, lightDim)
	}
	for i, w := range l.Watchers {
		r, col := u.names[i], lightText
		if w.Member == member {
			col = rl.White
		}
		drawText(fitText(w.Name, cardPx, int32(r.W)+2), int32(r.X), y, cardPx, col)
		if host {
			b := u.out[i].R
			uiKey(b.screen(), keyState{hot: wHot(b)})
			drawCross(b.X+b.W/2, b.Y+b.H/2, lightDim)
		}
	}
	if u.canWatch(l, host) {
		drawButtonW(&u.watch, false)
	}
}

// onlineWatching reports whether this player watches a match with other people.
func (a *App) onlineWatching() bool {
	_, online := a.onlineSim()
	return online && watching
}

// income is what a player makes, for those who watch: metal and energy a second.
func income(p *protocol.PlayerState) string {
	return "+" + short(p.Metal.Income) + "  +" + short(p.Energy.Income)
}

// lookAtPlayer is a click on a player in the list by somebody who watches: the bars at the
// top show theirs, and the camera goes to their commander.
func (a *App) lookAtPlayer(id protocol.PlayerID) {
	localPlayer = id
	a.FocusOwnCommander(false)
}
