package client

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Playing and filming a whole match (branch film/full-match, not for main).
//
// Live, orders come in as lines of text ("place energy_plant 40,20"). A hand
// carries them out with the pointer, the buttons and the keys, one frame of
// 1/60 s at a time, and every frame of it goes into a log. The game stands
// still while there is no line to carry out. Filming plays the log again and
// draws every frame of it, so the film is the match that was played.

// PlayConfig says what to do with a match's log.
type PlayConfig struct {
	Log   string // the hand's log: played first, and added to when Live is set
	Live  string // folder to take orders from ("" = only play the log)
	Out   string // film: the video to write
	From  int    // film: first frame drawn, from 1
	To    int    // film: last frame drawn; 0 = to the end
	Every int    // film: draw only every Nth frame (previews)
	Chunk int    // film: a new video every so many frames, Out with %d in it; 0 = one video
	Tail  bool   // film: when the log is over wait for more, until there is a file with its name and .end
	Enc   string // ffmpeg's video arguments
	Sound string // where to write what there is to hear
	Skip  string // parts left out of the picture (perf.go), to find what they cost
	Check string // where to write the state of the game every ten seconds
	// Orders is the file with every order the hand gave, by frame. Another
	// computer rounds the camera's math its own way, so its clicks can land a
	// hair off; the simulation does not, so with these orders in place of its
	// own it plays the same match. NoteOrders writes the file instead.
	Orders, NoteOrders string
}

type playRun struct {
	*PlayConfig
	st      *playState
	log     []playInput
	logFile *bufio.Writer
	hand    *playHand
	next    func() (struct{}, bool)
	want    bool // draw the next frame, for a picture
	shot    string
	sounds  *bufio.Writer
	checks  *bufio.Writer
	notes   *bufio.Writer
	given   map[int][]protocol.Command // the orders of each frame that had any; nil = the hand's own
	pipe    io.WriteCloser
	buf     *bufio.Writer
	cmd     *exec.Cmd
	last    []byte
	drew    int
	twins   int
	name    string
	ring    float64
	ringR   bool
	from    time.Time

	// where the map's numbers start: x east and y north, along the ground
	o, e, n mathx.Vec3
}

func (a *App) startPlay() {
	c := a.cfg.Play
	if c == nil {
		return
	}
	p := &playRun{PlayConfig: c, st: &playState{}, ring: 9, from: time.Now()}
	p.st.now = playInput{X: float32(a.cfg.Width) * 0.6, Y: float32(a.cfg.Height) * 0.62}
	if p.Every < 1 {
		p.Every = 1
	}
	b, err := os.ReadFile(c.Log)
	if err != nil && (!os.IsNotExist(err) || c.Live == "") {
		fmt.Fprintln(os.Stderr, "play:", err)
		os.Exit(3)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if in, ok := parseInput(l); ok {
			p.log = append(p.log, in)
		}
	}
	open := func(path string) *bufio.Writer {
		if path == "" {
			return nil
		}
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "play:", err)
			os.Exit(3)
		}
		return bufio.NewWriter(f)
	}
	p.sounds, p.checks, p.notes = open(c.Sound), open(c.Check), open(c.NoteOrders)
	if c.Orders != "" {
		if err := p.readOrders(); err != nil {
			fmt.Fprintln(os.Stderr, "play:", err)
			os.Exit(3)
		}
	}
	if c.Live != "" {
		f, err := os.OpenFile(c.Log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "play:", err)
			os.Exit(3)
		}
		p.logFile = bufio.NewWriter(f)
		p.hand = &playHand{a: a, p: p, rng: 4242, at: screenPt{float64(p.st.now.X), float64(p.st.now.Y)}}
		p.next, _ = iter.Pull(iter.Seq[struct{}](func(yield func(struct{}) bool) {
			p.hand.yield = func() { yield(struct{}{}) }
			p.hand.serve()
		}))
	}
	_, limits := soundTable()
	for i := range a.audio.sfx {
		a.audio.sfx[i].limit = rateLimiter{max: limits[i], window: 0.1}
	}
	a.pl, playing = p, p.st
}

func (in playInput) String() string {
	s := fmt.Sprintf("%g %g %d %g", in.X, in.Y, in.Btn, in.Wheel)
	if in.Shift {
		s += " s"
	} else {
		s += " -"
	}
	for _, k := range in.Keys {
		s += fmt.Sprintf(" %d", k)
	}
	return s
}

