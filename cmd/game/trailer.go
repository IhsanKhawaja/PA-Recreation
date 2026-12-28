package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The trailer: every shot is staged here and filmed by client/film.go, one
// shot to a run (scripts/trailer.sh runs them all).
var (
	filmName  = flag.String("film", "", "film this shot of the trailer ('list': print them all)")
	filmOut   = flag.String("film-out", ".", "with -film: folder for NAME.mp4 (or, with -film-png, pictures)")
	filmPNG   = flag.Bool("film-png", false, "with -film: pictures instead of a video")
	filmStep  = flag.Int("film-step", 1, "with -film: draw only every Nth frame")
	filmSize  = flag.String("film-size", "1920x1080", "with -film: the picture's size")
	filmFrom  = flag.Float64("film-from", 0, "with -film: draw nothing before this second")
	filmTo    = flag.Float64("film-to", 0, "with -film: draw nothing from this second on")
	filmEnc   = flag.String("film-encoder", "-c:v libx264 -preset veryfast -crf 11 -g 60", "with -film: ffmpeg's video options")
	filmScale = flag.Float64("film-scale", 2, "with -film: scene pixels drawn per picture pixel, each way")
	filmSnd   = flag.String("film-sounds", "", "write the sound effects to this folder and quit")
	filmQual  = flag.String("film-look", "high", "with -film: graphics quality")
)

const filmFPS = 120

// beat is the length everything is cut to: 100 to the minute, 72 frames.
const beat = 0.6

// set is a stage with a film camera.
type set struct {
	*stage
	R    float64 // the ground's height in the middle
	film *client.Film
	cues []cue
	td   protocol.TerrainData
	surf *lookgen.Surface
}

// cue is something that happens at a game time, counted from when the shot was staged.
type cue struct {
	at float64
	do func()
}

// cued plays the cues as the game's ticks pass.
type cued struct {
	client.Sim
	s    *set
	tick int
	cmds []protocol.Command
	each func(tick int) []protocol.Command
}

func (c *cued) Step(cmds []protocol.Command) {
	c.tick++
	t := float64(c.tick) / sim.TickRate
	c.cmds = append(c.cmds[:0], cmds...)
	for i := range c.s.cues {
		if q := &c.s.cues[i]; q.do != nil && t >= q.at {
			q.do()
			q.do = nil
		}
	}
	if c.each != nil {
		c.cmds = append(c.cmds, c.each(c.tick)...)
	}
	c.Sim.Step(c.cmds)
}

func (s *set) cue(at float64, do func()) { s.cues = append(s.cues, cue{at, do}) }

// tell gives an order from inside a cue.
func (s *set) tell(c protocol.Command) {
	g := s.game.(*cued)
	g.cmds = append(g.cmds, c)
}

func (s *set) send(kind protocol.CommandKind, owner protocol.PlayerID, x, z float64, ids ...protocol.EntityID) {
	s.tell(protocol.Command{Player: owner, Kind: kind, Units: ids, Body: 1, Pos: s.dir(x, z).Scale(s.w.Bodies[0].Radius)})
}

// p is a point h over the level of the middle of the set.
func (s *set) p(x, h, z float64) mathx.Vec3 { return s.dir(x, z).Scale(s.R + h) }

// lay puts a block of units down: n of them in rows of w, dx and dz apart, the
// first row at x, facing (fx, fz) as seen from each.
func (s *set) lay(def protocol.DefID, who protocol.PlayerID, n, w int, x, z, dx, dz, face float64) (ids []protocol.EntityID) {
	for i := range n {
		row, col := i/w, i%w
		jx, jz := jitter(i, 1)*0.22*math.Abs(dx), jitter(i, 2)*0.22*math.Abs(dz)
		px, pz := x+float64(row)*dx+jx, z+(float64(col)-float64(w-1)/2)*dz+jz
		ids = append(ids, s.put(def, who, px, pz, px+face, pz))
	}
	return ids
}

func jitter(i, k int) float64 {
	s := math.Sin(float64(i)*127.1+float64(k)*311.7) * 43758.5453
	return 2*(s-math.Floor(s)) - 1
}

func (s *set) tough(k float64, ids ...protocol.EntityID) {
	for _, id := range ids {
		if u := s.w.Unit(id); u != nil {
			u.Health *= k
		}
	}
}

