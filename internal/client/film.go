package client

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	"iter"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The feature films (branch film/feature-videos, not for main): a film is a list of
// things that a hand does with the mouse and the keys (films.go), played into the game
// as real input, at exactly 60 frames a second however slowly they are drawn. The frames
// go to FilmOut as raw pixels, for ffmpeg, and the game's own sounds to a WAV
// beside it. The music is added afterwards, so that it goes on over the cuts.

// FilmConfig is Config.Film.
type FilmConfig struct {
	Name, Out, Wav string
	Every          int // draw and save only every so many frames, for a look
	Seed           uint64
}

type film struct {
	begun     bool
	a         *App
	cfg       FilmConfig
	next      func() (struct{}, bool)
	yield     func(struct{}) bool
	events    []rl.AutomationEvent
	at        rl.Vector2
	down      bool
	pointer   bool // it is shown
	hidden    bool // play on without a picture
	part, now int  // only this part of a film is drawn, and the one that plays (films that are made in pieces)
	lapse     int  // only every so many frames are in the film
	n, saved  int
	counted   int // frames that are in the film, drawn or not
	out       *bufio.Writer
	file      *os.File
	dir       bool // Out is a folder, and every frame a JPEG in it
	sound     *filmSound
	cam       func(t float64) (at, to, up mathx.Vec3, fovy float64) // body-local, of the focused body
	camFrom   int
	hud       bool
	noMouse   bool         // a demo of its own moves it
	back      rl.Texture2D // what is behind the menu's screen backOf, which hardly moves
	backOf    mainMenuScreen
	backAge   int
}

const (
	evKeyUp, evKeyDown     = 1, 2
	evMouseUp, evMouseDown = 5, 6
	evMousePos, evWheel    = 7, 8
)

func (a *App) startFilm() {
	c := a.cfg.Film
	if c == nil {
		return
	}
	run := films[c.Name]
	if run == nil {
		run = uiFilms[c.Name]
	}
	if run == nil {
		panic("no film " + c.Name)
	}
	f := &film{a: a, cfg: *c, hud: !a.cfg.Clean, lapse: 1, at: rl.NewVector2(float32(rl.GetScreenWidth())*0.55, float32(rl.GetScreenHeight())*0.6)}
	a.film = f
	a.cfg.Perf = nil // its camera
	if f.dir = strings.HasSuffix(c.Out, "/"); f.dir {
		if err := os.MkdirAll(c.Out, 0o755); err != nil {
			panic(err)
		}
	} else if c.Out != "" {
		file, err := os.OpenFile(c.Out, os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			panic(err)
		}
		f.file, f.out = file, bufio.NewWriterSize(file, 1<<20)
	}
	f.next, _ = iter.Pull(func(yield func(struct{}) bool) {
		f.yield = yield
		run(f)
	})
	if c.Wav != "" {
		f.sound = newFilmSound(a, c.Seed)
	}
}

// filmFrame plays one frame of the script; true when the film is over.
func (a *App) filmFrame() bool {
	f := a.film
	if f == nil {
		return false
	}
	if f.n > 0 && f.counts() {
		f.counted++
	}
	f.n++
	if _, more := f.next(); !more {
		f.finish()
		return true
	}
	if !f.noMouse {
		rl.PlayAutomationEvent(ev(evMousePos, int32(f.at.X), int32(f.at.Y)))
	}
	for _, e := range f.events {
		rl.PlayAutomationEvent(e)
	}
	f.events = f.events[:0]
	a.cfg.Clean = !f.hud
	return false
}

// skips reports whether this frame needn't be drawn. The menus are always, since they read
// the mouse while they draw.
func (f *film) skips() bool { return f != nil && f.leftOut() && !f.a.menuOn() && !f.a.curr.GameOver }

func (f *film) leftOut() bool {
	return (f.hidden || f.part != f.now || f.lapse > 1 && f.n%f.lapse != 0 || f.cfg.Every > 1 && (f.n/f.lapse)%f.cfg.Every != 0)
}

// counts reports whether this frame is part of the film, drawn or not.
func (f *film) counts() bool { return !f.hidden && f.part == f.now && f.n%f.lapse == 0 }