func parseInput(l string) (playInput, bool) {
	f := strings.Fields(l)
	if len(f) < 5 {
		return playInput{}, false
	}
	num := func(s string) float32 { v, _ := strconv.ParseFloat(s, 32); return float32(v) }
	in := playInput{X: num(f[0]), Y: num(f[1]), Btn: uint8(num(f[2])), Wheel: num(f[3]), Shift: f[4] == "s"}
	for _, k := range f[5:] {
		in.Keys = append(in.Keys, int32(num(k)))
	}
	return in, true
}

// playFrame moves the hand on by a frame. False when the log is over.
func (a *App) playFrame() bool {
	p := a.pl
	n := a.frameNo
	var in playInput
	switch {
	case n <= len(p.log):
		in = p.log[n-1]
		if p.hand != nil {
			p.hand.at = screenPt{float64(in.X), float64(in.Y)}
		}
	case p.hand == nil && p.Tail && p.more(n):
		in = p.log[n-1]
	case p.hand == nil:
		p.finish()
		return false
	default:
		p.hand.begin()
		p.next()
		if p.hand.over {
			p.finish()
			return false
		}
		in = p.hand.input()
		fmt.Fprintln(p.logFile, in)
	}
	if p.Out != "" && p.To > 0 && n > p.To {
		p.finish()
		return false
	}
	p.st.frame = n - 1
	p.st.begin(in)
	p.ring += 1.0 / 60
	if was, now := p.st.was.Btn, in.Btn; now&^was&3 != 0 {
		p.ring, p.ringR = 0, now&2 != 0
	}
	if n%600 == 0 {
		a.playCheck()
	}
	return true
}

// more waits until the log has frame n. False when there won't be one.
func (p *playRun) more(n int) bool {
	for {
		_, over := os.Stat(p.Log + ".end")
		b, err := os.ReadFile(p.Log)
		if err != nil {
			return false
		}
		ls := strings.Split(string(b), "\n")
		for _, l := range ls[min(len(p.log), len(ls)-1) : len(ls)-1] { // what follows the last line break isn't whole yet
			if in, ok := parseInput(l); ok {
				p.log = append(p.log, in)
			}
		}
		if len(p.log) >= n {
			return true
		}
		if over == nil {
			return false
		}
		time.Sleep(time.Second)
	}
}

type frameOrders struct {
	F int
	C []protocol.Command
}

func (p *playRun) readOrders() error {
	b, err := os.ReadFile(p.Orders)
	if err != nil {
		return err
	}
	p.given = map[int][]protocol.Command{}
	for d := json.NewDecoder(bytes.NewReader(b)); ; {
		var o frameOrders
		if err := d.Decode(&o); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		p.given[o.F] = o.C
	}
}

// playOrders is what goes to the simulation in place of cmds.
func (a *App) playOrders(cmds []protocol.Command) []protocol.Command {
	p := a.pl
	if p == nil {
		return cmds
	}
	if p.given != nil {
		return p.given[a.frameNo]
	}
	if p.notes != nil && len(cmds) > 0 {
		json.NewEncoder(p.notes).Encode(frameOrders{a.frameNo, cmds})
	}
	return cmds
}

// playCheck writes down where the game is, to compare two runs of one log: the
// simulation's state, then that with the selection and the camera.
func (a *App) playCheck() {
	p := a.pl
	if p.checks == nil {
		return
	}
	h := uint64(14695981039346656037)
	mix := func(v uint64) { h = (h ^ v) * 1099511628211 }
	for i := range a.curr.Units {
		u := &a.curr.Units[i]
		mix(uint64(u.ID))
		mix(math.Float64bits(u.Pos.X))
		mix(math.Float64bits(u.Pos.Y))
		mix(math.Float64bits(u.Health))
	}
	world := h
	for _, id := range a.input.sel {
		mix(uint64(id))
	}
	mix(uint64(math.Float32bits(a.cam.Dir.X)))
	mix(math.Float64bits(a.cam.Dist))
	fmt.Fprintf(p.checks, "%d %d %d %016x %016x\n", a.frameNo, a.curr.Tick, len(a.curr.Units), world, h)
	p.checks.Flush()
}

func (p *playRun) heard(id sfxID, vol float64) {
	if p.sounds != nil {
		fmt.Fprintf(p.sounds, "%d %d %.4f\n", p.st.frame, id, vol)
	}
}

// playDraws reports whether this frame is drawn: for the film, or for a picture.
func (a *App) playDraws() bool {
	p := a.pl
	if p.want {
		return true
	}
	return p.Out != "" && a.frameNo >= p.From && (a.frameNo-p.From)%p.Every == 0
}

