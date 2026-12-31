// Package tight stages the places where units used to get in each other's way or
// stuck: crowded bases, factory exits, gaps in walls and between cliffs. Every
// stage gives its units orders and keeps count of how each trip went.
// cmd/simbench (-tight) prints the counts and cmd/game (-tight) draws a stage.
// Test only: nothing in the game uses it.
package tight

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// Trip is one unit's way to where it was sent.
type Trip struct {
	Def    protocol.DefID
	Direct float64 // seconds the straight way takes it at full speed
	Took   float64 // seconds until it stopped
	Left   float64 // how far from its goal it stopped, world units
	OK     bool    // it got there
	Still  float64 // seconds it stood still or got nowhere on the way
	Shake  float64 // seconds it moved back and forth
	Inside float64 // seconds it was more than half its size deep in a building

	id    protocol.EntityID
	goal  mathx.Vec3
	near  float64 // so close is there
	begin uint64
	limit uint64
	past  [sim.TickRate]mathx.Vec3 // its last second
	step  mathx.Vec3
	done  bool
}

// Stage is a World with something tight in it.
type Stage struct {
	*sim.World
	Name   string
	Center mathx.Vec3 // unit direction of the middle
	Along  mathx.Vec3 // unit tangent there: the way most units go
	Reach  float64    // how far from Center it all happens, world units
	Trips  []*Trip
	Budged float64 // how far units with nothing to do were moved, in all

	who    protocol.PlayerID // whose units walk: in the film an ally's, to tell them from the buildings
	rng    *rand.Rand
	open   []*Trip
	solo   []func() *Trip // one after the other
	orders map[uint64][]protocol.Command
	fresh  bool // follow what factories make
	seen   protocol.EntityID
	idle   map[protocol.EntityID]mathx.Vec3
	until  uint64
}

// Names are the stages, in order.
var Names = []string{"solo", "into", "group", "army", "exits", "builders", "gate", "meet", "titans", "parked", "strait", "rows", "match"}

// New builds stage name. Every seed has its own layout.
func New(name string, seed uint64) (*Stage, error) {
	cfg := sim.DefaultConfig()
	cfg.Seed = seed
	return Over(name, sim.New(cfg), seed)
}

