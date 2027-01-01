package client

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// matchOf is a match of n points, five seconds apart, that winner has won. metal and
// army are each player's at point i.
func matchOf(n int, winner protocol.PlayerID, players int, metal, army func(p protocol.PlayerID, i int) float64) protocol.Snapshot {
	s := protocol.Snapshot{GameOver: true, Winner: winner, Tick: uint64(n * 100)}
	for p := protocol.PlayerID(1); int(p) <= players; p++ {
		s.Players = append(s.Players, protocol.PlayerState{ID: p, Alive: p == winner})
		h := protocol.PlayerHistory{Player: p}
		for i := range n {
			h.Points = append(h.Points, protocol.HistoryPoint{Tick: uint32(i * 100), Metal: float32(metal(p, i)), Army: float32(army(p, i)), LostMetal: float32(i * int(p))})
		}
		s.History = append(s.History, h)
	}
	return s
}

// The line over the graphs says since when the winner was ahead, to whoever reads it.
func TestGraphStory(t *testing.T) {
	even := func(protocol.PlayerID, int) float64 { return 50 }
	from := func(who protocol.PlayerID, at int) func(protocol.PlayerID, int) float64 {
		return func(p protocol.PlayerID, i int) float64 {
			if p == who && i >= at {
				return 80
			}
			return 50
		}
	}
	for _, c := range []struct {
		name string
		s    protocol.Snapshot
		me   protocol.PlayerID
		want string
	}{
		{"lost", matchOf(200, 2, 2, from(2, 60), from(2, 90)), 1, "Player 2 earned more metal than you from 5:00 on, and had the larger army from 7:30 on."},
		{"won", matchOf(200, 1, 2, from(1, 0), from(1, 90)), 1, "You earned more metal than Player 2 from the start, and had the larger army from 7:30 on."},
		{"both at once", matchOf(200, 2, 2, from(2, 60), from(2, 60)), 1, "Player 2 earned more metal than you and had the larger army from 5:00 on."},
		{"army only", matchOf(200, 2, 2, even, from(2, 90)), 1, "Player 2 had a larger army than you from 7:30 on."},
		{"watched", matchOf(200, 2, 2, from(2, 60), even), 0, "Player 2 earned more metal than Player 1 from 5:00 on."},
		{"the commander", matchOf(200, 2, 2, even, from(1, 60)), 1, "You had the larger army at the end, and lost by the commander."},
		{"for a moment", matchOf(200, 2, 2, from(2, 195), even), 1, "Neither side was far ahead for long."},
		{"draw", matchOf(200, 0, 2, from(2, 60), even), 1, ""},
		{"nothing kept", protocol.Snapshot{GameOver: true, Winner: 1}, 1, ""},
		{"of three", matchOf(200, 1, 3, from(1, 60), even), 1, "You earned more metal than Player 3 from 5:00 on."},
	} {
		if got := graphStory(&c.s, c.me); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	s := matchOf(200, 3, 4, func(p protocol.PlayerID, i int) float64 { return float64(20 * p) }, even)
	for i := range s.Players {
		s.Players[i].Team = uint8(1 + i/2)
	}
	if got, want := graphStory(&s, 1), "Player 3's team earned more metal than your team from the start."; got != want {
		t.Errorf("teams: %q, want %q", got, want)
	}
}

func TestGraphScales(t *testing.T) {
	for _, most := range []float64{0.4, 3, 7, 19, 20, 45, 99, 100, 101, 167, 999, 5400, 21000, 1.2e6} {
		top, step := scaleTop(most)
		if n := top / step; top < most || top > 1.7*most || n < 2.5 || n > 5.01 {
			t.Errorf("up to %v: %v in steps of %v", most, top, step)
		}
	}
	if top, step := scaleTop(0); top <= 0 || step <= 0 {
		t.Error("nothing at all needs a scale too")
	}
	for _, ticks := range []uint32{100, 1200, 12000, 27758, 72000, 288000} {
		if n := ticks / timeStep(ticks); n > 8 || ticks > 2000 && n < 2 {
			t.Errorf("%d times under %d ticks", n, ticks)
		}
	}
	for v, want := range map[float64]string{0: "0", 7.5: "7.5", 940: "940", 6400: "6,400", 12500: "12.5k", 21000: "21k", 999600: "1M", 1.24e6: "1.2M"} {
		if got := short(v); got != want {
			t.Errorf("%v is %q, want %q", v, got, want)
		}
	}
}

// Numbers beside each other never cover one another, nor leave the graph.
func TestSpread(t *testing.T) {
	for _, ys := range [][]float64{{10, 10, 10, 10}, {0, 50, 51, 200}, {195, 199, 200, 198}, {5}} {
		got := spread(ys, 18, 0, 200)
		sorted := slices.Sorted(slices.Values(got))
		for i, y := range sorted {
			if y < 0 || y > 200 || i > 0 && y-sorted[i-1] < 18-1e-9 {
				t.Errorf("%v became %v", ys, got)
			}
		}
	}
}

func TestThinKeepsTheEnds(t *testing.T) {
	s := matchOf(3000, 1, 1, func(_ protocol.PlayerID, i int) float64 { return float64(i) }, func(protocol.PlayerID, int) float64 { return 0 })
	pts := thin(s.History[0].Points, 200)
	if len(pts) != 200 || pts[0].Tick != 0 || pts[199].Tick != 299900 {
		t.Errorf("%d points, %d to %d", len(pts), pts[0].Tick, pts[len(pts)-1].Tick)
	}
	if p := pointAt(s.History[0].Points, 250); p.Tick != 200 {
		t.Errorf("at 250: %d", p.Tick)
	}
	if p := pointAt(s.History[0].Points, -5); p.Tick != 0 {
		t.Errorf("before the first: %d", p.Tick)
	}
}

// The page fits every window, and its graphs don't touch.
func TestGraphsLayout(t *testing.T) {
	for i, sz := range [][2]float64{{800, 600}, {1024, 640}, {1280, 720}, {1280, 800}, {1920, 1080}, {2560, 1440}, {3840, 2160}, {1024, 640}, {1920, 1080}} {
		z := zoomFor(sz[0], sz[1])
		w, h := sz[0]/z, sz[1]/z
		players := 8
		if i > 6 { // the last two
			players = MaxSlots
		}
		page, wells, back := graphsLayout(w, h, players)
		if page.Min.X < 0 || page.Min.Y < 0 || page.Max.X > w || page.Max.Y > h {
			t.Errorf("%v: %+v", sz, page)
		}
		parts := append(wells[:], back)
		for i, r := range parts {
			if r.Min.X < page.Min.X || r.Min.Y < page.Min.Y || r.Max.X > page.Max.X || r.Max.Y > page.Max.Y {
				t.Errorf("%v: part %d %+v is off the page %+v", sz, i, r, page)
			}
			for j := range i {
				if rectsOverlap(r, parts[j]) {
					t.Errorf("%v: parts %d and %d overlap", sz, i, j)
				}
			}
		}
		if p := graphPlot(wells[0]); p.Max.X-p.Min.X < 180 || p.Max.Y-p.Min.Y < 90 {
			t.Errorf("%v: a graph of %.0f x %.0f", sz, p.Max.X-p.Min.X, p.Max.Y-p.Min.Y)
		}
	}
}

// Nobody gets to the page while the match runs, not even who is out of it already and
// sees everything.
func TestGraphsOnlyAfterTheEnd(t *testing.T) {
	flat := func(protocol.PlayerID, int) float64 { return 1 }
	a := &App{keys: DefaultActionMap(), overFor: overWait + 1}
	a.curr = matchOf(100, 2, 3, flat, flat)
	a.curr.GameOver, a.curr.Winner = false, 0
	a.curr.Players[2].Alive = true
	a.graphsOn = true
	if a.historyShown() || a.graphsUp() || a.graphsOffered() || a.graphsKey(rl.KeyG) {
		t.Error("the graphs of a match that runs")
	}
	a.graphsOn = false
	a.curr.GameOver, a.curr.Winner = true, 2
	if !a.graphsOffered() || !a.graphsKey(rl.KeyG) || !a.graphsUp() {
		t.Fatal("G doesn't open them")
	}
	if a.escape(); a.graphsUp() || a.pause.open() {
		t.Error("Esc goes back, and no further")
	}
	a.graphsKey(rl.KeyG)
	if !a.graphsKey(rl.KeyG) || a.graphsUp() {
		t.Error("G closes them")
	}
	if a.graphsKey(rl.KeyH) {
		t.Error("H is no key of theirs")
	}
	a.curr.History = a.curr.History[:1]
	a.curr.History[0].Points = a.curr.History[0].Points[:2]
	if a.graphsOffered() {
		t.Error("two points are no graph")
	}
}

// A recording of a match that was left has no end, but its last moment shows them.
func TestGraphsOfALeftMatch(t *testing.T) {
	flat := func(protocol.PlayerID, int) float64 { return 1 }
	a := &App{keys: DefaultActionMap(), replay: &replaySim{total: 500}}
	a.curr = matchOf(100, 0, 2, flat, flat)
	a.curr.GameOver = false
	for i := range a.curr.Players {
		a.curr.Players[i].Alive = true
	}
	if a.curr.Tick = 499; a.graphsOffered() {
		t.Error("before the recording ends")
	}
	if a.curr.Tick = 500; !a.graphsOffered() {
		t.Error("not at the end either")
	}
}

// With many players only some lines get a number beside them, one's own among them.
func TestLeadingLines(t *testing.T) {
	v := []float64{3, 9, math.Inf(1), 0, 7, 7}
	of := func(i int) float64 { return v[i] }
	if got := leading(len(v), 8, of); len(got) != len(v) {
		t.Errorf("all have room, and %v get one", got)
	}
	if got := leading(len(v), 3, of); !slices.Equal(got, []int{1, 2, 4}) {
		t.Errorf("%v", got)
	}
}
