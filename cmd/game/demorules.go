package main

import (
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoRules shows the rules of a match (sim/rules.go) at work.
var demoRules = flag.String("demo-rules", "", `three teams of two play by these rules and one side has nearly lost a commander: "bounty" (player 3 destroys player 6's, then player 1 player 5's), "sudden" (player 1 destroys player 5's), "both" (the same), "out" (sudden death, an ally of player 1's is destroyed), or four teams with "pings" (allies ping, player 5 is destroyed, and with -record a hand clicks the tiles and the players' boxes, 840 frames); with -screenshot and about 120 -frames, use -ai=false`)

// sandboxFlag is for speed tests and pictures as well as for trying things out.
var sandboxFlag = flag.Bool("sandbox", false, "without the menu: a sandbox match, in which any unit can be placed")

// demoRulesConfig sets the match up for it.
func demoRulesConfig(cfg *sim.Config) {
	cfg.Sandbox = *sandboxFlag
	if *demoRules == "" {
		return
	}
	if *demoRules == "pings" {
		cfg.Players, cfg.Teams = 8, []uint8{1, 1, 1, 2, 2, 3, 3, 4}
		return
	}
	cfg.Players, cfg.Teams = 6, []uint8{1, 1, 2, 2, 3, 3}
	if *demoRules != "sudden" && *demoRules != "out" {
		cfg.Bounty = 0.25
	}
	cfg.SuddenDeath = *demoRules != "bounty"
}

// ruleKill is a commander that is destroyed at a tick.
type ruleKill struct {
	at         int
	victim, by protocol.PlayerID
}

// rulesGame is a match in which the commanders of kills are destroyed when it is time.
type rulesGame struct {
	client.Sim
	w     *sim.World
	tick  int
	kills []ruleKill
}

// stageRules is view with what -demo-rules asks for.
func stageRules(w *sim.World, view client.Sim) client.Sim {
	kills := map[string][]ruleKill{
		"bounty": {{5, 6, 3}, {30, 5, 1}},
		"sudden": {{10, 5, 1}},
		"both":   {{10, 5, 1}},
		"out":    {{10, 2, 3}},
		"pings":  {{120, 5, 8}},
	}[*demoRules]
	if kills == nil {
		return view
	}
	return &rulesGame{Sim: view, w: w, kills: kills}
}

func (g *rulesGame) Step(cmds []protocol.Command) {
	g.tick++
	for _, k := range g.kills {
		if c := g.w.Unit(g.w.Player(k.victim).Commander); c != nil && g.tick == k.at {
			c.Health = 1 // and tanks around it, for the last shot
			up := c.Pos.Norm()
			east := mathx.V3(0, 1, 0).Cross(up).Norm()
			for i := range 4 {
				g.w.SpawnUnit(defs.Get(defs.VehicleTank), k.by, 1, up.Add(east.Scale((float64(i)*12-18)/c.Pos.Len())).Add(up.Cross(east).Scale(45/c.Pos.Len())))
			}
		}
	}
	g.Sim.Step(cmds)
}
