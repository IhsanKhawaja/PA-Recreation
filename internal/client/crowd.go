package client

import (
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What every frame does for every unit in view: with thousands of them it is shared
// among the processor's cores.

const (
	crowdChunk = 256 // units one core takes at a time
	crowdMin   = 768 // fewer aren't worth waking the others up
)

// sideBySide calls f for stretches of 0..n-1 that together are all of it, several at a
// time. f may write only what belongs to its own stretch.
func sideBySide(n int, f func(from, to int)) {
	workers := min(runtime.GOMAXPROCS(0), (n+crowdChunk-1)/crowdChunk)
	if n < crowdMin || workers < 2 {
		if n > 0 {
			f(0, n)
		}
		return
	}
	var next atomic.Int64
	run := func() {
		for {
			from := int(next.Add(crowdChunk)) - crowdChunk
			if from >= n {
				return
			}
			f(from, min(from+crowdChunk, n))
		}
	}
	var wg sync.WaitGroup
	for range workers - 1 {
		wg.Go(run)
	}
	run()
	wg.Wait()
}

// infoMemo is App.infoOf for units one after the other, most of which are of the same kind as
// the last: the catalog is a map by name, and its entries are large.
type infoMemo struct {
	mine bool
	def  protocol.DefID
	info protocol.DefInfo
	had  bool
}

func (m *infoMemo) of(a *App, owner protocol.PlayerID, def protocol.DefID) *protocol.DefInfo {
	if mine := owner == localPlayer; !m.had || m.mine != mine || m.def != def {
		m.mine, m.def, m.info, m.had = mine, def, a.infoOf(owner, def), true
	}
	return &m.info
}

// toScreen is where p shows on the screen (a point behind the camera comes out mirrored, as raylib has it).
func (l lens) toScreen(p mathx.Vec3) screenPt {
	d := p.Sub(l.eye)
	z := d.Dot(l.front) * l.px
	return screenPt{l.w/2 + d.Dot(l.right)/z, l.h/2 - d.Dot(l.up)/z}
}
