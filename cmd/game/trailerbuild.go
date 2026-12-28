package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The trailer's building scenes: the real panels, orders given by a hand.

// playing makes the shot one of the game being played: panels, no bars.
func (s *set) playing() {
	s.film.UI, s.film.Bars, s.film.Sway, s.film.Shake = true, 0, 0.25, 0.3
}

// flat says where a point is on the set.
func (s *set) flat(p mathx.Vec3) (x, z float64) {
	d := p.Norm()
	return d.Dot(s.r) / d.Dot(s.up) * s.R, d.Dot(s.f) / d.Dot(s.up) * s.R
}

// spots are the metal spots nearest to a point on the set.
func (s *set) spots(x, z float64, n int) (out []mathx.Vec3) {
	at := s.dir(x, z)
	for _, c := range s.td.MetalSpots {
		out = append(out, s.td.Cells[c])
	}
	slices.SortFunc(out, func(a, b mathx.Vec3) int {
		if a.Dot(at) > b.Dot(at) {
			return -1
		}
		return 1
	})
	return out[:n]
}

func ramp(t, a, b, from, to float64) float64 {
	u := mathx.Clamp((t-a)/(b-a), 0, 1)
	return from + (to-from)*u*u*(3-2*u)
}

func init() {
	shots = append([]shot{
		{"01-planet", 8, 9, "meadow", 0, "", func(s *set) {
			s.film.FadeIn, s.film.Sway = 1.6, 0.2
			s.sun(0.94, 0.05, 0.6)
			s.film.Texts = []client.FilmText{{Text: "ONE SMALL PLANET", X: 0.5, Y: 0.5, Size: 40, Space: 0.55, Weight: 0.1, In: 1.5, Out: 4.4, Fade: 0.6, SpreadOut: 0.012}}
			s.film.Cam = func(_ client.FilmView, t, _ float64) client.FilmCam {
				u := t / 4.8
				a := (-0.34 + 0.2*u) * math.Pi
				d := 1500 - 260*u
				dir := s.r.Scale(math.Sin(a)).Add(s.up.Scale(0.16)).Sub(s.f.Scale(math.Cos(a))).Norm()
				side := s.up.Cross(dir).Norm()
				return client.FilmCam{Eye: dir.Scale(d), To: side.Scale(-150).Add(s.up.Scale(170)), Up: s.up, Fov: 40}
			}
		}},
		{"02-commander", 6, 1, "", 0, "", func(s *set) {
			x, z := 0.0, 0.0
			s.cue(1.2, func() {
				z0 := s.w.Snapshot().Landing.Zones[0]
				s.tell(protocol.Command{Player: z0.Player, Kind: protocol.CmdLand, Body: z0.Body, Pos: z0.Spot})
			})
			s.clear(x, z, 60)
			s.sun(-0.6, 0.3, 0.45)
			s.film.Shake = 1.5
			s.film.Texts = append(s.film.Texts, client.FilmText{Text: "ONE COMMANDER", X: 0.5, Y: 0.5, Size: 40, Space: 0.55, Weight: 0.1, In: 0.15, Out: 1.25, Fade: 0.3, SpreadOut: 0.012})
			s.film.Cam = s.path(key{0, -34, 7, -58, 0, 26, 0, 42}, key{1.2, -31, 6, -52, 0, 17, 0, 42}, key{3.6, -13, 5, -36, 0, 11, 0, 38})
		}},
		{"03-base", 10, 13, "", 0, "", func(s *set) {
			s.playing()
			com := s.w.Players[0].Commander
			s.film.Sel = []protocol.EntityID{com}
			sp := s.spots(0, 0, 3)
			var mid mathx.Vec3
			for _, p := range sp {
				mid = mid.Add(p)
			}
			mx, mz := s.flat(mid.Norm())
			// look from the commander's far side toward the metal
			l := math.Hypot(mx, mz)
			ux, uz := mx/l, mz/l
			cam := func(back, h, side, to float64) key {
				return key{0, -ux*back - uz*side, h, -uz*back + ux*side, ux * to, 0, uz * to, 42}
			}
			a, b := cam(58, 78, 26, 26), cam(44, 62, 8, 36)
			b.t = 6
			s.film.Cam = s.path(a, b)
			s.film.Speed = func(t float64) float64 { return ramp(t, 1.8, 3, 1, 3.4) }
			// the plant goes beside the commander, away from the metal
			plant := s.dir(ux*30-uz*34, uz*30+ux*34)
			s.film.Hand = func(h *client.FilmHand) {
				h.Wait(0.25)
				h.Move(h.Tile(defs.MetalExtractor), 0)
				h.Wait(0.1)
				h.Click()
				h.Shift(true)
				h.Move(h.Spot(sp[0]), 0)
				h.Wait(0.14)
				h.Click()
				h.Move(h.Spot(sp[1]), 0)
				h.Wait(0.05)
				h.Click()
				h.Move(h.Spot(sp[2]), 0)
				h.Wait(0.04)
				h.Click()
				h.Wait(0.08)
				h.Move(h.Tile(defs.EnergyPlant), 0)
				h.Wait(0.08)
				h.Click()
				h.Move(h.Spot(plant), 0)
				h.Wait(0.16)
				h.Click()
				h.Shift(false)
				h.Wait(0.2)
				h.Move(h.Point(0.66, 0.44), 0.9)
				h.Rest()
			}
		}},
		{"04-factory", 8, 4, "jungle", 1, "", func(s *set) {
			s.playing()
			crew := s.crew()
			s.film.Sel = crew
			s.film.Cam = s.path(key{0, -14, 44, -62, 6, 0, 2, 44}, key{4.8, 14, 34, -60, 6, 5, 4, 42})
			s.film.Speed = func(t float64) float64 { return ramp(t, 1.5, 2.8, 1, 8) }
			spot := s.dir(4, 4)
			s.film.Hand = func(h *client.FilmHand) {
				h.Wait(0.12)
				h.Move(h.Tile(defs.VehicleFactory), 0.5)
				h.Wait(0.06)
				h.Click()
				h.Move(h.Spot(s.dir(12, -4)), 0.5)
				h.Wait(0.12)
				h.Move(h.Spot(spot), 0.22)
				h.Wait(0.08)
				h.Click()
				h.Wait(0.3)
				h.Move(h.Point(0.72, 0.62), 0.8)
				h.Rest()
			}
		}},
		{"05-queue", 8, 4, "jungle", 1, "", func(s *set) {
			s.playing()
			crew := s.crew()
			fac := s.put(defs.VehicleFactory, s.me, 4, 4, 4, -60)
			s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{fac}, Def: defs.VehicleTank, Count: 2},
				{Player: s.me, Kind: protocol.CmdAssist, Units: crew, Target: fac}})
			s.film.Pre = 1.2
			s.film.Cam = s.path(key{0, 40, 30, -56, 8, 3, 0, 42}, key{4.8, 26, 40, -72, 10, 0, -6, 42})
			s.film.Speed = func(t float64) float64 { return ramp(t, 2.6, 3.6, 1.2, 2.6) }
			s.film.Hand = func(h *client.FilmHand) {
				h.Wait(0.1)
				h.Move(h.Thing(fac), 0.45)
				h.Click()
				h.Wait(0.12)
				h.Move(h.Tile(defs.VehicleTank), 0)
				h.Wait(0.06)
				for range 5 {
					h.Click()
					h.Wait(0.015)
				}
				h.Move(h.Tile(defs.VehicleInferno), 0)
				h.Click()
				h.Click()
				h.Move(h.Spot(s.dir(34, -34)), 0)
				h.Wait(0.08)
				h.RightClick()
				h.Wait(0.25)
				h.Move(h.Point(0.6, 0.34), 0.8)
				h.Rest()
			}
		}},
		{"06-army", 8, 4, "jungle", 1, "", func(s *set) {
			s.playing()
			s.crew()
			s.put(defs.VehicleFactory, s.me, 4, 4, 4, -60)
			s.put(defs.BotFactory, s.me, -34, 34, 0, -60)
			s.lay(defs.VehicleTank, s.me, 32, 8, -6, -52, 14, 15, 60)
			s.lay(defs.BotRaider, s.me, 30, 10, 52, -52, 9, 11, 60)
			s.lay(defs.VehicleInferno, s.me, 8, 8, 72, -52, 14, 15, 60)
			s.clear(24, -52, 58)
			s.film.Cam = s.path(key{0, -50, 74, -128, 24, 0, -44, 44}, key{2.6, -46, 70, -124, 30, 0, -44, 44}, key{4.8, -20, 58, -120, 60, 0, -36, 44})
			s.film.Hand = func(h *client.FilmHand) {
				h.Move(h.Point(0.1, 0.24), 0.4)
				h.Wait(0.1)
				h.Drag(h.Point(0.86, 0.86), 0.95)
				h.Wait(0.14)
				h.Key(rl.KeyA)
				h.Wait(0.05)
				h.Move(h.Spot(s.dir(104, -26)), 0.5)
				h.Wait(0.1)
				h.RightClick()
				h.Wait(0.3)
				h.Move(h.Point(0.76, 0.42), 0.9)
				h.Rest()
			}
		}},
	}, append(shots, shot{"60-title", 10, 9, "meadow", 0, "", func(s *set) {
		s.film.WhiteIn, s.film.Fade, s.film.Sway = 1.1, 1.3, 0.15
		s.sun(0.9, 0.35, 0.72)
		s.film.Texts = []client.FilmText{
			{Text: "ORBITFALL", X: 0.5, Y: 0.37, Size: 124, Space: 0.34, Weight: 0.115, In: 0.75, Fade: 0.7, SpreadOut: 0.006, Rule: true},
			{Text: "A REAL-TIME STRATEGY GAME IN DEVELOPMENT", X: 0.5, Y: 0.525, Size: 24, Space: 0.32, Weight: 0.115, In: 1.7, Fade: 0.6, Alpha: 0.92},
			{Text: "EVERY MODEL, WORLD AND SOUND IS MADE IN CODE", X: 0.5, Y: 0.59, Size: 19, Space: 0.3, Weight: 0.12, In: 2.3, Fade: 0.6, Alpha: 0.8},
		}
		s.film.Cam = func(_ client.FilmView, t, _ float64) client.FilmCam {
			u := t / 6
			a := (0.18 + 0.07*u) * math.Pi
			d := 1330 + 90*u
			dir := s.r.Scale(math.Sin(a)).Add(s.up.Scale(0.1)).Sub(s.f.Scale(math.Cos(a))).Norm()
			return client.FilmCam{Eye: dir.Scale(d), To: s.up.Scale(690), Up: s.up, Fov: 40}
		}
	}})...)
}

// crew puts the builders and a small base down, the same in every shot here,
// and returns the builders.
func (s *set) crew() (ids []protocol.EntityID) {
	c := s.put(defs.Commander, s.me, -32, -6, 10, 8)
	ids = append(ids, c)
	for i, p := range [][2]float64{{-20, -20}, {-2, -30}, {-32, 14}, {-26, 28}} {
		ids = append(ids, s.put([]protocol.DefID{defs.BotFabricator, defs.VehicleFabricator}[i%2], s.me, p[0], p[1], 10, 8))
	}
	ids = append(ids, s.put(defs.BotFabricator, s.me, 20, -28, 10, 8))
	for i := range 3 {
		s.put(defs.EnergyPlant, s.me, -62-float64(i%2)*4, float64(i)*22-26, 0, 0)
	}
	s.put(defs.EnergyStorage, s.me, -86, 6, 0, 0)
	s.put(defs.MetalStorage, s.me, -86, -16, 0, 0)
	s.put(defs.MetalStorage, s.me, -104, -16, 0, 0)
	p := s.w.Player(s.me)
	p.Metal.Stored, p.Energy.Stored = 2600, 30000
	return ids
}
