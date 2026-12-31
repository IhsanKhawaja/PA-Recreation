package main

import (
	"errors"
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

var (
	newPlanets = flag.Int("planets", 0, "play in a new solar system with this many planets and moons, 1 to 10, made from the seed (in a sweep every seed has its own)")
	newSize    = flag.Int("planets-size", 1, "with -planets: how large the first planet is, 0 to 2")
)

// newSystem gives cfg the solar system that -planets asks for, if it does.
func newSystem(cfg *sim.Config) error {
	switch {
	case *newPlanets == 0:
		return nil
	case *newPlanets < 0 || *newPlanets > planetspec.MaxBodies:
		return errors.New("want 1 to 10")
	case *newSize < 0 || *newSize > 2:
		return errors.New("-planets-size: want 0 to 2")
	case flag.Lookup("planet").Value.String() != "":
		return errors.New("-planet has its own")
	}
	s := planetspec.Generate(cfg.Seed, *newPlanets, *newSize, cfg.Players)
	cfg.Planet, cfg.Moons = &s.Home, s.All()
	return nil
}
