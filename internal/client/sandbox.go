package client

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The sandbox (sim/sandbox.go). While nothing is selected the build menu offers
// everything there is, a tab for each kind, and a click on the ground puts it there.
// The buttons over the tabs say for whom and how many, keep a side's storage full,
// have a computer stand still, lift the fog and take things away. A structure picked
// here is one in hand like any other: it turns, and a drag makes a line of them.

// sandState is what the buttons are set to.
type sandState struct {
	tab   int
	side  int // index into the match's players
	count int // index into sandCounts
	full  map[protocol.PlayerID]bool
	still map[protocol.PlayerID]bool
	all   bool // the fog is lifted
	taker bool // a click takes away
	keys  []sandKey
	bar   screenRect
	tabs  []builderTab // made once, from the catalog
}

var sandCounts = [...]int{1, 10, 100, 500}

type sandAct uint8

const (
	sandSide sandAct = iota
	sandCount
	sandFull
	sandStill
	sandFog
	sandTake
	sandClear
)

// sandKey is one button.
type sandKey struct {
	act  sandAct
	n    int
	text string
	on   bool
	box  screenRect
	col  rl.Color // a player's, else none
}

// sandboxOpen reports whether the sandbox's menu is up.
func (a *App) sandboxOpen() bool {
	return a.curr.Sandbox && len(a.input.sel) == 0 && !a.sys.on && !a.curr.Landing.On && !spectating(a.curr, localPlayer)
}

// sandboxKinds are the tabs: what the match has, by where it moves.
func sandboxKinds(catalog map[protocol.DefID]protocol.DefInfo) []builderTab {
	bots := map[protocol.DefID]bool{}
	for _, id := range [...]protocol.DefID{"bot_factory", "bot_factory_adv"} {
		for _, b := range catalog[id].Builds {
			bots[b] = true
		}
	}
	giants := map[protocol.DefID]bool{}
	for _, d := range catalog {
		if d.Becomes != "" {
			giants[d.Becomes] = true
		}
	}
	names := [...]string{"Bots", "Tanks", "Air", "Sea", "Orbit", "Titans", "Base", "Guns"}
	tabs := make([]builderTab, len(names))
	for i, n := range names {
		tabs[i].def = protocol.DefInfo{ID: protocol.DefID("sandbox " + n), Name: n}
	}
	for _, d := range catalog {
		i := 0
		switch {
		case d.ID == commanderDef || d.Ammo || d.Lifetime > 0 || d.Becomes != "":
			continue
		case giants[d.ID]:
			i = 5
		case d.Layer == protocol.LayerOrbital:
			i = 4
		case d.Kind == protocol.DefStructure:
			if i = 6; d.WeaponRange > 0 || d.Magazine > 0 {
				i = 7
			}
		case d.Layer == protocol.LayerAir:
			i = 2
		case d.Layer == protocol.LayerNaval:
			i = 3
		case !bots[d.ID]:
			i = 1
		}
		d.Hotkey = "" // the letters stay the camera's and the orders'
		tabs[i].menu = append(tabs[i].menu, d)
	}
	for i := range tabs {
		slices.SortFunc(tabs[i].menu, func(a, b protocol.DefInfo) int {
			return cmp.Or(cmp.Compare(a.Cost.Metal, b.Cost.Metal), cmp.Compare(a.ID, b.ID))
		})
	}
	return slices.DeleteFunc(tabs, func(t builderTab) bool { return len(t.menu) == 0 })
}

// sandboxMenu puts the sandbox's tabs into the build menu, for this frame.
func (a *App) sandboxMenu() {
	s, in := &a.sand, &a.input
	if !a.sandboxOpen() {
		s.taker = false
		return
	}
	if s.tabs == nil {
		s.tabs = sandboxKinds(a.catalog)
	}
	s.tab = min(s.tab, len(s.tabs)-1)
	in.roles.tabs, in.tab, in.menuOpen = s.tabs, s.tab, len(s.tabs) > 0
}

// sandPlayer is who gets what is placed.
func (a *App) sandPlayer() protocol.PlayerID {
	if i := a.sand.side; i < len(a.curr.Players) {
		return a.curr.Players[i].ID
	}
	return localPlayer
}

// layoutSandbox places the buttons, in rows over the tabs that begin at top.
func (a *App) layoutSandbox(top float64) {
	s := &a.sand
	s.keys, s.bar = s.keys[:0], screenRect{}
	if !a.sandboxOpen() {
		return
	}
	who := a.sandPlayer()
	var rows [3][]sandKey
	for i, p := range a.curr.Players {
		if p.Alive {
			name := playerName(p.ID)
			switch {
			case p.ID == localPlayer:
				name = "You"
			case len(a.curr.Players) > 8: // in their color
				name = fmt.Sprint(p.ID)
			}
			rows[0] = append(rows[0], sandKey{act: sandSide, n: i, text: name, on: i == s.side, col: teamColors[int(p.ID)%len(teamColors)]})
		}
	}
	for i, n := range sandCounts {
		rows[1] = append(rows[1], sandKey{act: sandCount, n: i, text: fmt.Sprintf("×%d", n), on: i == s.count})
	}
	rows[1] = append(rows[1], sandKey{act: sandTake, text: "Take away", on: s.taker}, sandKey{act: sandClear, text: "Clear side"})
	rows[2] = append(rows[2], sandKey{act: sandFull, text: "Endless resources", on: s.full[who]}, sandKey{act: sandStill, text: "Stand still", on: s.still[who]})
	if _, ok := a.sim.(interface{ SeeAll(on bool) }); ok {
		rows[2] = append(rows[2], sandKey{act: sandFog, text: "No fog", on: s.all})
	}
	h, y := px(30), top-px(8)
	for i := len(rows) - 1; i >= 0; i-- {
		y -= h
		x := px(14)
		for _, k := range rows[i] {
			w := float64(faceWidth(faceBold, k.text, visorSize(18))) + px(20)
			if x+w > podWidth()-px(8) { // eight players: the rest goes on a row above
				x, y = px(14), y-h
			}
			k.box = boxAt(x, y, w, h-px(3))
			x += w + px(4)
			s.keys = append(s.keys, k)
		}
	}
	s.bar = screenRect{Min: screenPt{-px(10), y - px(8)}, Max: screenPt{podWidth(), top}}
	a.input.solid = append(a.input.solid, s.bar)
}

