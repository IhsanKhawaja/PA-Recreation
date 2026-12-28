package client

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Filming (the trailer): one shot drawn frame by frame, each frame a new
// picture exactly 1/FPS of film time after the last however long it took to
// draw, and piped to ffmpeg. Nothing of this is meant for the game itself.

// FilmCam is where the camera stands, planet-local on the home planet.
type FilmCam struct {
	Eye, To, Up mathx.Vec3
	Fov         float64 // degrees, top to bottom
}

// FilmText is a line of text on the picture. X and Y are its middle (or its
// left end) as shares of the picture; Size is the height of a capital at 1080 lines.
type FilmText struct {
	Text      string
	X, Y      float64
	Size      float64
	Space     float64 // extra room between letters, in capitals' heights
	Weight    float64 // stroke width, in capitals' heights
	In, Out   float64 // seconds
	Fade      float64
	Left      bool
	Alpha     float64
	Rule      bool // a thin line grows under it
	SpreadOut float64
}

// Film is one shot.
type Film struct {
	Name         string
	Secs         float64
	FPS          int
	Step         int    // draw only every Nth frame (previews)
	Out          string // the video, or a folder for PNGs
	Encoder      string // ffmpeg's video arguments
	Events       string // where to write what there is to hear
	Speed        func(t float64) float64
	Pre          float64 // game seconds to play first, unseen
	Cam          func(v FilmView, t, dt float64) FilmCam
	Bars         float64 // black bars above and below, as a share of the height each
	Texts        []FilmText
	FadeIn, Fade float64 // from and to black, seconds
	WhiteIn      float64
	White        float64
	UI           bool
	Hand         func(h *FilmHand)
	Shake        float64                    // how much explosions shake the camera
	Sway         float64                    // how unsteady the hand that holds it is
	OnTick       func(tick int, v FilmView) // each game tick on screen, for cues
	From         float64                    // previews: skip drawing before this time
	To           float64
	StratIcons   bool
	Sel          []protocol.EntityID // selected at the start
	Clear        []FilmSpot          // nothing grows here
	SunEase      func(t float64) mathx.Vec3
}

// FilmSpot is a round patch of ground, planet-local.
type FilmSpot struct {
	At mathx.Vec3
	R  float64
}

var filmClear []FilmSpot

// filmPuffs, when filming, is how many particles there may be: the game's own
// limit leaves nothing for a missile that lands in a battle of a thousand.
var filmPuffs int

// FilmView is what camera moves may ask for.
type FilmView struct{ a *App }

// Unit is where a unit is drawn, planet-local.
func (v FilmView) Unit(id protocol.EntityID) (mathx.Vec3, bool) {
	return v.a.unitLocal(id, 1)
}

// Mean is the middle of those of ids that are still there.
func (v FilmView) Mean(ids []protocol.EntityID) (mathx.Vec3, bool) {
	var sum mathx.Vec3
	n := 0.0
	for _, id := range ids {
		if p, ok := v.a.unitLocal(id, 1); ok {
			sum, n = sum.Add(p), n+1
		}
	}
	if n == 0 {
		return sum, false
	}
	return sum.Scale(1 / n), true
}

// Ground is the ground's distance from the middle of the planet along dir.
func (v FilmView) Ground(dir mathx.Vec3) float64 { g, _ := v.a.ground(1, dir.Norm()); return g }

// Shot is where the first missile in the air is.
func (v FilmView) Shot(from protocol.DefID) (mathx.Vec3, bool) {
	for i := range v.a.combat.shots {
		s := &v.a.combat.shots[i]
		if s.from == from {
			return s.local, true
		}
	}
	return mathx.Vec3{}, false
}

type filmEvent struct {
	t, gain, pan float64
	id           sfxID
}

type filmState struct {
	*Film
	frame         int     // from 1, of the film
	t             float64 // film seconds
	clock         float64 // game seconds, for everything that moves by itself
	pre           bool
	trauma        float64
	delay         *delaySim
	hand          *FilmHand
	next          func() (struct{}, bool)
	events        []filmEvent
	pipe          io.WriteCloser
	buf           *bufio.Writer
	cmd           *exec.Cmd
	texts, shades []rl.Texture2D
	drew          int
	last          []byte
	twins         int
	gameTicks     int
}

