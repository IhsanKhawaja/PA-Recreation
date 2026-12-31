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
	wants bool // the first was pressed this frame
	sent  int  // the member whose cross was, 0 = none
}

// layoutWatch places it: who watches at the left of the buttons, the guest's button at
// the right.
func (u *watchUI) layout(l *netplay.Lobby, lay setupLayout, back, start wRect) {
	u.watch.R = wRect{lay.panel.X + lay.panel.W - 22 - 200, start.Y, 200, start.H}
	x := lay.left + 100
	for i := range u.names {
		u.names[i], u.out[i].R = wRect{}, wRect{}
		if i >= len(l.Watchers) {
			continue
		}
		w := min(float32(measureText(l.Watchers[i].Name, cardPx)), max((back.X-14-lay.left-100)/float32(len(l.Watchers))-34, 20))
		u.names[i] = wRect{x, start.Y, w, start.H}
		u.out[i].R = wRect{x + w + 4, start.Y + start.H/2 - 12, 24, 24}
		x += w + 34
	}
}

// update runs one frame of input.
func (u *watchUI) update(l *netplay.Lobby, in wInput, host bool) {
	u.wants, u.sent = false, 0
	_, watches := l.Me()
	if !host && !watches && len(l.Watchers) < l.Seats {
		u.wants = u.watch.Update(in, false).Fired
	}
	for i, w := range l.Watchers {
		if host && u.out[i].Update(in, false).Fired {
			u.sent = w.Member
		}
	}
}

func (u *watchUI) draw(l *netplay.Lobby, lay setupLayout, host bool) {
	if l.Seats == 0 {
		return
	}
	member, watches := l.Me()
	y := int32(u.watch.R.Y+u.watch.R.H/2) - 9
	if len(l.Watchers) == 0 {
		drawText(fmt.Sprintf("Up to %d more can watch.", l.Seats), int32(lay.left), y, cardPx, lightDim)
	} else {
		drawText("Watching:", int32(lay.left), y, cardPx, lightDim)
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
	if !host && !watches && len(l.Watchers) < l.Seats {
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
