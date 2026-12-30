package client

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// kindApp has a commander, two fabricators, two raiders and two kinds of factory selected.
func kindApp() *App {
	a := markApp()
	a.catalog = tabCatalog()
	a.curr.Units = nil
	for i, d := range []protocol.DefID{"commander", "fab", "fab", "raider", "raider", "bots", "boats"} {
		a.curr.Units = append(a.curr.Units, protocol.UnitState{ID: protocol.EntityID(i + 1), Owner: 1, Def: d, Body: 1, Built: 1})
		a.input.sel = append(a.input.sel, protocol.EntityID(i+1))
	}
	return a
}

// panels is what handleInput makes of the selection each frame.
func (a *App) panels() {
	in := &a.input
	in.roles = selectionRolesOf(in.sel, a.curr.Units, a.catalog, in.kind)
	in.tab = activeTab(in.roles.tabs, in.kind)
	in.menuOpen = in.tab >= 0
	in.panelOfKind(a.curr.Units, a.catalog)
	in.selGroups = selectionGroups(in.sel, a.curr.Units, a.catalog)
}

func TestNextKind(t *testing.T) {
	a := kindApp()
	in := &a.input
	a.panels()
	if in.shownKind() != 0 || !in.menuOpen || in.roles.tabs[in.tab].def.ID != "commander" || in.roles.factory.ID != "bots" {
		t.Fatalf("before Tab: kind %d, menu %v, factory %s", in.shownKind(), in.menuOpen, in.roles.factory.ID)
	}
	everybody := slices.Clone(in.sel)
	for _, w := range []struct {
		back    bool
		kind    protocol.DefID
		menu    bool
		factory string // "" = its panel is closed
	}{
		{false, "fab", true, ""}, {false, "raider", false, ""}, {false, "bots", false, "bots"}, {false, "boats", false, "boats"},
		{false, "commander", true, ""}, {true, "boats", false, "boats"}, {true, "bots", false, "bots"},
	} {
		if !a.nextKind(w.back) {
			t.Fatal("there is a next one")
		}
		a.panels()
		got := ""
		if len(in.roles.factories) > 0 {
			got = string(in.roles.factory.ID)
		}
		if w.factory == "boats" || w.factory == "bots" {
			if len(in.roles.factories) != 1 {
				t.Errorf("%s: %d factories on the panel", w.kind, len(in.roles.factories))
			}
		}
		if in.kind != w.kind || in.selGroups[in.shownKind()].def.ID != w.kind || in.menuOpen != w.menu || got != w.factory {
			t.Errorf("%+v: kind %s, menu %v, factory %q", w, in.kind, in.menuOpen, got)
		}
		if w.menu && in.roles.tabs[in.tab].def.ID != w.kind {
			t.Errorf("%s: the menu is %s's", w.kind, in.roles.tabs[in.tab].def.ID)
		}
		if !equalSel(in.sel, everybody) {
			t.Error("the selection changed")
		}
	}
	// With letters free again, H holds position; with a build menu it may build.
	a.nextKind(true)
	a.panels()
	if act := resolveKey(contextStack(false, in.menuOpen, len(in.roles.factories) > 0, true), rl.KeyH, DefaultActionMap(), tabMenu(in.roles.tabs, in.tab), in.roles.factoryMenu); in.kind != "raider" || act.kind != actHold {
		t.Errorf("H with %s shown: %+v", in.kind, act)
	}
	in.sel = selection{4, 5}
	if a.nextKind(false) {
		t.Error("only one kind is left: Tab is the next planet's")
	}
	in.sel = selection{1, 2}
	if a.panels(); in.kind != "" || in.tab != 0 {
		t.Errorf("a kind that isn't selected any more is still shown: %q", in.kind)
	}
}

func TestHoldPositionOrder(t *testing.T) {
	a := kindApp()
	a.input.setMode(modeAttack)
	a.holdPosition()
	if len(a.pending) != 1 || a.pending[0].Kind != protocol.CmdHold || !slices.Equal(a.pending[0].Units, []protocol.EntityID{1, 2, 3, 4, 5}) || a.input.mode() != modeNone {
		t.Errorf("orders %+v, mode %d", a.pending, a.input.mode())
	}
	a.pending, a.input.sel = nil, selection{6}
	if a.holdPosition(); len(a.pending) != 0 {
		t.Error("a factory can't walk anyway")
	}
}