// drawSandbox draws them.
func (a *App) drawSandbox(mouse screenPt) {
	s := &a.sand
	if len(s.keys) == 0 {
		return
	}
	visorShade(s.bar)
	for _, k := range s.keys {
		hot := k.box.contains(mouse)
		if hot {
			touch(k.box)
		}
		visorPick(k.box, hot, k.on)
		col := visorDim
		if hot || k.on {
			col = visorText
		}
		if k.col.A > 0 {
			fillRect(rl.NewRectangle(float32(k.box.Min.X+px(3)), float32(k.box.Min.Y+px(6)), float32(px(4)), float32(px(15))), k.col)
		}
		stamp(faceBold, k.text, (k.box.Min.X+k.box.Max.X)/2+px(1), (k.box.Min.Y+k.box.Max.Y)/2, 18, col, alignMid)
	}
}

// sandboxClick is a left click; it reports whether it was the sandbox's.
func (a *App) sandboxClick(mouse screenPt) bool {
	s := &a.sand
	if len(s.keys) == 0 {
		return false
	}
	for _, k := range s.keys {
		if k.box.contains(mouse) {
			a.sandboxDo(k)
			return true
		}
	}
	if s.taker && !a.input.onButton(mouse) {
		if a.hoverUnit >= 0 {
			a.pending = append(a.pending, protocol.Command{Player: localPlayer, Kind: protocol.CmdSandbox, Units: []protocol.EntityID{a.units[a.hoverUnit].state.ID}})
		}
		return true
	}
	return false
}

// sandboxDo is button k.
func (a *App) sandboxDo(k sandKey) {
	s, who := &a.sand, a.sandPlayer()
	turn := func(m *map[protocol.PlayerID]bool) {
		if *m == nil {
			*m = map[protocol.PlayerID]bool{}
		}
		(*m)[who] = !(*m)[who]
		flags := 0
		if s.full[who] {
			flags |= protocol.SandboxFull
		}
		if s.still[who] {
			flags |= protocol.SandboxStill
		}
		a.pending = append(a.pending, protocol.Command{Player: localPlayer, Kind: protocol.CmdSandbox, Target: protocol.EntityID(who), Count: flags})
	}
	switch k.act {
	case sandSide:
		s.side = k.n
	case sandCount:
		s.count = k.n
	case sandFull:
		turn(&s.full)
	case sandStill:
		turn(&s.still)
	case sandFog:
		if v, ok := a.sim.(interface{ SeeAll(on bool) }); ok {
			s.all = !s.all
			v.SeeAll(s.all)
		}
	case sandTake:
		s.taker, a.input.placing = !s.taker, ""
	case sandClear:
		if cmd, ok := clearSide(a.curr.Units, who); ok {
			a.pending = append(a.pending, cmd)
		}
	}
}

// clearSide takes away everything of who's but the commander.
func clearSide(units []protocol.UnitState, who protocol.PlayerID) (protocol.Command, bool) {
	c := protocol.Command{Player: localPlayer, Kind: protocol.CmdSandbox}
	for i := range units {
		if u := &units[i]; u.Owner == who && u.Def != commanderDef {
			c.Units = append(c.Units, u.ID)
		}
	}
	return c, len(c.Units) > 0
}

// sandboxPlace turns what the button's release would build into what appears: units
// around the spot, and each structure on its own.
func (a *App) sandboxPlace(info protocol.DefInfo, body protocol.BodyID, sites []buildSite) []protocol.Command {
	var out []protocol.Command
	for _, s := range sites {
		if !s.OK {
			continue
		}
		n := 1
		if info.Speed > 0 {
			n = sandCounts[a.sand.count]
		}
		out = append(out, protocol.Command{Player: localPlayer, Kind: protocol.CmdSandbox, Target: protocol.EntityID(a.sandPlayer()),
			Def: info.ID, Count: n, Body: body, Pos: s.Pos, Facing: s.facing})
	}
	return out
}

// sandboxSite is where units appear: anywhere, the sim finds free ground around it.
func sandboxSite(at mathx.Vec3) buildSite { return buildSite{placement: placement{Pos: at, OK: true}} }

// sandboxHint is the text at the cursor, "" when the usual one is right.
func (a *App) sandboxHint(info protocol.DefInfo) string {
	switch {
	case !a.sandboxOpen():
		return ""
	case info.Speed > 0:
		return fmt.Sprintf("%d × %s for %s", sandCounts[a.sand.count], info.Name, a.sandName())
	}
	return info.Name + " for " + a.sandName()
}

func (a *App) sandName() string {
	if a.sandPlayer() == localPlayer {
		return "you"
	}
	return playerName(a.sandPlayer())
}

// endless is what a tile's price is measured against in the sandbox.
var endless = math.Inf(1)
