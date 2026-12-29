package client

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// playHand carries out lines of text with a pointer, buttons and keys. It can
// do what somebody at the computer can, and nothing else: whatever it wants
// done it has to have on the screen and click.
type playHand struct {
	a     *App
	p     *playRun
	yield func()
	at    screenPt
	rng   uint64
	t     float64
	btn   uint8
	shift bool
	ctrl  bool
	alt   bool
	wheel float64
	keys  []int32
	over  bool
	quiet bool // don't stop waiting for an alert
	said  strings.Builder
}

type target func() (screenPt, error)

func (h *playHand) begin() {
	h.t += 1.0 / 60
	h.keys, h.wheel = h.keys[:0], 0
}

// input is this frame's, rounded so that the log says exactly what was done.
func (h *playHand) input() playInput {
	q := func(v, k float64) float32 { return float32(math.Round(v*k) / k) }
	return playInput{X: q(h.at.X, 8), Y: q(h.at.Y, 8), Btn: h.btn, Shift: h.shift, Ctrl: h.ctrl, Alt: h.alt, Wheel: q(h.wheel, 4096), Keys: slices.Clone(h.keys)}
}

func (h *playHand) serve() {
	for n := 1; ; n++ {
		in := filepath.Join(h.p.Live, fmt.Sprintf("in-%d.txt", n))
		var b []byte
		for {
			var err error
			if b, err = os.ReadFile(in); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		h.said.Reset()
		lines := strings.Split(string(b), "\n")
		for i, l := range lines {
			if l = strings.TrimSpace(l); l == "" {
				continue
			}
			if err := h.do(strings.Fields(l)); err != nil {
				fmt.Fprintf(&h.said, "!! %s: %v (left out: %d lines after it)\n", l, err, len(lines)-i-1)
				h.btn, h.shift, h.ctrl, h.alt = 0, false, false, false
				break
			}
			if h.over {
				break
			}
		}
		h.p.want, h.p.shot = true, filepath.Join(h.p.Live, "shot.png")
		h.yield()
		h.p.logFile.Flush()
		out := h.said.String() + h.a.playState(false)
		// the picture was taken before the hand is asked for the next frame, which is now
		tmp := filepath.Join(h.p.Live, "tmp")
		os.WriteFile(tmp, []byte(out), 0o644)
		os.Rename(tmp, filepath.Join(h.p.Live, fmt.Sprintf("out-%d.txt", n)))
		if h.over {
			h.yield()
			return
		}
	}
}

func (h *playHand) do(f []string) error {
	add := false // shift held from the start: added to what is ordered already
	if strings.HasSuffix(f[0], "+") {
		add, f[0] = true, strings.TrimSuffix(f[0], "+")
	}
	num := func(i int, def float64) float64 {
		if i < len(f) {
			if v, err := strconv.ParseFloat(f[i], 64); err == nil {
				return v
			}
		}
		return def
	}
	switch f[0] {
	case "wait":
		h.wait(num(1, 1), true)
	case "wait!":
		h.wait(num(1, 1), false)
	case "origin":
		u, ok := findCommander(h.a.curr, localPlayer)
		if !ok {
			return errors.New("no commander")
		}
		h.p.setOrigin(u.Pos)
	case "zone":
		z, ok := landingZoneOf(h.a.curr.Landing, localPlayer)
		if !ok {
			return errors.New("not landing")
		}
		h.p.setOrigin(z.Center)
	case "map":
		h.said.WriteString(h.a.playMap(num(1, 0), num(2, 0), num(3, 200), num(4, 10)))
	case "metal":
		h.said.WriteString(h.a.playMetal())
	case "full":
		h.said.WriteString(h.a.playState(true))
	case "quit":
		h.over = true
	case "key":
		for _, k := range f[1:] {
			c, ok := keyFromName(k)
			if !ok {
				return errors.New("no such key")
			}
			h.shift = add
			h.key(c)
		}
		h.shift = false
	case "group": // save the selection as group n
		h.ctrl = true
		h.idle(0.05)
		h.key(rl.KeyZero + int32(num(1, 1)))
		h.ctrl = false
	case "pick": // select group n
		h.key(rl.KeyZero + int32(num(1, 1)))
	case "cam":
		return h.cam(f[1], num(2, 0))
	case "zoom":
		h.zoom(num(1, 200))
	case "move": // the pointer alone
		return h.move(h.target(f[1]), 0)
	case "click", "rclick", "dbl":
		h.shift = add
		defer func() { h.shift = false }()
		if err := h.move(h.target(f[1]), 0); err != nil {
			return err
		}
		if err := h.clear(f[1]); err != nil {
			return err
		}
		if f[0] == "rclick" {
			h.press(2)
			return nil
		}
		h.press(1)
		if f[0] == "dbl" {
			h.press(1)
		}
	case "box": // from one corner to the other
		h.shift = add
		defer func() { h.shift = false }()
		return h.drag(1, h.target(f[1]), h.target(f[2]))
	case "around": // a box round units: box round the given ones
		h.shift = add
		defer func() { h.shift = false }()
		return h.around(f[1:])
	case "line": // right-drag through the points: a formation
		h.shift = add
		defer func() { h.shift = false }()
		var ts []target
		for _, x := range f[1:] {
			ts = append(ts, h.target(x))
		}
		return h.drag(2, ts...)
	case "circle": // P, C: press in the middle and drag out
		return h.drag(1, h.target(f[1]), h.target(f[2]))
	case "attack": // attack-move by its key and a click
		h.shift = add
		defer func() { h.shift = false }()
		if err := h.move(h.target(f[1]), 0); err != nil {
			return err
		}
		if err := h.clear(f[1]); err != nil {
			return err
		}
		h.key(rl.KeyA)
		h.idle(0.08)
		h.press(1)
	case "place", "kplace":
		return h.place(f[0] == "kplace", add, protocol.DefID(f[1]), f[2:])
	case "queue":
		return h.queue(protocol.DefID(f[1]), int(num(2, 1)))
	default:
		return errors.New("what?")
	}
	return nil
}

func (h *playHand) rnd() float64 {
	h.rng = h.rng*6364136223846793005 + 1442695040888963407
	return float64(h.rng>>33) / (1 << 31)
}

func (h *playHand) span(a, b float64) float64 { return a + (b-a)*h.rnd() }

func (h *playHand) tremble() screenPt {
	t := h.t
	return screenPt{0.3*math.Sin(t*11.3) + 0.2*math.Sin(t*23.9+1), 0.3*math.Sin(t*9.7+2) + 0.2*math.Sin(t*27.1)}
}

func (h *playHand) idle(secs float64) {
	at := h.at
	for t := 0.0; t < secs; t += 1.0 / 60 {
		q := h.tremble()
		h.at = screenPt{at.X + 0.5*q.X, at.Y + 0.5*q.Y}
		h.yield()
	}
	h.at = at
}

// wait lets the game go on. An alert that is new ends it, as it would make
// anybody look.
func (h *playHand) wait(secs float64, wary bool) {
	last := func() uint64 {
		n := uint64(0)
		for _, al := range h.a.alerts.active {
			if al.Kind != alertSighted {
				n = max(n, al.At)
			}
		}
		return n
	}
	was := last()
	for t := 0.0; t < secs; t += 0.25 {
		h.idle(0.25)
		if n := last(); wary && n > was {
			fmt.Fprintf(&h.said, "(stopped waiting after %.1f s: an alert)\n", t+0.25)
			return
		}
		if h.a.curr.GameOver {
			return
		}
	}
}

func (h *playHand) key(k int32) {
	h.keys = append(h.keys, k)
	h.yield()
	h.idle(0.06)
}

func (h *playHand) press(b uint8) {
	h.btn |= b
	h.idle(h.span(0.05, 0.08))
	h.btn &^= b
	h.yield()
	h.idle(h.span(0.04, 0.07))
}

// clear says whether a click here goes to the ground rather than to a panel.
func (h *playHand) clear(what string) error {
	if strings.HasPrefix(what, "t:") || strings.HasPrefix(what, "px:") || strings.HasPrefix(what, "c:") {
		return nil
	}
	in := &h.a.input
	if in.onPanel(h.at) {
		return errors.New("a panel is in the way there")
	}
	for _, r := range [][]screenRect{in.buildRows, in.factoryRows, in.tabRows, in.selRows, in.cmdRows} {
		if hitRow(r, h.at) >= 0 {
			return errors.New("a panel is in the way there")
		}
	}
	if _, ok := h.a.alertUnder(h.at, in.projected); ok {
		return errors.New("an alert is in the way there")
	}
	return nil
}

func (h *playHand) onScreen(p mathx.Vec3) (screenPt, error) {
	a := h.a
	origin := a.bodyPos(a.focus, a.acc*float64(a.cfg.TickRate))
	w := origin.Add(p)
	c := a.camera3D()
	if p.Norm().Dot(mvec(c.Position).Sub(w)) <= 0 {
		return screenPt{}, errors.New("that is over the horizon")
	}
	s := rl.GetWorldToScreen(vec(w), c)
	at := screenPt{float64(s.X), float64(s.Y)}
	if at.X < 4 || at.Y < 4 || at.X > float64(a.cfg.Width)-4 || at.Y > float64(a.cfg.Height)-4 {
		return at, fmt.Errorf("that is off the screen (%.0f, %.0f)", at.X, at.Y)
	}
	return at, nil
}

func (h *playHand) target(s string) target {
	a := h.a
	pair := func(s string) (float64, float64, error) {
		x, y, ok := strings.Cut(s, ",")
		u, e1 := strconv.ParseFloat(x, 64)
		v, e2 := strconv.ParseFloat(y, 64)
		if !ok || e1 != nil || e2 != nil {
			return 0, 0, fmt.Errorf("%q is no place", s)
		}
		return u, v, nil
	}
	switch {
	case strings.HasPrefix(s, "#"):
		n, _ := strconv.Atoi(s[1:])
		return func() (screenPt, error) {
			for i := range a.units {
				if v := &a.units[i]; v.state.ID == protocol.EntityID(n) {
					c := v.center.Sub(a.bodyPos(a.focus, a.acc*float64(a.cfg.TickRate)))
					return h.onScreen(c)
				}
			}
			return screenPt{}, errors.New("it isn't there")
		}
	case strings.HasPrefix(s, "px:"):
		x, y, err := pair(s[3:])
		return func() (screenPt, error) { return screenPt{x, y}, err }
	case strings.HasPrefix(s, "t:"):
		def := protocol.DefID(s[2:])
		dx, dy := h.span(0.35, 0.65), h.span(0.35, 0.65)
		return func() (screenPt, error) {
			in := &a.input
			in2 := func(r screenRect) (screenPt, error) {
				return screenPt{r.Min.X + dx*(r.Max.X-r.Min.X), r.Min.Y + dy*(r.Max.Y-r.Min.Y)}, nil
			}
			if in.menuOpen {
				for i, d := range tabMenu(in.roles.tabs, in.tab) {
					if d.ID == def && i < len(in.buildRows) {
						return in2(in.buildRows[i])
					}
				}
			}
			for i, d := range in.roles.factoryMenu {
				if d.ID == def && i < len(in.factoryRows) {
					return in2(in.factoryRows[i])
				}
			}
			return screenPt{}, errors.New("nothing selected builds that")
		}
	case strings.HasPrefix(s, "c:"):
		return func() (screenPt, error) {
			for i, b := range a.input.cmdButtons {
				if strings.EqualFold(strings.ReplaceAll(b.label, " ", "_"), s[2:]) && i < len(a.input.cmdRows) {
					r := a.input.cmdRows[i]
					return screenPt{(r.Min.X + r.Max.X) / 2, (r.Min.Y + r.Max.Y) / 2}, nil
				}
			}
			return screenPt{}, errors.New("no such button")
		}
	case strings.HasPrefix(s, "sel:"): // a box of the selection panel
		def := protocol.DefID(s[4:])
		return func() (screenPt, error) {
			for i, g := range a.input.selGroups {
				if g.def.ID == def && i < len(a.input.selRows) {
					r := a.input.selRows[i]
					return screenPt{(r.Min.X + r.Max.X) / 2, (r.Min.Y + r.Max.Y) / 2}, nil
				}
			}
			return screenPt{}, errors.New("not in the selection")
		}
	}
	x, y, err := pair(s)
	return func() (screenPt, error) {
		if err != nil {
			return screenPt{}, err
		}
		d := a.mapDir(x, y)
		g, ok := a.ground(a.focus, d)
		if !ok {
			g = a.bodyRadius(a.focus)
		}
		if td, ok := a.terrainOf(a.focus); ok {
			g = math.Max(g, td.SeaLevel)
		}
		return h.onScreen(d.Scale(g))
	}
}

// move takes the pointer to a target the way a hand does: off quickly, slowing
// down, a little past it or short of it and then the correction.
func (h *playHand) move(to target, secs float64) error {
	p, err := to()
	if err != nil {
		return err
	}
	from := h.at
	dist := math.Hypot(p.X-from.X, p.Y-from.Y)
	if dist < 1 {
		h.at = p
		h.yield()
		return nil
	}
	if secs == 0 {
		secs = 0.13 + 0.075*math.Log2(1+dist/16)
	}
	nx, ny := -(p.Y-from.Y)/dist, (p.X-from.X)/dist
	bow, over := h.span(-0.07, 0.07)*dist, 0.0
	if dist > 90 {
		over = h.span(-0.03, 0.04)
	}
	miss := h.span(-0.015, 0.015) * dist
	first := secs * 0.76
	for t := 1.0 / 60; t < secs; t += 1.0 / 60 {
		if q, err := to(); err == nil {
			p = q
		}
		var s, side float64
		if t < first {
			u := math.Pow(t/first, 0.86)
			s = u * u * u * (10 + u*(-15+6*u)) * (1 + over)
			side = bow*math.Sin(math.Pi*math.Pow(u, 1.15)) + miss*u*u
		} else {
			u := (t - first) / (secs - first)
			e := u * u * u * (10 + u*(-15+6*u))
			s, side = 1+over*(1-e), miss*(1-e)
		}
		q := h.tremble()
		h.at = screenPt{from.X + (p.X-from.X)*s + nx*side + q.X, from.Y + (p.Y-from.Y)*s + ny*side + q.Y}
		h.yield()
	}
	if p, err = to(); err != nil {
		return err
	}
	h.at = p
	h.yield()
	return nil
}

func (h *playHand) drag(b uint8, ts ...target) error {
	if err := h.move(ts[0], 0); err != nil {
		return err
	}
	if b == 1 {
		if err := h.clear(""); err != nil {
			return err
		}
	}
	for _, t := range ts[1:] {
		if _, err := t(); err != nil {
			return err
		}
	}
	h.btn |= b
	h.idle(0.07)
	for _, t := range ts[1:] {
		if err := h.move(t, 0); err != nil {
			h.btn &^= b
			return err
		}
	}
	h.idle(0.1)
	h.btn &^= b
	h.yield()
	h.idle(0.05)
	return nil
}

// around draws a box round units, given by number or by kind ("light_tank"),
// as far as they are on the screen.
func (h *playHand) around(what []string) error {
	a := h.a
	lo, hi := screenPt{1e9, 1e9}, screenPt{-1e9, -1e9}
	n, missed := 0, 0
	for i := range a.curr.Units {
		u := &a.curr.Units[i]
		if u.Owner != localPlayer || a.catalog[u.Def].Kind == protocol.DefStructure {
			continue
		}
		if !slices.Contains(what, string(u.Def)) && !slices.Contains(what, fmt.Sprintf("#%d", u.ID)) {
			continue
		}
		p, err := h.target(fmt.Sprintf("#%d", u.ID))()
		if err != nil {
			missed++
			continue
		}
		n++
		lo, hi = screenPt{min(lo.X, p.X), min(lo.Y, p.Y)}, screenPt{max(hi.X, p.X), max(hi.Y, p.Y)}
	}
	if n == 0 {
		return errors.New("none of them is on the screen")
	}
	if missed > 0 {
		fmt.Fprintf(&h.said, "(%d of them are off the screen)\n", missed)
	}
	c := func(x, y float64) target {
		p := screenPt{mathx.Clamp(x, 6, float64(a.cfg.Width)-6), mathx.Clamp(y, 6, float64(a.cfg.Height)-6)}
		return func() (screenPt, error) { return p, nil }
	}
	return h.drag(1, c(lo.X-22, lo.Y-22), c(hi.X+22, hi.Y+22))
}

// smooth5 is the way a hand gets up to speed and slows down again.
func smooth5(u float64) float64 { u = mathx.Clamp(u, 0, 1); return u * u * u * (10 + u*(-15+6*u)) }

// cam brings the camera over a place: out with the wheel when it is far away,
// over with the middle button, and in again.
func (h *playHand) cam(to string, alt float64) error {
	a := h.a
	r := a.bodyRadius(a.focus)
	var dir mathx.Vec3
	if strings.HasPrefix(to, "#") {
		n, _ := strconv.Atoi(to[1:])
		i := findView(a.units, protocol.EntityID(n))
		if i < 0 {
			return errors.New("it isn't there")
		}
		dir = a.units[i].state.Pos.Norm()
	} else {
		x, y, ok := strings.Cut(to, ",")
		u, e1 := strconv.ParseFloat(x, 64)
		v, e2 := strconv.ParseFloat(y, 64)
		if !ok || e1 != nil || e2 != nil {
			return errors.New("no such place")
		}
		dir = a.mapDir(u, v)
	}
	if a.sys.on {
		return errors.New("the camera is out in the solar system")
	}
	now := a.cam.Dist - r
	if alt == 0 {
		alt = now
	}
	w, ht := float64(a.cfg.Width), float64(a.cfg.Height)
	mid := screenPt{w / 2, ht / 2}
	fixed := func(p screenPt) target { return func() (screenPt, error) { return p, nil } }
	g, ok := a.ground(a.focus, dir)
	if !ok {
		g = r
	}
	if td, ok := a.terrainOf(a.focus); ok {
		g = math.Max(g, td.SeaLevel)
	}
	spot := func() (screenPt, error) { return h.onScreen(dir.Scale(g)) }
	way := math.Acos(mathx.Clamp(mvec(a.cam.Dir).Dot(dir), -1, 1))
	if out := way * r * 0.8; out > now { // a look from higher up first
		h.move(fixed(mid), 0)
		h.zoom(min(out, 1.8*r))
	}
	for range 12 {
		p, err := spot()
		if err == nil && p.dist(mid) < 5 {
			break
		}
		// far spots are flat ground near the rim: pull them in by strokes
		from, to := p, mid
		if err != nil || p.X < 0.04*w || p.X > 0.96*w || p.Y < 0.04*ht || p.Y > 0.96*ht {
			d, up, right := mvec(a.cam.Dir), mvec(a.cam.Up), mvec(a.cam.Right())
			x, y := dir.Dot(right), -dir.Dot(up)
			if l := math.Hypot(x, y); l < 1e-6 || d.Dot(dir) < -0.999 {
				x, y = 1, 0
			} else {
				x, y = x/l, y/l
			}
			k := min(0.38*w/math.Max(math.Abs(x), 1e-6), 0.38*ht/math.Max(math.Abs(y), 1e-6))
			from, to = screenPt{mid.X + x*k, mid.Y + y*k}, screenPt{mid.X - x*k, mid.Y - y*k}
		}
		h.move(fixed(from), 0)
		h.btn |= 4
		h.yield()
		h.move(fixed(to), 0.16+from.dist(to)/1500)
		h.idle(0.03)
		h.btn &^= 4
		h.yield()
	}
	if math.Abs(math.Log(alt/(a.cam.Dist-r))) > 0.01 {
		h.move(func() (screenPt, error) { // the wheel holds on to what is under the pointer
			if p, err := spot(); err == nil {
				return p, nil
			}
			return mid, nil
		}, 0)
	}
	h.zoom(alt)
	return nil
}

// zoom turns the wheel until the camera is alt over the planet.
func (h *playHand) zoom(alt float64) {
	a := h.a
	r := a.bodyRadius(a.focus)
	alt = mathx.Clamp(alt, a.cam.MinDist-r, 2.2*r)
	from := a.cam.Dist - r
	way := math.Abs(math.Log(alt / from))
	if way < 0.01 {
		return
	}
	n := int((0.2 + way*0.42) * 60)
	for i := 1; i <= n; i++ {
		want := from * math.Pow(alt/from, smooth5(float64(i)/float64(n)))
		now := a.cam.Dist - r
		h.wheel = mathx.Clamp((1-want/now)/0.12, -4, 4)
		h.yield()
	}
}

func (h *playHand) place(byKey, add bool, def protocol.DefID, spots []string) error {
	a := h.a
	in := &a.input
	info, ok := a.catalog[def]
	if !ok {
		return errors.New("no such building")
	}
	if len(spots) == 0 {
		return errors.New("where?")
	}
	if byKey && info.Hotkey != "" {
		h.key(rl.KeyA + int32(info.Hotkey[0]-'a'))
	} else {
		if err := h.move(h.target("t:"+string(def)), 0); err != nil {
			return err
		}
		h.idle(0.05)
		h.press(1)
	}
	if in.placing != def {
		return errors.New("it can't be picked now")
	}
	drop := func() { h.shift = false; h.key(rl.KeyEscape) }
	h.shift = add || len(spots) > 1
	for _, s := range spots {
		if err := h.move(h.target(s), 0); err != nil {
			drop()
			return err
		}
		if err := h.clear(s); err != nil {
			drop()
			return err
		}
		h.idle(0.05)
		at := h.at
		for i := 1; !(in.placeShown && in.place.OK) && i <= 40; i++ { // look for room round about
			t := float64(i) * 2.4
			q := screenPt{at.X + 7*math.Sqrt(float64(i))*math.Cos(t), at.Y + 7*math.Sqrt(float64(i))*math.Sin(t)}
			h.move(func() (screenPt, error) { return q, nil }, 0.07)
		}
		if !in.placeShown || !in.place.OK {
			why := in.place.Reason
			drop()
			return fmt.Errorf("no room at %s: %s", s, why)
		}
		fmt.Fprintf(&h.said, "%s at %s\n", def, a.mapAt(in.place.Pos))
		h.press(1)
	}
	h.shift = false
	if in.placing != "" {
		h.key(rl.KeyEscape)
	}
	return nil
}

func (h *playHand) queue(def protocol.DefID, n int) error {
	if err := h.move(h.target("t:"+string(def)), 0); err != nil {
		return err
	}
	batch := queueBatch(true)
	for ; n >= batch; n -= batch {
		h.shift = true
		h.idle(0.05)
		h.press(1)
	}
	h.shift = false
	for ; n > 0; n-- {
		h.press(1)
	}
	return nil
}
