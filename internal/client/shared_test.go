package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// shareAs makes this player Ann (1), Bo (2), or Cy (3) of a match in which Ann and Bo share an army
// against Cy, until the test is over.
func shareAs(t *testing.T, you protocol.PlayerID) {
	t.Helper()
	nameOthers([]netplay.Player{{ID: 1, Name: "Ann", Army: 1}, {ID: 2, Name: "Bo", Slot: 1, Army: 1}, {ID: 3, Name: "Cy", Slot: 2, Army: 2}})
	whoIs(you)
	t.Cleanup(func() { nameOthers(nil); whoIs(1) })
}

// sharedSnap is that match as the army sees it.
func sharedSnap() protocol.Snapshot {
	at := func(x float64) mathx.Vec3 { return mathx.V3(x, 500, 0) }
	return protocol.Snapshot{Tick: 400, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}},
		Players: []protocol.PlayerState{{ID: 1, Alive: true, Commanders: []protocol.EntityID{1, 3}}, {ID: 2, Alive: true}},
		Units: []protocol.UnitState{{ID: 1, Def: commanderDef, Owner: 1, Body: 1, Pos: at(0), Health: 100, MaxHealth: 100, Built: 1},
			{ID: 2, Def: commanderDef, Owner: 2, Body: 1, Pos: at(200), Health: 100, MaxHealth: 100, Built: 1},
			{ID: 3, Def: commanderDef, Owner: 1, Body: 1, Pos: at(50), Health: 100, MaxHealth: 100, Built: 1}}}
}

func TestSharedArmyNames(t *testing.T) {
	shareAs(t, 2)
	s := sharedSnap()
	if localPlayer != 1 || localSeat != 1 || partners() != 1 {
		t.Fatalf("Bo plays %d in seat %d with %d others", localPlayer, localSeat, partners())
	}
	if n := playerName(1); n != "Ann and Bo" {
		t.Errorf("the army is %q", n)
	}
	if n := playerName(2); n != "Cy" {
		t.Errorf("the other is %q", n)
	}
	if u, ok := findCommander(s, 1); !ok || u.ID != 3 {
		t.Errorf("Bo's commander is %d", u.ID)
	}
	if got := whoseCommander(&s, &s.Units[0]); got != "Ann's commander" {
		t.Error(got)
	}
	if got := whoseCommander(&s, &s.Units[2]); got != "Your commander" {
		t.Error(got)
	}
	if b := playerBoxes(nil, &s, 1); len(b) != 2 || b[0].note != "2 commanders" || !b[0].you || b[1].name != "Cy" {
		t.Errorf("the boxes: %+v", b)
	}
	if !hasMates(&s) || hasAllies(&s) || !peopleOnTeam(&s, 1) {
		t.Error("Bo has nobody to talk to")
	}
	shareAs(t, 3)
	if localPlayer != 2 || localSeat != 0 || partners() != 0 {
		t.Errorf("Cy plays %d in seat %d with %d others", localPlayer, localSeat, partners())
	}
	if n := armyName([]netplay.Player{{Name: "A"}, {Name: "B"}, {Name: "C"}, {Name: "D"}, {Name: "E"}}); n != "A, B and 3 others" {
		t.Error(n)
	}
}

// Losing a commander is news while the army plays on, and the end is told as the army's.
func TestSharedArmyLosesACommander(t *testing.T) {
	shareAs(t, 2)
	prev, curr := sharedSnap(), sharedSnap()
	curr.Units = curr.Units[1:]
	curr.Players[0].Commanders = []protocol.EntityID{0, 3}
	var heard []string
	kingFell(&prev, &curr, 1, func(k alertKind, text string, u protocol.UnitState) {
		if k != alertOwnCommander || u.Body != 1 {
			t.Errorf("alert %d at %d", k, u.Body)
		}
		heard = append(heard, text)
	})
	if len(heard) != 1 || heard[0] != "Ann's commander was destroyed" {
		t.Error(heard)
	}
	if u, _ := findCommander(curr, 1); u.ID != 3 {
		t.Error("Bo's own is there")
	}
	end := curr
	end.Players = []protocol.PlayerState{{ID: 1, Commanders: []protocol.EntityID{0, 0}}, {ID: 2, Alive: true}}
	end.GameOver, end.Winner = true, 2
	if b, _ := gameOverFor(end, 1); !strings.HasPrefix(b.sub, "Your army's last commander was destroyed") {
		t.Error(b.sub)
	}
	end.Players[0].Commanders[0] = 1
	if b, _ := gameOverFor(end, 1); !strings.HasPrefix(b.sub, "Sudden death") {
		t.Error(b.sub)
	}
}

