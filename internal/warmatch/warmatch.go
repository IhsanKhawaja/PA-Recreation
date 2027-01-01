// Package warmatch makes the matches of the war for one player (internal/war):
// the usual simulation with the usual computer players, what a mission puts on
// the map, and the end of those that aren't won with the enemy commander alone.
//
// A Game is as deterministic as a World and follows from its Plan, so a match of
// the war is saved, gone on with and watched again like any other.
package warmatch

import (
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sync/atomic"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

const (
	you   protocol.PlayerID = 1
	enemy protocol.PlayerID = 2

	allyIncome = 0.4 // of the usual
	fullStores = 10000.0
	minute     = 60 * sim.TickRate

	// clockAgain is how long after the first missile the silo's own crew takes over.
	clockAgain = 5 * minute
)

// Target is a building the player has to destroy.
type Target struct {
	ID   protocol.EntityID
	Name string // over it on the map
	Body protocol.BodyID
	Pos  mathx.Vec3 // planet-local, on the ground
}

// Game is a match of the war. It is the simulation, with the mission's part in
// each step.
type Game struct {
	*sim.World
	Plan    war.Plan
	Battle  *galaxy.Battle // it is a battle of the galactic war instead (battle.go), and Plan says nothing
	Targets []Target

	aim      mathx.Vec3    // where the silo's first missile goes
	began    bool          // the commanders are on the ground
	standing atomic.Uint32 // a bit for each target
}

// Config is the world of p's match.
func Config(p war.Plan) sim.Config {
	m, l := p.Match(), war.Levels[p.Level]
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Sun, cfg.Cliffs, cfg.Landing = m.Seed, true, true, m.Landing
	home := m.World.Home
	cfg.Planet, cfg.Moons, cfg.Belt = &home, slices.Clone(m.World.All()), m.World.Belt
	cfg.Bodies = m.World.Bodies()
	cfg.Players, cfg.Teams, cfg.Tech = p.Players(), p.Teams(), tech(p)
	cfg.Income, cfg.Styles, cfg.FirstAttacks = []float64{1}, []uint8{0}, []uint64{0}
	add := func(income float64, style uint8, quiet float64) {
		cfg.Income, cfg.Styles = append(cfg.Income, income), append(cfg.Styles, style)
		cfg.FirstAttacks = append(cfg.FirstAttacks, uint64(math.Round(float64(quiet*minute))))
	}
	for _, e := range m.Enemies {
		add(float64(e.Income*l.Income), e.Style, float64(e.Quiet*l.Quiet))
	}
	if p.Ally() {
		add(allyIncome, war.Balanced, 0)
	}
	return cfg
}

// New makes the match, and the Sim that plays it with the computer players in it.
func New(p war.Plan) (*Game, *ai.Driver, error) {
	if err := p.Check(); err != nil {
		return nil, nil, err
	}
	cfg := Config(p)
	g := &Game{World: sim.New(cfg), Plan: p}
	if err := g.CheckHome(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", p.Match().ID, err)
	}
	g.stage()
	g.Staged()
	g.look()
	home, _ := g.Terrain(1)
	var ais []*ai.Player
	for i := 1; i < cfg.Players; i++ {
		ais = append(ais, g.player(protocol.PlayerID(i+1), home, cfg))
	}
	return g, ai.NewDriver(g, ais...), nil
}

// player is the computer player with that ID.
func (g *Game) player(id protocol.PlayerID, home protocol.TerrainData, cfg sim.Config) *ai.Player {
	p := ai.New(id, home).Playing(cfg.Styles, cfg.FirstAttacks).Without(cfg.Tech[id-1].Locked)
	es := g.Plan.Match().Enemies
	if i := int(id) - 2; i >= len(es) || es[i].Easy || war.Levels[g.Plan.Level].Easy { // the ally takes its time too: a second player as fast as the enemies would win alone

		p.ForIncomes(cfg.Income)
	}
	return p
}

// Terrains is the ground of every body, as the client takes it.
func (g *Game) Terrains() (out []protocol.TerrainData) {
	for _, b := range g.Bodies {
		if td, ok := g.Terrain(b.ID); ok {
			out = append(out, td)
		}
	}
	return out
}

// look notes which targets still stand.
func (g *Game) look() {
	bits := uint32(0)
	for i, t := range g.Targets {
		if g.Unit(t.ID) != nil {
			bits |= 1 << i
		}
	}
	g.standing.Store(bits)
}

// Stands reports whether target i does. It can be asked while a Step runs.
func (g *Game) Stands(i int) bool { return g.standing.Load()>>i&1 == 1 }

// Left is how many of them do.
func (g *Game) Left() int { return bits.OnesCount32(g.standing.Load()) }

// Step is World.Step with the mission's orders added.
func (g *Game) Step(cmds []protocol.Command) {
	if more := g.script(); len(more) > 0 {
		cmds = append(slices.Clone(cmds), more...)
	}
	g.World.Step(cmds)
	g.look()
	if !g.began && !g.Landing() {
		g.began = true
		g.arrive()
	}
}

// script is what the mission itself orders in the tick to come.
func (g *Game) script() []protocol.Command {
	if g.Battle != nil {
		return nil
	}
	m := g.Plan.Match()
	if over, _, _ := g.GameOver(); over || !g.began {
		return nil
	}
	until := uint64(math.Round(float64(m.Minutes * minute)))
	switch m.Goal {
	case war.Hold:
		if g.Tick() >= until {
			return g.giveUp()
		}
	case war.Targets:
		if g.Left() == 0 {
			return g.giveUp()
		}
		if m.Minutes == 0 {
			return nil
		}
		silo := g.Unit(g.Targets[0].ID)
		switch t := g.Tick(); {
		case t == until: // it takes aim: whoever sees that has a moment to walk away
			if c := g.Unit(g.Player(you).Commander); c != nil && c.Body == silo.Body {
				g.aim = c.Pos
			}
		case t == until+war.AimTime*sim.TickRate && g.aim != (mathx.Vec3{}):
			g.Arm(silo, defs.NukeMissile)
			g.Switch(silo, true)
			return []protocol.Command{{Player: silo.Owner, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{silo.ID}, Body: silo.Body, Pos: g.aim}}
		case t == until+minute: // it is empty again, and its crew has to load it by hand
			return []protocol.Command{power(silo, false)}
		case t == until+clockAgain:
			return []protocol.Command{power(silo, true)}
		}
	}
	return nil
}

func power(u *sim.Unit, on bool) protocol.Command {
	n := 0
	if on {
		n = 1
	}
	return protocol.Command{Player: u.Owner, Kind: protocol.CmdPower, Units: []protocol.EntityID{u.ID}, Count: n}
}

// giveUp ends the match for every enemy.
func (g *Game) giveUp() (out []protocol.Command) {
	for i := range g.Plan.Match().Enemies {
		out = append(out, protocol.Command{Player: enemy + protocol.PlayerID(i), Kind: protocol.CmdSurrender})
	}
	return out
}

// arrive is what comes with the player's commander.
func (g *Game) arrive() {
	if g.Battle != nil {
		g.supply()
		return
	}
	if g.Plan.Match().ID == "crowns" {
		g.guns(enemy, 3)
		g.guns(enemy+1, 3)
	}
	p := g.Player(you)
	if g.Plan.Has("stores") {
		fill(p)
	}
	c := g.Unit(p.Commander)
	if c == nil || !g.Plan.Has("vanguard") {
		return
	}
	g.escort(c, defs.BotRaider, defs.BotFabricator)
}

// fill gives p the metal of full stores.
func fill(p *sim.Player) {
	p.Metal.Stored = max(p.Metal.Stored, fullStores)
	p.Metal.Over = max(0, p.Metal.Stored-p.Metal.Capacity)
}

// escort puts eight units and a builder around the player's commander c.
func (g *Game) escort(c *sim.Unit, unit, builder protocol.DefID) {
	f := g.frame(c.Body, c.Pos.Norm(), mathx.Vec3{})
	for i := range 9 {
		def := unit
		if i == 8 {
			def = builder
		}
		s, co := math.Sincos(2 * math.Pi * float64(i) / 9)
		if at, ok := f.walkable(f.at(26*co, 26*s), 60); ok {
			g.SpawnUnit(defs.Get(def), you, c.Body, at)
		}
	}
}

// ---------------------------------------------------------------- places

// frame is a place on a body with two directions on the ground: r to the right
// and f ahead.
type frame struct {
	g       *Game
	body    protocol.BodyID
	pl      *planet.Planet
	o, r, f mathx.Vec3
}

// frame is the one at o that looks toward to.
func (g *Game) frame(body protocol.BodyID, o, to mathx.Vec3) frame {
	f := to.ProjectOnPlane(o).Norm()
	if f == (mathx.Vec3{}) {
		if f = mathx.V3(0, 1, 0).ProjectOnPlane(o).Norm(); f == (mathx.Vec3{}) {
			f = mathx.V3(1, 0, 0)
		}
	}
	return frame{g: g, body: body, pl: g.Body(body).Terrain, o: o, r: f.Cross(o), f: f}
}

// at is the direction of the place x to the right and z ahead, in world units.
func (f frame) at(x, z float64) mathx.Vec3 {
	return f.o.Scale(f.pl.Radius).Add(f.r.Scale(x)).Add(f.f.Scale(z)).Norm()
}

func (f frame) apart(a, b mathx.Vec3) float64 {
	return float64(a.Norm().AngleTo(b.Norm()) * f.pl.Radius)
}

// best is the cell within reach of dir that is closest to it and suits.
func (f frame) best(dir mathx.Vec3, reach float64, suits func(c mathx.Vec3) bool) (mathx.Vec3, bool) {
	var out mathx.Vec3
	least := reach
	for _, c := range f.pl.Cells {
		if d := f.apart(c, dir); d < least && suits(c) {
			out, least = c, d
		}
	}
	return out, least < reach
}

func (f frame) walkable(dir mathx.Vec3, reach float64) (mathx.Vec3, bool) {
	return f.best(dir, reach, func(c mathx.Vec3) bool { return f.pl.Walkable(f.pl.CellAt(c)) })
}

// site is the free place for owner's def closest to dir. It leaves the metal alone.
func (f frame) site(def protocol.DefID, owner protocol.PlayerID, dir mathx.Vec3, reach float64) (mathx.Vec3, bool) {
	d := defs.Get(def)
	return f.best(dir, reach, func(c mathx.Vec3) bool {
		for _, m := range f.pl.MetalSpots {
			if !d.NeedsMetalSpot && f.apart(f.pl.Cells[m], c) < d.Radius+14 {
				return false
			}
		}
		for _, u := range f.g.Units { // room to walk between them
			if u.Body == f.body && f.apart(u.Pos, c) < d.Radius+u.Def.Radius+7 {
				return false
			}
		}
		return f.g.CanPlace(owner, d, f.body, c)
	})
}

// put builds def there, or returns nil.
func (f frame) put(def protocol.DefID, owner protocol.PlayerID, dir mathx.Vec3, reach float64) *sim.Unit {
	at, ok := f.site(def, owner, dir, reach)
	if !ok {
		return nil
	}
	d := defs.Get(def)
	u := f.g.SpawnUnit(d, owner, f.body, at)
	if look := f.f.ProjectOnPlane(at).Norm(); look != (mathx.Vec3{}) {
		u.Forward = look
	}
	return u
}

// extractors puts n of owner's on the metal closest to the frame's place, on the
// same land.
func (f frame) extractors(n int, owner protocol.PlayerID) {
	comp := f.pl.LandComponents()
	home := comp[f.pl.CellAt(f.o)]
	spots := slices.DeleteFunc(slices.Clone(f.pl.MetalSpots), func(s int32) bool { return comp[s] != home })
	slices.SortStableFunc(spots, func(a, b int32) int {
		switch x, y := f.apart(f.pl.Cells[a], f.o), f.apart(f.pl.Cells[b], f.o); {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	})
	for _, s := range spots {
		if n > 0 && f.g.CanPlace(owner, defs.Get(defs.MetalExtractor), f.body, f.pl.Cells[s]) {
			f.g.SpawnUnit(defs.Get(defs.MetalExtractor), owner, f.body, f.pl.Cells[s])
			n--
		}
	}
}

// base gives owner extractors and energy plants behind the frame's place.
func (f frame) base(owner protocol.PlayerID, extractors, plants int) {
	f.extractors(extractors, owner)
	for i := range plants {
		f.put(defs.EnergyPlant, owner, f.at(float64(i)*28-float64(plants-1)*14, -58), 150)
	}
}

// Stand is somebody to try a match on: the computer in the player's place, at the
// usual income, with slow hands. It looks at its base only every so many seconds
// and answers nothing in between, so its factories stand idle for half of that.
type Stand struct {
	d    *ai.Driver
	g    *Game
	p    *ai.Player
	look uint64
	out  uint64
}

// Stand returns one who looks every look seconds (1 is as fast as the enemies) and
// stays at home for out minutes. d is the match as New made it.
func (g *Game) Stand(d *ai.Driver, look uint64, out float64) *Stand {
	cfg := g.Config()
	cfg.FirstAttacks[you-1] = uint64(math.Round(float64(out * minute)))
	home, _ := g.Terrain(g.Unit(g.Player(you).Commander).Body)
	p := ai.New(you, home).Playing(cfg.Styles, cfg.FirstAttacks).Without(cfg.Tech[you-1].Locked)
	for _, td := range g.Terrains() {
		p.AddTerrain(td)
	}
	return &Stand{d: d, g: g, p: p, look: look * sim.TickRate, out: cfg.FirstAttacks[you-1]}
}

// Step plays one tick.
func (s *Stand) Step() {
	var cmds []protocol.Command
	if t := s.g.Tick(); t%s.look == 0 && !s.g.Landing() {
		snap := s.g.SnapshotFor(you)
		cmds = s.p.Think(snap)
		if t >= s.out && t%(30*sim.TickRate) < s.look {
			cmds = append(cmds, s.hunt(snap)...)
		}
	}
	s.d.Step(cmds)
}

// hunt sends what has nothing to do at the next target, once it is an army: the
// computer itself only ever goes for commanders.
func (s *Stand) hunt(snap protocol.Snapshot) []protocol.Command {
	var army []protocol.EntityID
	for i := range snap.Units {
		u := &snap.Units[i]
		d := defs.Get(u.Def)
		if u.Owner == you && d.Kind == protocol.DefUnit && d.Weapon.Damage > 0 && d.Layer == protocol.LayerLand && u.Def != defs.Commander && len(u.OrderQueue) == 0 {
			army = append(army, u.ID)
		}
	}
	for i, t := range s.g.Targets {
		if s.g.Stands(i) && len(army) >= 20 {
			return []protocol.Command{{Kind: protocol.CmdAttackMove, Player: you, Units: army, Body: t.Body, Pos: t.Pos}}
		}
	}
	return nil
}
