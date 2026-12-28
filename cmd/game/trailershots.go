package main

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// attack sends units at a point from a game time on.
func (s *set) attack(at float64, who protocol.PlayerID, x, z float64, u ...protocol.EntityID) {
	s.cue(at, func() { s.send(protocol.CmdAttackMove, who, x, z, u...) })
}

func (s *set) move(at float64, who protocol.PlayerID, x, z float64, u ...protocol.EntityID) {
	s.cue(at, func() { s.send(protocol.CmdMove, who, x, z, u...) })
}

// orbit is the orbital layer's height over the set.
func (s *set) orbit() float64 { return sim.OrbitRadius(s.w.Bodies[0]) - s.R }

func cat(l ...[]protocol.EntityID) (out []protocol.EntityID) {
	for _, x := range l {
		out = append(out, x...)
	}
	return out
}

var shots = []shot{
	{"10-tanks", 4, 1, "desert", 0, "Bulwark  ·  Skimmer", func(s *set) {
		a := s.lay(defs.VehicleTank, s.me, 30, 6, 0, 0, -15, 16, 60)
		sc := s.lay(defs.VehicleScout, s.me, 3, 3, -30, -52, -10, 9, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 30, 6, 74, 0, 15, 16, -60)
		s.tough(3, a[:12]...)
		s.tough(1.5, b...)
		s.attack(0.05, s.me, 200, 0, a...)
		s.move(1.6, s.me, 60, -50, sc...)
		s.attack(0.05, s.enemy, -100, 0, b...)
		s.film.Pre = 2.4
		s.clear(20, -20, 85)
		s.sun(-0.6, 0.42, -0.5)
		s.film.Cam = s.path(key{0, -38, 13, -62, 26, 2, 0, 40}, key{2.4, -14, 17, -72, 38, 2, 2, 38})
	}},
	{"11-bots", 4, 2, "ice", 0, "Scrapper  ·  Arclight", func(s *set) {
		s.rich()
		a := s.lay(defs.BotRaider, s.me, 80, 12, -10, 0, -8, 9, 60)
		z := s.lay(defs.BotTesla, s.me, 8, 8, 6, 0, -8, 13, 60)
		b := s.lay(defs.BotRaider, s.enemy, 110, 12, 58, 0, 8, 9, -60)
		s.tough(6, z...)
		s.tough(2, cat(a, b)...)
		s.attack(0.05, s.me, 200, 0, append(a, z...)...)
		s.attack(0.05, s.enemy, -100, 0, b...)
		s.film.Pre = 1.0
		s.clear(10, -20, 70)
		s.film.Cam = s.path(key{0, 2, 12, -56, 22, 2, 4, 44}, key{2.4, 16, 17, -62, 34, 1, 4, 40})
	}},
	{"12-firecrackers", 4, 3, "savanna", 0, "Firecracker", func(s *set) {
		a := s.lay(defs.BotBomb, s.me, 40, 8, -34, 0, -9, 8, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 24, 6, 44, 0, 14, 15, -60)
		s.tough(8, a...)
		s.attack(0.05, s.me, 90, 0, a...)
		_ = b
		s.film.Pre = 0.6
		s.clear(20, -10, 70)
		s.film.Cam = s.path(key{0, -22, 9, -40, 14, 2, 0, 46}, key{1.2, 6, 14, -52, 40, 2, 0, 42}, key{2.4, 18, 18, -62, 50, 3, 0, 42})
	}},
	{"13-rippers", 4, 4, "volcanic", 0, "Ripper  ·  Kiln", func(s *set) {
		a := s.lay(defs.VehicleRaider, s.me, 30, 10, -8, 0, -11, 11, 60)
		k := s.lay(defs.VehicleInferno, s.me, 5, 5, 28, 0, -11, 20, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 24, 6, 56, 0, 14, 16, -60)
		s.tough(5, k...)
		s.tough(3, a...)
		s.tough(2.5, b...)
		s.attack(0.05, s.me, 200, 0, cat(a, k)...)
		s.attack(0.05, s.enemy, -100, 0, b...)
		s.film.Pre = 1.8
		s.clear(30, -20, 70)
		s.sun(-0.7, 0.4, -0.3)
		s.film.Cam = s.path(key{0, 4, 11, -56, 36, 1, 0, 42}, key{2.4, 22, 13, -52, 46, 1, 2, 40})
	}},
	{"14-lobbers", 4, 5, "taiga", 0, "Lobber  ·  Siegebreaker", func(s *set) {
		a := s.lay(defs.BotHeavy, s.me, 32, 8, -30, 0, -12, 12, 60)
		m := s.lay(defs.VehicleMortar, s.me, 6, 6, -10, 0, -12, 18, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 48, 8, 84, 0, 13, 13, -60)
		s.tough(2, b...)
		s.tough(8, m...)
		s.tough(2, a...)
		s.attack(0.05, s.me, 95, 0, cat(a, m)...)
		s.film.Pre = 1.4
		s.clear(20, 0, 95)
		s.film.Cam = s.path(key{0, -66, 24, -70, 14, 14, 4, 46}, key{2.4, -40, 40, -84, 46, 8, 2, 44})
	}},
	{"15-heavies", 6, 6, "meadow", 0, "Mauler  ·  Warhammer  ·  Juggernaut", func(s *set) {
		fl := s.lay(defs.VehicleFlame, s.me, 4, 4, 18, 0, -20, 26, 60)
		w := s.lay(defs.VehicleAssault, s.me, 10, 5, -14, 0, -19, 19, 60)
		m := s.lay(defs.BotAssault, s.me, 12, 6, 2, 0, -44, 16, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 48, 8, 60, 0, 14, 14, -60)
		t := s.lay(defs.VehicleAssault, s.enemy, 8, 8, 150, 0, 14, 18, -60)
		s.tough(3, w...)
		s.tough(12, fl...)
		s.tough(3, m...)
		s.tough(5, b...)
		s.attack(0.05, s.me, 200, 0, cat(fl, w, m)...)
		s.attack(0.05, s.enemy, -100, 0, cat(b, t)...)
		s.film.Pre = 1.6
		s.clear(20, -20, 95)
		s.sun(-0.6, 0.42, -0.4)
		s.film.Cam = s.path(key{0, 64, 13, -70, 14, 5, 0, 44}, key{1.8, 40, 17, -80, 26, 3, 0, 42}, key{3.6, 0, 24, -88, 42, 2, 2, 42})
	}},
	{"16-longshots", 4, 7, "tundra", 0, "Longshot", func(s *set) {
		a := s.lay(defs.BotSniper, s.me, 10, 5, -70, 0, -14, 13, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 30, 10, 95, 0, 14, 12, -60)
		for i, id := range a {
			s.w.Unit(id).Hold(5.0 + 0.23*float64((i*7)%10))
		}
		s.attack(0.05, s.me, -40, 0, a...)
		_ = b
		s.film.Pre = 4.9
		s.clear(-40, 0, 80)
		s.film.Cam = s.chase(a, 1, key{0, -30, 15, -26, 34, 0, 8, 38}, key{2.4, -24, 13, -22, 40, 0, 8, 34})
	}},
	{"17-towers", 6, 8, "savanna", 0, "Laser towers  ·  Artillery  ·  Ballista", func(s *set) {
		s.rich()
		for i := range 3 {
			s.put(defs.DefenseTurret, s.me, 0, float64(i)*34-34, 60, 0)
		}
		s.put(defs.AdvTurret, s.me, -16, -14, 60, 0)
		s.put(defs.AdvTurret, s.me, -16, 22, 60, 0)
		s.put(defs.Artillery, s.me, -44, -22, 60, 0)
		s.put(defs.Artillery, s.me, -44, 14, 60, 0)
		s.put(defs.MissileTower, s.me, -40, 48, 60, 0)
		s.put(defs.MissileTower, s.me, -66, -4, 60, 0)
		b := s.lay(defs.VehicleTank, s.enemy, 60, 10, 92, 0, 13, 13, -60)
		s.tough(3, b...)
		s.attack(0.05, s.enemy, -20, 0, b...)
		s.film.Pre = 2.2
		s.clear(10, 0, 110)
		s.film.Cam = s.path(key{0, -98, 40, -62, 30, 4, 8, 44}, key{3.6, -46, 30, -96, 58, 2, 2, 42})
	}},
	{"20-dogfight", 4, 1, "meadow", 0, "Kite  ·  Falcon", func(s *set) {
		a := s.lay(defs.AirFighter, s.me, 14, 7, -60, 0, -16, 15, 60)
		f := s.lay(defs.AdvAirFighter, s.me, 5, 5, -40, 0, -16, 18, 60)
		b := s.lay(defs.AirFighter, s.enemy, 34, 7, 130, 0, 18, 15, -60)
		s.attack(0.05, s.me, 260, 0, cat(a, f)...)
		s.attack(0.05, s.enemy, -200, 0, b...)
		s.tough(4, f...)
		s.film.Pre = 0.4
		s.film.Cam = s.chase(f, 0.5, key{0, -34, 17, -22, 30, -8, 4, 50}, key{2.4, -20, 13, -34, 34, -8, 6, 46})
	}},
	{"21-bombers", 4, 9, "desert", 0, "Anvil  ·  Stormcrow", func(s *set) {
		s.rich()
		a := s.lay(defs.AdvAirBomber, s.me, 5, 5, -70, 0, -16, 34, 60)
		c := s.lay(defs.AirBomber, s.me, 10, 5, -120, 0, -22, 22, 60)
		b := s.lay(defs.VehicleTank, s.enemy, 70, 10, -10, 0, 13, 13, -60)
		s.attack(0.05, s.me, 60, 0, cat(a, c)...)
		_ = b
		s.film.Pre = 1.0
		s.clear(20, -30, 90)
		s.film.Cam = s.chase(a, 0.8, key{0, -46, 20, -44, 30, -44, 10, 54}, key{2.4, -20, 22, -62, 36, -46, 8, 52})
	}},
	{"22-gunships", 4, 10, "jungle", 0, "Vulture  ·  Needler  ·  Skyhook", func(s *set) {
		s.rich()
		a := s.lay(defs.AirGunship, s.me, 14, 7, -80, 0, -18, 18, 60)
		b := cat(s.lay(defs.VehicleAA, s.enemy, 6, 6, 40, 0, 13, 15, -60), s.lay(defs.BotAA, s.enemy, 12, 6, 24, 0, 9, 13, -60), s.lay(defs.VehicleTank, s.enemy, 12, 6, 62, 0, 13, 15, -60))
		s.put(defs.AATurret, s.enemy, 80, -34, 0, 0)
		s.put(defs.AATurret, s.enemy, 80, 34, 0, 0)
		s.put(defs.AdvAATurret, s.enemy, 96, 0, 0, 0)
		s.attack(0.05, s.me, 60, 0, a...)
		_ = b
		s.tough(14, a...)
		s.film.Pre = 1.0
		s.clear(40, -10, 90)
		s.film.Cam = s.path(key{0, -86, 104, -52, 26, 48, 4, 50}, key{2.4, -46, 104, -80, 44, 50, 4, 50})
	}},
	{"23-ships", 4, 1, "sea", 0, "Cutlass  ·  Sentinel  ·  Minnow", func(s *set) {
		a := s.lay(defs.NavalDestroyer, s.me, 6, 3, -60, 0, -34, 34, 60)
		f := s.lay(defs.NavalFrigate, s.me, 6, 3, -30, 0, -90, 30, 60)
		m := s.lay(defs.NavalScout, s.me, 4, 4, -10, 0, -20, 22, 60)
		b := cat(s.lay(defs.NavalDestroyer, s.enemy, 8, 4, 96, 0, 30, 30, -60), s.lay(defs.NavalFrigate, s.enemy, 6, 3, 66, 0, 20, 28, -60))
		s.tough(3, cat(a, f, m)...)
		s.tough(2, b...)
		s.attack(0.05, s.me, 200, 0, cat(a, f, m)...)
		s.attack(0.05, s.enemy, -200, 0, b...)
		s.film.Pre = 3
		s.sun(-0.6, 0.3, 0.4)
		s.film.Cam = s.chase(a[:3], 1, key{0, 26, 12, -62, 26, 2, 0, 44}, key{2.4, 14, 17, -76, 40, 1, 0, 42})
	}},
	{"24-dreadnoughts", 4, 1, "sea", 0, "Dreadnought  ·  Tempest", func(s *set) {
		a := s.lay(defs.NavalBattleship, s.me, 2, 2, -20, 0, -50, 56, 60)
		t := s.lay(defs.NavalMissile, s.me, 3, 3, -64, 0, -50, 46, 60)
		b := cat(s.lay(defs.NavalDestroyer, s.enemy, 9, 3, 110, 0, 30, 34, -60), s.lay(defs.NavalBattleship, s.enemy, 2, 2, 200, 0, 30, 60, -60))
		s.tough(8, cat(a, t)...)
		s.tough(2, b...)
		s.attack(0.05, s.me, 260, 0, cat(a, t)...)
		s.attack(0.05, s.enemy, -200, 0, b...)
		s.film.Pre = 3.3
		s.sun(-0.55, 0.34, -0.5)
		s.film.Cam = s.chase(a, 1, key{0, 24, 14, -84, -8, 7, 0, 44}, key{2.4, -22, 26, -96, 30, 3, 0, 42})
	}},
	{"25-orbit", 4, 2, "meadow", 0, "Orbital fighter  ·  Orbital transport", func(s *set) {
		a := s.lay(defs.OrbitalFighter, s.me, 14, 7, -40, 0, -18, 17, 60)
		tr := s.lay(defs.OrbitalTransport, s.me, 4, 4, -66, 0, -20, 24, 60)
		b := cat(s.lay(defs.OrbitalFighter, s.enemy, 21, 7, 80, 0, 18, 17, -60), s.lay(defs.OrbitalLander, s.enemy, 4, 4, 140, 0, 18, 28, -60))
		s.attack(0.05, s.me, 300, 0, a...)
		s.move(0.05, s.me, 300, 0, tr...)
		s.attack(0.05, s.enemy, -200, 0, b...)
		s.tough(6, a...)
		s.tough(2, b...)
		s.film.Pre = 0.5
		h := s.orbit()
		s.sun(-0.5, 0.7, -0.5)
		s.film.Cam = s.path(key{0, -72, h + 44, -40, 30, h - 34, 14, 52}, key{2.4, -30, h + 42, -62, 52, h - 40, 12, 50})
	}},
	{"26-satellites", 4, 3, "meadow", 0, "Laser satellite  ·  Skylance", func(s *set) {
		s.rich()
		h := s.orbit()
		a := s.lay(defs.OrbitalLaser, s.enemy, 7, 7, 10, 0, 18, 30, -60)
		s.tough(1.6, a...)
		for i := range 24 {
			id := s.put(defs.OrbitTurret, s.me, -36+float64(i%6)*17, float64(i/6)*26-40, 60, 0)
			s.w.Unit(id).Hold(0.6 + 0.17*float64((i*11)%14))
		}
		s.attack(0.05, s.enemy, 0, 0, a...)
		s.film.Pre = 1.0
		s.clear(0, -20, 80)
		s.sun(-0.5, 0.6, -0.5)
		s.film.Cam = s.path(key{0, -46, h + 40, -66, 10, h - 30, 0, 52}, key{2.4, -20, h + 40, -80, 10, h - 28, 0, 52})
	}},
	{"30-silo", 4, 6, "meadow", 0, "Doomsday silo", func(s *set) {
		a := s.put(defs.NukeLauncher, s.me, 0, 0, 0, -60)
		s.put(defs.NukeLauncher, s.me, -46, 26, 0, -60)
		s.put(defs.AntiNuke, s.me, 44, 22, 0, -60)
		s.put(defs.AdvRadar, s.me, 80, 60, 0, -60)
		s.w.Unit(a).Ammo = 1
		s.cue(1.55, func() {
			s.send(protocol.CmdSpecial, s.me, 330, 240, a)
		})
		s.film.Pre = 1
		s.clear(0, -30, 75)
		s.sun(-0.7, 0.2, 0.5)
		s.film.Cam = s.path(key{0, -34, 5, -58, 0, 12, 0, 40}, key{1.2, -30, 5, -56, 0, 16, 0, 42}, key{2.4, -27, 5, -55, 3, 62, 2, 50})
	}},
	{"40-colossus", 6, 7, "meadow", 0, "Colossus", func(s *set) {
		id := s.put(defs.BotTitan, s.me, -62, 0, 80, 0)
		s.put(defs.AdvVehicleFactory, s.enemy, 62, 34, 0, 0)
		b := s.lay(defs.VehicleTank, s.enemy, 32, 8, -8, 0, 14, 15, -60)
		c := s.lay(defs.BotRaider, s.enemy, 40, 10, -26, 0, -7, 9, -60)
		s.w.Unit(id).Hold(2.0)
		s.move(0.05, s.me, 90, 0, id)
		s.attack(0.05, s.enemy, -50, 0, cat(b, c)...)
		s.film.Pre = 0.4
		s.film.Speed = func(t float64) float64 {
			if t < 1.75 {
				return ramp(t, 1.35, 1.75, 1, 0.45)
			}
			return ramp(t, 2.1, 3, 0.45, 1)
		}
		s.clear(0, -40, 110)
		s.sun(-0.45, 0.42, -0.5)
		s.film.Cam = s.path(key{0, 22, 8, -74, -38, 18, 0, 50}, key{1.6, 26, 16, -96, -26, 14, 0, 46}, key{3.6, 30, 26, -120, -14, 8, 0, 44})
	}},
	{"41-behemoth", 4, 8, "desert", 0, "Behemoth", func(s *set) {
		a := s.lay(defs.VehicleTitan, s.me, 2, 2, -40, 0, -20, 74, 60)
		t := s.lay(defs.VehicleTank, s.me, 14, 7, 0, 0, -90, 18, 60)
		b := s.lay(defs.VehicleAssault, s.enemy, 40, 8, 120, 0, 18, 19, -60)
		s.attack(0.05, s.me, 260, 0, cat(a, t)...)
		s.attack(0.05, s.enemy, -200, 0, b...)
		s.film.Pre = 2.8
		s.clear(0, -20, 110)
		s.sun(-0.5, 0.35, -0.6)
		s.film.Cam = s.chase(a[:1], 1, key{0, 70, 6, -50, 4, 14, 0, 46}, key{2.4, 48, 10, -78, 14, 12, 4, 44})
	}},
	{"42-thunderhead", 4, 9, "savanna", 0, "Thunderhead", func(s *set) {
		s.rich()
		a := s.lay(defs.AirTitan, s.me, 4, 2, -60, 0, -70, 78, 60)
		b := s.lay(defs.VehicleAssault, s.enemy, 48, 8, 20, 0, 17, 18, -60)
		s.attack(0.05, s.me, 200, 0, a...)
		_ = b
		s.film.Pre = 0.9
		s.clear(40, -30, 120)
		s.sun(-0.3, 0.26, 0.8)
		s.film.Cam = s.path(key{0, 78, 26, -118, -10, 48, 10, 54}, key{2.4, 60, 32, -128, 14, 44, 10, 50})
	}},
	{"50-horde", 6, 5, "horde", 0, "", func(s *set) {
		s.film.Shake = 0.4
		s.film.Texts = []client.FilmText{{Text: "ONE THOUSAND MACHINES", X: 0.5, Y: 0.2, Size: 40, Space: 0.55, Weight: 0.1, In: 0.3, Out: 3.3, Fade: 0.45, SpreadOut: 0.012}}
		s.film.Pre = 5
		s.sun(-0.5, 0.5, -0.5)
		s.film.Cam = s.path(key{0, -96, 34, -96, 16, 2, 0, 50}, key{1.8, -50, 62, -128, 10, 0, 0, 50}, key{3.6, 0, 112, -176, 4, 0, 0, 52})
	}},
	{"51-nuke", 10, 5, "horde", 0, "", func(s *set) {
		a := s.put(defs.NukeLauncher, s.me, -330, 120, 0, 0)
		s.w.Unit(a).Ammo = 1
		s.cue(0, func() { s.send(protocol.CmdSpecial, s.me, 40, 20, a) })
	fall: // play the battle until the missile is about to come down
		for range 90 * sim.TickRate {
			s.game.Step(nil)
			for _, p := range s.w.Projectiles {
				if p.From.ID == defs.NukeLauncher && p.ToAim > 0 && p.ToAim-p.Age < 46 {
					break fall
				}
			}
		}
		s.sun(-0.5, 0.5, -0.5)
		s.film.Speed = func(t float64) float64 { return ramp(t, 2.3, 3.0, 1, 0.62) }
		s.film.Shake = 1.6
		s.film.White = 0.55
		s.film.Cam = s.path(key{0, -30, 74, -172, 14, 42, 10, 54}, key{2.4, -14, 84, -200, 28, 34, 14, 54}, key{6, 6, 118, -262, 38, 50, 18, 54})
	}},
}

// stageHordeShot has two armies of a thousand in all marching into each other.
func stageHordeShot(w *sim.World, side int) (*horde.Battle, error) {
	k, err := horde.Find("tiny")
	if err != nil {
		return nil, err
	}
	return horde.Stage(w, k, side)
}

var _ = math.Pi
var _ client.FilmText
var _ mathx.Vec3
