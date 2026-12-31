package main

import (
	"flag"
	"fmt"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

var (
	newPlanets = flag.Int("planets", 0, "without the menu: play in a new solar system with this many planets and moons, 1 to 10, made from the seed")
	newSize    = flag.Int("planets-size", 1, "with -planets: how large the first planet is, 0 to 2")
)

// makeFlagPlanets makes the system that -planets asks for the one the flags' match is in.
func makeFlagPlanets(seed uint64) error {
	switch {
	case *newPlanets == 0:
		return nil
	case *newPlanets < 0 || *newPlanets > planetspec.MaxBodies || *newSize < 0 || *newSize > 2:
		return fmt.Errorf("-planets %d -planets-size %d: want 1 to %d planets and a size of 0 to 2", *newPlanets, *newSize, planetspec.MaxBodies)
	case *planetFile != "":
		return fmt.Errorf("-planet and -planets: only one of them")
	}
	s := planetspec.Generate(seed, *newPlanets, *newSize, max(*demoPlayers, 2))
	flagPlanet = &s
	return nil
}
