package client

import (
	"fmt"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Camera focus body (Phase 3, T7a). The camera orbits one body at a time,
// and picking, selection and orders only see that body: ground clicks hit
// its terrain, and units on other bodies are drawn but not selectable or
// hoverable. Tab cycles the focus through the snapshot's bodies (letter keys
// are reserved for hotkeys, and the arrows belong to the camera). Pure logic,
// no raylib calls.

// initialFocus picks the body the camera starts on: want if it exists, else
// the body of the local player's first unit (its commander at game start),
// else the first body.
func initialFocus(want protocol.BodyID, s protocol.Snapshot, local protocol.PlayerID) protocol.BodyID {
	if _, ok := findBody(s, want); ok && want != 0 {
		return want
	}
	for _, u := range s.Units {
		if u.Owner == local {
			if _, ok := findBody(s, u.Body); ok {
				return u.Body
			}
		}
	}
	if len(s.Bodies) > 0 {
		return s.Bodies[0].ID
	}
	return 1
}

// nextFocus returns the body after cur in snapshot (ID) order, wrapping
// around, past those that have broken apart. An unknown cur goes to the first body.
func nextFocus(cur protocol.BodyID, s protocol.Snapshot) protocol.BodyID {
	if len(s.Bodies) == 0 {
		return cur
	}
	for i, b := range s.Bodies {
		if b.ID == cur {
			for k := range s.Bodies {
				if n := &s.Bodies[(i+1+k)%len(s.Bodies)]; !n.Gone(s.Tick) {
					return n.ID
				}
			}
			return cur
		}
	}
	return s.Bodies[0].ID
}

// hideOtherBodies marks projected units that are not on body focus as not
// visible, so click and box select only pick units on the focused body.
// Units in transit (body 0) stay pickable through their marker (T13).
// proj[i] must be the projection of units[i].
func hideOtherBodies(proj []projectedUnit, units []unitView, focus protocol.BodyID) {
	for i := range proj {
		if b := units[i].state.Body; b != focus && b != 0 {
			proj[i].Visible = false
		}
	}
}

// bodyLabel names a body for the HUD: by the name that whoever made the system gave it, or
// by its number. The first body and those that circle the sun are planets, the others moons.
func bodyLabel(id protocol.BodyID, s protocol.Snapshot) string {
	if b, ok := findBody(s, id); ok && b.Name != "" {
		return b.Name
	} else if ok && (b.Parent == 0 || s.Bodies[0].ID == id) {
		return fmt.Sprintf("planet %d", id)
	}
	return fmt.Sprintf("moon %d", id)
}

// terrainSummary is the HUD line describing one body's terrain.
func terrainSummary(t protocol.TerrainData) string {
	if len(t.Cells) == 0 {
		return ""
	}
	water := 0
	for _, w := range t.Water {
		if w {
			water++
		}
	}
	return fmt.Sprintf("cells %d  water %.0f%%  metal %d",
		len(t.Cells), 100*float64(water)/float64(len(t.Cells)), len(t.MetalSpots))
}
