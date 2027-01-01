package client

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Frame timing (cmd/game -perf): where every frame's time goes, so a slow
// battle can be put down to the simulation, to preparing the drawing or to
// the graphics card. Off, a lap costs one nil check.

// perfPart is a stretch of the frame loop, in the order they run.
type perfPart int

const (
	perfSim    perfPart = iota // a tick run in the frame, or waiting for one run ahead (stepper.go)
	perfNote                   // what changed between snapshots: effects, sounds, alerts, fog
	perfUnits                  // unit positions and animation
	perfInput                  // cursor, projection to the screen, orders
	perfQueue                  // instance matrices
	perfFlora                  // trees, rocks and grass
	perfFX                     // particles, wreckage, light
	perfShadow                 // shadow maps
	perfGround                 // sky, land, water
	perfBodies                 // unit draws
	perfCombat                 // beams, shots and particles
	perfMarks                  // selection rings, order lines, previews
	perfPost                   // clouds, air and the finishing passes
	perfMap                    // the minimap's picture
	perfHUD                    // icons, health bars and panels
	perfSwap                   // EndDrawing: raylib's last batch, and waiting for the graphics card
	perfRest                   // everything else
	numPerfParts
)

var perfNames = [numPerfParts]string{"simulation", "changes", "units", "input", "queue", "plants", "effects", "shadows", "ground", "models", "shots", "marks", "finish", "map", "panels", "present", "rest"}

type perfFrame struct {
	at    float64 // seconds since the first timed frame
	total float64 // ms
	parts [numPerfParts]float64
	heavy [numPerfParts]int // triangles sent in each part
	steps int               // sim ticks run in it
	scale float64           // High: scene pixels per window pixel, each way
	units, seen, wrecks, shots, puffs,
	draws, tris int
}

// timed reports whether the run times its frames and quits (Perf also
// carries the camera of an untimed staged battle).
func (c *PerfConfig) timed() bool { return c != nil && c.Seconds > 0 }

type perfMeter struct {
	from, last, first time.Time
	cur               perfFrame
	frames            []perfFrame
	warm              int
	sent              *int // triangles sent so far this frame, nil in Classic
	seen              int  // of them, already given to a part
	mem               runtime.MemStats
	ticks             []float64 // ms each tick took, wherever it ran
}

// PerfConfig is Config.Perf: a timed run.
type PerfConfig struct {
	Path    string  // the report goes here as well as to the terminal; "" = terminal only
	Seconds float64 // how long to time; 0 = only the camera below
	Label   string
	// Look is the direction the camera hangs in, and Dist how far out in body
	// radii; it sways a little, as a player's would. Zero = the player's own.
	Look mathx.Vec3
	Tilt mathx.Vec3 // which way is up on the screen
	Dist float64
	// Film moves through these distances instead, four seconds from each to
	// the next.
	Film []float64
	// Select keeps every own unit selected.
	Select bool
	// Skip leaves these PerfParts out of the picture, to find what they cost.
	Skip []string
}

// PerfParts is what PerfConfig.Skip can leave out. wide is the wide shadow
// map, glow the finish except its last step (its picture is not right, as the
// contact shadows are left over), map the drawing of the minimap's picture, which
// stays empty. Without units there are no wrecks either.
var PerfParts = []string{"shadows", "wide", "ground", "water", "plants", "units", "wrecks", "effects", "glow", "map", "fallout"}

// skips reports whether a timed run leaves part out of its frames.
func (a *App) skips(part string) bool {
	return a.cfg.Perf != nil && slices.Contains(a.cfg.Perf.Skip, part)
}

const filmLeg = 4.0 // seconds

const perfWarm = 30 // frames before the timing starts

func (p *perfMeter) lap(k perfPart) {
	if p == nil {
		return
	}
	now := time.Now()
	p.cur.parts[k] += now.Sub(p.last).Seconds() * 1000
	p.last = now
	if p.sent != nil {
		if *p.sent > p.seen {
			p.cur.heavy[k] += *p.sent - p.seen
		}
		p.seen = *p.sent
	}
}

// tick notes how long a tick took.
func (p *perfMeter) tick(r stepResult) {
	if p != nil && p.warm >= perfWarm {
		p.ticks = append(p.ticks, (r.step+r.shot)*1000)
	}
}

