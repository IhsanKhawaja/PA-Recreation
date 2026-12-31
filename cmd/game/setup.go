package main

import (
	"flag"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Building a game: from the command line flags (newGame) or from the setup
// screen (setupConfig + newMatch).

var bodies = flag.Int("bodies", 0, "planets and moons, 1 to 4: the home planet, its moon, then two farther worlds (MP-1); 0 = as -moon says")

var planetFile = flag.String("planet", "", "play in the designed solar system saved in this file (PD-1, PD-3), or the premade one of this name, instead of the usual one")

// setupFreqs maps the setup screen's world size (small, medium, large) to sim.Config.Freq (G11).
var setupFreqs = [3]int{45, 64, 80}

// gameConfig is the world the flags ask for, without the setup screen.
func gameConfig(seed uint64, moon, sun bool) sim.Config {
	cfg := sim.DefaultConfig()
	if *demoFreq > 0 { // democliffs.go
		cfg.Freq = *demoFreq
	}
	if *demoPlayers > 0 { // demoplayers.go
		cfg.Players = *demoPlayers
	}
	cfg.Styles = demoStyles() // demostyles.go
	cfg.Seed = seed
	cfg.Moon = moon
	cfg.Bodies = *bodies
	cfg.Sun = sun
	cfg.Cliffs = !*flatTerrain // T2 (democliffs.go)
	cfg.Landing = *landingFlag // demolanding.go (G12)
	hordeConfig(&cfg)          // demohorde.go
	tightConfig(&cfg)          // demotight.go
	demoRulesConfig(&cfg)      // demorules.go
	useSystem(&cfg, flagPlanet)
	demoStartOn(&cfg)     // demostarts.go
	demoTeamsConfig(&cfg) // demolanding.go
	return cfg
}

// useSystem makes cfg's planets s, or the usual ones for nil.
func useSystem(cfg *sim.Config, s *planetspec.System) {
	cfg.Planet, cfg.Moons = nil, nil
	if s != nil {
		cfg.Planet, cfg.Moons = &s.Home, s.All()
	}
}

// flagPlanet is the system -planet names.
var flagPlanet *planetspec.System

// loadFlagPlanet reads -planet, and says why when a match on it wouldn't work.
func loadFlagPlanet(seed uint64) error {
	if *planetFile == "" {
		return nil
	}
	s, err := planetspec.Find(*planetFile)
	if err != nil {
		return err
	}
	flagPlanet = &s
	_, err = sim.Preview(gameConfig(seed, false, false))
	return err
}

// setupConfig is the world the setup screen asks for (MN-2). The default
// setup plays the same game as before there were slots (TestSetupDefaultHash).
func setupConfig(st client.GameSetup, sun bool) sim.Config {
	cfg := gameConfig(st.Seed, st.Planets >= 2, sun)
	cfg.Freq = setupFreqs[st.Size]
	cfg.Bodies = st.Planets      // MP-1
	useSystem(&cfg, st.System()) // PD-2; not -planet's, which is for the match the flags start
	cfg.Players, cfg.StartOn = st.Players(), nil
	cfg.Teams, _ = st.PlayerTeams()
	cfg.Income, cfg.Levels = st.Incomes(), st.PlayerLevels()
	cfg.Styles, cfg.FirstAttacks = st.PlayerStyles(), st.FirstAttacks()
	cfg.StartMetal = client.StartMetals()[st.Metal].Amount
	cfg.Bounty, cfg.SuddenDeath, cfg.Sandbox = st.RuleValues()
	cfg.Without(cfg.Players, defs.Barred(st.Limit))
	cfg.Land = st.Land
	if cfg.Landing = !st.Spectate(); !cfg.Landing { // G12: with nobody to choose, the game starts at once
		cfg.StartOn = computerStarts(cfg, st.System())
	}
	return cfg
}

// computerStarts is where the players of cfg start on s when all of them are computers: each
// team on one of the planets there are to start on, but an easy one, which stays on its planet
// for the whole match, on the first with everybody else who does.
func computerStarts(cfg sim.Config, s *planetspec.System) []protocol.BodyID {
	if s == nil || s.Starts() < 2 {
		return nil
	}
	var on []protocol.BodyID
	for n := 1; n <= s.Bodies(); n++ {
		if s.CanStart(n) {
			on = append(on, protocol.BodyID(n))
		}
	}
	out := make([]protocol.BodyID, cfg.Players)
	for i := range out {
		out[i] = 1
		if i < len(cfg.Levels) && ai.Level(cfg.Levels[i]) == ai.Easy {
			continue
		}
		team := uint8(0)
		if i < len(cfg.Teams) {
			team = cfg.Teams[i]
		}
		out[i] = ai.ChooseStart(on, protocol.PlayerID(i+1), team, cfg.Seed)
	}
	return out
}

// newMatch builds cfg's world and the Sim the client talks to. With useAI the
// client talks to the world through the AI driver, which adds the commands of
// every player but the first to each step (same interface as the world).
// terrain is every body's static terrain.
func newMatch(cfg sim.Config, useAI bool) (*sim.World, client.Sim, []protocol.TerrainData) {
	world := sim.New(cfg)

	var terrain []protocol.TerrainData
	for _, b := range world.Bodies {
		if td, ok := world.Terrain(b.ID); ok {
			terrain = append(terrain, td)
		}
	}

	var game client.Sim = world
	if home, ok := homeTerrain(terrain); useAI && ok && len(world.Players) >= 2 {
		var ais []*ai.Player
		for _, p := range world.Players[1:] {
			ais = append(ais, ai.New(p.ID, home).At(cfg.Levels).Playing(cfg.Styles, cfg.FirstAttacks).Landing(cfg.Land).Without(cfg.LockedFor(p.ID)))
		}
		game = ai.NewDriver(world, ais...)
	} else if zones := world.Snapshot().Landing.Zones; len(zones) > 1 { // G12: nobody chooses for the others
		var cmds []protocol.Command
		done := []protocol.PlayerID{localPlayer}
		for _, z := range zones {
			if slices.Contains(done, z.Player) || *demoLandAt > 0 && world.Players[z.Player-1].Team == world.Players[0].Team {
				continue // the first zone of each is on the first planet; demolanding.go has the allies choose later
			}
			done = append(done, z.Player)
			cmds = append(cmds, protocol.Command{Player: z.Player, Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot})
		}
		world.Step(cmds)
	}
	return world, game, terrain
}

// newGame is newMatch for the flags' world.
func newGame(seed uint64, useAI, moon, sun bool) (*sim.World, client.Sim, []protocol.TerrainData) {
	return newMatch(gameConfig(seed, moon, sun), useAI)
}
