package client

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// The page after a match: income, armies and losses over time, a line for each
// player, so that one can see when it was won and lost. The simulation keeps the
// numbers (Snapshot.History) and gives a player nothing of the others' before the
// end. Pure logic; graphsdraw.go draws it.

// graph is one of the page's four pictures.
type graph struct {
	title, unit string
	of          func(p *protocol.HistoryPoint) float64
	count       func(p *protocol.HistoryPoint) int32 // units behind the number, nil = none
}

var graphs = [4]graph{
	{"METAL INCOME", "a second", func(p *protocol.HistoryPoint) float64 { return float64(p.Metal) }, nil},
	{"ARMY", "metal in it (units)", func(p *protocol.HistoryPoint) float64 { return float64(p.Army) }, func(p *protocol.HistoryPoint) int32 { return p.Units }},
	{"ENERGY INCOME", "a second", func(p *protocol.HistoryPoint) float64 { return float64(p.Energy) }, nil},
	{"LOSSES", "metal lost so far (units and buildings)", func(p *protocol.HistoryPoint) float64 { return float64(p.LostMetal) }, func(p *protocol.HistoryPoint) int32 { return p.Lost }},
}

// graphLeast is the fewest points that make a line worth a look: after a few seconds
// there is nothing to see.
const graphLeast = 4

// historyShown reports whether the match on screen has graphs that may be seen: once
// it is over, or where the recording of one that was left ends.
func (a *App) historyShown() bool {
	h := a.curr.History
	return !a.menuOn() && !a.tut.on && len(h) > 0 && len(h[0].Points) >= graphLeast && (a.curr.GameOver || a.replay.over(a.curr.Tick))
}

// graphsUp reports whether the page is there.
func (a *App) graphsUp() bool { return a.graphsOn && a.historyShown() && !a.pause.open() }

// graphsOffered reports whether the button to it is.
func (a *App) graphsOffered() bool {
	_, over := a.verdict()
	return a.historyShown() && !a.graphsOn && !a.pause.open() && (!a.curr.GameOver || over && a.overShown() || a.replay.over(a.curr.Tick))
}

// graphsKeyIs is the key of the page. Letters give orders, and nobody gives any by then.
const graphsKeyIs = rl.KeyG

// graphsKeyFree reports whether the player has put nothing else on that key. Pings are
// over by then too.
func graphsKeyFree(keys ActionMap) bool {
	return !slices.ContainsFunc(keys.ActionsFor(graphsKeyIs), func(a Action) bool { return a != ActPing })
}

// graphsKey handles k if it opens or closes the page, and reports whether it did.
func (a *App) graphsKey(k int32) bool {
	if k != graphsKeyIs || !graphsKeyFree(a.keys) || a.textFocus() || !a.graphsUp() && !a.graphsOffered() {
		return false
	}
	a.graphsOn = !a.graphsOn
	a.play(sfxClick, 1)
	return true
}

// thin is pts with no more than n of them, evenly spread, the first and last included.
func thin(pts []protocol.HistoryPoint, n int) []protocol.HistoryPoint {
	if len(pts) <= n || n < 2 {
		return pts
	}
	out := make([]protocol.HistoryPoint, n)
	for i := range out {
		out[i] = pts[i*(len(pts)-1)/(n-1)]
	}
	return out
}

// scaleTop is the round number that a graph up to most ends at, and how far apart
// its lines are: three to five of them.
func scaleTop(most float64) (top, step float64) {
	if most <= 0 || math.IsNaN(most) || math.IsInf(most, 0) {
		return 1, 1
	}
	step = math.Pow(10, math.Floor(math.Log10(most/3)))
	for _, k := range []float64{2, 2.5, 5, 10} {
		if most/step <= 5 {
			break
		}
		if next := math.Pow(10, math.Floor(math.Log10(most/3))) * k; next > step {
			step = next
		}
	}
	return step * math.Ceil(most/step-1e-9), step
}

// timeStep is how far apart the times under a graph of that many ticks are: about five.
func timeStep(ticks uint32) uint32 {
	for _, s := range []uint32{10, 15, 30, 60, 120, 300, 600, 900, 1800} {
		if ticks/(20*s) <= 6 {
			return 20 * s
		}
	}
	return 20 * 3600
}

// short is v in a few characters: 940, 12.5k, 1.2M.
func short(v float64) string {
	cut := func(v float64, unit string) string {
		s := fmt.Sprintf("%.1f", v)
		if v >= 100 {
			s = fmt.Sprintf("%.0f", v)
		}
		return strings.TrimSuffix(s, ".0") + unit
	}
	switch {
	case v >= 999_500:
		return cut(v/1e6, "M")
	case v >= 9_995:
		return cut(v/1e3, "k")
	case v < 10 && v != math.Trunc(v):
		return fmt.Sprintf("%.1f", v)
	}
	return thousands(v)
}

// axisText is a number at a graph's left, all of them in one unit.
func axisText(v, top float64) string {
	switch {
	case v == 0:
		return "0"
	case top >= 1e6:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", v/1e6), ".0") + "M"
	case top >= 1e4:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", v/1e3), ".0") + "k"
	}
	return short(v)
}

