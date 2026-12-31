package client

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Playing a saved match again: quickly up to where it was left, to go on with
// it, or at its own speed, to watch it.

// watching reports whether the match on screen is one being watched.
var watching bool

// onlooker is that it is other people's, being played now: nobody in it is this player.
var onlooker bool

// noted is s with its match being noted.
func (a *App) noted(s Sim, st GameSetup) Sim {
	if r := a.newRecording(st, nil); r != nil {
		return recorded{s, r}
	}
	return s
}

func (a *App) notedOnline(s OnlineSim, st GameSetup, players []netplay.Player) Sim {
	if r := a.newRecording(st, players); r != nil {
		return recordedOnline{s, r}
	}
	return s
}

// setup is the match as the setup screen had it.
func (m *savedMatch) setup() (GameSetup, error) {
	st, err := decodeMatch(m.Match)
	if len(m.Players) == 0 {
		st.Slots = m.Slots
	} else {
		st = st.withPlayers(len(m.Players))
	}
	return st, err
}

// canGoOn reports whether the match can be played on: one against the computer
// that isn't over.
func (m *savedMatch) canGoOn() bool {
	return !m.Over && !m.old && len(m.Players) == 0 && m.Slots[0] == SlotYou
}

var errOtherVersion = errors.New("this match is from another version of the game and can't go on here. You can still watch it")

// catchUp plays a match up to where it was left, on another core.
type catchUp struct {
	sim     recorded
	terrain []protocol.TerrainData
	setup   GameSetup
	at      atomic.Uint64
	stop    atomic.Bool
	done    chan error
}

// goOn starts to play r's match up to its end on s.
func goOn(s Sim, td []protocol.TerrainData, st GameSetup, r *recording) *catchUp {
	c := &catchUp{terrain: td, setup: st, done: make(chan error, 1)}
	turns, sums, until, hash := r.turns, r.sums, r.about.Ticks, r.about.Hash
	r.turns, r.sums, r.about.Ticks = nil, nil, 0
	r.about.At = time.Now() // a match of its own from here: the one it came from may have gone on, and is kept too
	c.sim = recorded{s, r}
	go func() {
		for tick := uint64(0); tick < until && !c.stop.Load(); tick++ {
			var orders []protocol.Command
			if len(turns) > 0 && turns[0].Tick == tick {
				orders, turns = turns[0].Orders, turns[1:]
			}
			c.sim.Step(orders)
			if i := len(r.sums) - 1; tick+1 == until && stateOf(s) != hash || i >= 0 && i < len(sums) && r.sums[i] != sums[i] {
				c.done <- errOtherVersion
				return
			}
			c.at.Store(tick + 1)
		}
		c.done <- nil
	}()
	return c
}

// replaySim is a saved match being watched: each Step plays its next turn,
// whatever orders it is given.
type replaySim struct {
	Sim
	turns []savedTurn
	sums  []uint64
	tick  uint64 // the next one
	total uint64
	off   atomic.Uint64 // from this tick on it isn't the match any more, 0 = it still is

	rate int // times the game's speed

	all     []savedTurn // every turn, for going back (replayjump.go)
	setup   GameSetup
	players []netplay.Player
	jumping *replayJump // nil = none under way
}

func newReplay(s Sim, r *recording) *replaySim {
	return &replaySim{Sim: s, turns: r.turns, all: r.turns, sums: r.sums, total: r.about.Ticks, rate: 1}
}

func (p *replaySim) Step([]protocol.Command) {
	var orders []protocol.Command
	if len(p.turns) > 0 && p.turns[0].Tick == p.tick {
		orders, p.turns = p.turns[0].Orders, p.turns[1:]
	}
	p.Sim.Step(orders)
	p.tick++
	if i := p.tick/sumEvery - 1; p.tick%sumEvery == 0 && i < uint64(len(p.sums)) && stateOf(p.Sim) != p.sums[i] && p.off.Load() == 0 {
		p.off.Store(p.tick)
	}
}

func (p *replaySim) Hash() uint64 { return stateOf(p.Sim) }

// over reports whether the match has no more turns after this tick.
func (p *replaySim) over(tick uint64) bool { return p != nil && tick >= p.total }

// replayRates are the speeds a match can be watched at.
var replayRates = [...]int{1, 2, 4, 8}

// clockText is ticks as minutes and seconds.
func clockText(ticks uint64) string { return fmt.Sprintf("%d:%02d", ticks/1200, ticks/20%60) }

// offText says that what is being watched isn't the match any more since a check at
// tick off, or never was: 1.
func offText(off uint64) string {
	if off <= sumEvery {
		return "This match is from another version of the game: it can go differently here"
	}
	return "Since about " + clockText(off-sumEvery) + " this goes differently than it did"
}

// replayBarH is how high the bar is: the clock and the speeds, and the line to jump on.
const replayBarH = 80

// drawReplay draws the bar of a match being watched, and takes its clicks.
func (a *App) drawReplay() {
	p := a.replay
	if p == nil || a.graphsUp() {
		return
	}
	jumping := p.jumping // a click below may start one
	text := fmt.Sprintf("Watching   %s of %s", clockText(min(a.curr.Tick, p.total)), clockText(p.total))
	if a.tempo.held {
		text = fmt.Sprintf("PAUSED   %s of %s", clockText(min(a.curr.Tick, p.total)), clockText(p.total))
	}
	if p.over(a.curr.Tick) && !a.curr.GameOver {
		text = "It was left here, after " + clockText(p.total)
	}
	if jumping != nil {
		text = fmt.Sprintf("Going to %s of %s", clockText(jumping.to), clockText(p.total))
	}
	const size, bw, gap = 22, 56, 8
	tw := measureText(text, size)
	w := tw + 40 + int32(len(replayRates))*(bw+gap)
	sw := int32(winW())
	x, y := sw/2-w/2, int32(px(112))
	bar := boxAt(float64(x-22), float64(y), float64(w+44), replayBarH)
	a.banner = bar.scaled(zoom)
	visorPane(bar, rl.White)
	drawText(text, x, y+18, size, rl.RayWhite)
	x += tw + 40
	for _, r := range replayRates {
		b := Button{R: wRect{float32(x), float32(y + 10), bw, 38}, Label: fmt.Sprintf("%dx", r)}
		drawButtonW(&b, r == p.rate)
		if !a.pause.open() && wHot(b.R) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			p.rate = r
		}
		x += bw + gap
	}
	a.drawJumpLine(wRect{float32(sw/2 - w/2), float32(y + 56), float32(w), jumpLineH})
	if _, over := a.verdict(); a.graphsOffered() && !(over && a.overShown()) {
		at := y + replayBarH + 8
		if p.off.Load() > 0 { // the line below
			at += 48
		}
		a.drawGraphsButton(sw/2-100, at, 200)
	}
	if off := p.off.Load(); off > 0 {
		s := offText(off)
		w := measureText(s, 20)
		visorNote(boxAt(float64(sw/2-w/2-22), float64(y+replayBarH+8), float64(w+44), 40), rl.White)
		drawText(s, sw/2-w/2, y+replayBarH+18, 20, visorWarm)
	}
}