// delaySim runs the game one tick ahead of what the client shows, so that
// moves can be drawn as curves through the ticks before and after.
type delaySim struct {
	Sim
	show, ahead protocol.Snapshot
	past        protocol.Snapshot // the one before a.prev
	older       protocol.Snapshot
	mid         protocol.Snapshot
}

func newDelaySim(s Sim) *delaySim {
	d := &delaySim{Sim: s, show: s.Snapshot()}
	d.past, d.older, d.mid = d.show, d.show, d.show
	s.Step(nil)
	d.ahead = s.Snapshot()
	return d
}

func (d *delaySim) Step(c []protocol.Command) {
	d.Sim.Step(c)
	d.past, d.older = d.older, d.show
	d.show = d.ahead
	d.ahead = d.Sim.Snapshot()
}

func (d *delaySim) Snapshot() protocol.Snapshot { return d.show }

// smooth replaces the straight line between two ticks by a curve that also
// knows the ticks around them.
func (d *delaySim) smooth(id protocol.EntityID, p1, p2, f1, f2 mathx.Vec3, k float64) (pos, fwd mathx.Vec3) {
	p0, g0 := p1.Scale(2).Sub(p2), f1
	p3, g3 := p2.Scale(2).Sub(p1), f2
	if u := findUnit(d.past.Units, id); u != nil && !leapt(u.Pos, p1) {
		p0, g0 = u.Pos, u.Forward
	}
	if u := findUnit(d.ahead.Units, id); u != nil && !leapt(u.Pos, p2) {
		p3, g3 = u.Pos, u.Forward
	}
	return bspline(p0, p1, p2, p3, k), bspline(g0, f1, f2, g3, k)
}

func findUnit(us []protocol.UnitState, id protocol.EntityID) *protocol.UnitState {
	i, ok := slices.BinarySearchFunc(us, id, func(u protocol.UnitState, id protocol.EntityID) int { return int(u.ID) - int(id) })
	if !ok {
		return nil
	}
	return &us[i]
}

// bspline is the uniform cubic B-spline: it doesn't pass quite through the
// points, but neither its speed nor its acceleration ever jumps.
func bspline(a, b, c, d mathx.Vec3, u float64) mathx.Vec3 {
	v := 1 - u
	return a.Scale(v * v * v / 6).Add(b.Scale((3*u*u*u - 6*u*u + 4) / 6)).Add(c.Scale((-3*u*u*u + 3*u*u + 3*u + 1) / 6)).Add(d.Scale(u * u * u / 6))
}

func (a *App) startFilm() {
	if a.cfg.Film == nil {
		return
	}
	f := &filmState{Film: a.cfg.Film, pre: a.cfg.Film.Pre > 0}
	if f.Step < 1 {
		f.Step = 1
	}
	if f.Speed == nil {
		f.Film.Speed = func(float64) float64 { return 1 }
	}
	a.film, filmClear = f, f.Clear
	f.delay = newDelaySim(a.sim)
	a.sim, filmDelay = f.delay, f.delay
	filmPuffs = 60000
	a.input.sel = selection(slices.Clone(f.Sel))
	a.cam.Dist = a.cam.MinDist // no icons
	if f.Hand != nil {
		f.hand = &FilmHand{a: a, f: f, at: screenPt{float64(a.cfg.Width) * 0.62, float64(a.cfg.Height) * 0.6}, rng: 77}
		f.next, _ = iter.Pull(iter.Seq[struct{}](func(yield func(struct{}) bool) {
			f.hand.yield = func() { yield(struct{}{}) }
			f.Hand(f.hand)
		}))
	}
	filmHand = f.hand
}

// filmFrame moves the clocks on and says how much game time this frame is.
func (a *App) filmFrame() float64 {
	f := a.film
	if f.pre {
		if f.clock+1.0/60 <= f.Pre {
			f.clock += 1.0 / 60
			return 1.0 / 60
		}
		f.pre = false
	}
	f.frame++
	f.t = float64(f.frame-1) / float64(f.FPS)
	dt := f.Speed(f.t) / float64(f.FPS)
	if f.frame == 1 {
		dt = 1e-6
	}
	f.clock += dt
	filmClock = f.clock
	if f.hand != nil {
		f.hand.begin()
		f.next()
	}
	return dt
}

