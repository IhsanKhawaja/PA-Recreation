package client

import (
	"errors"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestActionMapDefaults(t *testing.T) {
	m := DefaultActionMap()
	want := map[Action]int32{
		ActMenu: rl.KeyEscape, ActStop: rl.KeyS, ActAttackMove: rl.KeyA, ActConfirm: rl.KeyEnter,
		ActNextBody: rl.KeyTab, ActCamLeft: rl.KeyLeft, ActCamRight: rl.KeyRight, ActCamUp: rl.KeyUp, ActCamDown: rl.KeyDown,
	}
	for a, k := range want {
		if got := m.Key(a); got != k {
			t.Errorf("default key of %d = %s, want %s", a, keyName(got), keyName(k))
		}
	}
	if len(actionDefs) != int(numActions)-1 {
		t.Errorf("actionDefs has %d entries, want one per action (%d)", len(actionDefs), numActions-1)
	}
	for _, d := range actionDefs {
		if c := m.ConflictsWith(d.act); len(c) > 0 {
			t.Errorf("default binding of %s conflicts with %v", d.name, c)
		}
		if d.camera && isLetter(d.key) {
			t.Errorf("camera action %s defaults to a letter", d.name)
		}
	}
}

func TestActionMapRebind(t *testing.T) {
	m := DefaultActionMap()
	if err := m.Rebind(ActStop, rl.KeyH); err != nil {
		t.Fatal(err)
	}
	if m.Key(ActStop) != rl.KeyH || !m.Bound(ActStop, rl.KeyH) || m.Bound(ActStop, rl.KeyS) {
		t.Errorf("stop = %s, want H", keyName(m.Key(ActStop)))
	}
	if got := m.ActionsFor(rl.KeyS); len(got) != 0 {
		t.Errorf("S still bound to %v", got)
	}
	// Letters never move the camera.
	if err := m.Rebind(ActCamLeft, rl.KeyW); !errors.Is(err, ErrLetterCamera) {
		t.Errorf("binding a letter to the camera: err = %v, want ErrLetterCamera", err)
	}
	if m.Key(ActCamLeft) != rl.KeyLeft {
		t.Error("a refused rebind changed the binding")
	}
	if err := m.Rebind(ActCamLeft, rl.KeyKp4); err != nil {
		t.Errorf("keypad on camera: %v", err)
	}
	if err := m.Rebind(ActStop, 9999); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("unknown key: err = %v", err)
	}
	if err := m.Rebind(numActions, rl.KeyX); !errors.Is(err, ErrUnknownAction) {
		t.Errorf("unknown action: err = %v", err)
	}
}

func TestActionMapConflicts(t *testing.T) {
	m := DefaultActionMap()
	if err := m.Rebind(ActStop, rl.KeyA); err != nil { // A is attack-move
		t.Fatal(err)
	}
	if got := m.ConflictsWith(ActStop); !slices.Equal(got, []Action{ActAttackMove}) {
		t.Errorf("stop conflicts = %v, want [attack-move]", got)
	}
	if got := m.ConflictsWith(ActAttackMove); !slices.Equal(got, []Action{ActStop}) {
		t.Errorf("attack-move conflicts = %v, want [stop]", got)
	}
	if got := m.ActionsFor(rl.KeyA); !slices.Equal(got, []Action{ActStop, ActAttackMove}) {
		t.Errorf("A triggers %v, want stop then attack-move (actionDefs order)", got)
	}
	if conflictText(m, ActStop, nil) != "conflicts with Attack-move" {
		t.Errorf("conflict text = %q", conflictText(m, ActStop, nil))
	}
	if conflictText(m, ActMenu, nil) != "" {
		t.Errorf("menu has no conflict, got %q", conflictText(m, ActMenu, nil))
	}
}

// A menu's letter beats an action's, so binding one to the other must warn; the
// defaults must not.
func TestActionMapMenuLetters(t *testing.T) {
	m := DefaultActionMap()
	for _, d := range actionDefs {
		if c := conflictText(m, d.act, defs.Catalog()); c != "" {
			t.Errorf("default key of %s %s", d.label, c)
		}
	}
	if err := m.Rebind(ActStop, rl.KeyM); err != nil {
		t.Fatal(err)
	}
	if c := conflictText(m, ActStop, defs.Catalog()); c != "conflicts with Metal Extractor (its menu wins)" {
		t.Errorf("stop on M: %q", c)
	}
}

func TestActionMapReset(t *testing.T) {
	m := DefaultActionMap()
	_ = m.Rebind(ActStop, rl.KeyH)
	_ = m.Rebind(ActNextBody, rl.KeyF5)
	m.Reset()
	if m != DefaultActionMap() {
		t.Error("Reset did not restore the defaults")
	}
}

func TestActionMapExportRoundTrip(t *testing.T) {
	m := DefaultActionMap()
	_ = m.Rebind(ActStop, rl.KeyH)
	_ = m.Rebind(ActCamUp, rl.KeyPageUp)
	saved := m.Export()
	if saved["stop"] != "H" || saved["cam_up"] != "PageUp" || saved["menu"] != "Escape" {
		t.Errorf("export = %v", saved)
	}
	if got := ActionMapFrom(saved); got != m {
		t.Errorf("round trip lost bindings: %v", got.Export())
	}
	// Unknown actions and keys are ignored, a letter on the camera is refused.
	got := ActionMapFrom(map[string]string{"stop": "NoSuchKey", "bogus": "X", "cam_left": "W", "attack_move": "F2"})
	want := DefaultActionMap()
	_ = want.Rebind(ActAttackMove, rl.KeyF2)
	if got != want {
		t.Errorf("ActionMapFrom with bad entries = %v, want defaults + attack_move F2", got.Export())
	}
}

func TestKeyNames(t *testing.T) {
	seen := map[string]bool{}
	for k, n := range keyNames {
		if seen[n] {
			t.Errorf("duplicate key name %q", n)
		}
		seen[n] = true
		if back, ok := keyFromName(n); !ok || back != k {
			t.Errorf("keyFromName(%q) = %d, want %d", n, back, k)
		}
	}
	if keyName(rl.KeyS) != "S" || keyName(rl.KeyF12) != "F12" || keyName(rl.KeyKp7) != "Kp7" || keyName(0) != "" {
		t.Error("unexpected key names")
	}
}
