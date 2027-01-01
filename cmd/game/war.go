package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
	"github.com/IhsanKhawaja/PA-Recreation/internal/warmatch"
)

// The matches of the war for one player.

var (
	demoWar   = flag.Int("demo-war", 0, "start in this match of the war, 1 to 7, without its menu and without counting for it")
	demoPick  = flag.Int("demo-war-pick", 0, "with -demo-war: which of the two upgrades was chosen after every match before it, 0 or 1")
	demoFight = flag.Uint64("demo-fight", 0, "start in a battle of the galactic war of this seed, which a computer has played for seven minutes")
)

// warGame is one as the client plays it.
type warGame struct {
	client.Sim
	match *warmatch.Game
}

// Hash is the state of the world, whoever sees how much of it.
func (g warGame) Hash() uint64 { return g.match.Hash() }

// Stands is client.WarSim's.
func (g warGame) Stands(i int) bool { return g.match.Stands(i) }

// War is what the client shows of the mission.
func (g warGame) War() client.WarInfo {
	info := client.WarInfo{Plan: g.match.Plan, Battle: g.match.Battle, Catalog: g.match.CatalogFor(localPlayer)}
	for _, t := range g.match.Targets {
		info.Targets = append(info.Targets, client.WarTarget(t))
	}
	return info
}

// warMatch makes the match of p.
func warMatch(p war.Plan, fog bool) (client.Sim, []protocol.TerrainData) {
	g, d, err := warmatch.New(p)
	if err != nil {
		panic(err) // a plan is checked before it gets here, and a test makes every match
	}
	return warGame{playerView(d, fog), g}, g.Terrains()
}

// warBattle makes the battle b of the galactic war.
func warBattle(b galaxy.Battle, fog bool) (client.Sim, []protocol.TerrainData) {
	g, d, err := warmatch.NewBattle(b)
	if err != nil {
		panic(err) // the same
	}
	return warGame{playerView(d, fog), g}, g.Terrains()
}

// ofWar makes the match of st if it is one of a war. ok is false for any other.
func ofWar(st client.GameSetup, fog bool) (s client.Sim, td []protocol.TerrainData, ok bool) {
	switch {
	case st.War != nil:
		s, td = warMatch(*st.War, fog)
	case st.Battle != nil:
		s, td = warBattle(*st.Battle, fog)
	default:
		return nil, nil, false
	}
	return s, td, true
}

// demoWarMatch is the one of -demo-war.
func demoWarMatch(fog bool) (client.Sim, []protocol.TerrainData) {
	p := war.Plan{Mission: *demoWar - 1, Level: war.Usual}
	for i := range min(p.Mission, len(war.Missions)-1) {
		p.Picks = append(p.Picks, war.Missions[i].Picks[min(max(*demoPick, 0), 1)])
	}
	if err := p.Check(); err != nil {
		fmt.Fprintln(os.Stderr, "-demo-war:", err)
		os.Exit(2)
	}
	return warMatch(p, fog)
}

// demoFightMatch is the one of -demo-fight: the first star that somebody holds, with some
// technology.
func demoFightMatch(fog bool) (client.Sim, []protocol.TerrainData) {
	w := galaxy.Begin(galaxy.Plan{Seed: *demoFight, Level: galaxy.Usual, Loadout: galaxy.Loadouts[0].ID}, nil, time.Unix(0, 0))
	w.Techs = []string{"vehicles-armor", "guns", "drills", galaxy.Ally}
	for i := range w.Stars {
		w.Stars[i].Seen = w.Stars[i].Side == galaxy.Nobody
		b, ok := w.Battle(i)
		if !ok {
			continue
		}
		g, d, err := warmatch.NewBattle(b)
		if err != nil {
			panic(err)
		}
		for s := g.Stand(d, 5, 1); g.Tick() < 7*1200; {
			s.Step()
		}
		return warGame{playerView(d, fog), g}, g.Terrains()
	}
	panic("nobody holds anything")
}
