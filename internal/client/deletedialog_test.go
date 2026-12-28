package client

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func deleteFixture() ([]protocol.UnitState, map[protocol.DefID]protocol.DefInfo) {
	catalog := map[protocol.DefID]protocol.DefInfo{
		"plant": {ID: "plant", Kind: protocol.DefStructure},
		"tank":  {ID: "tank", Kind: protocol.DefUnit},
	}
	units := []protocol.UnitState{ // sorted by ID, as in a Snapshot
		{ID: 1, Def: "tank", Owner: 1, Built: 1},
		{ID: 2, Def: "plant", Owner: 1, Built: 1},
		{ID: 3, Def: "plant", Owner: 1, Built: 0.3}, // under construction
		{ID: 4, Def: "plant", Owner: 2, Built: 1},   // enemy
		{ID: 5, Def: "plant", Owner: 3, Built: 1},   // ally (another player all the same)
		{ID: 7, Def: "plant", Owner: 1, Built: 1},
	}
	return units, catalog
}

func TestDeletableStructures(t *testing.T) {
	units, catalog := deleteFixture()
	tests := []struct {
		name string
		sel  selection
		want []protocol.EntityID
	}{
		{"own structures, finished or not", selection{2, 3}, []protocol.EntityID{2, 3}},
		{"units are left out", selection{1, 2}, []protocol.EntityID{2}},
		{"enemy and allied structures are left out", selection{2, 4, 5, 7}, []protocol.EntityID{2, 7}},
		{"IDs no longer in the snapshot are left out", selection{2, 6, 9}, []protocol.EntityID{2}},
		{"only units: nothing", selection{1}, nil},
		{"empty selection: nothing", nil, nil},
	}
	for _, tt := range tests {
		if got := deletableStructures(tt.sel, units, catalog, 1); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestDeleteDialog(t *testing.T) {
	keys := DefaultActionMap()
	enter := keys.ActionsFor(rl.KeyEnter)

	var d deleteDialog
	d.request(nil) // no own structures: the key does nothing
	if d.open() {
		t.Fatal("dialog opened with nothing to delete")
	}
	if _, ok := d.key(enter, 1); ok {
		t.Fatal("Enter on a closed dialog sent a command")
	}

	ids := []protocol.EntityID{2, 3, 7}
	d.request(ids)
	if !d.open() {
		t.Fatal("dialog did not open")
	}
	ids[0] = 99 // the dialog keeps its own copy
	if got, want := d.text(keys), "Delete 3 structures? Enter to confirm · Escape to cancel"; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
	d.request([]protocol.EntityID{2}) // pressing Delete again while open changes nothing
	for _, k := range []int32{rl.KeyBackspace, rl.KeyDelete, rl.KeyS, rl.KeyA} {
		if _, ok := d.key(keys.ActionsFor(k), 1); ok || !d.open() {
			t.Fatalf("key %s confirmed or closed the dialog", keyName(k))
		}
	}

	// Esc: resolveEsc closes the dialog before placement or attack-move.
	if got := resolveEsc(escContext{dialogOpen: d.open(), placing: true, attackMode: true}); got != escCloseDialog {
		t.Fatalf("Esc with the dialog open = %d, want escCloseDialog", got)
	}
	d.cancel()
	if d.open() {
		t.Fatal("cancel left the dialog open")
	}
	if _, ok := d.key(enter, 1); ok {
		t.Fatal("Enter after cancel sent a command")
	}

	// Open again and confirm.
	d.request([]protocol.EntityID{2, 3})
	cmd, ok := d.key(enter, 1)
	if !ok {
		t.Fatal("Enter did not confirm")
	}
	if cmd.Kind != protocol.CmdDeleteStructures || cmd.Player != 1 || !slices.Equal(cmd.Units, []protocol.EntityID{2, 3}) {
		t.Errorf("confirm sent %+v", cmd)
	}
	if d.open() {
		t.Error("dialog still open after confirming")
	}
	if _, ok := d.key(enter, 1); ok {
		t.Error("a second Enter sent another command")
	}

	d.request([]protocol.EntityID{5})
	if got := d.text(keys); got != "Delete 1 structure? Enter to confirm · Escape to cancel" {
		t.Errorf("singular text = %q", got)
	}
	// Rebinding Confirm changes both the key that confirms and the text.
	if err := keys.Rebind(ActConfirm, rl.KeySpace); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.key(keys.ActionsFor(rl.KeyEnter), 1); ok {
		t.Error("Enter confirmed after Confirm was rebound to Space")
	}
	if got := d.text(keys); got != "Delete 1 structure? Space to confirm · Escape to cancel" {
		t.Errorf("rebound text = %q", got)
	}
}

func TestDeleteKeys(t *testing.T) {
	keys := DefaultActionMap()
	stack := contextStack(false, false, false, true)
	for _, k := range []int32{rl.KeyBackspace, rl.KeyDelete} {
		if got := resolveKey(stack, k, keys, nil, nil); got.kind != actDelete {
			t.Errorf("%s with units selected = %+v, want actDelete", keyName(k), got)
		}
	}
	if got := resolveKey(nil, rl.KeyBackspace, keys, nil, nil); got.kind != actNone {
		t.Errorf("Backspace with nothing selected = %+v", got)
	}
	// Both keys are rebindable.
	if err := keys.Rebind(ActDelete, rl.KeyX); err != nil {
		t.Fatal(err)
	}
	if err := keys.Rebind(ActDeleteAlt, rl.KeyEnd); err != nil {
		t.Fatal(err)
	}
	if got := resolveKey(stack, rl.KeyBackspace, keys, nil, nil); got.kind != actNone {
		t.Errorf("Backspace still deletes after rebinding: %+v", got)
	}
	for _, k := range []int32{rl.KeyX, rl.KeyEnd} {
		if got := resolveKey(stack, k, keys, nil, nil); got.kind != actDelete {
			t.Errorf("rebound %s = %+v, want actDelete", keyName(k), got)
		}
	}
	m := ActionMapFrom(keys.Export())
	if m.Key(ActDelete) != rl.KeyX || m.Key(ActDeleteAlt) != rl.KeyEnd {
		t.Error("delete bindings did not survive a save/load round trip")
	}
}

// While the dialog is open a click beside it cancels, and one on it doesn't.
func TestDeleteDialogClick(t *testing.T) {
	d := deleteDialog{ids: []protocol.EntityID{3}, box: screenRect{Min: screenPt{100, 100}, Max: screenPt{300, 160}}}
	if d.click(screenPt{200, 130}); !d.open() {
		t.Error("a click on the dialog closed it")
	}
	if d.click(screenPt{200, 170}); d.open() {
		t.Error("a click beside the dialog left it open")
	}
}

// Nothing started before the dialog opened may give an order after it closes.
func TestDeleteDialogStopsTheMouse(t *testing.T) {
	a := &App{catalog: map[protocol.DefID]protocol.DefInfo{}, focus: 1, cam: NewOrbitCamera(500), keys: DefaultActionMap()}
	a.curr = protocol.Snapshot{Viewer: localPlayer, Players: []protocol.PlayerState{{ID: localPlayer, Alive: true}}, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
	in := &a.input
	in.del.request([]protocol.EntityID{3})
	in.dragging, in.placeShown, in.rightClick = true, true, true
	in.patrol, in.line, in.rightHold = patrolDrag{on: true}, formationDrag{on: true}, rightHold{active: true}
	a.handleInput(1)
	if in.dragging || in.placeShown || in.rightClick || in.patrol.on || in.line.on || in.rightHold.active {
		t.Errorf("still under way behind the dialog: %+v", in)
	}
	if !in.del.open() || len(a.pending) != 0 {
		t.Errorf("open %v, orders %v", in.del.open(), a.pending)
	}
}
