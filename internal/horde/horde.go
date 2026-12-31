// Package horde stages the battles the game's speed is tested with: two
// armies of the size Planetary Annihilation fights with, walking into each
// other and fighting, kept at full strength by fresh units from the rear.
// cmd/game (-horde) draws them and cmd/simbench (-horde) times the simulation
// alone, so both measure the same fight. Test only: nothing in the game uses
// it, and its large units are stand-ins that exist only here.
package horde

import (
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Kind is one of the army sizes.
type Kind struct {
	Name    string
	Side    int     // units in each of the two armies
	Spacing float64 // world units between neighbors
	Gap     float64 // between the two front lines at the start
	Water   float64 // share of the planet that is sea; 0 = the game's normal
	Owners  int     // how many players the units belong to, half of them on each side; 0 = 2
	units   []*defs.Def
}

// Kinds are the test's army sizes. Tiny: 500 enemies and as many of your own,
// four Scrappers to a Lobber. Bombs: 6,000 Firecrackers that run into each other
// and blow up by the hundred, which is what players try to bring the game to its
// knees with. Large: 100 a side, about 1.7 tanks wide.
// Titans: 1,000 in all, 2.5 tanks wide, which is about as many as fit on the
// half of the planet that one screen can show, so the test's world is nearly
// all land. Colossi: the game's real titans, which take three times the ground
// of those stand-ins, so 240 fill the same half.
var Kinds = []Kind{
	{Name: "tiny", Side: 500, Spacing: 9, Gap: 190, units: []*defs.Def{defs.Get(defs.BotRaider), defs.Get(defs.BotRaider), defs.Get(defs.BotRaider), defs.Get(defs.BotHeavy), defs.Get(defs.BotRaider)}},
	{Name: "bombs", Side: 3000, Spacing: 6, Gap: 60, units: []*defs.Def{defs.Get(defs.BotBomb)}},
	{Name: "large", Side: 100, Spacing: 23, Gap: 210, units: []*defs.Def{
		standIn(defs.VehicleTank, "horde_large_tank", "Large tank (test)", 1.7, 1800, 300, 2, 120),
		standIn(defs.BotHeavy, "horde_large_bot", "Large bot (test)", 2, 1200, 220, 1.5, 140),
	}},
	{Name: "titans", Side: 500, Spacing: 32, Gap: 170, Water: 0.03, units: []*defs.Def{
		standIn(defs.VehicleTank, "horde_titan_tank", "Titan tank (test)", 2.5, 9000, 900, 2, 150),
		standIn(defs.BotHeavy, "horde_titan_bot", "Titan bot (test)", 3, 9000, 700, 1.5, 150),
	}},
	{Name: "colossi", Side: 120, Spacing: 54, Gap: 230, Water: 0.03, units: []*defs.Def{defs.Get(defs.BotTitan), defs.Get(defs.VehicleTitan), defs.Get(defs.BotTitan), defs.Get(defs.AirTitan)}},
}

// standIn is base made k times bigger, with its own health and gun.
func standIn(base protocol.DefID, id protocol.DefID, name string, k, health, damage, reload, reach float64) *defs.Def {
	d := *defs.Get(base)
	d.ID, d.Name, d.Hotkey = id, name, ""
	d.Radius *= k
	d.MaxHealth, d.Speed = health, 14
	w := &d.Weapon
	w.Damage, w.Reload, w.Range = damage, reload, reach
	w.Muzzle.Height *= k
	w.Muzzle.Pivot *= k
	w.Muzzle.Forward *= k
	w.Muzzle.Side *= k
	d.SightRange, d.VisionRadius = 1.3*reach, 0
	return &d
}

// Find returns the kind called name.
func Find(name string) (Kind, error) {
	for _, k := range Kinds {
		if k.Name == name {
			return k, nil
		}
	}
	return Kind{}, fmt.Errorf("unknown horde %q: want tiny, bombs, large, titans or colossi", name)
}

// Infos describes the stand-ins, for the client's catalog.
func Infos() []protocol.DefInfo {
	var out []protocol.DefInfo
	for _, k := range Kinds {
		for i, d := range k.units {
			if defs.Get(d.ID) == nil && !slices.Contains(k.units[:i], d) {
				out = append(out, defs.Info(d))
			}
		}
	}
	return out
}

// Adjust changes the world setup where k needs it.
func (k Kind) Adjust(cfg *sim.Config) {
	if k.Water > 0 {
		cfg.WaterFraction = k.Water
	}
	if k.Owners > 2 {
		cfg.Players, cfg.Teams = k.Owners, nil
		for i := range k.Owners {
			cfg.Teams = append(cfg.Teams, uint8(1+i%2))
		}
	}
}

const (
	ownEvery   = 5 * sim.TickRate  // the player clicks a new attack-move for the whole army this often
	enemyEvery = 10 * sim.TickRate // and the enemy
)

// army is one side.
type army struct {
	player protocol.PlayerID   // who commands it
	owners []protocol.PlayerID // whose its units are, in turn: player first
	slots  []mathx.Vec3        // where its units start, front line first
	ids    []protocol.EntityID
	goals  [3]mathx.Vec3 // attack-move targets on the other side, in turn
	next   int           // slot of the next fresh unit, from the back
	made   int
}

// Battle is a World with a battle going on in it. Step gives the armies
// their orders and replaces their dead.
type Battle struct {
	*sim.World
	Kind   Kind
	Center mathx.Vec3 // unit direction of the middle of the battlefield
	Along  mathx.Vec3 // unit tangent from player 1's side toward player 2's
	Angle  float64    // radians from Center that hold both armies
	Spawns int        // fresh units so far

	armies [2]army
	tick   uint64
	cmds   []protocol.Command
}

// Stage puts k's armies on w's home planet. side overrides the units in each
// army when positive.
func Stage(w *sim.World, k Kind, side int) (*Battle, error) {
	if side > 0 {
		k.Side = side
	}
	td, ok := w.Terrain(1)
	if !ok || len(w.Players) < 2 {
		return nil, fmt.Errorf("horde: needs a home planet and two players")
	}
	b := &Battle{World: w, Kind: k}
	// Each unit takes about spacing² of ground; half as much again for what
	// is cliff or sea.
	area := 1.5 * 2 * float64(k.Side) * k.Spacing * k.Spacing * 0.866
	reach := math.Sqrt(area/math.Pi) + k.Gap/2
	b.Center = openGround(&td, math.Min(reach/td.Radius, 1.3))
	b.Along = mathx.V3(0, 1, 0).ProjectOnPlane(b.Center).Norm()
	if b.Along == (mathx.Vec3{}) {
		b.Along = b.Center.AnyPerp().Norm()
	}
	side2 := b.Center.Cross(b.Along)
	b.armies[0].player, b.armies[1].player = w.Players[0].ID, w.Players[1].ID
	for i, p := range w.Players {
		if ar := &b.armies[i%2]; i < max(2, k.Owners) {
			ar.owners = append(ar.owners, p.ID)
		}
	}

	// Spots an even distance apart, from the middle outward (a golden-angle
	// spiral), each going to the army whose half it is in.
	per := k.Spacing * k.Spacing * 0.866 / (2 * math.Pi * td.Radius * td.Radius) // of a hemisphere
	const golden = 2.399963229728653
	cell := nearest(&td, b.Center, 0)
	for i := 0; ; i++ {
		c := 1 - (float64(i)+0.5)*per
		if c < -0.9 {
			return nil, fmt.Errorf("horde: no room on the planet for %d %s units a side", k.Side, k.Name)
		}
		s, a := math.Sqrt(1-c*c), float64(i)*golden
		dir := b.Center.Scale(c).Add(b.Along.Scale(s * math.Cos(a))).Add(side2.Scale(s * math.Sin(a)))
		off := math.Asin(mathx.Clamp(dir.Dot(b.Along), -1, 1)) * td.Radius
		if math.Abs(off) < k.Gap/2 {
			continue
		}
		cell = nearest(&td, dir, cell)
		if td.Water[cell] || td.Cliff != nil && td.Cliff[cell] {
			continue
		}
		ar := &b.armies[0]
		if off > 0 {
			ar = &b.armies[1]
		}
		if len(ar.slots) < k.Side {
			ar.slots = append(ar.slots, dir)
			b.Angle = math.Max(b.Angle, math.Acos(mathx.Clamp(c, -1, 1)))
		}
		if len(b.armies[0].slots) == k.Side && len(b.armies[1].slots) == k.Side {
			break
		}
	}
	for i := range b.armies {
		ar := &b.armies[i]
		sign := float64(1 - 2*i)
		for g := range ar.goals { // the enemy's near half: middle, left, right
			want := b.Center.Add(b.Along.Scale(sign * (k.Gap/2 + 0.35*reach) / td.Radius)).Add(side2.Scale(float64([3]int{0, 1, -1}[g]) * 0.35 * reach / td.Radius)).Norm()
			ar.goals[g] = td.Cells[passable(&td, want)]
		}
		for _, dir := range ar.slots {
			b.spawn(ar, dir, b.Along.Scale(sign))
		}
	}
	for i := range w.Players { // a commander caught in the test must not end it
		if c := w.Unit(w.Players[i].Commander); c != nil {
			c.Health = 1e15
		}
	}
	return b, nil
}

func (b *Battle) spawn(ar *army, dir, face mathx.Vec3) *sim.Unit {
	d := b.Kind.units[ar.made%len(b.Kind.units)]
	u := b.World.SpawnUnit(d, ar.owners[ar.made/len(b.Kind.units)%len(ar.owners)], 1, dir)
	ar.made++
	u.Forward = face.ProjectOnPlane(dir).Norm()
	ar.ids = append(ar.ids, u.ID)
	return u
}

// Step runs one tick, with cmds from the client as well.
func (b *Battle) Step(cmds []protocol.Command) {
	b.cmds = append(b.cmds[:0], cmds...)
	every := [2]uint64{ownEvery, enemyEvery}
	for i := range b.armies {
		ar := &b.armies[i]
		n := len(ar.ids)
		ar.ids = slices.DeleteFunc(ar.ids, func(id protocol.EntityID) bool { return b.World.Unit(id) == nil })
		var fresh []protocol.EntityID
		for range n - len(ar.ids) {
			back := len(ar.slots) - 1 - ar.next%max(1, len(ar.slots)/3) // the third farthest from the front
			ar.next++
			fresh = append(fresh, b.spawn(ar, ar.slots[back], b.Along.Scale(float64(1-2*i))).ID)
			b.Spawns++
		}
		turn := b.tick / every[i]
		goal := ar.goals[turn%3]
		order := protocol.Command{Player: ar.player, Kind: protocol.CmdAttackMove, Body: 1, Pos: goal}
		if b.tick%every[i] == uint64(i) {
			order.Units = slices.Clone(ar.ids)
		} else if len(fresh) > 0 {
			order.Units = fresh
		}
		if len(order.Units) > 0 {
			b.order(ar, order)
		}
	}
	b.tick++
	b.World.Step(b.cmds)
}

// order has every owner in ar give c to its own units.
func (b *Battle) order(ar *army, c protocol.Command) {
	if len(ar.owners) == 1 {
		b.cmds = append(b.cmds, c)
		return
	}
	all := c.Units
	for _, p := range ar.owners {
		c.Player, c.Units = p, nil
		for _, id := range all {
			if b.World.Unit(id).Owner == p {
				c.Units = append(c.Units, id)
			}
		}
		if len(c.Units) > 0 {
			b.cmds = append(b.cmds, c)
		}
	}
}

// openGround is the direction of the middle of the largest stretch of
// passable ground within angle.
func openGround(td *protocol.TerrainData, angle float64) mathx.Vec3 {
	near := math.Cos(angle)
	best, bestN := 0, -1
	for i := 0; i < len(td.Cells); i += 16 {
		if td.Water[i] {
			continue
		}
		n := 0
		for j := i % 7; j < len(td.Cells); j += 7 {
			if td.Cells[j].Dot(td.Cells[i]) >= near && !td.Water[j] && (td.Cliff == nil || !td.Cliff[j]) {
				n++
			}
		}
		if n > bestN {
			best, bestN = i, n
		}
	}
	return td.Cells[best]
}

// nearest is the cell under dir, walking from cell.
func nearest(td *protocol.TerrainData, dir mathx.Vec3, cell int32) int32 {
	for {
		best, d := cell, td.Cells[cell].Dot(dir)
		for _, n := range td.Neighbors[cell] {
			if e := td.Cells[n].Dot(dir); e > d {
				best, d = n, e
			}
		}
		if best == cell {
			return cell
		}
		cell = best
	}
}

// passable is the walkable cell closest to dir.
func passable(td *protocol.TerrainData, dir mathx.Vec3) int32 {
	best, bestD := int32(0), math.Inf(-1)
	for i, c := range td.Cells {
		if d := c.Dot(dir); d > bestD && !td.Water[i] && (td.Cliff == nil || !td.Cliff[i]) {
			best, bestD = int32(i), d
		}
	}
	return best
}