// rich gives both players energy to shoot with.
func (s *set) rich() {
	for _, p := range []protocol.PlayerID{s.me, s.enemy} {
		for i := range 8 {
			s.put(defs.EnergyStorage, p, -480+float64(i)*24, 480+40*float64(p), 0, 0)
			s.put(defs.AdvPlant, p, -480+float64(i)*30, 620+30*float64(p), 0, 0)
		}
		s.w.Player(p).Energy.Stored = 200000
	}
}

// clear keeps plants and rocks away from around a point.
func (s *set) clear(x, z, r float64) {
	s.film.Clear = append(s.film.Clear, client.FilmSpot{At: s.p(x, 0, z), R: r})
}

func (s *set) sun(x, h, z float64) {
	d := s.r.Scale(x).Add(s.up.Scale(h)).Add(s.f.Scale(z)).Norm()
	client.LookSunDir = &d
}

// key is a place for the camera at a time, in the set's x, height, z.
type key struct {
	t          float64
	x, h, z    float64
	tx, th, tz float64
	fov        float64
}

// path flies the camera through keys on a smooth curve, already moving at the
// first and still moving at the last.
func (s *set) path(ks ...key) func(client.FilmView, float64, float64) client.FilmCam {
	return func(v client.FilmView, t, _ float64) client.FilmCam {
		k := at(ks, t)
		return client.FilmCam{Eye: s.p(k.x, k.h, k.z), To: s.p(k.tx, k.th, k.tz), Fov: k.fov}
	}
}

func at(ks []key, t float64) key {
	if len(ks) == 1 {
		return ks[0]
	}
	i := 0
	for i+2 < len(ks) && t > ks[i+1].t {
		i++
	}
	a, b := ks[i], ks[i+1]
	u := mathx.Clamp((t-a.t)/(b.t-a.t), 0, 1)
	// Hermite, with the slopes of a Catmull-Rom spline over uneven times.
	get := func(f func(key) float64) float64 {
		slope := func(j int) float64 {
			lo, hi := max(0, j-1), min(len(ks)-1, j+1)
			return (f(ks[hi]) - f(ks[lo])) / (ks[hi].t - ks[lo].t)
		}
		d := b.t - a.t
		m0, m1 := slope(i)*d, slope(i+1)*d
		u2, u3 := u*u, u*u*u
		return (2*u3-3*u2+1)*f(a) + (u3-2*u2+u)*m0 + (-2*u3+3*u2)*f(b) + (u3-u2)*m1
	}
	return key{t, get(func(k key) float64 { return k.x }), get(func(k key) float64 { return k.h }), get(func(k key) float64 { return k.z }),
		get(func(k key) float64 { return k.tx }), get(func(k key) float64 { return k.th }), get(func(k key) float64 { return k.tz }), get(func(k key) float64 { return k.fov })}
}

// chase flies along with units: the keys are relative to their middle, which
// the camera follows a little late, like someone would.
func (s *set) chase(ids []protocol.EntityID, lag float64, ks ...key) func(client.FilmView, float64, float64) client.FilmCam {
	var mid, vel mathx.Vec3
	on := false
	return func(v client.FilmView, t, dt float64) client.FilmCam {
		if m, ok := v.Mean(ids); ok {
			if !on || dt == 0 {
				mid, on = m, true
			} else { // a critically damped spring
				w := 2 / lag
				acc := m.Sub(mid).Scale(w * w).Sub(vel.Scale(2 * w))
				vel = vel.Add(acc.Scale(dt))
				mid = mid.Add(vel.Scale(dt))
			}
		}
		k := at(ks, t)
		up := mid.Norm()
		r := s.r.ProjectOnPlane(up).Norm()
		f := s.f.ProjectOnPlane(up)
		f = f.Sub(r.Scale(f.Dot(r))).Norm()
		put := func(x, h, z float64) mathx.Vec3 { return mid.Add(r.Scale(x)).Add(up.Scale(h)).Add(f.Scale(z)) }
		return client.FilmCam{Eye: put(k.x, k.h, k.z), To: put(k.tx, k.th, k.tz), Up: up, Fov: k.fov}
	}
}

// shot is one cut of the trailer.
type shot struct {
	name  string
	beats float64
	seed  uint64
	biome string // where: a biome, "sea", or "" for where the game starts
	nth   int
	names string // the units to know it by
	run   func(s *set)
}