// spread moves labels apart that are h tall and want to be at ys, within lo..hi. It
// returns their places in the same order.
func spread(ys []float64, h, lo, hi float64) []float64 {
	order := make([]int, len(ys))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(ys[i], ys[j]) })
	out := make([]float64, len(ys))
	at := lo
	for _, i := range order {
		out[i] = math.Max(ys[i], at)
		at = out[i] + h
	}
	at = hi
	for k := len(order) - 1; k >= 0; k-- {
		i := order[k]
		out[i] = math.Min(out[i], at)
		at = out[i] - h
	}
	return out
}

// ---------------------------------------------------------------- in words

const (
	aheadBy   = 1.1     // times the other's, from which one is ahead
	aheadLong = 20 * 45 // ticks one has to have been ahead until the end for it to be told
)

// aheadSince is the tick from which x was ahead of y until the end.
func aheadSince(x, y []float64, ticks []uint32) (since uint32, ok bool) {
	i := len(ticks)
	for i > 0 && x[i-1] > 0 && x[i-1] >= aheadBy*y[i-1] {
		i--
	}
	if i == len(ticks) || ticks[len(ticks)-1]-ticks[i] < aheadLong {
		return 0, false
	}
	return ticks[i], true
}

// graphStory says in a line what decided the match, as far as the numbers show it:
// since when the winners earned more, and since when their army was larger. "" where
// nobody won. me is the player who reads it, 0 for somebody watching.
func graphStory(s *protocol.Snapshot, me protocol.PlayerID) string {
	h := s.History
	if !s.GameOver || s.Winner == 0 || len(h) < 2 || len(h[0].Points) == 0 {
		return ""
	}
	team := map[protocol.PlayerID]uint8{}
	for _, p := range s.Players {
		team[p.ID] = p.Team
	}
	same := func(p, q protocol.PlayerID) bool { return p == q || team[p] != 0 && team[p] == team[q] }
	// The other side is me's when it lost, else whichever of them had the most to lose.
	rival, most := protocol.PlayerID(0), -1.0
	if me != 0 && !same(me, s.Winner) {
		rival = me
	} else {
		for _, p := range h {
			if last := p.Points[len(p.Points)-1]; !same(p.Player, s.Winner) && float64(last.LostMetal) > most {
				rival, most = p.Player, float64(last.LostMetal)
			}
		}
	}
	if rival == 0 {
		return ""
	}
	ticks := make([]uint32, len(h[0].Points))
	for i, p := range h[0].Points {
		ticks[i] = p.Tick
	}
	total := func(side protocol.PlayerID, g *graph) (out []float64, players int) {
		out = make([]float64, len(ticks))
		for _, p := range h {
			if same(p.Player, side) && len(p.Points) == len(ticks) {
				players++
				for i := range p.Points {
					out[i] += g.of(&p.Points[i])
				}
			}
		}
		return out, players
	}
	name := func(side protocol.PlayerID, object bool) string {
		_, n := total(side, &graphs[0])
		mine := me != 0 && same(me, side)
		switch {
		case mine && n > 1 && object:
			return "your team"
		case mine && n > 1:
			return "Your team"
		case mine && object:
			return "you"
		case mine:
			return "You"
		case n > 1:
			return fmt.Sprintf("%s's team", playerName(side))
		}
		return playerName(side)
	}
	when := func(since uint32) string {
		if since <= ticks[0]+20*20 {
			return "from the start"
		}
		return "from " + clockText(uint64(since)) + " on"
	}
	var said []string
	last := ""
	for _, k := range []struct {
		g    int
		text string
	}{{0, "earned more metal than %s "}, {1, "had the larger army "}} {
		w, _ := total(s.Winner, &graphs[k.g])
		l, _ := total(rival, &graphs[k.g])
		if since, ok := aheadSince(w, l, ticks); ok {
			text := k.text
			if strings.Contains(text, "%s") {
				text = fmt.Sprintf(text, name(rival, true))
			} else if len(said) == 0 {
				text = "had a larger army than " + name(rival, true) + " "
			}
			if len(said) == 1 && when(since) == last { // once is enough
				return name(s.Winner, false) + " " + strings.TrimSuffix(said[0], last) + "and had the larger army " + last + "."
			}
			last = when(since)
			said = append(said, text+last)
		}
	}
	if len(said) == 0 {
		w, _ := total(s.Winner, &graphs[1])
		l, _ := total(rival, &graphs[1])
		if _, ok := aheadSince(l, w, ticks); ok { // then it was a raid, or a commander too far out
			return name(rival, false) + " had the larger army at the end, and lost by the commander."
		}
		return "Neither side was far ahead for long."
	}
	return name(s.Winner, false) + " " + strings.Join(said, ", and ") + "."
}

// pointAt is the last of pts that isn't after tick t.
func pointAt(pts []protocol.HistoryPoint, t float64) *protocol.HistoryPoint {
	i, _ := slices.BinarySearchFunc(pts, t, func(p protocol.HistoryPoint, t float64) int {
		if float64(p.Tick) <= t {
			return -1
		}
		return 1
	})
	return &pts[max(i-1, 0)]
}