// Over is New on w, a fresh world, whose home planet it flattens into one plain
// (its hills stay).
func Over(name string, w *sim.World, seed uint64) (*Stage, error) {
	b := w.Bodies[0]
	t := b.Terrain
	if name == "match" {
		return match(w, seed)
	}
	for i := range t.Water {
		t.Water[i] = false
	}
	for i := range t.Cliff {
		t.Cliff[i] = false
	}
	for len(w.Units) > 0 {
		w.Remove(w.Units[0].ID)
	}
	s := &Stage{World: w, Name: name, Center: mathx.V3(0.2, 0.3, 1).Norm(), who: 1, rng: rand.New(rand.NewPCG(seed, 77)),
		orders: map[uint64][]protocol.Command{}, idle: map[protocol.EntityID]mathx.Vec3{}, until: 180 * sim.TickRate}
	s.Along = mathx.V3(1, 0, 0).ProjectOnPlane(s.Center).Norm()
	b.Nav = nav.FromPlanet(t)
	for i := range w.Players { // out of the way, but a match without commanders is over
		p := &w.Players[i]
		p.Commander = w.SpawnUnit(defs.Get(defs.Commander), p.ID, 1, s.At(1100, float64(i)*600-300)).ID
	}
	switch name {
	case "film": // many at once, each on its own errand, for a clip; w's players have to be allies
		s.base()
		s.who = 2
		for i := range 26 {
			k := walkers[i%5]
			from, to := s.ring(), s.room(k)
			if i%2 == 0 {
				from, to = s.room(k), s.ring()
			}
			s.send(k, from, to)
		}
		s.crowd([]protocol.DefID{defs.BotRaider}, 9, -s.Reach-20, 0, s.Reach+30, 0, 1)
		s.crowd([]protocol.DefID{defs.VehicleTank}, 6, 20, -s.Reach-20, -20, s.Reach+30, 1)
	case "solo":
		s.base()
		for range 6 {
			for _, k := range walkers {
				s.solo = append(s.solo, func() *Trip { a := s.rng.Float64() * 2 * math.Pi; return s.walk(k, a, a+math.Pi+s.rng.Float64()-0.5) })
			}
		}
	case "into":
		s.base()
		for range 6 {
			for _, k := range walkers[:5] {
				s.solo = append(s.solo, func() *Trip {
					from, to := s.At(s.Reach*math.Cos(1), s.Reach*math.Sin(1)), s.room(k)
					if s.rng.IntN(2) == 0 {
						from, to = s.room(k), s.ring()
					}
					return s.send(k, from, to)
				})
			}
		}
	case "group", "army":
		s.base()
		n, kinds := 40, mixed
		if name == "army" {
			n, kinds = 300, []protocol.DefID{defs.BotRaider, defs.BotRaider, defs.BotRaider, defs.BotHeavy}
		}
		s.crowd(kinds, n, -s.Reach-40, 0, s.Reach+60, 0, 1)
	case "exits":
		s.exits()
	case "builders":
		s.builders()
	case "gate":
		s.gate()
	case "meet":
		s.Reach = 160
		for x := -70.0; x <= 70; x += 9 { // two rows of walls with a street between them
			for _, side := range []float64{-1, 1} {
				s.put(defs.Wall, x, side*17)
			}
		}
		for _, side := range []float64{-1, 1} {
			for y := 26.0; y <= 160; y += 8.5 {
				s.put(defs.Wall, -70, side*y)
				s.put(defs.Wall, 70, side*y)
			}
		}
		s.crowd(mixed, 30, -140, 0, 150, 0, 1)
		s.crowd(mixed, 30, 140, 0, -150, 0, 1)
	case "titans":
		s.base()
		s.crowd([]protocol.DefID{defs.BotTitan, defs.VehicleTitan}, 2, -s.Reach-60, 0, s.Reach+80, 0, 1)
		s.crowd([]protocol.DefID{defs.BotRaider}, 60, -s.Reach-130, 0, s.Reach+80, 0, 1)
	case "parked":
		s.base()
		for range 40 {
			s.stand(mixed[s.rng.IntN(len(mixed))], s.room(defs.VehicleTank))
		}
		for range 5 {
			for _, k := range walkers[:5] {
				s.solo = append(s.solo, func() *Trip { a := s.rng.Float64() * 2 * math.Pi; return s.walk(k, a, a+math.Pi) })
			}
		}
	case "strait":
		s.Reach = 170
		for i := range t.Cells { // a neck of land in the sea
			x, y := s.offset(t.Cells[i])
			if math.Abs(x) < 60 && math.Abs(y) > 17 && math.Abs(y) < 400 {
				t.Water[i] = true
			}
		}
		b.Nav = nav.FromPlanet(t)
		s.crowd(mixed, 40, -120, 0, 150, 0, 1)
		s.crowd([]protocol.DefID{defs.BotTitan}, 1, -100, 0, 150, 0, 1)
		s.crowd(mixed, 20, 130, 0, -150, 0, 1)
	case "rows":
		s.rows()
	default:
		return nil, fmt.Errorf("unknown stage %q: want one of %v", name, Names)
	}
	w.Staged()
	return s, nil
}

var (
	walkers = []protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.VehicleFabricator, defs.VehicleAssault, defs.Commander, defs.BotTitan}
	mixed   = []protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.BotHeavy, defs.BotRaider, defs.VehicleAssault}
)

// At is the direction x world units along and y to the left of the middle.
func (s *Stage) At(x, y float64) mathx.Vec3 {
	d := math.Hypot(x, y) / s.Bodies[0].Radius
	if d == 0 {
		return s.Center
	}
	h := s.Along.Scale(x).Add(s.Center.Cross(s.Along).Scale(y)).Norm()
	return s.Center.Scale(math.Cos(d)).Add(h.Scale(math.Sin(d))).Norm()
}

// offset is At the other way round.
func (s *Stage) offset(dir mathx.Vec3) (x, y float64) {
	h := dir.ProjectOnPlane(s.Center).Norm().Scale(s.Center.AngleTo(dir) * s.Bodies[0].Radius)
	return h.Dot(s.Along), h.Dot(s.Center.Cross(s.Along))
}

func (s *Stage) put(id protocol.DefID, x, y float64) *sim.Unit {
	u := s.SpawnUnit(defs.Get(id), 1, 1, s.At(x, y))
	u.Built = 1
	return u
}