var filmClock = -1.0

// clockNow is the game's own clock for looks: real seconds, or the film's.
func clockNow() float64 {
	if filmClock >= 0 {
		return filmClock
	}
	return rl.GetTime()
}

// filmAim points the camera.
func (a *App) filmAim(alpha float64) {
	f := a.film
	if f == nil || f.Cam == nil {
		return
	}
	dt := 1 / float64(f.FPS)
	t := f.t
	if f.pre {
		t, dt = 0, 0
	}
	c := f.Cam(FilmView{a}, t, dt)
	if c.Up == (mathx.Vec3{}) {
		c.Up = c.To.Norm()
	}
	if c.Fov == 0 {
		c.Fov = 40
	}
	way := c.To.Sub(c.Eye)
	side := way.Cross(c.Up).Norm()
	high := side.Cross(way).Norm()
	wob := func(s float64) float64 {
		return math.Sin(t*2.1+s) + 0.6*math.Sin(t*3.7+2.3*s) + 0.35*math.Sin(t*6.1+4.1*s)
	}
	k := way.Len() * 0.0011 * f.Sway * c.Fov / 40
	c.To = c.To.Add(side.Scale(k * wob(1))).Add(high.Scale(k * wob(5)))
	f.trauma = math.Max(0, f.trauma-dt*1.5)
	if f.Shake > 0 && f.trauma > 0 {
		q := f.trauma * f.trauma * f.Shake * way.Len() * 0.012 * c.Fov / 40
		n := func(s float64) float64 { return math.Sin(t*47+s) + 0.7*math.Sin(t*71+1.7*s) }
		c.To = c.To.Add(side.Scale(q * n(2))).Add(high.Scale(q * n(7)))
		c.Eye = c.Eye.Add(high.Scale(0.3 * q * n(4)))
	}
	o := a.bodyPos(1, alpha)
	a.lookCam = &rl.Camera3D{Position: vec(o.Add(c.Eye)), Target: vec(o.Add(c.To)), Up: vec(c.Up), Fovy: float32(c.Fov), Projection: rl.CameraPerspective}
	if f.SunEase != nil {
		s := f.SunEase(t)
		LookSunDir = &s
	}
}

// filmDraws reports whether this frame is to be drawn.
func (a *App) filmDraws() bool {
	f := a.film
	if f.pre {
		return false
	}
	return (f.frame-1)%f.Step == 0 && f.t >= f.From && (f.To == 0 || f.t < f.To)
}

func (a *App) filmHear(id sfxID, gain float64, world mathx.Vec3) {
	f := a.film
	c := a.camView()
	d := world.Sub(c.Pos)
	dist := math.Max(d.Len(), 1)
	near := 1 / (1 + (dist/110)*(dist/110))
	pan := mathx.Clamp(d.Scale(1/dist).Dot(c.Forward.Cross(c.Up).Norm()), -1, 1)
	switch id {
	case sfxStomp:
		f.trauma = math.Min(1.3, f.trauma+1.1*near*gain)
	case sfxBlast, sfxUber:
		f.trauma = math.Min(1.2, f.trauma+0.75*near*gain)
	case sfxBoom, sfxCannon, sfxMortar, sfxBomb, sfxThunder:
		f.trauma = math.Max(f.trauma, math.Min(0.42, f.trauma+0.13*near*gain))
	}
	if !f.pre {
		f.events = append(f.events, filmEvent{f.t, gain * near, pan, id})
	}
}

var sfxNames = [sfxCount]string{sfxFire: "fire", sfxBoom: "boom", sfxPlaced: "placed", sfxFinished: "finished", sfxClick: "click", sfxAck: "ack",
	sfxAlertInfo: "alert_info", sfxAlertWarn: "alert_warn", sfxAlertLost: "alert_lost", sfxBolt: "bolt", sfxGun: "gun", sfxShell: "shell", sfxCannon: "cannon",
	sfxMortar: "mortar", sfxMissile: "missile", sfxBomb: "bomb", sfxFlame: "flame", sfxLance: "lance", sfxUber: "uber", sfxStomp: "stomp", sfxThunder: "thunder", sfxBlast: "blast", sfxGate: "gate"}

