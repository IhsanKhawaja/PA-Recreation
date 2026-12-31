package client

import (
	"slices"
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Jumping in a match being watched: a click on the line under its clock goes to that
// time, forward or back, as in Titans. A match is kept as its orders only, so going
// back means playing it from the start, and either way it is played up to there
// without being shown, on another core. That takes a few seconds for a long match, and
// the bar shows how far it is.

// replayJump is a jump under way.
type replayJump struct {
	to   uint64
	from uint64
	at   atomic.Uint64
	stop atomic.Bool
	done chan struct{}
}

// jump starts to go to tick to. again makes the match as it began. Until the jump is
// done nobody else may touch p.
func (p *replaySim) jump(to uint64, again func() Sim) *replayJump {
	to = min(to, p.total)
	if p.jumping != nil || to == p.tick {
		return nil
	}
	j := &replayJump{to: to, from: p.tick, done: make(chan struct{})}
	p.jumping = j
	back := to < p.tick
	if back {
		j.from = 0
	}
	go func() {
		defer close(j.done)
		if back {
			p.Sim, p.turns, p.tick = again(), p.all, 0
			if p.off.Load() > 1 {
				p.off.Store(0) // it is found again on the way
			}
		}
		for p.tick < to && !j.stop.Load() {
			p.Step(nil)
			j.at.Store(p.tick)
		}
	}()
	return j
}

// halt ends a jump under way, where it is.
func (p *replaySim) halt() {
	if p != nil && p.jumping != nil {
		p.jumping.stop.Store(true)
		<-p.jumping.done
		p.jumping = nil
	}
}

// arrived reports whether a jump has just got there.
func (p *replaySim) arrived() bool {
	if p == nil || p.jumping == nil {
		return false
	}
	select {
	case <-p.jumping.done:
		p.jumping = nil
		return true
	default:
		return false
	}
}

// away reports whether a jump is under way: the match on the screen stands still.
func (p *replaySim) away() bool { return p != nil && p.jumping != nil }

// share is how far j is, 0 to 1.
func (j *replayJump) share() float64 {
	if j.to <= j.from {
		return 1
	}
	return min(1, max(0, float64(max(j.at.Load(), j.from)-j.from)/float64(j.to-j.from)))
}

// watchFrom is a click on the line.
func (a *App) watchFrom(to uint64) {
	p := a.replay
	a.step.drop() // the tick that was under way counts as played
	st, players := p.setup, p.players
	if p.jump(to, func() Sim { s, _ := a.cfg.Replay(st, players); return s }) != nil {
		a.play(sfxClick, 1)
	}
}

// jumpFrame takes the end of a jump: what was on the screen has nothing to do with what
// comes now.
func (a *App) jumpFrame() {
	if !a.replay.arrived() {
		return
	}
	was := a.curr
	now := a.snapshot()
	if a.overAt, a.outAt, a.overFor = 0, 0, 0; !now.GameOver {
		a.graphsOn = false
	}
	if slices.ContainsFunc(now.Bodies, func(b protocol.BodyState) bool { return bodyGone(was, b.ID) != bodyGone(now, b.ID) }) {
		cam, focus, kinds := a.cam, a.focus, playerKinds // a planet is there again, or gone: they are all made anew
		a.loadGame(a.replay, a.terrain)
		if playerKinds = kinds; !bodyGone(now, focus) {
			a.setFocus(focus)
			a.cam = cam
		}
		return
	}
	a.prev, a.curr = now, now
	a.acc = 0
	a.input = inputState{}
	a.decals.line = linePlan{}
	a.hoverUnit, a.hoverGhost = -1, -1
	a.combat.fx, a.combat.shots = a.combat.fx[:0], a.combat.shots[:0]
	a.resetAlerts()
	a.anim.reset()
	a.updateFog(true)
}

const (
	jumpLineH   = 14 // the line's height
	jumpLineHit = 7  // and how far beside it a click still counts
)

// jumpTick is the time at x on the line r of a match of total ticks.
func jumpTick(r wRect, x float32, total uint64) uint64 {
	share := min(1, max(0, (x-r.X)/r.W))
	return uint64(float64(share)*float64(total)/20) * 20 // whole seconds
}

// drawJumpLine draws the line in r, and takes a click on it.
func (a *App) drawJumpLine(r wRect) {
	p := a.replay
	if p.total == 0 {
		return
	}
	at := float32(min(a.curr.Tick, p.total)) / float32(p.total)
	mid := r.Y + r.H/2
	fillRect(rl.NewRectangle(r.X, mid-2, r.W, 4), rl.Fade(visorIce, 0.25))
	fillRect(rl.NewRectangle(r.X, mid-2, r.W*at, 4), visorIce)
	if j := p.jumping; j != nil {
		a, b := float32(j.from)/float32(p.total), float32(j.to)/float32(p.total)
		fillRect(rl.NewRectangle(r.X+r.W*a, mid-3, r.W*(b-a)*float32(j.share()), 6), visorWarm)
		fillRect(rl.NewRectangle(r.X+r.W*b-2, mid-7, 4, 14), visorWarm)
		return
	}
	fillRect(rl.NewRectangle(r.X+r.W*at-2, mid-7, 4, 14), visorText)
	hit := wRect{r.X - jumpLineHit, r.Y - jumpLineHit, r.W + 2*jumpLineHit, r.H + 2*jumpLineHit}
	if a.pause.open() || !wHot(hit) {
		return
	}
	in := readWInput()
	to := jumpTick(r, in.MouseX, p.total)
	x := r.X + r.W*float32(to)/float32(p.total)
	fillRect(rl.NewRectangle(x-1, mid-7, 2, 14), visorWarm)
	s := clockText(to)
	drawText(s, int32(x)-measureText(s, 18)/2, int32(r.Y+r.H+8), 18, visorWarm)
	if in.Pressed {
		a.watchFrom(to)
	}
}

// demoWatch is Config.DemoMenu "watch", for a picture: five minutes of two computers' match,
// being watched from the fourth, with a jump back to the second after a few frames.
func (a *App) demoWatch() {
	if a.cfg.DemoMenu != "watch" {
		return
	}
	switch a.frameNo {
	case 2:
		st := defaultSetup()
		st.Slots[0] = SlotAI
		s, _ := a.cfg.NewGame(st)
		a.cfg.OnlineCheck = func() string { return "" }
		r := a.newRecording(st, nil)
		for range 6000 {
			recorded{s, r}.Step(nil)
		}
		a.watch(r, st, &r.about, false)
		a.watchFrom(4800)
	case 4:
		if j := a.replay.jumping; j != nil {
			<-j.done
		}
	case 12:
		a.watchFrom(2400)
	}
}
