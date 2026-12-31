package main

import (
	"flag"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// landingFlag opens a game started without the menu with the landing phase
// (G12), as games from the setup screen do.
var landingFlag = flag.Bool("landing", false, "without the menu: choose where to land first (G12), as after Play")

// For pictures of the landing.
var (
	demoLandAt = flag.Float64("demo-land-at", 0, "with -landing: player 1 takes the marked spot by itself after this many seconds, and the allies one after the other before")
	demoTeams  = flag.String("teams", "", `without the menu, with -demo-players: the players' teams, a digit each, like 1122`)
)

// demoTeamsConfig is Config.Teams from -teams.
func demoTeamsConfig(cfg *sim.Config) {
	if len(*demoTeams) != cfg.Players {
		return
	}
	cfg.Teams = nil
	for _, c := range *demoTeams {
		cfg.Teams = append(cfg.Teams, uint8(c-'0'))
	}
}

// landLater makes a hand for client.DemoLand out of -demo-land-at: who chooses when, in ticks.
func landLater(world *sim.World) {
	if *demoLandAt <= 0 || !*landingFlag {
		return
	}
	var ids []protocol.PlayerID
	for _, p := range world.Players {
		if p.ID != 1 && p.Team != 0 && p.Team == world.Players[0].Team {
			ids = append(ids, p.ID)
		}
	}
	last := uint64(*demoLandAt * sim.TickRate)
	client.DemoLand = func(s protocol.Snapshot) (out []protocol.Command) {
		for _, z := range s.Landing.Zones {
			at := last
			if i := slices.Index(ids, z.Player); i >= 0 {
				at = last * uint64(i+1) / uint64(len(ids)+1)
			} else if z.Player != 1 {
				continue
			}
			if z.Body == 1 && !z.Chosen && s.Tick >= at {
				out = append(out, protocol.Command{Player: z.Player, Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot})
			}
		}
		return out
	}
}
