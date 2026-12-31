package client

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The camera goes along with units, as Titans' does since its later versions: a key
// with some selected, or a second press of a group's number, and their middle stays where it is in the picture while they
// drive, fly or fight, for this many of them as are left. Only the place under the
// camera moves: how high it is, how it is tilted and which way is up stay the
// player's, and so does the selection. The key again ends it, and so does whatever
// else moves the camera over the planet.

// followSoft is how long the camera takes to follow a change of their middle, in
// seconds: one that falls doesn't make the picture jump.
const followSoft = 0.18

// camFollow is what is followed.
type camFollow struct {
	ids  []protocol.EntityID // sorted; nil = nobody
	body protocol.BodyID
	at   mathx.Vec3 // their middle as the camera has it, a direction
	last rl.Vector3 // where it left the camera, zero = not there yet

	coming bool // the camera is still flying to them
}

func (f *camFollow) on() bool { return len(f.ids) > 0 }

// moved reports whether something else has taken the camera to another place since:
// farther than zooming in on what is under the mouse moves it in a frame.
func (f *camFollow) moved(c *OrbitCamera) bool {
	return f.last != (rl.Vector3{}) && mvec(f.last).AngleTo(mvec(c.Dir)) > 0.12
}

// frame carries c along to where the middle of the units, at, is now.
func (f *camFollow) frame(c *OrbitCamera, at mathx.Vec3, dt float64) {
	to := f.at.Slerp(at, 1-math.Exp(-dt/followSoft)).Norm()
	if f.at.AngleTo(to) > 1e-9 {
		c.Dir, c.Up = vec(carry(mvec(c.Dir), f.at, to)), vec(carry(mvec(c.Up), f.at, to))
		c.orthonormalize()
	}
	f.at, f.last = to, c.Dir
}

// middle is the direction of the middle of ids among units on body, and how many of
// them are there. pos is where a unit is, planet-local.
func middle(ids []protocol.EntityID, units []unitView, body protocol.BodyID, pos func(*unitView) mathx.Vec3) (at mathx.Vec3, n int) {
	for i := range units {
		if v := &units[i]; v.state.Body == body {
			if _, ok := slices.BinarySearch(ids, v.state.ID); ok {
				at = at.Add(pos(v).Norm())
				n++
			}
		}
	}
	return at.Norm(), n
}

// track goes along with those of sel that are on the planet in view and can move, as
// Titans does after a second press of a group's number. The camera is there already.
func (a *App) track(sel selection) {
	f := camFollow{body: a.focus}
	forSelected(sel, a.curr.Units, func(u *protocol.UnitState) {
		if u.Body == f.body && a.catalog[u.Def].Speed > 0 {
			f.ids = append(f.ids, u.ID)
		}
	})
	slices.Sort(f.ids)
	f.at, _ = middle(f.ids, a.units, f.body, func(v *unitView) mathx.Vec3 { return v.state.Pos })
	if f.at != (mathx.Vec3{}) {
		a.follow = f
	}
}

// followKey begins to follow the selection, or stops.
func (a *App) followKey() {
	f, m := &a.follow, &a.marks
	say := func(s string, bad bool) { m.note, m.bad, m.end = s, bad, rl.GetTime()+markNoteLife }
	if f.on() {
		*f = camFollow{}
		say("The camera stays here", false)
		return
	}
	var ids []protocol.EntityID
	body := protocol.BodyID(0)
	forSelected(a.input.sel, a.curr.Units, func(u *protocol.UnitState) {
		if u.Body != 0 && (body == 0 || body == u.Body) && a.catalog[u.Def].Speed > 0 {
			body, ids = u.Body, append(ids, u.ID)
		}
	})
	if len(ids) == 0 {
		say("Select units for the camera to follow", true)
		return
	}
	slices.Sort(ids)
	at, _ := middle(ids, a.units, body, func(v *unitView) mathx.Vec3 { return v.state.Pos })
	if at == (mathx.Vec3{}) {
		return
	}
	a.stopCamera()
	a.flyTo(body, at.Scale(a.bodyRadius(body)))
	*f = camFollow{ids: ids, body: body, at: at, coming: true}
	name := a.catalog[a.unitDef(ids[0])].Name
	if len(ids) > 1 {
		name = fmt.Sprintf("%d units", len(ids))
	}
	say("The camera goes along with "+name, false)
}

func (a *App) unitDef(id protocol.EntityID) protocol.DefID {
	if u := unitWith(a.curr.Units, id); u != nil {
		return u.Def
	}
	return ""
}

// followFrame moves the camera with them. ctl is what the player does to it.
func (a *App) followFrame(alpha, dt float64, ctl camControls) {
	f := &a.follow
	if !f.on() {
		return
	}
	keys := !ctl.turn && (ctl.left || ctl.right || ctl.up || ctl.down) || !ctl.roll && ctl.mouse && middleDown() // those only turn the view
	if keys || a.glide.edge > 0 || a.sys.on || a.focus != f.body || a.flight.on && !f.coming || f.moved(&a.cam) {
		*f = camFollow{}
		return
	}
	origin := a.bodyPos(f.body, alpha)
	at, n := middle(f.ids, a.units, f.body, func(v *unitView) mathx.Vec3 { return v.ground.Sub(origin) })
	if n == 0 {
		*f = camFollow{}
		return
	}
	if a.flight.on { // still on the way there
		f.at, f.last = at, rl.Vector3{}
		return
	}
	f.coming = false
	f.frame(&a.cam, at, dt)
}
