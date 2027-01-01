package client

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// rowOf is the row as text, of players with these teams, a bar at each gap. Those in out
// are out of the match.
func rowOf(teams []uint8, me protocol.PlayerID, out ...protocol.PlayerID) string {
	var s protocol.Snapshot
	for i, t := range teams {
		s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: t, Alive: true})
	}
	for _, id := range out {
		s.Players[id-1].Alive = false
	}
	learnTeams(&s)
	var row []string
	for _, b := range playerBoxes(nil, &s, me) {
		if b.gap {
			row = append(row, "|")
		}
		row = append(row, strings.TrimSpace(fmt.Sprintf("%d %s %s", b.id, b.name, b.note)))
	}
	return strings.Join(row, ", ")
}

func TestPlayerBoxes(t *testing.T) {
	defer func() { playerTeams, playerNames, playerKinds = [MaxSlots + 1]uint8{}, nil, nil }()
	st := defaultSetup()
	st.Slots = [MaxSlots]SlotKind{SlotYou, SlotAI, SlotEmpty, SlotAI}
	st.Levels[3] = easyLevel
	noteKinds(st, nil)
	for _, c := range []struct {
		name  string
		teams []uint8
		me    protocol.PlayerID
		out   []protocol.PlayerID
		want  string
	}{
		{"everybody alone", []uint8{0, 0, 0}, 1, nil, "1 You, |, 2 Player 2 Normal AI, 3 Player 3 Easy AI"},
		{"somebody is out", []uint8{0, 0, 0}, 1, []protocol.PlayerID{3}, "1 You, |, 2 Player 2 Normal AI, 3 Player 3 out"},
		{"two sides, the reader is second", []uint8{1, 2, 2, 1}, 2, nil, "2 You, 3 Player 3 Easy AI, |, 1 Player 1, 4 Player 4"},
		{"alone against a team", []uint8{1, 2, 2}, 1, nil, "1 You, |, 2 Player 2 Normal AI, 3 Player 3 Easy AI"},
		{"three teams", []uint8{1, 3, 1, 2, 3}, 3, nil, "3 You, 1 Player 1, |, 4 Player 4, |, 2 Player 2 Normal AI, 5 Player 5"},
		{"watching", []uint8{1, 2, 2, 1}, 0, nil, "1 Player 1, 4 Player 4, |, 2 Player 2 Normal AI, 3 Player 3 Easy AI"},
	} {
		if got := rowOf(c.teams, c.me, c.out...); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, got, c.want)
		}
	}

	people := []netplay.Player{{ID: 1, Name: "Ann"}, {ID: 2, Name: "Bo", Slot: 1}, {ID: 3, AI: true, Slot: 3}}
	nameOthers(people)
	noteKinds(st, people)
	if got := rowOf([]uint8{1, 1, 2}, 2); got != "2 Bo, 1 Ann, |, 3 AI 1 Easy" {
		t.Error(got)
	}
}

// Many players get rows, where the boxes are still large enough to click, clear of each other
// and of the gauges. Two large teams have a row each.
func TestManyBoxesFit(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	for _, sz := range [][2]float64{{1024, 640}, {1280, 720}, {1280, 800}, {1920, 1080}, {2560, 1440}, {3440, 1440}} {
		for n := oneRow + 1; n <= MaxSlots; n++ {
			for name, gap := range map[string]func(i int) bool{"alone": func(i int) bool { return i == 1 }, "pairs": func(i int) bool { return i%2 == 0 }, "two": func(i int) bool { return i == n/2 }} {
				hudK = hudScaleFor(sz[0], sz[1])
				boxes := make([]playerBox, n)
				for i := range boxes {
					boxes[i].gap = i > 0 && gap(i)
				}
				all := placeBoxes(boxes, sz[0])
				if gauges := resourceBarRects(sz[0])[0].Min.X - px(30); all.Max.X > gauges || all.Max.Y > px(boxTop+rowsHigh)+1 {
					t.Errorf("%v, %d %s: the boxes end at %v, the gauges begin at %.0f", sz, n, name, all.Max, gauges)
				}
				for i := range boxes {
					r := boxes[i].r
					if r.Max.X-r.Min.X < 10 {
						t.Errorf("%v, %d %s: box %d is %v", sz, n, name, i, r)
					}
					for j := range i {
						if o := boxes[j].r; r.Min.X < o.Max.X && o.Min.X < r.Max.X && r.Min.Y < o.Max.Y && o.Min.Y < r.Max.Y {
							t.Fatalf("%v, %d %s: box %d is over box %d", sz, n, name, i, j)
						}
					}
				}
				if name == "two" && n >= 20 && sz[0] < 3000 && boxes[n/2].r.Min.Y == boxes[0].r.Min.Y {
					t.Errorf("%v, %d: both teams in one row", sz, n)
				}
			}
		}
	}
}

