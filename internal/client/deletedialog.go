package client

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Delete structures (G9). With own structures selected, ActDelete (Backspace)
// or ActDeleteAlt (Delete) opens a confirmation dialog; ActConfirm (Enter)
// sends CmdDeleteStructures and Esc (resolveEsc, escCloseDialog) cancels.
// The sim does the deleting: no refund, construction sites are cancelled.
//
// Everything above drawDeleteDialog is pure (no raylib calls) and tested.

// deletableStructures lists the selected IDs that are player's own structures,
// finished or under construction, in ID order. Units and other players'
// structures (enemy or allied) are never included. sel is sorted, and units
// is sorted by ID as in a Snapshot.
func deletableStructures(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, player protocol.PlayerID) []protocol.EntityID {
	var out []protocol.EntityID
	j := 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j >= len(units) || units[j].ID != id {
			continue
		}
		u := units[j]
		if u.Owner == player && catalog[u.Def].Kind == protocol.DefStructure {
			out = append(out, id)
		}
	}
	return out
}

// deleteDialog is the confirmation dialog. The IDs are fixed when it opens,
// so the count the player confirms is the count that is sent.
type deleteDialog struct {
	ids []protocol.EntityID // nil = closed
	box screenRect          // where it was last drawn
}

func (d *deleteDialog) open() bool { return len(d.ids) > 0 }

// request opens the dialog for ids. With no ids it does nothing (the key does
// nothing when the selection has no own structures); while already open it
// keeps the IDs it was opened with.
func (d *deleteDialog) request(ids []protocol.EntityID) {
	if d.open() || len(ids) == 0 {
		return
	}
	d.ids = slices.Clone(ids)
}

func (d *deleteDialog) cancel() { d.ids = nil }

// key handles one key press while the dialog is open. The dialog is modal:
// every key is consumed. ActConfirm returns the delete command and closes the
// dialog; anything else does nothing. Esc never gets here (menuKeys hands it
// to resolveEsc, which closes the dialog first).
func (d *deleteDialog) key(acts []Action, player protocol.PlayerID) (protocol.Command, bool) {
	if !d.open() || !slices.Contains(acts, ActConfirm) {
		return protocol.Command{}, false
	}
	cmd := protocol.Command{Player: player, Kind: protocol.CmdDeleteStructures, Units: d.ids}
	d.ids = nil
	return cmd, true
}

// click handles a left click while the dialog is open: beside the box cancels,
// on it does nothing. No click reaches the game.
func (d *deleteDialog) click(p screenPt) {
	if !d.box.contains(p) {
		d.cancel()
	}
}

// text is the dialog line, with the player's current key names.
func (d *deleteDialog) text(keys ActionMap) string {
	n := len(d.ids)
	noun := "structures"
	if n == 1 {
		noun = "structure"
	}
	return fmt.Sprintf("Delete %d %s? %s to confirm · %s to cancel",
		n, noun, keyName(keys.Key(ActConfirm)), keyName(keys.Key(ActMenu)))
}

// drawDeleteDialog draws the open dialog as a centered box over the game.
func (a *App) drawDeleteDialog() {
	d := &a.input.del
	if !d.open() {
		return
	}
	const size, pad = int32(22), int32(22)
	text := d.text(a.keys)
	sw, sh := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	w := rl.MeasureText(text, size) + 2*pad
	h := size + 2*pad
	x, y := sw/2-w/2, sh/2-h/2
	d.box = screenRect{Min: screenPt{float64(x), float64(y)}, Max: screenPt{float64(x + w), float64(y + h)}}
	rl.DrawRectangle(0, 0, sw, sh, rl.NewColor(0, 0, 0, 90)) // dim the game behind it
	rl.DrawRectangle(x, y, w, h, rl.NewColor(10, 12, 22, 230))
	rl.DrawRectangleLines(x, y, w, h, attackColor)
	rl.DrawText(text, x+pad, y+pad, size, rl.RayWhite)
}
