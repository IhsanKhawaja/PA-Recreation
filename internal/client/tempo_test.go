package client

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestTempo(t *testing.T) {
	var p tempo
	if tempos[p.at()] != 1 || p.shown() {
		t.Error("a match doesn't begin at the usual speed")
	}
	for range 5 {
		p.faster(1)
	}
	if p.at() != len(tempos)-1 || !p.shown() {
		t.Error("fastest:", p.at())
	}
	if p.calm(alertLost) || !p.calm(alertArmy) || p.off != 0 || p.calm(alertArmy) {
		t.Error("an army doesn't end the hurry")
	}
	for range 9 {
		p.faster(-1)
	}
	if p.at() != 0 {
		t.Error("slowest:", p.at())
	}
	if p.calm(alertArmy) {
		t.Error("an army makes a slow match faster")
	}
}

// The keys work in a match against the computer and in one being watched, not with others
// in it, in a lesson, during the landing or after the end.
func TestTempoKeys(t *testing.T) {
	keys := DefaultActionMap()
	press := func(a *App, k int32) bool { return a.tempoKey(k, keys.ActionsFor(k)) }
	a := &App{keys: keys}
	if !press(a, rl.KeyBackSlash) || !a.held() || !press(a, rl.KeyPause) || a.held() {
		t.Error("no pause")
	}
	if !press(a, rl.KeyEqual) || tempos[a.tempo.at()] != 2 || !press(a, rl.KeyMinus) || a.tempo.shown() {
		t.Error("no other speed")
	}
	if press(a, rl.KeyS) {
		t.Error("S is Stop")
	}
	mine := DefaultActionMap()
	_ = mine.Rebind(ActRepair, rl.KeyEqual)
	if a.tempoKey(rl.KeyEqual, mine.ActionsFor(rl.KeyEqual)) {
		t.Error("a key the player uses for something else is taken")
	}
	a.tempo.held = true
	a.curr.GameOver = true
	if a.held() || press(a, rl.KeyBackSlash) {
		t.Error("held at the end")
	}
	for name, no := range map[string]*App{"online": {net: &session{}}, "lesson": {tut: tutorial{on: true}}, "landing": {curr: protocol.Snapshot{Landing: protocol.LandingState{On: true}}}} {
		no.keys = keys
		press(no, rl.KeyBackSlash)
		press(no, rl.KeyEqual)
		if no.held() || no.ownTempo() || no.tempo.shown() {
			t.Error(name, "can be held")
		}
	}
	w := &App{keys: keys, replay: &replaySim{rate: 1}}
	press(w, rl.KeyEqual)
	press(w, rl.KeyEqual)
	if press(w, rl.KeyBackSlash); w.replay.rate != 4 || !w.held() {
		t.Error("watching:", w.replay.rate, w.held())
	}
}

// Clearing a queue leaves what is being built, and takes it too when nothing else is left.
func TestClearQueues(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	tank, scout := defs.VehicleTank, defs.VehicleFabricator
	units := []protocol.UnitState{
		{ID: 1, Def: defs.VehicleFactory, Owner: 1, Queue: []protocol.DefID{tank, scout, tank, tank}, Repeat: true},
		{ID: 2, Def: defs.VehicleFactory, Owner: 1, Queue: []protocol.DefID{scout}},
		{ID: 3, Def: defs.VehicleFactory, Owner: 1},
	}
	got := clearQueues(1, selection{1, 2, 3}, units, cat)
	if len(got) != 4 {
		t.Fatalf("%+v", got)
	}
	for i, w := range []struct {
		kind protocol.CommandKind
		unit protocol.EntityID
		def  protocol.DefID
		n    int
	}{{protocol.CmdCancelQueue, 1, scout, 1}, {protocol.CmdCancelQueue, 1, tank, 2}, {protocol.CmdCancelQueue, 2, scout, 1}, {protocol.CmdRepeat, 1, "", 0}} {
		if c := got[i]; c.Kind != w.kind || c.Units[0] != w.unit || c.Def != w.def || c.Count != w.n {
			t.Errorf("%d: %+v", i, c)
		}
	}
	label := func(sel selection) (out string) {
		for _, b := range buttonsFor(sel, units, cat) {
			if b.kind == actStop {
				out = b.label
			}
		}
		return out
	}
	if label(selection{1}) != clearLabel || label(selection{3}) != "" {
		t.Error("buttons:", label(selection{1}), label(selection{3}))
	}
}

// A match under way is on disk every two minutes, in the file that its end will take.
func TestMatchUnderWayIsKept(t *testing.T) {
	a := savesApp(t)
	s := a.noted(&sumSim{}, defaultSetup())
	a.sim, a.rec = s, s.(recorded).rec
	for range keepEvery*2 + 50 {
		a.playTicks(1)
		a.keepAlong()
	}
	<-a.keeping
	list := savedMatches(a.matchesDir())
	if len(list) != 1 || !list[0].own || list[0].Over || list[0].Ticks%keepEvery != 0 || list[0].Ticks == 0 {
		t.Fatalf("under way: %+v", list)
	}
	r, err := readMatch(list[0].file)
	if err != nil {
		t.Fatal(err)
	}
	again := &sumSim{}
	for i := uint64(0); i < r.about.Ticks; i++ { // it can be gone on with
		var orders []protocol.Command
		if len(r.turns) > 0 && r.turns[0].Tick == i {
			orders, r.turns = r.turns[0].Orders, r.turns[1:]
		}
		again.Step(orders)
	}
	if again.sum != r.about.Hash {
		t.Error("the copy is of another state than it says")
	}
	a.keepMatch()
	if list = savedMatches(a.matchesDir()); len(list) != 1 || list[0].Ticks != keepEvery*2+50 {
		t.Errorf("at the end: %+v", list)
	}
}

// Warnings can be made quieter than the rest.
func TestWarningVolume(t *testing.T) {
	s := AudioSettings{Effects: 0.5, Alerts: 0.2}
	if s.loudness(sfxAlertLost) != 0.1 || s.loudness(sfxGun) != 0.5 || DefaultSettings().Audio.Alerts != 1 {
		t.Error(s.loudness(sfxAlertLost), s.loudness(sfxGun))
	}
}