// playSkip runs what a frame that isn't drawn would have done for the ones after it.
func (a *App) playSkip(alpha float64) {
	a.markTinyModels()
	a.cullUnits(alpha)
	a.updateWrecks()
	a.placeAlerts()
	if a.menuOn() || a.pause.open() || a.curr.GameOver { // the buttons work while they are drawn
		rl.BeginDrawing()
		if a.menuOn() {
			a.drawMainMenu()
		} else {
			a.drawGameOver()
			a.drawReturnToMenu()
		}
		a.drawPauseMenu()
		rl.EndDrawing()
	}
	if a.lookOn() {
		a.look.clock = float64(a.frameNo) / 60
		a.look.skip(a, alpha)
	}
}

// placeAlerts puts the alerts' boxes where drawAlerts draws them.
func (a *App) placeAlerts() {
	const size, pad, gap, y0 = 18, 8, 4, 84
	y := int32(y0)
	a.alertBoxes = a.alertBoxes[:0]
	for n := len(a.alerts.active) - 1; n >= 0; n-- {
		al := a.alerts.active[n]
		bw, bh := rl.MeasureText(al.Text, size)+2*pad+10, int32(size+2*pad)
		x := (int32(rl.GetScreenWidth()) - bw) / 2
		a.alertBoxes = append(a.alertBoxes, alertBox{screenRect{Min: screenPt{float64(x), float64(y)}, Max: screenPt{float64(x + bw), float64(y + bh)}}, al})
		y += bh + gap
	}
}

// playDrew takes the picture that was just drawn.
func (a *App) playDrew() {
	p := a.pl
	if p == nil {
		return
	}
	if p.want {
		img := rl.LoadImageFromScreen()
		rl.ExportImage(*img, p.shot)
		rl.UnloadImage(img)
		p.want = false
	}
	if p.Out == "" || a.frameNo < p.From || (a.frameNo-p.From)%p.Every != 0 {
		return
	}
	img := rl.LoadImageFromScreen()
	defer rl.UnloadImage(img)
	w, h := int(img.Width), int(img.Height)
	pix := unsafe.Slice((*byte)(img.Data), w*h*4)
	if len(p.last) == len(pix) && string(p.last) == string(pix) {
		p.twins++
	}
	p.last = append(p.last[:0], pix...)
	if p.Chunk > 0 && p.pipe != nil && (a.frameNo-1)%p.Chunk == 0 {
		p.closeVideo()
	}
	if p.pipe == nil {
		p.name = p.Out
		if p.Chunk > 0 {
			p.name = fmt.Sprintf(p.Out, (a.frameNo-1)/p.Chunk)
		}
		p.from, p.drew = time.Now(), 0
		args := []string{"-hide_banner", "-loglevel", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgba", "-s", fmt.Sprintf("%dx%d", w, h), "-r", fmt.Sprint(60 / p.Every), "-i", "-", "-an",
			"-vf", "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709"}
		args = append(append(args, strings.Fields(p.Enc)...), "-f", "mp4", p.name+".part")
		p.cmd = exec.Command("ffmpeg", args...)
		p.cmd.Stderr = os.Stderr
		in, err := p.cmd.StdinPipe()
		if err == nil {
			err = p.cmd.Start()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "play: ffmpeg:", err)
			os.Exit(3)
		}
		p.pipe, p.buf = in, bufio.NewWriterSize(in, 1<<22)
	}
	if _, err := p.buf.Write(pix); err != nil {
		fmt.Fprintln(os.Stderr, "play: ffmpeg stopped:", err)
		os.Exit(3)
	}
	if p.drew++; p.drew%200 == 0 {
		fmt.Printf("film: frame %d, %d drawn, %d the same as the one before, %.0f ms each\n", a.frameNo, p.drew, p.twins, 1000*time.Since(p.from).Seconds()/float64(p.drew))
	}
}

func (p *playRun) finish() {
	for _, w := range []*bufio.Writer{p.logFile, p.sounds, p.checks, p.notes} {
		if w != nil {
			w.Flush()
		}
	}
	p.closeVideo()
}

func (p *playRun) closeVideo() {
	if p.pipe == nil {
		return
	}
	p.buf.Flush()
	p.pipe.Close()
	if err := p.cmd.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, "play: ffmpeg:", err)
		os.Exit(3)
	}
	os.Rename(p.name+".part", p.name)
	fmt.Printf("film done: %s, %d frames drawn, %d the same as the one before so far, %.0f ms each\n", p.name, p.drew, p.twins, 1000*time.Since(p.from).Seconds()/float64(p.drew))
	p.pipe = nil
}