// base puts a base like the computer players' in the middle: every building on the nearest
// cell that leaves 6 world units to the others.
func (s *Stage) base() {
	list := []protocol.DefID{defs.BotFactory, defs.VehicleFactory, defs.AirFactory}
	add := func(id protocol.DefID, n int) {
		for range n {
			list = append(list, id)
		}
	}
	add(defs.EnergyPlant, 14)
	add(defs.DefenseTurret, 8)
	add(defs.EnergyStorage, 4)
	add(defs.MetalStorage, 3)
	add(defs.AATurret, 5)
	add(defs.AdvBotFactory, 1)
	add(defs.AdvVehicleFactory, 1)
	add(defs.AdvPlant, 5)
	add(defs.MetalExtractor, 6)
	add(defs.Artillery, 3)
	add(defs.BotFactory, 1)
	s.rng.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	t := s.Bodies[0].Terrain
	cells := slices.Clone(t.Cells)
	slices.SortStableFunc(cells, func(a, b mathx.Vec3) int {
		if a.Dot(s.Center) > b.Dot(s.Center) {
			return -1
		}
		return 1
	})
	for _, id := range list {
		r := defs.Get(id).Radius
		for _, c := range cells {
			if s.gap(c, r) >= 6 {
				s.SpawnUnit(defs.Get(id), 1, 1, c).Built = 1
				s.Reach = max(s.Reach, s.Center.AngleTo(c)*500+r+25)
				break
			}
		}
	}
}

// gap is the room between a circle of radius r at dir and the closest building.
func (s *Stage) gap(dir mathx.Vec3, r float64) float64 {
	least := math.Inf(1)
	for _, u := range s.Units {
		if u.Def.Speed <= 0 {
			least = min(least, u.Pos.Norm().AngleTo(dir)*s.Bodies[0].Radius-u.Def.Radius-r)
		}
	}
	return least
}

// room is a random place inside the base with some room around it for a unit of id.
func (s *Stage) room(id protocol.DefID) mathx.Vec3 {
	r := defs.Get(id).Radius
	for need := r; ; need *= 0.99 {
		a, d := s.rng.Float64()*2*math.Pi, s.rng.Float64()*(s.Reach-25)
		if p := s.At(d*math.Cos(a), d*math.Sin(a)); s.gap(p, 0) >= need {
			return p
		}
	}
}

func (s *Stage) ring() mathx.Vec3 {
	a := s.rng.Float64() * 2 * math.Pi
	return s.At((s.Reach+20)*math.Cos(a), (s.Reach+20)*math.Sin(a))
}

func (s *Stage) stand(id protocol.DefID, dir mathx.Vec3) {
	u := s.SpawnUnit(defs.Get(id), 1, 1, dir)
	s.idle[u.ID] = u.Pos
}

// walk sends one unit from one side of the base to the other.
func (s *Stage) walk(id protocol.DefID, a, b float64) *Trip {
	d := s.Reach + defs.Get(id).Radius
	return s.send(id, s.At(d*math.Cos(a), d*math.Sin(a)), s.At(d*math.Cos(b), d*math.Sin(b)))
}

func (s *Stage) send(id protocol.DefID, from, to mathx.Vec3) *Trip {
	u := s.SpawnUnit(defs.Get(id), s.who, 1, from)
	u.Forward = to.ProjectOnPlane(from).Norm()
	s.order(1, protocol.Command{Player: s.who, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: to.Scale(500)})
	return s.follow(u, to, 1.35*u.Def.Radius+2)
}

func (s *Stage) order(in uint64, c protocol.Command) {
	s.orders[s.Tick()+in] = append(s.orders[s.Tick()+in], c)
}

// follow starts to watch u on its way to goal.
func (s *Stage) follow(u *sim.Unit, goal mathx.Vec3, near float64) *Trip {
	from := u.Pos.Norm()
	t := &Trip{Def: u.Def.ID, Direct: from.AngleTo(goal) * 500 / u.Def.Speed, id: u.ID, goal: goal, near: near, begin: s.Tick()}
	t.limit = uint64((30 + 5*t.Direct) * sim.TickRate)
	for i := range t.past {
		t.past[i] = u.Pos
	}
	s.Trips, s.open = append(s.Trips, t), append(s.open, t)
	return t
}