func (f *film) save() {
	if f.leftOut() {
		return
	}
	if !f.begun { // the first picture is still that of the loading screen
		f.begun = true
		return
	}
	f.saved++
	if f.out == nil && !f.dir {
		return
	}
	img := rl.LoadImageFromScreen()
	if f.dir {
		n := int(img.Width * img.Height * 4)
		pic := &image.NRGBA{Pix: unsafe.Slice((*byte)(img.Data), n), Stride: int(img.Width) * 4, Rect: image.Rect(0, 0, int(img.Width), int(img.Height))}
		for i := 3; i < n; i += 4 {
			pic.Pix[i] = 255
		}
		w, err := os.Create(filepath.Join(f.cfg.Out, fmt.Sprintf("%05d.jpg", f.saved)))
		if err == nil {
			b := bufio.NewWriterSize(w, 1<<20)
			if err = jpeg.Encode(b, pic, &jpeg.Options{Quality: 94}); err == nil {
				err = b.Flush()
			}
			w.Close()
		}
		if err != nil {
			panic(err)
		}
		rl.UnloadImage(img)
		return
	}
	f.out.Write(unsafe.Slice((*byte)(img.Data), int(img.Width*img.Height*4)))
	rl.UnloadImage(img)
	f.out.Flush()
}

func (f *film) finish() {
	if f.out != nil {
		f.out.Flush()
		f.file.Close()
	}
	if f.sound != nil {
		f.sound.write(f.cfg.Wav)
	}
	fmt.Printf("film %s: %d frames played, %d drawn\n", f.cfg.Name, f.n, f.saved)
}

func ev(kind uint32, p ...int32) rl.AutomationEvent {
	e := rl.AutomationEvent{Type: kind}
	copy(e.Params[:], p)
	return e
}

// What a script can do.

func (f *film) frame() { f.yield(struct{}{}) }

func (f *film) wait(n int) {
	for range n {
		f.frame()
	}
}

// skip plays n frames that aren't in the film.
func (f *film) skip(n int) {
	f.hidden = true
	f.wait(n)
	f.hidden = false
}

func (f *film) until(most int, ok func() bool) bool {
	for range most {
		if ok() {
			return true
		}
		f.frame()
	}
	fmt.Fprintf(os.Stderr, "film: frame %d waited in vain\n", f.n)
	return false
}

func (f *film) to(n int, at func() rl.Vector2) {
	from := f.at
	for i := 1; i <= n; i++ {
		f.at = rl.Vector2Lerp(from, at(), float32(ease(float64(i)/float64(n))))
		f.frame()
	}
}

func (f *film) xy(n int, x, y float32) { f.to(n, func() rl.Vector2 { return rl.NewVector2(x, y) }) }

func (f *film) press(b int32) {
	f.events = append(f.events, ev(evMouseDown, b))
	f.down = true
	f.frame()
}

func (f *film) release(b int32) {
	f.events = append(f.events, ev(evMouseUp, b))
	f.down = false
	f.frame()
}

func (f *film) tap(b int32) { f.press(b); f.wait(4); f.release(b); f.wait(3) }
func (f *film) click()      { f.tap(0) }
func (f *film) rclick()     { f.tap(1) }

func (f *film) keyDown(k int32) { f.events = append(f.events, ev(evKeyDown, k)) }
func (f *film) keyUp(k int32)   { f.events = append(f.events, ev(evKeyUp, k)) }

func (f *film) key(k int32) { f.hold(k, 4) }
func (f *film) hold(k int32, n int) {
	f.keyDown(k)
	f.wait(n)
	f.keyUp(k)
	f.frame()
}

// wheel turns the wheel by n notches (below 0: out), one every each frames.
func (f *film) wheel(n, each int) {
	way := int32(1)
	if n < 0 {
		n, way = -n, -1
	}
	for range n {
		f.events = append(f.events, ev(evWheel, 0, way))
		f.wait(each)
	}
}

// Where things are.

func (f *film) screen(p mathx.Vec3) rl.Vector2 {
	return rl.GetWorldToScreen(vec(p.Add(f.a.bodyPos(f.a.focus, 1))), f.a.camera3D())
}

// spot is where the ground at dir is on the screen.
func (f *film) spot(dir mathx.Vec3) func() rl.Vector2 {
	return func() rl.Vector2 {
		g, _ := f.a.ground(f.a.focus, dir)
		return f.screen(dir.Norm().Scale(g))
	}
}

func rectMid(r screenRect) rl.Vector2 {
	return rl.NewVector2(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
}

func wMid(r wRect) rl.Vector2 {
	k := float32(zoomFor(float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())))
	return rl.NewVector2((r.X+r.W/2)*k, (r.Y+r.H/2)*k)
}

