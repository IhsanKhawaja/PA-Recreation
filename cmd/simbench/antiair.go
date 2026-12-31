package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"runtime"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How well everything that is made against aircraft does it: how much of its fire
// arrives on aircraft that fly in different ways, and fights against
// bombers that come for a base.
var antiAirFlag = flag.Bool("antiair", false, "how much of the fire of each anti-air weapon hits, and what bombers lose to it")

// antiAir is what is made against aircraft. The commander costs nothing, so it
// only shows how well it hits.
var antiAir = []protocol.DefID{defs.AATurret, defs.AdvAATurret, defs.VehicleAA, defs.VehicleFlak, defs.BotAA, defs.Commander,
	defs.AirFighter, defs.AdvAirFighter, defs.NavalFrigate, defs.NavalMissile}

// airWeapon is the weapon d shoots at aircraft with.
func airWeapon(d *defs.Def) *defs.Weapon {
	if d.Second.TargetLayers == protocol.MaskOf(protocol.LayerAir) {
		return &d.Second
	}
	return &d.Weapon
}

// perSecond is wp's damage a second to one aircraft when everything hits.
func perSecond(wp *defs.Weapon) float64 {
	n := float64(max(wp.Burst, 1))
	return n * wp.Damage / (math.Round(wp.Reload*sim.TickRate)*sim.TickDT + (n-1)*wp.BurstGap)
}

// airRange is an even, empty planet, all land or all sea, and a place on it.
type airRange struct {
	w      *sim.World
	base   mathx.Vec3
	e1, e2 mathx.Vec3
}

func newAirRange(sea bool) *airRange {
	cfg := sim.DefaultConfig()
	cfg.WaterFraction = 0.01
	if sea {
		cfg.WaterFraction = 0.99
	}
	w := sim.New(cfg)
	pl := w.Bodies[0].Terrain
	pl.SeaLevel = 505
	for i := range pl.Heights {
		pl.Heights[i], pl.Water[i] = 505, sea
	}
	base := mathx.V3(0.3, 0.8, 0.5).Norm()
	e1 := base.AnyPerp().Norm()
	for _, u := range w.Units { // the commanders stay out of it, far away
		u.Pos = base.Neg().Scale(505)
	}
	return &airRange{w: w, base: base, e1: e1, e2: base.Cross(e1)}
}

func (r *airRange) at(x, y float64) mathx.Vec3 {
	return r.base.Scale(505).Add(r.e1.Scale(x)).Add(r.e2.Scale(y)).Norm()
}

func (r *airRange) put(id protocol.DefID, owner protocol.PlayerID, x, y float64) *sim.Unit {
	u := r.w.SpawnUnit(defs.Get(id), owner, 1, r.at(x, y))
	if u == nil {
		panic(fmt.Sprintf("no room for %s", id))
	}
	return u
}

func (r *airRange) step(cmds ...protocol.Command) {
	for _, p := range r.w.Players {
		p.Energy.Stored, p.Metal.Stored = 1e6, 1e6
	}
	r.w.Step(cmds)
}

func (r *airRange) order(kind protocol.CommandKind, us []*sim.Unit, x, y float64) protocol.Command {
	c := protocol.Command{Player: us[0].Owner, Kind: kind, Body: 1, Pos: r.at(x, y).Scale(505)}
	for _, u := range us {
		c.Units = append(c.Units, u.ID)
	}
	return c
}

// sturdy makes u last for ever, so that every hit on it counts.
func sturdy(u *sim.Unit) {
	d := *u.Def
	d.MaxHealth = 1e9
	u.Def, u.Health = &d, 1e9
}

// flights are the ways the aircraft fly in the first table.
var flights = []string{"straight", "weaving", "bombing", "leaving", "nine"}