func caption(s string) []client.FilmText {
	if s == "" {
		return nil
	}
	return []client.FilmText{{Text: strings.ToUpper(s), X: 0.052, Y: 0.9365, Left: true, Size: 23, Space: 0.16, Weight: 0.115, In: 0.12, Fade: 0.28, Alpha: 0.92}}
}

const bars = 0.105 // 2.25 to 1

func runFilm() bool {
	if *filmSnd != "" {
		if err := client.FilmSounds(*filmSnd); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return true
	}
	if *filmName == "" {
		return false
	}
	if *filmName == "list" {
		for _, x := range shots {
			fmt.Println(x.name, math.Round(x.beats*beat*filmFPS))
		}
		return true
	}
	var x *shot
	for i := range shots {
		if shots[i].name == *filmName {
			x = &shots[i]
		}
	}
	if x == nil {
		fmt.Fprintf(os.Stderr, "film: no shot %q\n", *filmName)
		os.Exit(2)
	}
	w, h := 0, 0
	fmt.Sscanf(*filmSize, "%dx%d", &w, &h)

	*landingFlag = x.name == "02-commander"
	world, game, terrain := newGame(x.seed, false, false, true)
	td, _ := homeTerrain(terrain)
	surf := lookgen.NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), false, 2)
	var where, toward mathx.Vec3
	switch x.biome {
	case "horde": // below
	case "sea":
		where, toward = openSea(td), mathx.V3(0, 1, 0)
	case "":
		toward = mathx.V3(0.3, 1, 0.2)
		if z := world.Snapshot().Landing.Zones; len(z) > 0 {
			where = z[0].Spot.Norm()
		} else {
			where = world.Unit(world.Players[0].Commander).Pos.Norm()
		}
	default:
		reach := 105.0
		if x.biome == "jungle" && x.name < "07" {
			reach = 60
		}
		where, toward = surf.Site(x.biome, reach, x.nth)
		if where == (mathx.Vec3{}) {
			fmt.Fprintf(os.Stderr, "film: seed %d has no %s\n", x.seed, x.biome)
			os.Exit(2)
		}
	}
	var battle client.Sim
	if x.biome == "horde" {
		b, err := stageHordeShot(world, 500)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		battle, where, toward = b, b.Center, b.Center.Cross(b.Along)
	}
	up := where.Norm()
	r, _, f := client.LookFrame(up, toward)
	r = r.Scale(-1) // x to the right for a camera that looks along z
	s := &set{td: td, surf: surf}
	c := &cued{Sim: game, s: s}
	if battle != nil {
		c.Sim = battle
	}
	s.stage = &stage{w: world, game: c, up: up, r: r, f: f, me: world.Players[0].ID, enemy: world.Players[1].ID}
	b := world.Bodies[0]
	if x.biome != "" && x.biome != "horde" { // the commanders stay out of it, behind the planet
		for i, pl := range world.Players {
			far, best := 0, 2.0
			for c, d := range td.Cells {
				if q := d.Dot(up) + 0.02*float64(i*(c%7)); !td.Water[c] && q < best {
					far, best = c, q
				}
			}
			if u := world.Unit(pl.Commander); u != nil {
				u.Pos, u.Cell = td.Cells[far].Scale(td.Heights[far]), int32(far)
			}
		}
	}
	s.R = max(b.Terrain.HeightAt(up), b.Terrain.SeaLevel)
	s.film = &client.Film{Name: x.name, Secs: x.beats * beat, FPS: filmFPS, Step: *filmStep, From: *filmFrom, To: *filmTo, Encoder: *filmEnc,
		Bars: bars, Texts: caption(x.names), Sway: 1, Shake: 1}
	s.sun(-0.55, 0.62, -0.35)
	fmt.Printf("film %s: air at %.0f, orbit at %.0f, ground %.0f over 500\n", x.name, td.AirAltitude, s.orbit(), s.R-500)
	x.run(s)
	s.film.Out = *filmOut
	if !*filmPNG {
		s.film.Out += "/" + x.name + ".mp4"
	}
	s.film.Events = *filmOut + "/" + x.name + ".events"
	cfg := client.Config{Width: int32(w), Height: int32(h), Title: "Orbitfall", TickRate: sim.TickRate, Clean: !s.film.UI,
		Look: *filmQual, LookScale: *filmScale, Film: s.film, DemoSunAngle: -1}
	client.New(cfg, c, terrain, hordeCatalog(world.DefCatalog())).Run()
	return true
}