// crowd puts n units around (x, y) and sends them all to (tx, ty) with one order.
func (s *Stage) crowd(kinds []protocol.DefID, n int, x, y, tx, ty float64, in uint64) {
	area, units := 0.0, []*sim.Unit{}
	for i := range n {
		area += math.Pow(2*defs.Get(kinds[i%len(kinds)]).Radius+1.5, 2)
	}
	wide := math.Sqrt(area)
	c := protocol.Command{Player: s.who, Kind: protocol.CmdMove, Body: 1, Pos: s.At(tx, ty).Scale(500)}
	px, py, row := 0.0, -wide/2, 0.0
	for i := range n {
		d := defs.Get(kinds[i%len(kinds)])
		if py > wide/2 {
			px, py, row = px+row, -wide/2, 0
		}
		row = max(row, 2*d.Radius+1.5)
		back := px + d.Radius
		if tx > x {
			back = -back
		}
		u := s.SpawnUnit(d, s.who, 1, s.At(x+back, y+py+d.Radius))
		u.Forward = s.Along.Scale(math.Copysign(1, tx-x)).ProjectOnPlane(u.Pos.Norm()).Norm()
		py += 2*d.Radius + 1.5
		units, c.Units = append(units, u), append(c.Units, u.ID)
	}
	s.order(in, c)
	for _, u := range units {
		s.follow(u, s.At(tx, ty), wide*0.9+2*u.Def.Radius+8)
	}
}

// match is the base that computer player 1 has built after ten minutes of a match,
// on the planet as it is. Everybody walks in, out and across.
func match(w *sim.World, seed uint64) (*Stage, error) {
	var ais []*ai.Player
	for i := range w.Players {
		td, _ := w.Terrain(1)
		ais = append(ais, ai.New(w.Players[i].ID, td))
	}
	game := ai.NewDriver(w, ais...)
	for range 10 * 60 * sim.TickRate {
		game.Step(nil)
	}
	home := w.StartPositions()[0].Norm()
	for _, u := range slices.Clone(w.Units) {
		if u.Def.Speed > 0 || u.Owner != 1 || u.Pos.Norm().AngleTo(home)*500 > 160 {
			w.Remove(u.ID)
		}
	}
	s := &Stage{World: w, Name: "match", Center: home, who: 1, rng: rand.New(rand.NewPCG(seed, 77)), Reach: 150,
		orders: map[uint64][]protocol.Command{}, idle: map[protocol.EntityID]mathx.Vec3{}, until: 180 * sim.TickRate}
	s.Along = home.AnyPerp().ProjectOnPlane(home).Norm()
	b := w.Bodies[0]
	spot := func(id protocol.DefID, from, to float64) mathx.Vec3 { // on the same ground as home, clear of buildings
		for need := defs.Get(id).Radius; ; need *= 0.99 {
			a, d := s.rng.Float64()*2*math.Pi, from+s.rng.Float64()*(to-from)
			p := s.At(d*math.Cos(a), d*math.Sin(a))
			if b.Nav.Reachable(protocol.LayerLand, b.Terrain.CellAt(home), b.Terrain.CellAt(p)) && s.gap(p, 0) >= need {
				return p
			}
		}
	}
	for i := range 36 {
		k := walkers[i%len(walkers)]
		s.solo = append(s.solo, func() *Trip {
			switch i / 6 % 3 {
			case 0:
				return s.send(k, spot(k, 100, 160), spot(k, 0, 90))
			case 1:
				return s.send(k, spot(k, 0, 90), spot(k, 100, 160))
			}
			return s.send(k, spot(k, 0, 110), spot(k, 0, 110))
		})
	}
	w.Staged()
	return s, nil
}

// exits has four factories inside the base build for a rally point outside it.
func (s *Stage) exits() {
	s.base()
	s.fresh = true
	s.until = 240 * sim.TickRate
	for _, u := range slices.Clone(s.Units) {
		var made protocol.DefID
		switch u.Def.ID {
		case defs.BotFactory:
			made = defs.BotRaider
		case defs.VehicleFactory:
			made = defs.VehicleTank
		case defs.AdvVehicleFactory:
			made = defs.VehicleAssault
		case defs.AdvBotFactory:
			made = defs.BotTesla
		default:
			continue
		}
		a := s.rng.Float64() * 2 * math.Pi
		id := []protocol.EntityID{u.ID}
		s.order(1, protocol.Command{Player: 1, Kind: protocol.CmdSetRally, Units: id, Body: 1, Pos: s.At((s.Reach+60)*math.Cos(a), (s.Reach+60)*math.Sin(a)).Scale(500)})
		s.order(1, protocol.Command{Player: 1, Kind: protocol.CmdQueueUnit, Units: id, Def: made, Count: 14})
	}
}

// builders has fabricators walk to sites between the buildings, one site each.
func (s *Stage) builders() {
	s.base()
	kinds := []protocol.DefID{defs.BotFabricator, defs.VehicleFabricator, defs.Commander}
	for i := range 30 {
		k := kinds[i%3]
		s.solo = append(s.solo, func() *Trip {
			d := defs.Get(k)
			from := s.ring()
			site := s.room(defs.DefenseTurret)
			u := s.SpawnUnit(d, 1, 1, from)
			s.order(1, protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: site.Scale(500)})
			return s.follow(u, site, d.Radius+3)
		})
	}
}

