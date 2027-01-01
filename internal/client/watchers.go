package client

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Watching a match with other people, as in Titans: there are places beside the
// players' for a few who only look, taken in the lobby or once the match is under way. They
// see everything, choose whose metal and energy they read, and talk among themselves. So that
// nobody can tell a player what the others do, they are some minutes behind; the host says how
// many. The host's side is in netplay (watch.go).

// watchChoices are what the host can say about that.
var watchChoices = []struct {
	name    string
	seats   int
	minutes int
}{
	{"Not allowed", 0, 0},
	{"No delay", netplay.MaxWatchers, 0},
	{"1 min delay", netplay.MaxWatchers, 1},
	{"3 min delay", netplay.MaxWatchers, 3},
	{"5 min delay", netplay.MaxWatchers, 5},
}

// watchUsual is the one a lobby opens with.
const watchUsual = 3

// turnsASecond is how many turns a second a match has.
const turnsASecond = int(time.Second / netplay.DefaultInterval)

// watchTicks is a delay in turns.
func watchTicks(minutes int) int { return minutes * 60 * turnsASecond }

// watchChoice is the one that a lobby has.
func watchChoice(l *netplay.Lobby) int {
	best := watchUsual
	for i, c := range watchChoices {
		if (c.seats == 0) == (l.Seats == 0) && watchTicks(c.minutes) == l.Delay {
			return i
		} else if l.Seats == 0 && c.seats == 0 {
			best = i
		}
	}
	return best
}

// watchUI is the lobby's row about them, under the teams.
type watchUI struct {
	delay Dropdown                    // the host's: one of watchChoices
	watch Button                      // a guest's: give up the place and look on
	out   [netplay.MaxWatchers]Button // the host's: send one away
	names [netplay.MaxWatchers]wRect
	r     wRect
	wants bool // the second was pressed this frame
	sent  int  // the member whose cross was, 0 = none
}

func newWatchUI() watchUI {
	u := watchUI{watch: Button{Label: "Watch"}, delay: Dropdown{Sel: watchUsual, Px: cardPx}}
	for _, c := range watchChoices {
		u.delay.Options = append(u.delay.Options, c.name)
	}
	return u
}

const (
	watchRowH  = 44
	watchHead  = 158 // before the delay
	watchDelay = 146
	watchCross = 40 // after each name, for the host
	watchGap   = 14 // and for the others
	watchBtn   = 100
)

// place puts the row in r.
func (u *watchUI) place(r wRect) {
	u.r = r
	u.delay.R = wRect{r.X + watchHead, r.Y + 6, watchDelay, r.H - 12}
	u.watch.R = wRect{r.X + r.W - watchBtn - 6, r.Y + 6, watchBtn, r.H - 12}
}

// layout places the names.
func (u *watchUI) layout(l *netplay.Lobby, host bool) {
	x, end := u.delay.R.X+u.delay.R.W+18, u.r.X+u.r.W-6
	if u.canWatch(l, host) {
		end = u.watch.R.X - 8
	}
	each, after := (end-x)/float32(max(len(l.Watchers), 3)), float32(watchGap)
	if host {
		after = watchCross
	}
	for i := range u.names {
		u.names[i], u.out[i].R = wRect{}, wRect{}
		if i >= len(l.Watchers) {
			continue
		}
		w := min(float32(measureText(l.Watchers[i].Name, cardPx)), max(each-after, 12))
		u.names[i] = wRect{x, u.r.Y, w, u.r.H}
		u.out[i].R = wRect{x + w + 5, u.r.Y + u.r.H/2 - 12, 24, 24}
		x += w + after
	}
}

// canWatch reports whether the reader could give up their place and look on.
func (u *watchUI) canWatch(l *netplay.Lobby, host bool) bool {
	_, watches := l.Me()
	return !host && !watches && len(l.Watchers) < l.Seats
}

// update runs one frame of input, but for the list, which is the setup screen's.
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

func (u *watchUI) draw(l *netplay.Lobby, host, focused bool) {
	member, _ := l.Me()
	lightPlate(u.r.screen(), 9, 150, 95, false)
	y := int32(u.r.Y+u.r.H/2) - 9
	head := "Spectators"
	if l.Seats > 0 {
		head = fmt.Sprintf("Spectators: %d of %d", len(l.Watchers), l.Seats)
	}
	drawText(head, int32(u.r.X)+12, y, cardPx, lightCol)
	if host {
		drawDropdown(&u.delay, focused)
	} else {
		drawText(watchChoices[watchChoice(l)].name, int32(u.delay.R.X)+8, y, cardPx, lightDim)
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
		uiButton(u.watch.R.screen(), u.watch.Label, cardPx, keyState{hot: wHot(u.watch.R)})
	}
}

// watchLine is what somebody who watches reads while there is nothing to see yet, or "".
func watchLine(w netplay.Watched) string {
	if left := (w.Delay - w.Live + turnsASecond - 1) / turnsASecond; w.Live < w.Delay && left > 0 {
		return "The match shows in " + minutes(left)
	}
	return ""
}

// notYet reports whether this player watches a match of which nothing shows yet.
func (a *App) notYet() bool {
	if !a.onlineWatching() || a.net.net == nil {
		return false
	}
	w, ok := a.net.net.Watched()
	return ok && watchLine(w) != ""
}

// behindNote says for as long as somebody watches how far behind the match that is, "" if it isn't.
func (a *App) behindNote() string {
	if !a.onlineWatching() || a.net.net == nil || a.net.broke != "" {
		return ""
	}
	w, ok := a.net.net.Watched()
	if !ok || w.Delay == 0 || a.curr.GameOver {
		return ""
	}
	return fmt.Sprintf("Spectating, %d min behind", (w.Delay+30*turnsASecond)/(60*turnsASecond))
}

// onlineWatching reports whether this player watches a match with other people.
func (a *App) onlineWatching() bool {
	_, online := a.onlineSim()
	return online && onlooker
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
