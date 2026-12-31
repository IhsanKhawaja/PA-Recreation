package planetspec

// MaxBodies is the most planets and moons a system can have.
const MaxBodies = 1 + MaxMoons

// Generate is a new solar system for a match (from the setup screen): planets
// bodies in all, 1 to MaxBodies, around one sun. size is how large the planet
// everybody starts on is (0 small, 1 medium, 2 large); more players get more ground
// and metal. The same numbers give the same system on every computer.
func Generate(seed uint64, planets, size, players int) System {
	s := Default()
	s.Seed = seed
	return s.System() // TODO
}