// drawPlayCursor draws the pointer, which a picture of the window lacks: an
// arrow with a dark edge, and a ring where it clicks.
func (a *App) drawPlayCursor() {
	p := a.pl
	x, y := p.st.now.X, p.st.now.Y
	if p.ring < 0.32 {
		u := p.ring / 0.32
		c := rl.NewColor(255, 255, 255, uint8(210*(1-u)))
		if p.ringR {
			c = rl.NewColor(130, 255, 160, uint8(230*(1-u)))
		}
		r := float32(7 + 17*u)
		rl.DrawRing(rl.NewVector2(x, y), r, r+2.2, 0, 360, 40, c)
	}
	s := float32(1.25)
	at := func(px, py float32) rl.Vector2 { return rl.NewVector2(x+px*s, y+py*s) }
	tri := func(a, b, c rl.Vector2, col rl.Color) { rl.DrawTriangle(a, b, c, col); rl.DrawTriangle(a, c, b, col) }
	shape := func(g float32, col rl.Color) {
		tri(at(-g, -2.2*g), at(-g, 17+2.2*g), at(12.4+2.2*g, 12.4+g), col)
		tri(at(4.4-g, 12-g), at(7.4-g, 19.2+g), at(10.2+g, 18+g), col)
		tri(at(4.4-g, 12-g), at(10.2+g, 18+g), at(7.4+g, 11-g), col)
	}
	shape(1.5, rl.NewColor(12, 14, 20, 255))
	shape(0, rl.NewColor(250, 250, 252, 255))
}

// PlayMix writes the sound of a match, frames long, from what a run of its log
// heard (PlayConfig.Sound): every effect as loud as the game plays it over the
// music, then all of it brought up until the loudest moment is just below full.
func PlayMix(heard, wav string, frames int) error {
	b, err := os.ReadFile(heard)
	if err != nil {
		return err
	}
	at := func(frame int) int { return int(float64(frame-1) / 60 * audioRate) }
	set := DefaultSettings().Audio
	out := make([]float64, at(frames+1))
	for i, m := 0, synthPad(16); i < len(out); i++ {
		out[i] = m[i%len(m)] * audioMusic * set.Music
	}
	all, _ := soundTable()
	type shot struct{ start, end int }
	var voices [sfxCount][]shot // when each voice of a sound plays; one played again is cut short
	type event struct {
		id  int
		vol float64
		n   int // in voices[id]
	}
	var evs []event
	for _, l := range strings.Split(string(b), "\n") {
		var f int
		var e event
		if n, _ := fmt.Sscan(l, &f, &e.id, &e.vol); n < 3 || e.id < 0 || e.id >= int(sfxCount) {
			continue
		}
		v := &voices[e.id]
		e.n = len(*v)
		*v = append(*v, shot{at(f), at(f) + len(all[e.id])})
		if e.n >= sfxVoices {
			o := &(*v)[e.n-sfxVoices]
			o.end = min(o.end, at(f))
		}
		evs = append(evs, e)
	}
	for _, e := range evs {
		s := voices[e.id][e.n]
		for i := max(0, s.start); i < min(s.end, len(out)); i++ {
			out[i] += all[e.id][i-s.start] * e.vol
		}
	}
	top := 0.0
	for _, x := range out {
		top = max(top, math.Abs(x))
	}
	for i := range out {
		out[i] *= 0.89 / top
	}
	pcm := pcm16(out)
	h := []byte("RIFF")
	u32 := func(v int) { h = binary.LittleEndian.AppendUint32(h, uint32(v)) }
	u32(36 + len(pcm))
	h = append(h, "WAVEfmt "...)
	u32(16)
	u32(1 | 1<<16) // PCM, one channel
	u32(audioRate)
	u32(audioRate * 2)
	u32(2 | 16<<16)
	h = append(h, "data"...)
	u32(len(pcm))
	return os.WriteFile(wav, append(h, pcm...), 0o644)
}

// ---- the map's numbers ----

func (p *playRun) setOrigin(at mathx.Vec3) {
	p.o = at.Norm()
	p.n = mathx.V3(0, 1, 0).ProjectOnPlane(p.o).Norm()
	p.e = p.n.Cross(p.o).Norm()
}