// gate walls a camp in, with one way out.
func (s *Stage) gate() {
	s.Reach = 150
	const r = 75.0
	const n = 55
	for i := range n {
		a := 2 * math.Pi * float64(i) / float64(n)
		if math.Abs(math.Remainder(a, 2*math.Pi))*r < 12 {
			continue
		}
		s.put(defs.Wall, r*math.Cos(a), r*math.Sin(a))
	}
	s.crowd(mixed, 40, 0, 0, -190, 0, 1) // the way out is on the other side
}

// rows is a base as people build it: blocks of the same thing side by side, with streets between them.
func (s *Stage) rows() {
	for i := range 3 {
		for j := range 4 {
			s.put(defs.EnergyPlant, -60+float64(i)*16.2, 20+float64(j)*16.2)
			s.put(defs.EnergyPlant, 30+float64(i)*16.2, 20+float64(j)*16.2)
		}
	}
	for i := range 4 {
		s.put(defs.BotFactory, -75+float64(i)*42, -20)
		s.put(defs.VehicleFactory, -75+float64(i)*42, -62)
	}
	for i := range 12 {
		s.put(defs.Wall, -90+float64(i)*8.3, 100)
	}
	s.Reach = 130
	for range 6 {
		for _, k := range walkers {
			s.solo = append(s.solo, func() *Trip { a := s.rng.Float64() * 2 * math.Pi; return s.walk(k, a, a+math.Pi+s.rng.Float64()-0.5) })
		}
	}
}

// Done reports whether everybody is done.
func (s *Stage) Done() bool {
	if len(s.solo) > 0 || s.fresh && s.Tick() < s.until {
		return false
	}
	return len(s.open) == 0
}

// Step runs one tick, with cmds from the client as well.
func (s *Stage) Step(cmds []protocol.Command) {
	for i := range s.Players {
		p := &s.Players[i]
		p.Metal.Stored, p.Energy.Stored = 1e9, 1e9
	}
	if len(s.open) == 0 && len(s.solo) > 0 {
		s.solo[0]()
		s.solo = s.solo[1:]
	}
	cmds = append(slices.Clone(cmds), s.orders[s.Tick()+1]...)
	delete(s.orders, s.Tick()+1)
	s.World.Step(cmds)
	if s.fresh {
		for _, u := range s.Units {
			if u.ID > s.seen && u.Def.Speed > 0 && len(u.Orders) > 0 {
				s.follow(u, u.Orders[0].Pos.Norm(), 5*u.Def.Radius)
			}
			s.seen = max(s.seen, u.ID)
		}
	}
	for id, at := range s.idle {
		if u := s.Unit(id); u != nil {
			s.Budged += u.Pos.Sub(at).Len()
			s.idle[id] = u.Pos
		}
	}
	s.open = slices.DeleteFunc(s.open, s.watch)
	if len(s.open) == 0 && len(s.solo) > 0 {
		s.Remove(s.Trips[len(s.Trips)-1].id)
	}
}

// watch counts one tick of t and reports whether that was the last of it.
func (s *Stage) watch(t *Trip) bool {
	u := s.Unit(t.id)
	n := s.Tick() - t.begin
	if u == nil {
		return true
	}
	if n <= 2 { // the order takes a tick
		return false
	}
	t.Left = u.Pos.Norm().AngleTo(t.goal) * 500
	if len(u.Orders) == 0 || n >= t.limit {
		t.Took = float64(n) * sim.TickDT
		t.OK = len(u.Orders) == 0 && t.Left <= t.near
		return true
	}
	k := n % sim.TickRate
	last := t.past[(k+sim.TickRate-1)%sim.TickRate]
	if n > sim.TickRate && u.Pos.Sub(t.past[k]).Len() < 0.15*u.Def.Speed {
		t.Still += sim.TickDT
	}
	step := u.Pos.Sub(last)
	if step.Dot(t.step) < 0 && step.Len() > 0.05*u.Def.Speed*sim.TickDT {
		t.Shake += sim.TickDT
	}
	t.step, t.past[k] = step, u.Pos
	if s.gap(u.Pos.Norm(), 0) < 0.5*u.Def.Radius {
		t.Inside += sim.TickDT
	}
	return false
}
