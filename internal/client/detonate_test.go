package client

import (
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func wholeCatalog() map[protocol.DefID]protocol.DefInfo {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	return cat
}

// Selected Drone Burners get a button that sets them off, and only them. Its key is D, then Backspace, then
// none: never one that means something else for what is selected with them.
func TestDetonateButton(t *testing.T) {
	cat := wholeCatalog()
	var units []protocol.UnitState
	for i, d := range []protocol.DefID{defs.BotBurner, defs.BotAssault, defs.Commander, defs.DefenseTurret, defs.PlanetEngine, defs.BotFabricator, defs.BotBurner, defs.BotBurner, defs.BotBurner} {
		units = append(units, protocol.UnitState{ID: protocol.EntityID(i + 1), Def: d, Owner: localPlayer, Body: 1, Built: 1})
	}
	units[7].Built = 0.5
	units[8].Owner = localPlayer + 1
	for _, c := range []struct {
		sel  selection
		ids  []protocol.EntityID
		key  Action
		name string
	}{
		{selection{1}, []protocol.EntityID{1}, ActSpecial, "a burner"},
		{selection{1, 2, 7}, []protocol.EntityID{1, 7}, ActSpecial, "two and another bot"},
		{selection{1, 3}, []protocol.EntityID{1}, ActDelete, "with the commander"},
		{selection{1, 5}, []protocol.EntityID{1}, ActNone, "with a Planet Engine"},
		{selection{1, 6}, []protocol.EntityID{1}, ActDelete, "with a builder"},
		{selection{1, 4}, []protocol.EntityID{1}, ActSpecial, "with a turret"},
		{selection{2, 3}, nil, ActNone, "without any"},
		{selection{8, 9}, nil, ActNone, "one under construction and an enemy's"},
	} {
		bs := buttonsFor(c.sel, units, cat)
		i := slices.IndexFunc(bs, func(b cmdButton) bool { return b.kind == actDetonate })
		if (i >= 0) != (len(c.ids) > 0) {
			t.Errorf("%s: the button is there: %v", c.name, i >= 0)
			continue
		}
		cmd, ok := detonateCommand(localPlayer, c.sel, units, cat)
		if ok != (len(c.ids) > 0) || !slices.Equal([]protocol.EntityID(cmd.Units), c.ids) || ok && cmd.Kind != protocol.CmdDetonate {
			t.Errorf("%s: %+v", c.name, cmd)
		}
		if i >= 0 && bs[i].act != c.key {
			t.Errorf("%s: its key is %q, want %q", c.name, buttonHotkey(bs[i], DefaultActionMap()), keyName(DefaultActionMap().Key(c.key)))
		}
		if len(bs) > orderCols*orderRows {
			t.Errorf("%s: %d buttons", c.name, len(bs))
		}
	}
	for _, k := range []int32{rl.KeyD, rl.KeyDelete, rl.KeyBackspace} {
		if act := resolveKey(contextStack(false, false, false, true), k, DefaultActionMap(), nil, nil); act.kind != actSpecial && act.kind != actDelete {
			t.Errorf("%s does %v", keyName(k), act.kind)
		}
	}
}

// What the keys do, in a real selection.
func TestDetonateKeys(t *testing.T) {
	at := func(def protocol.DefID, id protocol.EntityID) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: def, Owner: localPlayer, Body: 1, Built: 1, Pos: mathx.V3(0, 500, 0)}
	}
	for _, c := range []struct {
		kind actionKind
		with []protocol.DefID
		want protocol.CommandKind
		ask  bool // about deleting buildings
	}{
		{actSpecial, nil, protocol.CmdDetonate, false},
		{actDelete, nil, protocol.CmdDetonate, false},
		{actDetonate, []protocol.DefID{defs.Commander, defs.DefenseTurret}, protocol.CmdDetonate, false},
		{actSpecial, []protocol.DefID{defs.Commander}, protocol.CmdNone, false},
		{actSpecial, []protocol.DefID{defs.PlanetEngine}, protocol.CmdNone, false},
		{actDelete, []protocol.DefID{defs.Commander}, protocol.CmdDetonate, false},
		{actDelete, []protocol.DefID{defs.DefenseTurret}, protocol.CmdNone, true},
	} {
		a := &App{catalog: wholeCatalog()}
		a.curr.Units = []protocol.UnitState{at(defs.BotBurner, 1)}
		a.input.sel = selection{1}
		for i, d := range c.with {
			a.curr.Units = append(a.curr.Units, at(d, protocol.EntityID(i+2)))
			a.input.sel = append(a.input.sel, protocol.EntityID(i+2))
		}
		a.doAction(action{kind: c.kind}, false)
		got := protocol.CmdNone
		if len(a.pending) == 1 {
			got = a.pending[0].Kind
		}
		if got != c.want || a.input.del.open() != c.ask || got == protocol.CmdDetonate && !a.alerts.deleted[1] {
			t.Errorf("%v with %v: command %v, asks %v", c.kind, c.with, got, a.input.del.open())
		}
	}
}

