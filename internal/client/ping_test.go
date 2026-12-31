package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// pingMatch is an App in a match with these teams.
func pingMatch(teams ...uint8) *App {
	a := &App{keys: DefaultActionMap(), net: &session{}}
	a.curr = protocol.Snapshot{Tick: 40, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
	for i, t := range teams {
		a.curr.Players = append(a.curr.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: t, Alive: true})
	}
	learnTeams(&a.curr)
	return a
}

func TestWhoSeesPings(t *testing.T) {
	defer func() { playerTeams, playerKinds = [MaxSlots + 1]uint8{}, nil }()
	a := pingMatch(1, 1, 2)
	ping := func(who protocol.PlayerID, x float64) {
		a.hear(netplay.Say{Player: who, Name: "P", Allies: true, Body: 1, Pos: mathx.Vec3{X: x}})
	}
	ping(3, 500)
	if len(a.points) != 0 {
		t.Error("an enemy's ping shows")
	}
	ping(1, 500)
	if len(a.points) != 1 || len(a.ping.tiles) != 1 || len(a.alerts.past) != 0 {
		t.Error("the own ping has a pin and a tile, but the last-alert key doesn't go there:", len(a.points), a.ping.tiles, a.alerts.past)
	}
	ping(2, 500)
	ping(2, 400)
	if n := len(a.ping.tiles); len(a.points) != 3 || n == 0 || a.ping.tiles[n-1].who != 2 || a.ping.tiles[n-1].pos.X != 400 || n > 1 && a.ping.tiles[n-2].who == 2 {
		t.Error("an ally's pings have one tile, for the latest:", len(a.points), a.ping.tiles)
	}
	if al, ok := a.alerts.back(a.curr.Tick); !ok || al.Pos.X != 400 || len(a.alerts.active) != 0 {
		t.Error("the last-alert key goes there, and no banner is at the left:", al, a.alerts.active)
	}
	a.hear(netplay.Say{Player: 2, Allies: true, Body: 9, Pos: mathx.Vec3{X: 1}})
	if len(a.points) != 3 {
		t.Error("a ping on a planet that isn't there")
	}
	for range 20 {
		ping(2, 500)
	}
	if len(a.points) != pointMost {
		t.Error(len(a.points), "pins at once")
	}
	a.curr.Tick += pointFor
	if a.pointFrame(); len(a.points) != 0 {
		t.Error("old pins stay")
	}
	a.curr.Players[0].Alive = false // the reader is out, and sees everybody's
	if ping(3, 500); len(a.points) != 1 {
		t.Error("whoever is out doesn't see an enemy's ping")
	}

	a = pingMatch(1, 1, 2)
	playerKinds = map[protocol.PlayerID]string{1: "", 2: "Hard AI", 3: ""}
	if peopleOnTeam(&a.curr, 1) {
		t.Error("a computer is somebody to ping")
	}
	if playerKinds[2] = ""; !peopleOnTeam(&a.curr, 1) || peopleOnTeam(&a.curr, 3) {
		t.Error("a person is, but not an enemy")
	}
}

// G builds something while a menu that has it is open, and pings otherwise.
func TestPingKeyAndBuildMenu(t *testing.T) {
	defer func() { playerTeams = [MaxSlots + 1]uint8{} }()
	a := pingMatch(1, 1)
	a.keys = DefaultActionMap()
	if a.letterBuilds(rl.KeyG) {
		t.Error("nothing is selected")
	}
	in := &a.input
	in.roles.tabs = []builderTab{{menu: []protocol.DefInfo{{ID: "wall", Hotkey: "g"}}}}
	in.menuOpen = true
	if !a.letterBuilds(rl.KeyG) || a.letterBuilds(rl.KeySlash) {
		t.Error("the build menu has G, and not the slash")
	}
	a.curr.Players[0].Alive = false
	if a.letterBuilds(rl.KeyG) {
		t.Error("whoever is out builds nothing")
	}
}

func TestBeyondTheHorizon(t *testing.T) {
	c := mathx.V3(1000, 0, 0)
	eye := c.Add(mathx.V3(0, 1500, 0))
	for deg, far := range map[float64]bool{0: false, 60: false, 80: true, 180: true} {
		s, k := math.Sincos(deg * math.Pi / 180)
		if beyond(eye, c, c.Add(mathx.V3(500*s, 500*k, 0))) != far {
			t.Error(deg, "degrees away: want hidden", far)
		}
	}
}
