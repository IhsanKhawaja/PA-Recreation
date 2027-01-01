package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

var (
	newPlanets = flag.Int("planets", 0, "play in a new solar system with this many planets and moons, 1 to 16, made from the seed (in a sweep every seed has its own)")
	startsFlag = flag.String("starts", "", `the planets the players start on, in ID order, like "1,3"; "apart" gives each team, or each player without one, the next planet that players can start on; "any" draws them from the seed. All planets with ground are marked as places to start then`)
	newSize    = flag.Int("planets-size", 1, "with -planets: how large the first planet is, 0 to 2")
)

// newSystem gives cfg the solar system that -planets asks for, if it does, and the starts of
// -starts.
func newSystem(cfg *sim.Config) error {
	if err := makeSystem(cfg); err != nil {
		return err
	}
	if *apartFlag {
		if *startsFlag = "1,2"; len(cfg.Moons) == 0 {
			s := planetspec.Generate(cfg.Seed, 2, *newSize, cfg.Players)
			cfg.Planet, cfg.Moons = &s.Home, s.All()
		}
	}
	return startOn(cfg)
}

// startOn does what -starts says.
func startOn(cfg *sim.Config) error {
	if *startsFlag == "" || len(cfg.Moons) == 0 {
		return nil
	}
	cfg.Moons = slices.Clone(cfg.Moons)
	open := []protocol.BodyID{1}
	for i := range cfg.Moons {
		if m := &cfg.Moons[i]; !m.Kind.Gas() {
			m.Start = true
			open = append(open, protocol.BodyID(i+2))
		}
	}
	cfg.StartOn = make([]protocol.BodyID, cfg.Players)
	switch *startsFlag {
	case "apart":
		var teams []uint8
		for i := range cfg.StartOn {
			n := i
			if cfg.Teams != nil && cfg.Teams[i] != 0 {
				if n = slices.Index(teams, cfg.Teams[i]); n < 0 {
					n = len(teams)
					teams = append(teams, cfg.Teams[i])
				}
			}
			cfg.StartOn[i] = open[n%len(open)]
		}
	case "any":
		rng := rand.New(rand.NewPCG(cfg.Seed, 1))
		for i := range cfg.StartOn {
			cfg.StartOn[i] = open[rng.IntN(len(open))]
		}
	default:
		for i, f := range strings.Split(*startsFlag, ",") {
			n, err := strconv.Atoi(f)
			if err != nil || n < 1 || n > planetspec.MaxBodies || i >= cfg.Players {
				return fmt.Errorf("-starts: %q", *startsFlag)
			}
			cfg.StartOn[i] = protocol.BodyID(n)
		}
	}
	return nil
}

func makeSystem(cfg *sim.Config) error {
	switch {
	case *newPlanets == 0:
		return nil
	case *newPlanets < 0 || *newPlanets > planetspec.MaxBodies:
		return fmt.Errorf("want 1 to %d", planetspec.MaxBodies)
	case *newSize < 0 || *newSize > 2:
		return errors.New("-planets-size: want 0 to 2")
	case flag.Lookup("planet").Value.String() != "":
		return errors.New("-planet has its own")
	}
	s := planetspec.Generate(cfg.Seed, *newPlanets, *newSize, cfg.Players)
	cfg.Planet, cfg.Moons = &s.Home, s.All()
	return nil
}