// filmOverlay draws what lies over the picture: bars, texts, fades, cursor.
func (a *App) filmOverlay() {
	f := a.film
	if f == nil {
		return
	}
	w, h := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	k := h / 1080
	if f.hand != nil {
		f.hand.draw(k)
	}
	if b := f.Bars * h; b > 0 {
		rl.DrawRectangle(0, 0, int32(w), int32(b), rl.Black)
		rl.DrawRectangle(0, int32(h-math.Floor(b)), int32(w), int32(b)+1, rl.Black)
	}
	cover := func(v float64, white bool) {
		if v <= 0 {
			return
		}
		c := rl.NewColor(0, 0, 0, byteOf(255*math.Min(1, v)))
		if white {
			c = rl.NewColor(255, 250, 240, c.A)
		}
		rl.DrawRectangle(0, 0, int32(w), int32(h), c)
	}
	if f.WhiteIn > 0 {
		q := 1 - f.t/f.WhiteIn
		cover(q*math.Abs(q), true)
	}
	if f.White > 0 {
		cover(smoothstep(0, 1, 1-(f.Secs-f.t)/f.White), true)
	}
	if f.FadeIn > 0 {
		cover(1-smoothstep(0, f.FadeIn, f.t), false)
	}
	if f.texts == nil {
		for _, x := range f.Texts {
			img := strokeText(x.Text, x.Size*k, x.Space, x.Weight)
			t := rl.LoadTextureFromImage(img)
			rl.GenTextureMipmaps(&t)
			rl.SetTextureFilter(t, rl.FilterTrilinear)
			f.texts = append(f.texts, t)
			// a soft shade under it, or white letters are lost on white clouds
			shade := softened(img, int(x.Size*k*0.22))
			f.shades = append(f.shades, rl.LoadTextureFromImage(shade))
		}
	}
	for i, x := range f.Texts {
		fade := x.Fade
		if fade == 0 {
			fade = 0.35
		}
		v := smoothstep(x.In, x.In+fade, f.t)
		if x.Out > 0 {
			v *= 1 - smoothstep(x.Out-fade, x.Out, f.t)
		}
		if v <= 0 {
			continue
		}
		al := x.Alpha
		if al == 0 {
			al = 1
		}
		t := f.texts[i]
		grow := 1 + x.SpreadOut*(f.t-x.In)
		tw, th := float64(t.Width)*grow, float64(t.Height)*grow
		px, py := x.X*w-tw/2, x.Y*h-th/2
		if x.Left {
			px = x.X * w
		}
		s := f.shades[i]
		sw, sh := float64(s.Width)*grow, float64(s.Height)*grow
		for range 3 {
			rl.DrawTexturePro(s, rl.NewRectangle(0, 0, float32(s.Width), float32(s.Height)), rl.NewRectangle(float32(px+tw/2-sw/2), float32(py+th/2-sh/2), float32(sw), float32(sh)), rl.Vector2{}, 0, rl.NewColor(8, 14, 26, byteOf(255*v*al)))
		}
		rl.DrawTexturePro(t, rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height)), rl.NewRectangle(float32(px), float32(py), float32(tw), float32(th)), rl.Vector2{}, 0, rl.NewColor(255, 255, 255, byteOf(255*v*al)))
		if x.Rule {
			l := tw * 0.5 * smoothstep(x.In+0.1, x.In+1.1, f.t)
			rl.DrawRectangleRec(rl.NewRectangle(float32(x.X*w-l/2), float32(x.Y*h+th*0.62), float32(l), float32(2*k)), rl.NewColor(255, 170, 80, byteOf(255*v)))
		}
	}
	if f.Fade > 0 {
		cover(smoothstep(0, 1, 1-(f.Secs-1/float64(f.FPS)-f.t)/f.Fade), false)
	}
	rl.DrawRenderBatchActive()
	a.filmSave()
}

