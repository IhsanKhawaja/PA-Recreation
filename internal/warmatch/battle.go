package warmatch

import (
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The battles of the galactic war (internal/galaxy): a usual match, where the player
// builds only what there is technology for.

// battleAlly is what an ally makes, times the usual.
const battleAlly = 0.5

var heavyGuns = []protocol.DefID{defs.Artillery, defs.Lob, defs.MissileTower, defs.AdvArtillery}

// opens is what each technology opens. Whatever is in here and not opened can't be
// built; everything else always can: metal, energy, the basic towers, radar and
// teleporters, and a Skylance against what comes from orbit.
var opens = map[string][]protocol.DefID{
	"bots":      {defs.BotFactory},
	"vehicles":  {defs.VehicleFactory},
	"aircraft":  {defs.AirFactory},
	"ships":     {defs.NavalFactory},
	"bots2":     {defs.BotFactory, defs.AdvBotFactory},
	"vehicles2": {defs.VehicleFactory, defs.AdvVehicleFactory},
	"aircraft2": {defs.AirFactory, defs.AdvAirFactory},
	"ships2":    {defs.NavalFactory, defs.AdvNavalFactory},
	"orbit":     {defs.OrbitalLauncher, defs.OrbitalFactory},
	"guns":      append(slices.Clone(heavyGuns), defs.UnitCannon),
	"towers":    {defs.AdvTurret, defs.AdvAATurret, defs.AdvTorpedoTower, defs.Jammer},
	"silos":     {defs.NukeLauncher},
	"titans":    {defs.BotTitanFrame, defs.VehicleTitanFrame, defs.AirTitanFrame, defs.OrbitalTitanFrame, defs.PlanetBreaker, defs.PlanetEngine},
}

// closedTo is what somebody with that technology can't build.
func closedTo(techs []string) (out []protocol.DefID) {
	var open []protocol.DefID
	for _, t := range techs {
		open = append(open, opens[t]...)
	}
	for _, t := range galaxy.Techs { // the map has no order
		for _, id := range opens[t.ID] {
			if !slices.Contains(open, id) && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	return out
}

// makers are the factories whose units each kind of boost is for.
var makers = map[string][]protocol.DefID{
	"bots":     {defs.BotFactory, defs.AdvBotFactory, defs.UnitCannon},
	"vehicles": {defs.VehicleFactory, defs.AdvVehicleFactory},
	"aircraft": {defs.AirFactory, defs.AdvAirFactory},
	"ships":    {defs.NavalFactory, defs.AdvNavalFactory},
}

// madeBy are the units of one kind, the titan left out: it is a building first.
func madeBy(kind string) (out []protocol.DefID) {
	for _, f := range makers[kind] {
		for _, id := range defs.Get(f).Builds {
			if !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	return out
}

func towers(d *defs.Def) bool {
	return d.Kind == protocol.DefStructure && d.Weapon.Range > 0 && d.Layer != protocol.LayerOrbital && d.ID != defs.Mine
}

func builds(d *defs.Def) bool { return d.Kind == protocol.DefUnit && d.BuildRate > 0 }

func titan(d *defs.Def) bool { return d.Becomes != "" || d.Breaks > 0 || d.Engine }

func satellite(d *defs.Def) bool {
	return d.Layer == protocol.LayerOrbital && !titan(d) && d.ID != defs.OrbitalTitan
}

// battleBoosts are what the technologies that make things better do to the unit table.
var battleBoosts = func() map[string]sim.Boost {
	out := map[string]sim.Boost{
		"satellites": {Defs: which(satellite), Health: 1.5, Damage: 1.3},
		"drills":     {Defs: which(func(d *defs.Def) bool { return d.NeedsMetalSpot }), Output: 1.5},
		"plants":     {Defs: []protocol.DefID{defs.EnergyPlant, defs.AdvPlant, defs.SolarArray}, Output: 1.5},
		"hands":      {Defs: which(builds), Build: 1.5},
		"crash":      {Defs: which(factories), Build: 1.4},
		"barrels":    {Defs: which(towers), Range: 1.25},
		"walls":      {Defs: append(which(towers), defs.Wall), Health: 2},
		"hull":       {Defs: []protocol.DefID{defs.Commander}, Health: 2},
		"masonry":    {Defs: which(towers), Cost: 0.5},
		"thrift":     {Defs: append(which(func(d *defs.Def) bool { return d.NeedsMetalSpot }), defs.EnergyPlant, defs.AdvPlant), Cost: 0.5},
		"foundry":    {Defs: heavyGuns, Cost: 0.25},
		"shells":     {Defs: heavyGuns, Damage: 1.3},
		"stride":     {Defs: []protocol.DefID{defs.Commander}, Speed: 2},
		"cannon":     {Defs: []protocol.DefID{defs.Commander}, Damage: 1.6},
		"yards":      {Defs: which(titan), Cost: 0.6},
		"warheads":   {Defs: []protocol.DefID{defs.NukeLauncher, defs.NukeMissile, defs.NukeAcross}, Cost: 0.5},
	}
	for _, kind := range []string{"bots", "vehicles", "aircraft", "ships"} {
		ids := madeBy(kind)
		out[kind+"-armor"] = sim.Boost{Defs: ids, Health: 1.5}
		out[kind+"-arms"] = sim.Boost{Defs: ids, Damage: 1.3}
		out[kind+"-engines"] = sim.Boost{Defs: ids, Speed: 1.3}
		out[kind+"-cheap"] = sim.Boost{Defs: ids, Cost: 0.75}
	}
	return out
}()

// battleTech is what everybody in b can build and has better. An ally has what the
// player has, and bots in any case: a computer needs something that walks.
func battleTech(b galaxy.Battle) []sim.Tech {
	you := sim.Tech{Locked: closedTo(b.Techs)}
	if b.Bare {
		you.Locked = append(you.Locked, which(towers)...)
	}
	for _, id := range b.Techs {
		if boost, ok := battleBoosts[id]; ok {
			you.Boosts = append(you.Boosts, boost)
		}
	}
	ally := sim.Tech{Locked: slices.DeleteFunc(slices.Clone(you.Locked), func(id protocol.DefID) bool { return id == defs.BotFactory }), Boosts: you.Boosts}
	out := []sim.Tech{you}
	for range b.Foes {
		out = append(out, sim.Tech{})
	}
	for range b.Allies() {
		out = append(out, ally)
	}
	return out
}

// BattleConfig is the world of b.
func BattleConfig(b galaxy.Battle) sim.Config {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Sun, cfg.Cliffs, cfg.Landing = b.Seed, true, true, true
	home := b.World.Home
	cfg.Planet, cfg.Moons, cfg.Bodies, cfg.Belt = &home, slices.Clone(b.World.All()), b.World.Bodies(), b.World.Belt
	cfg.Players, cfg.Teams, cfg.Tech = b.Players(), b.Teams(), battleTech(b)
	cfg.Income, cfg.Styles, cfg.FirstAttacks, cfg.Levels = []float64{1}, []uint8{0}, []uint64{0}, []uint8{0}
	add := func(income float64, style uint8, quiet float64) {
		cfg.Income, cfg.Styles, cfg.Levels = append(cfg.Income, income), append(cfg.Styles, style), append(cfg.Levels, b.AI)
		cfg.FirstAttacks = append(cfg.FirstAttacks, uint64(math.Round(float64(quiet*minute))))
	}
	for _, f := range b.Foes {
		add(f.Income, f.Style, f.Quiet)
	}
	for range b.Allies() {
		add(battleAlly, 0, 0)
	}
	return cfg
}

// battleTries is how many seeds are tried for starts that everybody can play from, before
// another world takes the place of this one.
const battleTries = 8

// NewBattle makes b, and the Sim that plays it with the computer players in it.
func NewBattle(b galaxy.Battle) (*Game, *ai.Driver, error) {
	if err := b.Check(); err != nil {
		return nil, nil, err
	}
	cfg := BattleConfig(b)
	var g *Game
	for try := 1; ; try++ {
		g = &Game{World: sim.New(cfg), Battle: &b}
		err := g.CheckHome()
		if err == nil {
			break
		}
		switch {
		case try == 10*battleTries:
			return nil, nil, fmt.Errorf("%s: %w", b.Name, err)
		case try%battleTries == 0:
			other := planetspec.Generate(cfg.Seed, 1, 0, cfg.Players)
			cfg.Planet, cfg.Moons, cfg.Bodies, cfg.Belt = &other.Home, nil, 1, planetspec.Belt{}
		}
		cfg.Seed++ // the same world, other starts
	}
	home, _ := g.Terrain(1)
	var ais []*ai.Player
	for i := 1; i < cfg.Players; i++ {
		id := protocol.PlayerID(i + 1)
		ais = append(ais, ai.New(id, home).At(cfg.Levels).Playing(cfg.Styles, cfg.FirstAttacks).Without(cfg.LockedFor(id)))
	}
	return g, ai.NewDriver(g, ais...), nil
}

// supply is what comes with the player's commander.
func (g *Game) supply() {
	b, p := g.Battle, g.Player(you)
	if b.Has("stores") {
		fill(p)
	}
	if c := g.Unit(p.Commander); c != nil && b.Has("vanguard") {
		unit, builder := defs.VehicleTank, defs.VehicleFabricator
		if b.Has("bots") || b.Has("bots2") {
			unit, builder = defs.BotRaider, defs.BotFabricator
		}
		g.escort(c, unit, builder)
	}
}
