package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoPings (Config.DemoPings) shows pings and the players' boxes in a recording, about 840
// frames: two allies ping, and a hand clicks the first tile, looks at who somebody is, goes
// to an ally, asks for an enemy that nobody has found, and goes home.
func (a *App) demoPings(frameNo int) {
	if !a.cfg.DemoPings {
		return
	}
	if frameNo == 1 {
		people := []netplay.Player{{ID: 1, Name: "Ann"}, {ID: 2, Name: "Bo"}, {ID: 3, Name: "Cy"}}
		if a.curr.Alliances { // pacts.go
			people = append(people, netplay.Player{ID: 4, Name: "Di"})
		}
		st := defaultSetup()
		for i := len(people); i < len(a.curr.Players); i++ {
			people = append(people, netplay.Player{ID: protocol.PlayerID(i + 1), AI: true, Slot: i})
			st.Levels[i] = uint8(i % len(aiLevels))
		}
		nameOthers(people)
		noteKinds(st, people)
	}
	if a.curr.Alliances {
		return
	}
	ping := func(at int, who protocol.PlayerID, off float64) {
		if frameNo != at {
			return
		}
		if c, ok := findCommander(a.curr, who); ok {
			up := c.Pos.Norm()
			side := mathx.V3(0, 1, 0).Cross(up).Norm().Scale(off)
			a.showPoint(netplay.Say{Player: who, Name: playerName(who), Body: c.Body, Pos: up.Add(side).Norm().Scale(c.Pos.Len())}, who == localPlayer)
		}
	}
	ping(70, 2, 0.12)
	ping(330, 3, -0.1)
	ping(355, 2, -0.15)
	if a.cfg.RecordDir == "" { // a picture has them, and the mouse stays where it is
		return
	}
	t := &tourHand
	if frameNo == 1 {
		camHand.on, t.on = true, true
		t.at = rl.NewVector2(float32(rl.GetScreenWidth())*0.55, float32(rl.GetScreenHeight())*0.62)
	}
	to := func(from, frames int, r screenRect) {
		if frameNo == from {
			t.from = t.at
		}
		if frameNo >= from && frameNo <= from+frames {
			at := rl.NewVector2(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+0.6*(r.Max.Y-r.Min.Y)))
			t.at = rl.Vector2Lerp(t.from, at, float32(ease(float64(frameNo-from)/float64(frames))))
		}
	}
	box := func(id protocol.PlayerID) *playerBox {
		for i := range a.players.boxes {
			if b := &a.players.boxes[i]; b.id == id {
				return b
			}
		}
		return &playerBox{}
	}
	tile := func(who protocol.PlayerID) (alertBox, bool) {
		for _, b := range a.alertBoxes {
			for _, p := range a.ping.tiles {
				if p.who == who && b.alert.Kind == alertPoint && b.alert.Pos == p.pos {
					return b, true
				}
			}
		}
		return alertBox{}, false
	}
	t.down = false
	press := func(at int, do func()) {
		t.down = t.down || frameNo >= at && frameNo < at+8
		if frameNo == at+1 {
			do()
		}
	}
	if b, ok := tile(2); ok && frameNo < 250 {
		to(130, 40, b.screenRect)
		press(190, func() { a.clickAlert(b.alert) })
	}
	if b, ok := tile(3); ok && frameNo > 330 && frameNo < 500 {
		to(410, 35, b.screenRect)
		press(460, func() { a.clickAlert(b.alert) })
	}
	to(530, 40, box(5).r) // who is out
	to(600, 15, box(6).r)
	press(640, func() { a.toCommander(box(6)) })
	to(735, 25, box(1).r)
	press(775, func() { a.toCommander(box(1)) })
	rl.SetMousePosition(int(t.at.X), int(t.at.Y))
}