// filmSave takes the finished picture.
func (a *App) filmSave() {
	f := a.film
	img := rl.LoadImageFromScreen()
	defer rl.UnloadImage(img)
	w, h := int(img.Width), int(img.Height)
	if w != int(a.cfg.Width) || h != int(a.cfg.Height) {
		fmt.Fprintf(os.Stderr, "film: the window is %dx%d, not the %dx%d asked for\n", w, h, a.cfg.Width, a.cfg.Height)
		os.Exit(3)
	}
	pix := unsafe.Slice((*byte)(img.Data), w*h*4)
	if len(f.last) == len(pix) && string(f.last) == string(pix) {
		f.twins++
	}
	f.last = append(f.last[:0], pix...)
	f.drew++
	if !strings.HasSuffix(f.Out, ".mp4") && !strings.HasSuffix(f.Out, ".mkv") {
		rl.ExportImage(*img, fmt.Sprintf("%s/%s-%05d.png", f.Out, f.Name, f.frame-1))
		return
	}
	if f.pipe == nil {
		args := []string{"-hide_banner", "-loglevel", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgba", "-s", fmt.Sprintf("%dx%d", w, h), "-r", fmt.Sprint(f.FPS / f.Step), "-i", "-", "-an",
			"-vf", "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709"}
		args = append(append(args, strings.Fields(f.Encoder)...), f.Out)
		f.cmd = exec.Command("ffmpeg", args...)
		f.cmd.Stderr = os.Stderr
		p, err := f.cmd.StdinPipe()
		if err == nil {
			err = f.cmd.Start()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "film: ffmpeg:", err)
			os.Exit(3)
		}
		f.pipe, f.buf = p, bufio.NewWriterSize(p, 1<<22)
	}
	if _, err := f.buf.Write(pix); err != nil {
		fmt.Fprintln(os.Stderr, "film: ffmpeg stopped:", err)
		os.Exit(3)
	}
}

// filmDone reports whether the shot is over, and finishes its files.
func (a *App) filmDone() bool {
	f := a.film
	if f.pre || float64(f.frame) < math.Round(f.Secs*float64(f.FPS)) {
		return false
	}
	if f.pipe != nil {
		f.buf.Flush()
		f.pipe.Close()
		if err := f.cmd.Wait(); err != nil {
			fmt.Fprintln(os.Stderr, "film: ffmpeg:", err)
			os.Exit(3)
		}
	}
	if f.Events != "" {
		var b strings.Builder
		for _, e := range f.events {
			fmt.Fprintf(&b, "%.4f %s %.3f %.2f\n", e.t, sfxNames[e.id], e.gain, e.pan)
		}
		os.WriteFile(f.Events, []byte(b.String()), 0o644)
	}
	fmt.Printf("film %s: %d frames drawn, %d the same as the one before, %d sounds, %d units at the end\n", f.Name, f.drew, f.twins, len(f.events), len(a.curr.Units))
	return true
}

// FilmSounds writes every sound effect as raw 16-bit mono at 22050 Hz.
func FilmSounds(dir string) error {
	all := [sfxCount][]float64{
		sfxBoom: synthExplosion(0.9, 2), sfxPlaced: synthTone(0.15, 300, 450, 18, 0.1, 3), sfxFinished: synthChime(0.5, 660, 990),
		sfxClick: synthTone(0.04, 1800, 1500, 80, 0, 4), sfxAck: synthTone(0.1, 500, 700, 25, 0, 5),
		sfxAlertInfo: synthChime(0.4, 520, 780), sfxAlertWarn: synthTone(0.2, 420, 360, 12, 0, 6), sfxAlertLost: synthChime(0.5, 440, 330), sfxGate: synthWhoosh(0.7, 9),
	}
	for id, v := range shotVoices {
		all[id] = synthShot(v, uint32(id)+7)
	}
	for i, s := range all {
		if err := os.WriteFile(fmt.Sprintf("%s/%s.s16", dir, sfxNames[i]), pcm16(s), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// filmAhead is where a shot will be a tick from now, when filming.
func filmAhead(id protocol.ProjectileID) (mathx.Vec3, bool) {
	if filmDelay == nil {
		return mathx.Vec3{}, false
	}
	for i := range filmDelay.ahead.Projectiles {
		if p := &filmDelay.ahead.Projectiles[i]; p.ID == id {
			return p.Pos, true
		}
	}
	return mathx.Vec3{}, false
}

var filmDelay *delaySim