// Eight players in eight teams stay clear of the gauges, and large enough to click.
func TestBoxesFit(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	for _, sz := range [][2]float64{{960, 600}, {1024, 640}, {800, 600}, {1280, 800}, {1920, 1080}, {2560, 1440}, {3440, 1440}} {
		for _, own := range []float64{0.75, 1, 1.25} {
			hudK = hudScaleFor(sz[0], sz[1]) * own
			boxes := make([]playerBox, oneRow)
			for i := range boxes {
				boxes[i].gap = i > 0
			}
			all := placeBoxes(boxes, sz[0])
			if gauges := resourceBarRects(sz[0])[0].Min.X - px(30); all.Max.X > gauges {
				t.Errorf("%v at %.2f: the boxes end at %.0f, the gauges begin at %.0f", sz, own, all.Max.X, gauges)
			}
			for i := range boxes {
				if r := boxes[i].r; r.Max.X-r.Min.X < 12 && sz[0]/own > 900 || r.Max.X-r.Min.X < 8 || i > 0 && r.Min.X <= boxes[i-1].r.Max.X {
					t.Errorf("%v at %.2f: box %d is %v", sz, own, i, r)
				}
			}
			if all.Max.Y > infoLine(0) {
				t.Errorf("%v at %.2f: the boxes lie over the text", sz, own)
			}
		}
	}
}

// Where an enemy's commander is comes only from what the reader's side has seen of it.
func TestCommanderSeen(t *testing.T) {
	var l playerRow
	at := func(tick uint64, us ...protocol.UnitState) {
		l.look(&protocol.Snapshot{Tick: tick, Units: us})
	}
	enemy := protocol.UnitState{ID: 9, Def: commanderDef, Owner: 2, Body: 1, Pos: mathx.V3(0, 100, 0)}
	at(20, protocol.UnitState{ID: 3, Def: "bot_raider", Owner: 2, Body: 1})
	if _, ok := l.seen[2]; ok {
		t.Fatal("one of its bots isn't the commander")
	}
	at(40, enemy)
	at(60) // back in the fog, and it walks on
	if s := l.seen[2]; s != (sighting{1, enemy.Pos, 40}) {
		t.Errorf("last seen %+v", s)
	}
	enemy.Body = 0 // between two planets
	if at(80, enemy); l.seen[2].body != 1 {
		t.Error("a place between planets is none")
	}
	for s, want := range map[uint64]string{2: "just now", 40: "40 s ago", 200: "3 min ago"} {
		if got := agoText(s); got != want {
			t.Errorf("%d s: %q", s, got)
		}
	}
}

// A click on a box flies to the commander if the reader sees it, else to where they saw it
// last, and stays for one that they never saw. The height stays, on another planet too.
func TestToCommander(t *testing.T) {
	a := markApp()
	a.cfg.TickRate = 20
	a.lookAt(mathx.V3(0, 0, 500))
	a.cam.Dist = 900
	go2 := func(id protocol.PlayerID) mathx.Vec3 {
		a.marks.note = ""
		a.toCommander(&playerBox{id: id, name: "Bo", alive: true})
		a.flight.land(&a.cam)
		return mvec(a.cam.Dir).Norm()
	}
	was := a.cam
	if go2(2); a.cam != was || a.marks.note != "Bo: commander not found yet" {
		t.Errorf("never seen: %q", a.marks.note)
	}
	pole := mathx.V3(0, 500, 0)
	a.curr.Units = []protocol.UnitState{{ID: 90, Def: commanderDef, Owner: 2, Body: 1, Pos: pole}}
	a.curr.Tick = 1000
	a.players.look(&a.curr)
	if at := go2(2); at.AngleTo(pole) > 1e-3 || a.marks.note != "" || math.Abs(a.cam.Dist-900) > 1 {
		t.Errorf("in view: at %v, %.0f away, %q", at, a.cam.Dist, a.marks.note)
	}
	a.lookAt(mathx.V3(0, 0, 500))
	a.curr.Units, a.curr.Tick = nil, 1000+40*20 // in the fog
	a.players.look(&a.curr)
	if at := go2(2); at.AngleTo(pole) > 1e-3 || a.marks.note != "Bo: last seen 40 s ago" {
		t.Errorf("last seen: at %v, %q", at, a.marks.note)
	}
}