// hitShare is how much of the damage that id could do to an aircraft in its range
// arrives: 1 is every shot. With nine aircraft it is what all of them take together.
func hitShare(id, plane protocol.DefID, flight string) float64 {
	d := defs.Get(id)
	wp := airWeapon(d)
	dealt, could := 0.0, 0.0
	for lane := range 6 {
		r := newAirRange(d.Layer == protocol.LayerNaval)
		gun := r.put(id, 1, 0, 0)
		sturdy(gun)
		side := float64(lane-3)*16 + 8
		turn := 2 * math.Pi * float64(lane) / 6
		cos, sin := math.Cos(turn), math.Sin(turn)
		spot := func(x, y float64) (float64, float64) { return x*cos - y*sin, x*sin + y*cos }
		n := 1
		if flight == "nine" {
			n = 9
		}
		var planes []*sim.Unit
		for i := range n {
			x, y := spot(-240-float64(i/3)*16, side+float64(i%3)*16)
			u := r.put(plane, 2, x, y)
			sturdy(u)
			planes = append(planes, u)
		}
		if flight == "bombing" || flight == "leaving" {
			for i := range 4 {
				x, y := spot(20+float64(i/2)*18, float64(i%2)*18-9)
				id := defs.EnergyPlant
				if d.Layer == protocol.LayerNaval {
					id = defs.NavalFabricator
				}
				sturdy(r.put(id, 1, x, y))
			}
		}
		go1 := func(kind protocol.CommandKind, x, y float64) protocol.Command {
			x, y = spot(x, y)
			return r.order(kind, planes, x, y)
		}
		cmd := go1(protocol.CmdMove, 260, side)
		if flight == "bombing" || flight == "leaving" {
			cmd = go1(protocol.CmdAttackMove, 29, 0)
		}
		speed := planes[0].Def.Speed
		ticks := int(500 / speed * sim.TickRate)
		if flight == "bombing" {
			ticks = 25 * sim.TickRate
		}
		r.step(cmd)
		health := func() (h float64) {
			for _, u := range planes {
				h += u.Health
			}
			return h
		}
		gone := false
		for t := range ticks {
			var cmds []protocol.Command
			ux, uy := planes[0].Pos.Dot(r.e1), planes[0].Pos.Dot(r.e2)
			along, across := ux*cos+uy*sin, -ux*sin+uy*cos
			if flight == "weaving" && t%15 == 0 {
				k := 1.0
				if (t/15)%2 == 1 {
					k = -1
				}
				cmds = append(cmds, go1(protocol.CmdMove, along+120, across+k*120))
			}
			if flight == "leaving" && !gone && along > 0 {
				gone = true
				cmds = append(cmds, go1(protocol.CmdMove, along-100, across+250))
			}
			before := health()
			r.step(cmds...)
			dealt += before - health()
			for _, u := range planes {
				ground := u.Pos.Norm().Scale(505)
				if ground.Dist(gun.Pos.Norm().Scale(505)) <= wp.Range+u.Def.Radius {
					could += perSecond(wp) * sim.TickDT
					if flight == "nine" {
						break // it can only shoot at one
					}
					_ = u
				}
			}
		}
	}
	return dealt / could
}

// raid is what became of bombers, a base and its anti-air.
type raid struct {
	planes, guns, base float64 // shares lost
	seconds            float64 // until half of the bombers were gone, or 60
}

// bomb sends planes worth metal at four energy plants with guns worth part of
// that around them, spread out by gap. With leave they fly off again after the first bombs.
func bomb(id, plane protocol.DefID, metal, part, gap float64, leave bool, lane int) raid {
	d := defs.Get(id)
	sea := d.Layer == protocol.LayerNaval
	r := newAirRange(sea)
	count := func(id protocol.DefID, metal float64) int {
		return max(1, int(math.Round(metal/defs.Get(id).Cost.Metal)))
	}
	var guns, planes, base []*sim.Unit
	for i, n := 0, count(id, metal*part); i < n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		reach := math.Max(38, 1.3*d.Radius*float64(n)/math.Pi)
		guns = append(guns, r.put(id, 1, reach*math.Cos(a), reach*math.Sin(a)))
	}
	target := defs.EnergyPlant
	if sea {
		target = defs.NavalFabricator
	}
	for i := range 4 {
		base = append(base, r.put(target, 1, float64(i/2)*20-10, float64(i%2)*20-10))
	}
	turn := 2 * math.Pi * (float64(lane) + 0.5) / 8
	cos, sin := math.Cos(turn), math.Sin(turn)
	n := count(plane, metal)
	row := int(math.Ceil(math.Sqrt(float64(n))))
	for i := range n {
		x, y := -260-float64(i/row)*gap, (float64(i%row)-float64(row-1)/2)*gap
		planes = append(planes, r.put(plane, 2, x*cos-y*sin, x*sin+y*cos))
	}
	alive := func(us []*sim.Unit) (k int) {
		for _, u := range us {
			if u.Health > 0 {
				k++
			}
		}
		return k
	}
	health := func(us []*sim.Unit) (h float64) {
		for _, u := range us {
			h += math.Max(u.Health, 0) / u.Def.MaxHealth / float64(len(us))
		}
		return h
	}
	r.step(r.order(protocol.CmdAttackMove, planes, 0, 0))
	out := raid{seconds: 60}
	left := false
	for t := range 60 * sim.TickRate {
		var cmds []protocol.Command
		if leave && !left && (health(base) < 0.99 || health(guns) < 0.99) {
			left = true
			cmds = append(cmds, r.order(protocol.CmdMove, planes, 600*cos, 600*sin))
		}
		r.step(cmds...)
		if out.seconds == 60 && alive(planes) <= n/2 {
			out.seconds = float64(t) * sim.TickDT
		}
		if alive(planes) == 0 || alive(guns) == 0 && !leave {
			break
		}
	}
	out.planes = 1 - float64(alive(planes))/float64(n)
	out.guns = 1 - float64(alive(guns))/float64(len(guns))
	out.base = 1 - health(base)
	return out
}

