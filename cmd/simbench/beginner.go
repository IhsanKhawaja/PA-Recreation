package main

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// Beginners (-beginner): somebody to try the Easy level on. One is the computer player
// at the usual income with slow hands: it looks at its whole base only every
// so many seconds, so its factories and builders stand idle for half of that on
// average, and attacks come a while before it answers them. It stays at home until
// beginnerOut. Nobody measured a person for it: what it is good for is comparing two
// versions of Easy, and seeing when the first attack comes and how big it is.
const (
	beginnerOut = 12 * 60 * sim.TickRate
)

var beginnerLook = flag.Uint64("beginner-look", 30, "with -beginner: the seconds between two looks of the beginner at the base")

// beginners adds the orders of p to every step of a game.
type beginners struct {
	ai.Sim
	w  *sim.World
	ps []*ai.Player
}

func withBeginners(game ai.Sim, w *sim.World, list []protocol.PlayerID) ai.Sim {
	if len(list) == 0 {
		return game
	}
	b := &beginners{Sim: game, w: w}
	home, _ := w.Terrain(1)
	for _, id := range list {
		out := make([]uint64, len(w.Players))
		out[id-1] = beginnerOut
		p := ai.New(id, home).Playing(nil, out)
		var terrain []protocol.TerrainData
		for _, o := range w.Bodies {
			if td, ok := w.Terrain(o.ID); ok {
				terrain = append(terrain, td)
			}
		}
		p.Landed(w.StartPositions(), w.StartBodies(), terrain)
		b.ps = append(b.ps, p)
	}
	return b
}

func (b *beginners) Step(cmds []protocol.Command) {
	for i, p := range b.ps {
		if b.w.Tick()%(*beginnerLook*sim.TickRate) == uint64(i*ai.ThinkEvery) {
			cmds = append(cmds, p.Think(b.w.SnapshotFor(p.ID()))...)
		}
	}
	b.Sim.Step(cmds)
}

// playerList reads "1,3".
func playerList(list string, players int) (out []protocol.PlayerID, err error) {
	for _, f := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' }) {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 1 || n > players {
			return nil, fmt.Errorf("bad player %q (have players 1..%d)", f, players)
		}
		out = append(out, protocol.PlayerID(n))
	}
	return out, nil
}

// styleNames are the -styles, in the order of ai.Style.
var styleNames = ai.StyleNames[:]

// parseStyles reads "balanced,rusher": what each player is, in ID order.
func parseStyles(list string) (out []uint8, err error) {
	for _, f := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' }) {
		s := slices.Index(styleNames, strings.TrimSpace(f))
		if s < 0 {
			return nil, fmt.Errorf("-styles: no style %q", f)
		}
		out = append(out, uint8(s))
	}
	return out, nil
}

// levelNames are the -levels.
var levelNames = map[string]ai.Level{"easy": ai.Easy, "normal": ai.Normal, "hard": ai.Hard, "relentless": ai.Relentless, "absurd": ai.Absurd}

// parseLevels reads "absurd,easy": how good each player is, in ID order.
func parseLevels(list string) (out []uint8, err error) {
	for _, f := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' }) {
		l, ok := levelNames[strings.TrimSpace(f)]
		if !ok {
			return nil, fmt.Errorf("-levels: no level %q", f)
		}
		out = append(out, uint8(l))
	}
	return out, nil
}

// parseQuiet reads "0,10": the minutes before each player attacks.
func parseQuiet(list string) (out []uint64, err error) {
	for _, f := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' }) {
		m, err := strconv.ParseFloat(strings.TrimSpace(f), 64)
		if err != nil || m < 0 {
			return nil, fmt.Errorf("-quiet: bad number %q", f)
		}
		out = append(out, uint64(m*60*sim.TickRate))
	}
	return out, nil
}
