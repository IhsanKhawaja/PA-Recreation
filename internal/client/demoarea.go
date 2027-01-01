package client

import (
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoArea is the -demo-area scene (cmd/game/demoarea.go); mode "" = off.
var demoArea struct {
	mode   string
	body   protocol.BodyID
	center mathx.Vec3
	given  bool
}

const demoAreaRadius = 48.0

// SetDemoArea has the builders or transports selected, and a circle around center dragged for
// mode ("assist", "load" or "unload"), or with "-given" behind it the order given.
func SetDemoArea(mode string, body protocol.BodyID, center mathx.Vec3) {
	demoArea.mode, demoArea.body, demoArea.center = mode, body, center
}

func (a *App) demoAreaSetup() {
	d := &demoArea
	if d.mode == "" {
		return
	}
	name, give := strings.CutSuffix(d.mode, "-given")
	m, def := modeAssist, defs.VehicleFabricator
	switch name {
	case "load":
		m, def = modeLoad, defs.AirTransport
	case "unload":
		m, def = modeUnload, defs.AirTransport
	}
	in := &a.input
	var ids []protocol.EntityID
	for _, u := range a.curr.Units {
		if u.Owner == localPlayer && u.Def == def {
			ids = append(ids, u.ID)
		}
	}
	in.sel = in.sel[:0].set(ids, false)
	if !give {
		in.help = m
		in.patrol = patrolDrag{on: true, body: d.body, center: d.center, radius: demoAreaRadius, start: screenPt{-1000, -1000}}
		return
	}
	if !d.given {
		d.given = true
		a.pending = append(a.pending, a.helpArea(m, d.body, d.center, demoAreaRadius, false)...)
	}
}