// A selected bomb shows what it would take, and its hover text says the three things that set it apart.
func TestBurnerCircleAndText(t *testing.T) {
	cat := wholeCatalog()
	d, none := cat[defs.BotBurner], protocol.DefInfo{}
	v := []unitView{{info: d, state: protocol.UnitState{Def: d.ID, Owner: localPlayer, Body: 1, Pos: mathx.V3(0, 500, 0)}}}
	if got := reachRings(nil, v, []bool{true}, &none, nil, 0); len(got) != 1 || !got[0].blast || got[0].r != d.BlastRadius {
		t.Errorf("selected: %+v", got)
	}
	if got := reachRings(nil, v, []bool{false}, &none, nil, 0); len(got) != 0 {
		t.Errorf("not selected: %+v", got)
	}
	if blastInHand(v, []bool{true}) != d.BlastRadius || blastInHand(v, nil) != 0 {
		t.Error("an attack order shows another circle")
	}
	d.RadarSeen, d.BlastDamage, d.BlastRadius, d.FalloutDamage, d.FalloutSeconds = 0.35, 700, 60, 90, 4
	text := tipText(tooltipFor(d, 30))
	for _, want := range []string{"Blast: 700 dmg within 60", "Radiation: 90 dmg/s for 4 s", "Enemy radar finds it at 35% of its range"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Weapon:") || strings.Contains(text, "Splash:") {
		t.Errorf("it lists the match that lights it:\n%s", text)
	}
}

// Somebody's bomb that goes off near what the player has is told once, and who stands in what it
// leaves is in radiation, not under attack.
func TestFalloutAlerts(t *testing.T) {
	cat := wholeCatalog()
	d := cat[defs.BotBurner]
	mine := protocol.UnitState{ID: 5, Def: defs.VehicleTank, Owner: 1, Body: 1, Built: 1, Health: 500, MaxHealth: 500, Pos: mathx.V3(50, 500, 0)}
	f := protocol.FalloutState{ID: 3, From: d.ID, Owner: 2, Body: 1, Pos: mathx.V3(0, 500, 0), Radius: d.FalloutRadius, Age: 1, Opens: 25, Ends: 225}
	snap := func(tick uint64, u protocol.UnitState, fs ...protocol.FalloutState) protocol.Snapshot {
		return protocol.Snapshot{Tick: tick, Units: []protocol.UnitState{u}, Fallouts: fs, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
	}
	var tr alertTracker
	got := tr.note(snap(100, mine), snap(101, mine, f), 1, cat)
	if len(got) != 1 || got[0].Kind != alertNuke || got[0].Text != "Enemy Drone Burner went off near you" {
		t.Fatalf("%+v", got)
	}
	f.Age = 40
	hurt := mine
	hurt.Health = 250
	if got = tr.note(snap(140, mine, f), snap(141, hurt, f), 1, cat); len(got) != 1 || got[0].Kind != alertDamage || !strings.HasSuffix(got[0].Text, "in radiation") {
		t.Errorf("in it: %+v", got)
	}
	far := mine
	far.Pos = mathx.V3(0, -500, 0)
	f.Age = 1
	if got = new(alertTracker).note(snap(100, far), snap(101, far, f), 1, cat); len(got) != 0 {
		t.Errorf("across the planet: %+v", got)
	}
	f.Owner = 1
	if got = new(alertTracker).note(snap(100, mine), snap(101, mine, f), 1, cat); len(got) != 0 {
		t.Errorf("the player's own: %+v", got)
	}
}

// A match in which one was set off comes back from its file, and plays again, the same.
func TestDetonationIsRecorded(t *testing.T) {
	cfg := sim.DefaultConfig()
	cfg.Freq = 24
	world := func() (*sim.World, protocol.EntityID) {
		w := sim.New(cfg)
		c := w.Unit(w.Players[0].Commander)
		side := c.Pos.Cross(mathx.V3(0, 1, 0)).Norm().Scale(0.2 * c.Pos.Len())
		u := w.SpawnUnit(defs.Get(defs.BotBurner), 1, c.Body, c.Pos.Add(side).Norm())
		if u == nil {
			t.Fatal("no place for it")
		}
		return w, u.ID
	}
	w, id := world()
	a := savesApp(t)
	st := a.noted(w, defaultSetup())
	a.sim, a.rec = st, st.(recorded).rec
	for i := range 200 {
		var orders []protocol.Command
		if i == 20 {
			orders = []protocol.Command{{Player: 1, Kind: protocol.CmdDetonate, Units: []protocol.EntityID{id}}}
		}
		a.sim.Step(orders)
	}
	if w.Unit(id) != nil || len(w.Snapshot().Fallouts) != 1 {
		t.Fatal("it didn't go off")
	}
	if err := a.saveMatch(); err != nil {
		t.Fatal(err)
	}
	list := savedMatches(a.matchesDir())
	if len(list) != 1 {
		t.Fatalf("the list: %+v", list)
	}
	r, err := readMatch(list[0].file)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := world()
	p := newReplay(again, r)
	for !p.over(p.tick) {
		p.Step(nil)
	}
	if again.Hash() != w.Hash() || p.off.Load() != 0 {
		t.Error("the recording plays out differently")
	}
}