func (a *App) mapDir(x, y float64) mathx.Vec3 {
	p, r := a.pl, a.bodyRadius(1)
	d := math.Hypot(x, y)
	if d < 1e-9 {
		return p.o
	}
	t := d / r
	return p.o.Scale(math.Cos(t)).Add(p.e.Scale(x / d).Add(p.n.Scale(y / d)).Scale(math.Sin(t))).Norm()
}

func (a *App) mapXY(pos mathx.Vec3) (x, y float64) {
	p, r := a.pl, a.bodyRadius(1)
	d := pos.Norm()
	t := math.Acos(mathx.Clamp(d.Dot(p.o), -1, 1))
	px, py := d.Dot(p.e), d.Dot(p.n)
	l := math.Hypot(px, py)
	if l < 1e-9 {
		return 0, 0
	}
	return px / l * t * r, py / l * t * r
}

func (a *App) mapAt(pos mathx.Vec3) string {
	x, y := a.mapXY(pos)
	return fmt.Sprintf("%.0f,%.0f", x, y)
}

// ---- what the player can see, in words ----

func (a *App) playState(full bool) string {
	var b strings.Builder
	s := &a.curr
	sec := float64(s.Tick) / 20
	fmt.Fprintf(&b, "frame %d tick %d time %d:%04.1f body %d alt %.0f cam %s icons %v", a.frameNo, s.Tick, int(sec)/60, math.Mod(sec, 60), a.focus, a.cam.Dist-a.bodyRadius(a.focus), a.mapAt(mvec(a.cam.Dir)), a.iconMode)
	if a.menuOn() {
		return fmt.Sprintf("frame %d menu %d\n", a.frameNo, a.menu.top())
	}
	if s.GameOver {
		fmt.Fprintf(&b, " GAME OVER winner %d", s.Winner)
	}
	b.WriteByte('\n')
	if s.Landing.On {
		if z, ok := landingZoneOf(s.Landing, localPlayer); ok {
			fmt.Fprintf(&b, "landing: %d s left, zone r %.0f, offered %s chosen %v\n", s.Landing.TicksLeft/20, z.Radius, a.mapAt(z.Spot), z.Chosen)
		}
	}
	for _, pl := range s.Players {
		if pl.ID == localPlayer {
			fmt.Fprintf(&b, "metal %.0f/%.0f +%.0f -%.0f eff %.2f | energy %.0f/%.0f +%.0f -%.0f eff %.2f | kills %d\n", pl.Metal.Stored, pl.Metal.Capacity, pl.Metal.Income, pl.Metal.Demand, pl.Metal.Efficiency, pl.Energy.Stored, pl.Energy.Capacity, pl.Energy.Income, pl.Energy.Demand, pl.Energy.Efficiency, pl.Kills)
		}
	}
	fmt.Fprintf(&b, "selected: %s  placing %q mode %d\n", a.selText(), a.input.placing, a.input.mode())
	for _, al := range a.alerts.active {
		fmt.Fprintf(&b, "alert: %s at %s (%.0f s ago)\n", al.Text, a.mapAt(al.Pos), float64(s.Tick-al.At)/20)
	}
	line := func(u *protocol.UnitState) string {
		t := fmt.Sprintf("#%d@%s", u.ID, a.mapAt(u.Pos))
		if u.Body != 1 {
			t += fmt.Sprintf("(body %d)", u.Body)
		}
		if u.Built < 1 {
			t += fmt.Sprintf(" built %.0f%%", 100*u.Built)
		}
		if u.Health < u.MaxHealth*0.99 && u.Built >= 1 {
			t += fmt.Sprintf(" hp %.0f%%", 100*u.Health/u.MaxHealth)
		}
		if len(u.Queue) > 0 {
			t += fmt.Sprintf(" queue %d %s %.0f%%", len(u.Queue), u.Queue[0], 100*u.QueueProgress)
		}
		if u.Owner == localPlayer && len(a.catalog[u.Def].Builds) > 0 && len(u.OrderQueue) > 0 {
			t += " orders"
			for i, o := range u.OrderQueue {
				if i == 6 {
					t += "..."
					break
				}
				t += fmt.Sprintf(" %s%s", o.Kind, map[bool]string{true: ":" + string(o.Def)}[o.Def != ""])
			}
		}
		if u.Owner == localPlayer && len(u.OrderQueue) == 0 && len(u.Queue) == 0 && len(a.catalog[u.Def].Builds) > 0 && u.Built >= 1 {
			t += " IDLE"
		}
		return t
	}
	list := func(title string, mine bool) {
		fmt.Fprintln(&b, title)
		var defs []protocol.DefID
		for _, d := range a.defOrder {
			defs = append(defs, d.ID)
		}
		for _, d := range defs {
			var ts []string
			for i := range s.Units {
				if u := &s.Units[i]; u.Def == d && (u.Owner == localPlayer) == mine {
					ts = append(ts, line(u))
				}
			}
			if len(ts) == 0 {
				continue
			}
			n := len(ts)
			if n > 12 && !full && a.catalog[d].Kind == protocol.DefUnit {
				ts = append(ts[:12], "...")
			}
			fmt.Fprintf(&b, "  %s x%d: %s\n", d, n, strings.Join(ts, "; "))
		}
	}
	list("mine:", true)
	list("enemy in sight:", false)
	if len(s.Ghosts) > 0 {
		b.WriteString("remembered enemy buildings:")
		for i := range s.Ghosts {
			g := &s.Ghosts[i]
			fmt.Fprintf(&b, " %s@%s", g.Def, a.mapAt(g.Pos))
			if g.Body != 1 {
				fmt.Fprintf(&b, "(body %d)", g.Body)
			}
		}
		b.WriteByte('\n')
	}
	if len(s.Blips) > 0 {
		b.WriteString("radar:")
		for i := range s.Blips {
			if i == 40 {
				b.WriteString(" ...")
				break
			}
			fmt.Fprintf(&b, " %s", a.mapAt(s.Blips[i].Pos))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func (a *App) selText() string {
	n := map[protocol.DefID]int{}
	var order []protocol.DefID
	for i := range a.curr.Units {
		if u := &a.curr.Units[i]; a.input.sel.has(u.ID) {
			if n[u.Def] == 0 {
				order = append(order, u.Def)
			}
			n[u.Def]++
		}
	}
	t := ""
	for _, d := range order {
		t += fmt.Sprintf("%d %s ", n[d], d)
	}
	return t
}

func (a *App) playMetal() string {
	td, ok := a.terrainOf(1)
	if !ok {
		return ""
	}
	type spot struct {
		x, y, d float64
		own     string
	}
	var all []spot
	for _, c := range td.MetalSpots {
		x, y := a.mapXY(td.Cells[c])
		s := spot{x: x, y: y, d: math.Hypot(x, y)}
		for i := range a.curr.Units {
			u := &a.curr.Units[i]
			if u.Body == 1 && a.catalog[u.Def].Kind == protocol.DefStructure && u.Pos.Norm().Dist(td.Cells[c]) < 0.015 {
				s.own = fmt.Sprintf("(taken by %d)", u.Owner)
			}
		}
		all = append(all, s)
	}
	slices.SortFunc(all, func(a, b spot) int { return int(a.d*10) - int(b.d*10) })
	t := "metal:"
	for _, s := range all {
		t += fmt.Sprintf(" %.0f,%.0f%s", s.x, s.y, s.own)
	}
	return t + "\n"
}

// playMap is the ground around x, y as a player sees it: ~ water, # cliff, M metal.
func (a *App) playMap(x, y, half, step float64) string {
	var pm *planetMesh
	for _, m := range a.planets {
		if m.body == 1 {
			pm = m
		}
	}
	if pm == nil {
		return ""
	}
	td := &pm.terrain
	metal := map[int]bool{}
	for _, c := range td.MetalSpots {
		metal[int(c)] = true
	}
	var b strings.Builder
	for v := y + half; v >= y-half; v -= step {
		fmt.Fprintf(&b, "%6.0f ", v)
		for u := x - half; u <= x+half; u += step / 2 {
			d := a.mapDir(u, v)
			c := pm.loc.Nearest(d)
			ch := byte('.')
			switch {
			case td.Water[c]:
				ch = '~'
			case td.Cliff != nil && td.Cliff[c]:
				ch = '#'
			case metal[int(c)]:
				ch = 'M'
			}
			for i := range a.curr.Units {
				q := &a.curr.Units[i]
				if q.Body == 1 && a.catalog[q.Def].Kind == protocol.DefStructure && q.Pos.Norm().Dist(d)*td.Radius < a.catalog[q.Def].Radius {
					ch = 'o'
					if q.Owner != localPlayer {
						ch = 'E'
					}
				}
			}
			b.WriteByte(ch)
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "x from %.0f to %.0f, %.0f a letter\n", x-half, x+half, step/2)
	return b.String()
}