// tile is the build menu's or the factory panel's tile of def.
func (f *film) tile(def protocol.DefID) func() rl.Vector2 {
	return func() rl.Vector2 {
		in := &f.a.input
		for i, d := range tabMenu(in.roles.tabs, in.tab) {
			if d.ID == def && i < len(in.buildRows) {
				return rectMid(in.buildRows[i])
			}
		}
		for i, d := range in.roles.factoryMenu {
			if d.ID == def && i < len(in.factoryRows) {
				return rectMid(in.factoryRows[i])
			}
		}
		fmt.Fprintf(os.Stderr, "film: frame %d: no tile for %s\n", f.n, def)
		return f.at
	}
}

func (f *film) unitsOf(owner protocol.PlayerID, defs string) (out []protocol.UnitState) {
	for _, u := range f.a.curr.Units {
		if u.Owner == owner && u.Body == f.a.focus && (defs == "" || strings.Contains(","+defs+",", ","+string(u.Def)+",")) {
			out = append(out, u)
		}
	}
	return out
}

func (f *film) unitAt(id protocol.EntityID) func() rl.Vector2 {
	return func() rl.Vector2 {
		for _, u := range f.a.curr.Units {
			if u.ID == id {
				return f.screen(u.Pos)
			}
		}
		return f.at
	}
}

// first is the first of player 1's units of def.
func (f *film) first(def protocol.DefID) protocol.UnitState {
	if us := f.unitsOf(localPlayer, string(def)); len(us) > 0 {
		return us[0]
	}
	fmt.Fprintf(os.Stderr, "film: frame %d: no %s\n", f.n, def)
	return protocol.UnitState{}
}

// The camera.

// view puts the player's camera over dir at dist planet radii at once.
func (f *film) view(dir mathx.Vec3, dist float64) {
	f.a.stopCamera()
	f.a.lookAt(dir)
	f.a.cam.Upright()
	f.a.cam.Dist = dist * f.a.cam.Radius
}

// facing is view with ahead at the top of the screen.
func (f *film) facing(dir, ahead mathx.Vec3, dist float64) {
	f.view(dir, dist)
	f.a.cam.Up = vec(ahead.ProjectOnPlane(dir.Norm()).Norm())
	f.a.cam.orthonormalize()
}

// fly takes the player's camera there in n frames.
func (f *film) fly(n int, dir mathx.Vec3, dist float64) {
	c := &f.a.cam
	from, d0, up := mvec(c.Dir), c.Dist, mvec(c.Up)
	for i := 1; i <= n; i++ {
		k := ease(float64(i) / float64(n))
		d := slerp(from, dir.Norm(), k)
		c.Dir, c.Up = vec(d), vec(up)
		c.orthonormalize()
		c.Dist = d0 * math.Pow(dist*c.Radius/d0, k)
		f.frame()
	}
}

func slerp(a, b mathx.Vec3, k float64) mathx.Vec3 {
	w := math.Acos(mathx.Clamp(a.Dot(b), -1, 1))
	if w < 1e-5 {
		return b
	}
	return a.Scale(math.Sin((1-k)*w) / math.Sin(w)).Add(b.Scale(math.Sin(k*w) / math.Sin(w))).Norm()
}

// shoot is a camera of the film's own, without panels, until the next cut.
func (f *film) shoot(path func(t float64) (at, to, up mathx.Vec3, fovy float64)) {
	f.cam, f.camFrom, f.hud, f.pointer = path, f.n, false, false
}

func (f *film) playerCam() { f.cam, f.a.lookCam, f.hud = nil, nil, true }

func (a *App) filmCam(alpha float64) {
	f := a.film
	if f == nil || f.cam == nil {
		return
	}
	o := a.bodyPos(a.focus, alpha)
	at, to, up, fovy := f.cam(float64(f.n-f.camFrom) / 60)
	a.lookCam = &rl.Camera3D{Position: vec(o.Add(at)), Target: vec(o.Add(to)), Up: vec(up), Fovy: float32(fovy), Projection: rl.CameraPerspective}
}

// frameAt lays out a place on the focused body: x right, y up from the ground, z ahead.
func (f *film) frameAt(up, ahead mathx.Vec3) func(x, y, z float64) mathx.Vec3 {
	r, u, fw := unitFrame(up, ahead)
	R := f.a.bodyRadius(f.a.focus)
	return func(x, y, z float64) mathx.Vec3 {
		d := u.Scale(R).Add(r.Scale(x)).Add(fw.Scale(z)).Norm()
		g, _ := f.a.ground(f.a.focus, d)
		return d.Scale(max(g, R*0.98) + y)
	}
}

func (f *film) drawPointer() {
	if f == nil || !f.pointer || f.a.lookCam != nil {
		return
	}
	t := tourPointer{on: true, at: f.at, down: f.down}
	t.draw()
}