// perfFrame ends one frame's timing and starts the next. It reports whether
// the run is over.
func (a *App) perfFrame() bool {
	p := a.perf
	if p == nil {
		return false
	}
	p.lap(perfRest)
	c := &p.cur
	c.total = p.last.Sub(p.from).Seconds() * 1000
	c.units, c.shots = len(a.curr.Units), len(a.curr.Projectiles)
	for i := range a.units {
		if v := &a.units[i]; !v.off {
			c.seen++
		}
	}
	if a.lookOn() {
		if a.look.q == QualityHigh {
			c.scale = a.look.sceneScale()
		}
		c.puffs, c.draws, c.tris = len(a.look.fx.puffs), a.look.stats.draws, a.look.stats.tris
	}
	c.wrecks = len(a.wrecks.drawn)
	switch p.warm++; {
	case p.warm < perfWarm:
	case p.warm == perfWarm:
		p.first = p.last
		runtime.ReadMemStats(&p.mem)
		p.last = time.Now()
	default:
		c.at = p.from.Sub(p.first).Seconds()
		p.frames = append(p.frames, *c)
	}
	p.from, p.cur, p.sent = p.last, perfFrame{}, nil
	if a.lookOn() {
		p.sent = &a.look.stats.tris
	}
	return p.warm > perfWarm && p.last.Sub(p.first).Seconds() >= a.cfg.Perf.Seconds
}

// perfCamera holds the camera where the run wants it.
func (a *App) perfCamera() {
	c := a.cfg.Perf
	if c == nil {
		return
	}
	dist := c.Dist
	if c.Look != (mathx.Vec3{}) {
		up := c.Tilt.ProjectOnPlane(c.Look).Norm()
		t := float64(a.curr.Tick)/float64(max(a.cfg.TickRate, 1)) + a.acc
		if a.cfg.RecordDir != "" {
			t = float64(a.frameNo) / 60
		}
		dir := rotateAbout(mathx.Vec3{}, c.Look, 0.05*math.Sin(t*0.5)).applyDir(up)
		look := rotateAbout(mathx.Vec3{}, dir, 0.03*math.Sin(t*0.35)).applyDir(c.Look)
		a.cam.Dir, a.cam.Up = vec(look), vec(dir)
		a.cam.orthonormalize()
		if n := len(c.Film); n > 1 {
			i := min(int(t/filmLeg), n-2)
			k := mathx.Clamp(t/filmLeg-float64(i), 0, 1)
			dist = c.Film[i] + (c.Film[i+1]-c.Film[i])*k*k*(3-2*k)
		}
	}
	if dist > 0 {
		a.cam.Dist = mathx.Clamp(dist*a.bodyRadius(a.focus), a.cam.MinDist, a.cam.MaxDist)
	}
	if c.Select {
		a.input.sel = a.input.sel[:0]
		for i := range a.curr.Units {
			if u := &a.curr.Units[i]; u.Owner == localPlayer && u.MaxHealth > 0 && a.catalog[u.Def].Kind == protocol.DefUnit {
				a.input.sel = append(a.input.sel, u.ID)
			}
		}
	}
}

// endDrawing is rl.EndDrawing, timed.
func (a *App) endDrawing() {
	a.perf.lap(perfHUD)
	a.trialFrame() // firstquality.go
	rl.EndDrawing()
	a.perf.lap(perfSwap)
}