// Everybody sees the zone for their own commander, and who else has chosen.
func TestSharedArmyZones(t *testing.T) {
	shareAs(t, 2)
	s := protocol.LandingState{On: true, Zones: []protocol.LandingZone{{Player: 1, Body: 1, Chosen: true}, {Player: 1, Body: 1, Seat: 1}, {Player: 1, Body: 2}, {Player: 1, Body: 2, Seat: 1}, {Player: 2, Body: 1}}}
	own := landingZones(s, localPlayer)
	if len(own) != 2 || own[0].Seat != 1 || own[1].Seat != 1 || own[1].Body != 2 {
		t.Errorf("%+v", own)
	}
	if on := alliesOn(s, 1, localPlayer); len(on) != 1 {
		t.Errorf("on planet 1: %v", on)
	}
	if z := landingZones(s, 2); len(z) != 1 {
		t.Errorf("Cy has %d zones", len(z))
	}
}

// In the lobby a team of people can share an army, one with a computer can't, and the flag goes
// with the team.
func TestSharedArmyLobby(t *testing.T) {
	ui, u, st := newOnlineUI(), newSetupUI(), defaultSetup()
	lu := &ui.lobby
	u.lobby = lu
	k := &lu.now.Slots
	for i := range k {
		k[i].Kind = netplay.SlotClosed
	}
	for i, n := range []string{"Ann", "Bo", "Cy", "Di"} {
		k[i] = netplay.Slot{Kind: netplay.SlotPlayer, Name: n}
	}
	click := func(r wRect) {
		u.update(&st, u.layout(&st, 1280, 800).seed, clickAt(r))
		for _, c := range lu.set {
			k[c.slot] = netplay.Slot{Kind: c.kind}
		}
		lu.set = lu.set[:0]
		u.layout(&st, 1280, 800)
	}
	c := &u.teams
	click(wRect{})
	click(c.two.R)
	ids := func() (out []int) {
		for i := range 4 {
			out = append(out, c.seatID(&st, i))
		}
		return out
	}
	want := func(what string, shared uint64, id ...int) {
		t.Helper()
		got := ids()
		for i := range id {
			if got[i] != id[i] || st.Shared != shared {
				t.Fatalf("%s: shared %b, players %v, want %b, %v", what, st.Shared, got, shared, id)
			}
		}
	}
	want("apart", 0, 1, 2, 3, 4)
	st.Rates[0] = 5
	click(c.share[1].R)
	want("team 1 shares", 1<<1, 1, 1, 2, 3)
	if st.Rates[1] != 5 {
		t.Error("one army has two incomes")
	}
	if u.has(&st, suCard(1, cardAI)) || !u.has(&st, suCard(2, cardAI)) {
		t.Error("a computer can join a shared army")
	}
	click(c.share[2].R)
	want("both share", 1<<1|1<<2, 1, 1, 2, 2)
	if n := st.partnersIn(&lu.now); n != 2 {
		t.Errorf("%d partners", n)
	}
	if s := st.sharing(); s[0] != 1 || s[1] != 1 || s[2] != 2 || s[3] != 2 || s[4] != 0 {
		t.Errorf("sharing %v", s)
	}
	raw, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decodeMatch(raw); err != nil || got.Shared != st.Shared {
		t.Errorf("arrives as %b: %v", got.Shared, err)
	}
	click(c.add.R) // team 3, open
	click(c.share[3].R)
	click(c.drop[2].R)
	if st.Shared != 1<<1|1<<2 || st.TeamCount != 2 {
		t.Errorf("without team 2: shared %b of %d teams", st.Shared, st.TeamCount)
	}
	click(c.share[2].R) // off again, then a computer
	click(c.ai[2].R)
	if u.has(&st, suCard(2, cardShare)) || st.shares(2) {
		t.Error("a team with a computer shares")
	}
	click(c.alone.R)
	if st.Shared != 0 {
		t.Error("everybody for themselves, and shared")
	}
}

// Two who land side by side: one name over the other, both to be read.
func TestLandingNamesApart(t *testing.T) {
	var drawn []screenRect
	for i := range 4 {
		r := above(drawn, boxAt(100+float64(5*i), 200, 60, 28))
		for _, d := range drawn {
			if r.Min.Y < d.Max.Y && d.Min.Y < r.Max.Y {
				t.Errorf("name %d at %v covers %v", i, r, d)
			}
		}
		drawn = append(drawn, r)
	}
	if r := above(drawn, boxAt(400, 200, 60, 28)); r.Min.Y != 200 {
		t.Errorf("a name with room around it moved to %v", r)
	}
}