// crowd times a fight of 250 bombers over 250 Skyhooks, Threshers and Needlers, all of
// which last for ever, and counts the shots in the air.
func crowd(out io.Writer) {
	r := newAirRange(false)
	kinds := []protocol.DefID{defs.VehicleAA, defs.VehicleAA, defs.VehicleFlak, defs.BotAA, defs.AATurret}
	var planes []*sim.Unit
	for i := range 250 {
		sturdy(r.put(kinds[i%len(kinds)], 1, float64(i%16)*16-120, float64(i/16)*16-120))
		planes = append(planes, r.put(defs.AirBomber, 2, float64(i%16)*16-120, float64(i/16)*16+180))
		sturdy(planes[i])
	}
	r.step(r.order(protocol.CmdAttackMove, planes, 0, 0))
	var ms []float64
	shots := 0
	for range 30 * sim.TickRate {
		from := time.Now()
		r.step()
		ms = append(ms, time.Since(from).Seconds()*1000)
		shots = max(shots, len(r.w.Projectiles))
	}
	mean, p50, p99, top := spread(ms)
	fmt.Fprintf(out, "\n250 bombers over 250 anti-air units: ms per tick %.2f mean, %.2f p50, %.2f p99, %.2f max, up to %d shots in the air\n", mean, p50, p99, top, shots)
}

func runAntiAir(out io.Writer) {
	each := func(n int, f func(int)) {
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				f(i)
			}()
		}
		wg.Wait()
	}
	planes := []protocol.DefID{defs.AirBomber, defs.AdvAirBomber}
	fmt.Fprintf(out, "share of its fire that arrives, while there is an aircraft in range (nine: on all of them together)\n%-18s %-10s", "", "")
	for _, f := range flights {
		fmt.Fprintf(out, " %9s", f)
	}
	fmt.Fprintln(out)
	share := make([]float64, len(antiAir)*len(planes)*len(flights))
	each(len(share), func(i int) {
		f, rest := i%len(flights), i/len(flights)
		share[i] = hitShare(antiAir[rest/len(planes)], planes[rest%len(planes)], flights[f])
	})
	for i := 0; i < len(share); i += len(flights) {
		k := i / len(flights)
		fmt.Fprintf(out, "%-18s %-10s", defs.Get(antiAir[k/len(planes)]).Name, defs.Get(planes[k%len(planes)]).Name)
		for f := range flights {
			fmt.Fprintf(out, " %8.0f%%", 100*share[i+f])
		}
		fmt.Fprintln(out)
	}

	fmt.Fprintf(out, "\nbombers (metal : metal in anti-air, distance between them): lost of the bombers, of the anti-air, damage to four plants, seconds until half the bombers were gone\n")
	type col struct {
		plane protocol.DefID
		metal float64
		part  float64 // of that in anti-air
		gap   float64
		leave bool
	}
	cols := []col{{defs.AirBomber, 1800, 1, 16, false}, {defs.AirBomber, 6400, 0.25, 16, false}, {defs.AirBomber, 6400, 0.25, 30, false}, {defs.AirBomber, 6400, 0.25, 16, true}, {defs.AdvAirBomber, 9900, 0.5, 26, false}}
	fmt.Fprintf(out, "%-18s", "")
	for _, c := range cols {
		how := "stay"
		if c.leave {
			how = "leave"
		}
		fmt.Fprintf(out, " | %-25s", fmt.Sprintf("%.0f:%.0f %s %.0f %s", c.metal, c.metal*c.part, defs.Get(c.plane).Name, c.gap, how))
	}
	fmt.Fprintln(out)
	const lanes = 4
	raids := make([]raid, len(antiAir)*len(cols)*lanes)
	each(len(raids), func(i int) {
		c := cols[i/lanes%len(cols)]
		if id := antiAir[i/lanes/len(cols)]; id != defs.Commander {
			raids[i] = bomb(id, c.plane, c.metal, c.part, c.gap, c.leave, i%lanes*2)
		}
	})
	for i, id := range antiAir {
		if id == defs.Commander {
			continue
		}
		fmt.Fprintf(out, "%-18s", defs.Get(id).Name)
		for c := range cols {
			var m raid
			for _, r := range raids[(i*len(cols)+c)*lanes:][:lanes] {
				m.planes, m.guns, m.base, m.seconds = m.planes+r.planes/lanes, m.guns+r.guns/lanes, m.base+r.base/lanes, m.seconds+r.seconds/lanes
			}
			fmt.Fprintf(out, " | %3.0f%% %3.0f%% %3.0f%% %4.1f s   ", 100*m.planes, 100*m.guns, 100*m.base, m.seconds)
		}
		fmt.Fprintln(out)
	}
	crowd(out)
}
