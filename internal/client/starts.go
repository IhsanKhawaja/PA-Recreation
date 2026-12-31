package client

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The planets that players can start on (planetspec.Spec.Start), on the setup screen's map of
// the solar system: a click on a planet there marks it or takes the mark away. The first one
// always has it. Where there are several, each player chooses one in the landing phase, and
// the match's Land says how the computers do.

// landChoice is one way for the computers to choose.
type landChoice struct{ name, hint string }

// landChoices are in the order of ai.LandPolicy (TestLandChoices in cmd/game compares them).
var landChoices = []landChoice{
	{"anywhere", "The computers choose any of the marked planets, those on your team the same as you."},
	{"with people", "The computers land on a planet that a person has chosen."},
	{"away from people", "The computers land on a planet that no person has chosen, where there is one."},
}

// NumLandChoices is how many there are.
func NumLandChoices() int { return len(landChoices) }

// startsKey is a system and what differs from it.
type startsKey struct {
	base  *planetspec.System
	flips uint16
}

// lastStarts is the last one asked for: the screens do that every frame.
var lastStarts struct {
	sync.Mutex
	key startsKey
	is  *planetspec.System
}

// withStarts is base with the planets of flips marked if they aren't there, and not if they are.
func withStarts(base *planetspec.System, flips uint16) *planetspec.System {
	if base == nil || flips == 0 {
		return base
	}
	l := &lastStarts
	l.Lock()
	defer l.Unlock()
	if k := (startsKey{base, flips}); l.is == nil || l.key != k {
		s := *base
		for n := 2; n <= s.Bodies(); n++ {
			if flips&(1<<(n-1)) != 0 {
				s.SetStart(n, !s.CanStart(n))
			}
		}
		l.key, l.is = k, &s
	}
	return l.is
}

// leavesPlanets reports whether anybody gets from one planet to another in a match with limit.
func leavesPlanets(limit int) bool {
	return limit <= 0 || !slices.Contains(defs.Barred(limit), defs.OrbitalLauncher)
}

// startBits are the planets of s that are marked, beside the first.
func startBits(s *planetspec.System) (bits uint16) {
	for n := 2; n <= s.Bodies(); n++ {
		if s.CanStart(n) {
			bits |= 1 << (n - 1)
		}
	}
	return bits
}

// flipStart marks planet n of the match's system, or no longer. If it can't, why says so.
func (st *GameSetup) flipStart(n int) (why string) {
	s := st.System()
	switch {
	case s == nil || n < 1 || n > s.Bodies():
		return ""
	case !leavesPlanets(st.Limit):
		return "Nothing leaves a planet in this match, so everybody starts on planet 1."
	case n == 1:
		return "Planet 1 has a place for everybody, so players can always start there."
	case s.Body(n).Kind.Gas():
		return "Nobody can start on a gas giant: nothing can land there."
	}
	st.Starts ^= 1 << (n - 1)
	return ""
}

// startsText says on the map where players can start. The green rings say which exactly.
func startsText(s *planetspec.System) string {
	var on []string
	for n := 1; n <= s.Bodies(); n++ {
		if s.CanStart(n) {
			on = append(on, fmt.Sprint(n))
		}
	}
	switch last := len(on) - 1; {
	case last > 3: // there is no room for more beside the button
		return fmt.Sprintf("Start on any of %d planets", len(on))
	case last > 0:
		return "Start on " + strings.Join(on[:last], ", ") + " or " + on[last]
	}
	return "Everybody starts on 1"
}

// mapSays is the line for what is under the mouse on the map, "" for nothing.
func mapSays(s *planetspec.System, n int) string {
	if n < 1 || n > s.Bodies() {
		return ""
	}
	switch b := s.Body(n); {
	case n == 1:
		return "Planet 1 has a place for everybody."
	case b.Kind.Gas():
		return "A gas giant: nobody can start there."
	case !s.CanStart(n):
		return fmt.Sprintf("Click to let players start on %d too: room for %s.", n, upTo(b.Room()))
	default:
		return fmt.Sprintf("Players can start on %d, up to %s. Click to change that.", n, upTo(b.Room()))
	}
}

func upTo(n int) string {
	if n == 1 {
		return "one player"
	}
	return fmt.Sprintf("%d players", n)
}

// updateStarts runs the map of the system in r, and the button beside it.
func (u *setupUI) updateStarts(st *GameSetup, in wInput) {
	s := st.System()
	u.says = ""
	if s == nil || !u.has(st, suStarts) {
		return
	}
	if u.orbits.sys != *s {
		u.orbits.sys = *s
	}
	u.mapAt = min(max(u.mapAt, 1), s.Bodies())
	hit := in
	hit.Pressed = true
	over := u.orbits.mapHit(u.chart, hit) // under the mouse
	if u.land.R.contains(in.MouseX, in.MouseY) && u.has(st, suLand) {
		over = 0
	}
	u.says = mapSays(s, over)
	focused := u.focus.Cur == suStarts
	switch {
	case in.Pressed && over > 0:
		u.focus.Cur, u.mapAt = suStarts, over
		u.why = st.flipStart(over)
	case in.Pressed || len(in.Keys) > 0:
		u.why = ""
		if !focused {
			break
		}
		if in.key(wkLeft) {
			u.mapAt = max(u.mapAt-1, 1)
		}
		if in.key(wkRight) {
			u.mapAt = min(u.mapAt+1, s.Bodies())
		}
		if in.key(wkEnter) {
			u.why = st.flipStart(u.mapAt)
		}
	}
	if u.has(st, suLand) && u.land.Update(in, u.focus.Cur == suLand).Fired {
		u.focus.Cur = suLand
		st.Land = uint8((int(st.Land) + 1) % len(landChoices))
	}
	if u.has(st, suLand) && (u.focus.Cur == suLand || u.land.R.contains(in.MouseX, in.MouseY)) {
		u.says = landChoices[st.Land].hint
	} else if u.says == "" && u.focus.Cur == suStarts {
		u.says = mapSays(s, u.mapAt)
	}
	if u.why != "" {
		u.says = u.why
	}
}

var startMark = rl.NewColor(120, 235, 140, 255)

// drawStartsMap draws the map of s, the planets to start on in green, and beside it how the
// computers choose. fixed is for those who can't change it.
func (u *setupUI) drawStartsMap(r wRect, s *planetspec.System, st *GameSetup, fixed bool) {
	if u.orbits.sys != *s {
		u.orbits.sys = *s
	}
	u.orbits.body = -1
	u.orbits.drawOrbits(r)
	if n := u.mapAt; !fixed && u.focus.Cur == suStarts && n <= s.Bodies() {
		b := u.orbits.orbitMap(r)[n]
		softRing(b.at, max(b.r, 3)+8, 1.5, rl.White)
	}
	drawText(s.Home.Name, int32(r.X)+12, int32(r.Y)+9, cardPx, lightText)
	x, y := int32(r.X)+2, int32(r.Y+r.H)+10
	drawText(startsText(s), x, y, 16, startMark)
	if s.Starts() < 2 {
		if !fixed && s.Bodies() > 1 {
			drawText("Click a planet to start there too", x+measureText(startsText(s), 16)+14, y, 16, lightDim)
		}
		return
	}
	text := "Computers: " + landChoices[st.Land].name
	if fixed {
		drawText(text, int32(r.X+r.W)-2-measureText(text, 16), y, 16, lightDim)
		return
	}
	if !u.has(st, suLand) {
		return
	}
	uiButton(u.land.R.screen(), text, 16, keyState{hot: wHot(u.land.R), focus: u.focus.Cur == suLand})
}