// The sound: what the game would have played, mixed here instead of by a sound card.

type filmSound struct {
	a     *App
	takes [sfxCount][][]float32 // stereo, 44.1 kHz
	mix   []float32
}

const filmRate = 44100

func filmWave(name string) []float32 {
	data, err := soundFiles.ReadFile(name)
	if err != nil {
		return nil
	}
	w := rl.LoadWaveFromMemory(".ogg", data, int32(len(data)))
	rl.WaveFormat(&w, filmRate, 32, 2)
	out := make([]float32, int(w.FrameCount)*2)
	copy(out, unsafe.Slice((*float32)(w.Data), len(out)))
	rl.UnloadWave(w)
	return out
}

func newFilmSound(a *App, seed uint64) *filmSound {
	s := &filmSound{a: a}
	a.audio = audio{ok: true, mix: newMixer(seed), band: newConductor(seed), master: float32(audioMaster)}
	for id := range sfxCount {
		s.takes[id] = make([][]float32, soundSpecs[id].takes)
		for t := range s.takes[id] {
			s.takes[id][t] = filmWave(takeFile(id, t))
			a.audio.mix.length[id][t] = float64(len(s.takes[id][t])/2) / filmRate
		}
	}
	return s
}

// at is where the film is now, in samples.
func (s *filmSound) at() int {
	n := s.a.film.counted
	return n * filmRate / 60 * 2
}

func (s *filmSound) room(n int) {
	if n > len(s.mix) {
		s.mix = append(s.mix, make([]float32, n-len(s.mix))...)
	}
}

func (s *filmSound) play(c cue, vol float64) {
	if s.a.film.hidden {
		return
	}
	src, from := s.takes[c.id][c.take], s.at()
	n := int(float64(len(src)/2) / c.pitch)
	s.room(from + 2*n)
	l, r := float32(vol*min(1, 1-c.pan)), float32(vol*min(1, 1+c.pan))
	for i := range n {
		p := float64(i) * c.pitch
		j, k := int(p), float32(p-math.Floor(p))
		if j+1 >= len(src)/2 {
			break
		}
		s.mix[from+2*i] += l * (src[2*j]*(1-k) + src[2*j+2]*k)
		s.mix[from+2*i+1] += r * (src[2*j+1]*(1-k) + src[2*j+3]*k)
	}
}

func (s *filmSound) write(path string) {
	end := s.a.film.counted * filmRate / 60 * 2
	s.room(end)
	s.mix = s.mix[:end]
	file, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	defer w.Flush()
	size := uint32(len(s.mix) * 4)
	w.WriteString("RIFF")
	binary.Write(w, binary.LittleEndian, 36+size)
	w.WriteString("WAVEfmt ")
	binary.Write(w, binary.LittleEndian, []uint32{16, 3 | 2<<16, filmRate, filmRate * 8, 8 | 32<<16})
	w.WriteString("data")
	binary.Write(w, binary.LittleEndian, size)
	for i := range s.mix {
		s.mix[i] *= float32(audioMaster)
	}
	binary.Write(w, binary.LittleEndian, s.mix)
}

// hear is updateAudio's part for a film.
func (f *film) hear() {
	a, au := f.a, &f.a.audio
	for _, l := range au.due() {
		a.playAt(l.id, l.gain, l.pan)
	}
}

// keepScene keeps what is behind a screen of the menu, a planet that hardly moves, and
// quick draws the menu over it: without a graphics card that is many times faster.
func (f *film) keepScene() {
	if f == nil {
		return
	}
	top := f.a.menu.top()
	if top != f.backOf {
		f.backOf, f.backAge = top, 0
		if f.back.ID != 0 {
			rl.UnloadTexture(f.back)
			f.back = rl.Texture2D{}
		}
	}
	if f.backAge++; f.backAge != 5 || f.n < 60 && f.hidden || top == mmMain || top == mmDesign {
		if f.n < 60 && f.hidden {
			f.backAge = 0
		}
		return
	}
	rl.DrawRenderBatchActive()
	img := rl.LoadImageFromScreen()
	f.back = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
}

func (f *film) quick() bool {
	if f == nil || f.back.ID == 0 || !f.a.menuOn() || f.a.menu.top() != f.backOf {
		return false
	}
	a, t := f.a, f.back
	rl.ClearBackground(rl.Black)
	drawPicture(t, rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height)), rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), rl.White)
	inMenus, hudK = true, a.hudScale()
	touched.on = false
	a.drawMainMenu()
	a.drawCursor()
	a.touchSounds()
	a.endDrawing()
	return true
}