// perfReport writes the run's numbers.
func (a *App) perfReport() {
	p := a.perf
	if p == nil || len(p.frames) == 0 {
		return
	}
	var end runtime.MemStats
	runtime.ReadMemStats(&end)
	var b strings.Builder
	fs := p.frames
	out := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	total := func(f *perfFrame) float64 { return f.total }
	line := func(name string, fs []perfFrame) {
		if len(fs) == 0 {
			return
		}
		s := perfSorted(fs, total)
		mean := perfMean(fs, total)
		slow := 0
		for _, x := range s {
			if x > 1000.0/60 {
				slow++
			}
		}
		worst := s[len(s)-max(1, len(s)/100):]
		low := 0.0
		for _, x := range worst {
			low += x / float64(len(worst))
		}
		out("%-10s %5d frames  %6.1f FPS  mean %6.2f ms  median %6.2f  95%% %6.2f  99%% %6.2f  worst %7.2f  slowest 1%% %5.1f FPS  over 16.7 ms %5.1f%%", name, len(s), 1000/mean, mean,
			perfAt(s, 0.5), perfAt(s, 0.95), perfAt(s, 0.99), s[len(s)-1], 1000/low, 100*float64(slow)/float64(len(s)))
	}
	w, h := rl.GetScreenWidth(), rl.GetScreenHeight()
	out("perf %s  %s  %dx%d", a.cfg.Perf.Label, a.quality, w, h)
	count := func(f func(*perfFrame) int) (float64, float64) {
		g := func(p *perfFrame) float64 { return float64(f(p)) }
		s := perfSorted(fs, g)
		return perfMean(fs, g), s[len(s)-1]
	}
	for _, c := range []struct {
		name string
		f    func(*perfFrame) int
	}{{"units", func(f *perfFrame) int { return f.units }}, {"units in view", func(f *perfFrame) int { return f.seen }}, {"wrecks in view", func(f *perfFrame) int { return f.wrecks }}, {"shots", func(f *perfFrame) int { return f.shots }},
		{"particles", func(f *perfFrame) int { return f.puffs }}, {"draw calls", func(f *perfFrame) int { return f.draws }}, {"triangles", func(f *perfFrame) int { return f.tris }}} {
		mean, top := count(c.f)
		out("  %-14s mean %9.0f  most %9.0f", c.name, mean, top)
	}
	if s := perfSorted(fs, func(f *perfFrame) float64 { return f.scale }); s[len(s)-1] > 0 {
		out("  %-14s mean %9.2f  least %8.2f", "scene scale", perfMean(fs, func(f *perfFrame) float64 { return f.scale }), s[0])
	}
	march := slices.IndexFunc(fs, func(f perfFrame) bool { return f.shots > 0 })
	line("all", fs)
	if march > 0 {
		line("marching", fs[:march])
	}
	if march >= 0 {
		line("fighting", fs[march:])
	}
	var tick, still []perfFrame
	for _, f := range fs {
		if f.steps > 0 {
			tick = append(tick, f)
		} else {
			still = append(still, f)
		}
	}
	line("with tick", tick)
	line("no tick", still)
	if t := slices.Clone(p.ticks); len(t) > 0 {
		slices.Sort(t)
		sum := 0.0
		for _, x := range t {
			sum += x
		}
		out("  simulation: %d ticks, mean %.2f ms  median %.2f  99%% %.2f  worst %.2f (a tick is due every %.0f ms)", len(t), sum/float64(len(t)), perfAt(t, 0.5), perfAt(t, 0.99), t[len(t)-1], 1000/float64(max(a.cfg.TickRate, 1)))
	}
	n := float64(len(fs))
	out("  memory: %.0f KB a frame, %d collections, paused %.2f ms in all", float64(end.TotalAlloc-p.mem.TotalAlloc)/n/1024, end.NumGC-p.mem.NumGC, float64(end.PauseTotalNs-p.mem.PauseTotalNs)/1e6)
	out("  part         mean ms   99%% ms  worst ms   in slowest 1%%   triangles")
	order := slices.Clone(fs)
	slices.SortFunc(order, func(x, y perfFrame) int { return cmp.Compare(y.total, x.total) })
	slow := order[:max(1, len(order)/100)]
	for k := range numPerfParts {
		f := func(p *perfFrame) float64 { return p.parts[k] }
		s := perfSorted(fs, f)
		tris := perfMean(fs, func(p *perfFrame) float64 { return float64(p.heavy[k]) })
		out("  %-11s %8.2f %8.2f  %8.2f   %8.2f       %9.0f", perfNames[k], perfMean(fs, f), perfAt(s, 0.99), s[len(s)-1], perfMean(slow, f), tris)
	}
	out("  slowest frames:")
	for i := range min(6, len(order)) {
		f := &order[i]
		text := ""
		for k, ms := range f.parts {
			if ms > 0.1*f.total {
				text += fmt.Sprintf("  %s %.1f", perfNames[k], ms)
			}
		}
		out("    %6.2f s  %7.2f ms:%s", f.at, f.total, text)
	}
	out("  by second:  FPS / worst ms / shots")
	text := ""
	for i, from := 0, 0; i < len(fs); i++ {
		if i+1 < len(fs) && int(fs[i+1].at) == int(fs[from].at) {
			continue
		}
		s := fs[from : i+1]
		x := perfSorted(s, total)
		text += fmt.Sprintf(" %d/%.0f/%d", int(1000/perfMean(s, total)), x[len(x)-1], fs[i].shots)
		from = i + 1
	}
	out("   %s", text)
	fmt.Print(b.String())
	if a.cfg.Perf.Path != "" {
		if err := os.WriteFile(a.cfg.Perf.Path, []byte(b.String()), 0o644); err != nil {
			fmt.Println("perf:", err)
		}
	}
}

func perfMean(fs []perfFrame, f func(*perfFrame) float64) float64 {
	s := 0.0
	for i := range fs {
		s += f(&fs[i])
	}
	return s / float64(max(len(fs), 1))
}

func perfSorted(fs []perfFrame, f func(*perfFrame) float64) []float64 {
	out := make([]float64, len(fs))
	for i := range fs {
		out[i] = f(&fs[i])
	}
	slices.Sort(out)
	return out
}

func perfAt(sorted []float64, q float64) float64 {
	return sorted[min(len(sorted)-1, int(q*float64(len(sorted))))]
}
