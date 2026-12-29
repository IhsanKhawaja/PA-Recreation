package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// range1 is a smooth planet, all land or all sea, with nobody on it.
func range1(sea bool) *sim.World {
	cfg := sim.DefaultConfig()
	cfg.Freq = 24
	w := sim.New(cfg)
	td := w.Bodies[0].Terrain
	for i := range td.Heights {
		td.Heights[i], td.Water[i] = td.SeaLevel+5, sea
		if sea {
			td.Heights[i] = td.SeaLevel - 20
		}
	}
	w.Units = nil
	return w
}

// targetFor is an unarmed unit that d's main weapon hits.
func targetFor(d *defs.Def) *defs.Def {
	want := protocol.LayerLand
	hits := d.Weapon.TargetLayers
	switch {
	case d.Layer == protocol.LayerNaval || d.Weapon.Torpedo:
		want = protocol.LayerNaval
	case hits.Has(protocol.LayerLand):
	case hits.Has(protocol.LayerAir):
		want = protocol.LayerAir
	default:
		want = protocol.LayerOrbital
	}
	for i := range defs.All {
		if t := &defs.All[i]; t.Layer == want && t.Speed > 0 && t.Weapon.Range == 0 && t.Second.Range == 0 && !t.Sub && !t.Hidden && t.Radius >= 3 {
			tough := *t
			tough.MaxHealth = 1e9
			return &tough
		}
	}
	return nil
}

// Every unit and building with a gun fires along its barrel, whatever stands
// where: near or far around the planet's curve, on any side, above or below, or
// running. Its shots come out of the end of the gun, in both looks.
func TestGunsPointWhereTheyShoot(t *testing.T) {
	catalog := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		catalog[d.ID] = d
	}
	look := &lookRenderer{units: map[protocol.DefID]*lookUnit{}, fx: newLookFX(QualityLow)}
	for i := range defs.All {
		if d := &defs.All[i]; d.Weapon.Range > 0 {
			look.units[d.ID] = &lookUnit{def: d.ID, muzzles: lookgen.All[string(d.ID)](lookgen.LOD1).Muzzles}
		}
	}
	defer func(was bool) { detailedGuns = was }(detailedGuns)
	worlds := [2]*sim.World{range1(false), range1(true)}
	base := mathx.V3(0.3, 0.8, 0.5).Norm()
	covered := 0
	for i := range defs.All {
		d := &defs.All[i]
		wp := &d.Weapon
		if wp.Range == 0 || wp.ProjectileSpeed == 0 || wp.Stomp || wp.Throws != "" {
			continue
		}
		look.units[d.ID].def = d.ID
		target := targetFor(d)
		w := worlds[0]
		if target.Layer == protocol.LayerNaval {
			w = worlds[1]
		}
		for _, detailed := range [2]bool{true, false} {
			detailedGuns = detailed
			most, shots := 0.0, 0
			for c, bearing := range []float64{0, 1.1, 2.4, math.Pi, -0.7} {
				for _, far := range []float64{0.3, 0.93} {
					w.Units, w.Projectiles = nil, nil
					dist := math.Max(far*wp.Range, d.Radius+target.Radius+4)
					e1 := base.AnyPerp().Norm()
					u := w.SpawnUnit(d, 1, 1, base)
					u.Forward = e1
					way := e1.Scale(math.Cos(bearing)).Add(base.Cross(e1).Scale(math.Sin(bearing)))
					at := base.Scale(math.Cos(dist / 500)).Add(way.Scale(math.Sin(dist / 500)))
					foe := w.SpawnUnit(target, 2, 1, at)
					spy := *defs.Get(defs.MetalStorage) // sees it for the long guns
					spy.VisionRadius, spy.Radius = 60, 0.1
					w.SpawnUnit(&spy, 1, 1, at)
					if c%2 == 1 { // it runs across
						foe.Orders = []sim.Order{{Kind: sim.OrderMove, Body: 1, Pos: at.Cross(way).Scale(500), Group: 1}}
					}
					a := &App{catalog: catalog, focus: 1, cam: NewOrbitCamera(500), cfg: Config{TickRate: sim.TickRate}}
					if detailed {
						a.look = look
					}
					last, shot := protocol.ProjectileID(0), 0
					a.curr = w.SnapshotFor(1)
					for tick := 0; tick < 5*sim.TickRate && shot < 4; tick++ {
						for p := range w.Players {
							w.Players[p].Energy.Stored = 1e6
						}
						w.Step(nil)
						a.prev, a.curr = a.curr, w.SnapshotFor(1)
						for f := range 3 {
							alpha := float64(f) / 3
							a.units = a.interpolateUnits(alpha, a.units[:0])
							a.anim.update(a.units, 1.0/60)
							a.placeShots(alpha)
							if f > 0 {
								continue
							}
							for k, p := range a.curr.Projectiles {
								if p.ID <= last || p.Shooter != u.ID || p.Second {
									continue
								}
								last = p.ID
								shot++
								v := &a.units[0]
								tips := a.tipsOf(v, nil)
								if len(tips) == 0 {
									continue
								}
								off, near := math.Pi, math.Inf(1)
								for _, tip := range tips {
									if tip.fixed {
										off = 0
									}
									off = min(off, tip.dir.AngleTo(p.Step.Norm()))
									near = min(near, tip.at.Sub(v.center.Sub(v.local)).Dist(a.combat.shots[k].local))
								}
								shots++
								most = max(most, off)
								if near > 0.02+0.02*p.Step.Len() {
									t.Errorf("%s (detailed %v): a shot starts %.2f from its gun", d.ID, detailed, near)
								}
							}
						}
					}
				}
			}
			t.Logf("%-20s detailed %-5v off by up to %4.1f°, %d shots", d.ID, detailed, most*180/math.Pi, shots)
			covered += shots
			if marks := look.units[d.ID].muzzles; shots < 5 && detailed && len(marks) > 0 && marks[0].Group != lookgen.Body {
				t.Errorf("%s: only %d shots", d.ID, shots)
			}
			limit := 7.0
			if most*180/math.Pi > limit {
				t.Errorf("%s (detailed %v): a shot left %.0f° off its gun", d.ID, detailed, most*180/math.Pi)
			}
		}
	}
	if covered < 500 {
		t.Errorf("only %d shots", covered)
	}
}
