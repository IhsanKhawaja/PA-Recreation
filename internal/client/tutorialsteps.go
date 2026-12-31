package client

import (
	"fmt"
	"math"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The lessons (tutorial.go). In a text [commander] is the key of the action of
// that name, [build:energy_plant] the letter of that unit or structure in its
// menu, and [Shift] or [1] just that key. {energy_plant} is a unit's name. So a
// changed key, letter or name changes here too; TestLessonTexts finds what
// nothing stands for.

// The units and structures the lessons name.
const (
	metalDef    protocol.DefID = "metal_extractor"
	plantDef    protocol.DefID = "energy_plant"
	factoryDef  protocol.DefID = "bot_factory"
	riggerDef   protocol.DefID = "fab_bot"
	scrapperDef protocol.DefID = "assault_bot"
	lobberDef   protocol.DefID = "artillery_bot"
	launcherDef protocol.DefID = "orbital_launcher"
	landerDef   protocol.DefID = "orbital_lander"
)

// The places internal/lessons marks (a test compares them).
const (
	spotField   = "field"
	spotOutpost = "outpost"
	spotEnemy   = "enemy"
)

const keyOne = int32(rl.KeyOne)

// slotKey and slotName are the number key of a slot (bookmarks.go).
func slotKey(slot int) int32   { return keyOne + int32(slot+1)%markSlots - 1 }
func slotName(slot int) string { return string(rune('0' + (slot+1)%markSlots)) }

const (
	moonBody = protocol.BodyID(2)

	extractorsWanted = 3
	plantsWanted     = 3
	scrappersWanted  = 5
	armyWanted       = 12
	turnWanted       = 0.9 // radians
	nearZoom         = 1.32
	farZoom          = 3.0
)

// homeHint helps on a MacBook, whose F keys do other things by themselves.
func homeHint() string {
	if runtime.GOOS == "darwin" {
		return "Nothing happens? Hold the fn key as well."
	}
	return ""
}

var lessons = []lesson{
	{id: "camera", title: "Look around", minutes: 1,
		end: "You can look anywhere now.",
		steps: []lessonStep{
			{title: "Turn the planet",
				why:  "Grab the planet and pull it around.",
				hint: "The arrow keys turn it too.",
				done: func(v *lessonView) bool { return v.turned >= turnWanted },
				next: func(v *lessonView) move {
					return move{text: "Hold the middle mouse button and drag.", do: gPull}
				}},
			{title: "Zoom in",
				why:  "The camera goes to where the mouse is.",
				hint: "Moving away? Scroll the other way.",
				done: func(v *lessonView) bool { return !v.system && v.dist <= nearZoom },
				next: func(v *lessonView) move { return move{text: "Scroll until you are close to the ground.", do: gZoomIn} }},
			{title: "Zoom out",
				why:  "From far away units turn into icons.",
				hint: "Coming closer? Scroll the other way.",
				done: func(v *lessonView) bool { return v.system || v.dist >= farZoom },
				next: func(v *lessonView) move {
					return move{text: "Scroll back until you see the whole planet.", do: gZoomOut}
				}},
			{title: "Find your commander",
				why:  "One key always brings you back.",
				hint: homeHint(),
				done: func(v *lessonView) bool { return v.did[didHome] > 0 },
				next: func(v *lessonView) move {
					return move{text: "Press [commander].", do: gKey, key: v.keys.Key(ActCommander)}
				}},
			{title: "Save this view",
				why:  "Each number key can hold one.",
				done: func(v *lessonView) bool { return v.did[didSaveSpot] > 0 },
				next: func(v *lessonView) move {
					return move{text: "Hold [Shift] and press [1].", do: gKey, key: keyOne, mod: modShift}
				}},
			{title: "Jump back to it",
				why:  "It works from other planets, too.",
				done: func(v *lessonView) bool { return v.did[didGoSpot] > 0 && v.jumped >= 0.3 },
				next: func(v *lessonView) move {
					slot := v.savedSpot()
					if slot < 0 {
						return move{text: "First hold [Shift] and press [1].", do: gKey, key: keyOne, mod: modShift}
					}
					if s := v.marks.spots[slot]; !v.system && s.body == v.focus && mvec(s.dir).AngleTo(v.dir) < 0.35 {
						return move{text: "Turn the planet away from here first.", do: gPull}
					}
					return move{text: "Hold [Alt] and press [" + slotName(slot) + "].", do: gKey, key: slotKey(slot), mod: modAlt}
				}},
		}},

	{id: "base", title: "Land and build", minutes: 2,
		end: "Every match starts like this.",
		steps: []lessonStep{
			{title: "Land your commander",
				why:  "The gold spots hold metal. Land close to them.",
				done: func(v *lessonView) bool { return !v.curr.Landing.On },
				next: func(v *lessonView) move {
					if v.curr.Landing.Stage != protocol.LandingChoice {
						return move{text: "Your commander is on its way down."}
					}
					m := move{text: "Click a place inside the ring.", do: gClick}
					if z, ok := landingZoneOf(v.curr.Landing, localPlayer); ok {
						m.at = []pointer{{kind: ptGround, body: z.Body, pos: z.Spot, r: 14, label: "Land here"}}
					}
					return m
				}},
			{title: "Take the metal",
				why:   "Your commander builds and fights. If it dies, you lose. {metal_extractor}s bring in metal.",
				hint:  "Hold [Shift] to queue several.",
				done:  func(v *lessonView) bool { return v.built(metalDef) >= extractorsWanted },
				count: func(v *lessonView) (int, int) { return v.built(metalDef), extractorsWanted },
				next:  func(v *lessonView) move { return v.extractors(extractorsWanted) }},
			{title: "Make energy",
				why:   "Building takes energy, too. Drag to place a line of {energy_plant}s.",
				hint:  "A short drag only turns the building.",
				done:  func(v *lessonView) bool { return v.begun(plantDef) >= plantsWanted },
				count: func(v *lessonView) (int, int) { return v.begun(plantDef), plantsWanted },
				next:  func(v *lessonView) move { return v.plants(plantsWanted) }},
			{title: "Watch your income",
				why:  "When a gauge runs dry, building slows down.",
				done: func(v *lessonView) bool { return v.hover >= 0.6 },
				next: func(v *lessonView) move {
					return move{text: "Rest the cursor on the metal gauge.", do: gHover, at: []pointer{{kind: ptGauge, n: 0}}}
				}},
		}},

	{id: "factory", title: "Run a factory", minutes: 3,
		end: "Add more factories when metal piles up.",
		steps: []lessonStep{
			{title: "Build a {bot_factory}",
				why:  "Units come out at the front, which turns toward your mouse.",
				done: func(v *lessonView) bool { return v.begun(factoryDef) > 0 },
				keep: func(v *lessonView) bool { return v.begun(factoryDef) > 0 },
				next: func(v *lessonView) move { return v.factory() }},
			{title: "Order a builder",
				why:  "A {fab_bot} builds like your commander does.",
				done: func(v *lessonView) bool { return v.begun(riggerDef) > 0 },
				keep: func(v *lessonView) bool { return v.begun(riggerDef) > 0 },
				next: func(v *lessonView) move { return v.queue(riggerDef, 1) }},
			{title: "Order an army",
				why:   "{assault_bot}s are cheap and fast.",
				done:  func(v *lessonView) bool { return v.begun(scrapperDef) >= scrappersWanted },
				count: func(v *lessonView) (int, int) { return v.begun(scrapperDef), scrappersWanted },
				next:  func(v *lessonView) move { return v.queue(scrapperDef, scrappersWanted-v.begun(scrapperDef)) }},
			{title: "Choose where they gather",
				why: "New units walk to the factory's rally point.",
				done: func(v *lessonView) bool {
					return v.ownFactory(func(u *protocol.UnitState) bool { return u.Rally != mathx.Vec3{} }) != nil
				},
				next: func(v *lessonView) move {
					if m, ok := v.pickFactory(); !ok {
						return m
					}
					return move{text: "Right-click the ground.", do: gRightClick, at: []pointer{v.rallyPlace()}}
				}},
			{title: "Keep it going",
				why: "On repeat it builds its list over and over.",
				done: func(v *lessonView) bool {
					return v.ownFactory(func(u *protocol.UnitState) bool { return u.Repeat }) != nil
				},
				next: func(v *lessonView) move {
					if m, ok := v.pickFactory(); !ok {
						return m
					}
					return move{text: "Press [repeat], or click the lit button.", do: gClick, at: []pointer{{kind: ptOrder, act: actRepeat}}}
				}},
			{title: "Lend a hand",
				why:  "A builder makes a factory faster.",
				done: func(v *lessonView) bool { return v.helping() },
				next: func(v *lessonView) move { return v.help() }},
		}},

	{id: "army", title: "Lead an army", minutes: 2,
		end: "Remember attack-move: your army fights what it meets.",
		steps: []lessonStep{
			{title: "Select your army",
				why:  "A box selects the units in it.",
				hint: "[F2] selects your whole army.",
				done: func(v *lessonView) bool {
					_, most := v.crowd()
					return most > 0 && v.picked(v.fighters()) >= min(8, most)
				},
				next: func(v *lessonView) move { return v.pickArmy() }},
			{title: "March",
				why: "A right click sends whatever is selected.",
				done: func(v *lessonView) bool {
					s := v.spots[spotField]
					return v.ordered(protocol.CmdMove, func(c *protocol.Command) bool { return c.Body == s.Body && v.over(s.Body, c.Pos, s.Pos) < 2*s.Radius }) ||
						v.gathered(s) >= 4
				},
				next: func(v *lessonView) move {
					if m, ok := v.armyReady(); !ok {
						return m
					}
					s := v.spots[spotField]
					return move{text: "Right-click the marked ground.", do: gRightClick, at: []pointer{{kind: ptGround, body: s.Body, pos: s.Pos, r: s.Radius, label: "March here"}}}
				}},
			{title: "Form a line",
				why:  "In a line everybody can fire.",
				done: func(v *lessonView) bool { return v.did[didLine] > 0 },
				next: func(v *lessonView) move {
					if m, ok := v.armyReady(); !ok {
						return m
					}
					s := v.spots[spotField]
					a, b := v.across(s, v.spots[spotOutpost], 55)
					return move{text: "Hold the right button and draw a line.", do: gLine, at: []pointer{
						{kind: ptGround, body: s.Body, pos: a, r: 8, label: "From here"}, {kind: ptGround, body: s.Body, pos: b, r: 8, label: "to here"}}}
				}},
			{title: "Make them a group",
				why:  "Put an army on a number key.",
				done: func(v *lessonView) bool { return v.did[didSaveGroup] > 0 },
				next: func(v *lessonView) move {
					if m, ok := v.armyReady(); !ok {
						return m
					}
					return move{text: "Hold [Ctrl] and press [1].", do: gKey, key: keyOne, mod: modCtrl}
				}},
			{title: "Call the group",
				why:  "Press it twice and the camera goes there.",
				done: func(v *lessonView) bool { return v.did[didPickGroup] > 0 },
				next: func(v *lessonView) move {
					slot := v.savedGroup()
					if slot < 0 {
						if m, ok := v.armyReady(); !ok {
							return m
						}
						return move{text: "First hold [Ctrl] and press [1].", do: gKey, key: keyOne, mod: modCtrl}
					}
					return move{text: "Press [" + slotName(slot) + "].", do: gKey, key: slotKey(slot)}
				}},
			{title: "Attack the outpost",
				why:  "An attack-move fights on its way. A move just walks.",
				done: func(v *lessonView) bool { return v.attacked(v.spots[spotOutpost]) || v.cleared(v.spots[spotOutpost]) },
				next: func(v *lessonView) move { return v.attack(v.spots[spotOutpost], "Enemy outpost") }},
			{title: "Take the outpost",
				why:  "Right-click an enemy to aim at that one.",
				hint: "Select them all and attack again.",
				done: func(v *lessonView) bool { return v.cleared(v.spots[spotOutpost]) },
				next: func(v *lessonView) move {
					s := v.spots[spotOutpost]
					if v.marching() {
						return move{text: "Watch them clear it.", do: gWait, at: []pointer{{kind: ptGround, body: s.Body, pos: s.Pos, r: s.Radius, label: "Enemy outpost"}}}
					}
					return v.attack(s, "Enemy outpost")
				}},
		}},

	{id: "moon", title: "Reach the moon", minutes: 2,
		end: "Build a base there. A teleporter brings your army.",
		steps: []lessonStep{
			{title: "Build an {orbital_launcher}", given: true,
				why:  "It makes everything that flies in space.",
				done: func(v *lessonView) bool { return v.begun(launcherDef) > 0 || v.onMoon() },
				keep: func(v *lessonView) bool { return v.begun(launcherDef) > 0 || v.onMoon() },
				next: func(v *lessonView) move { return v.place(launcherDef, "Click open ground near your commander.") }},
			{title: "Order an {orbital_lander}",
				why:  "A lander carries a builder to another world.",
				done: func(v *lessonView) bool { return v.begun(landerDef) > 0 || v.onMoon() },
				keep: func(v *lessonView) bool { return v.begun(landerDef) > 0 || v.onMoon() },
				next: func(v *lessonView) move {
					m, ok := v.pickStructure(launcherDef)
					if !ok {
						return m
					}
					return move{text: "Press [build:orbital_lander], or click the lit tile.", do: gClick, at: []pointer{{kind: ptQueue, def: landerDef}}}
				}},
			{title: "Select the lander",
				why:  "It waits in orbit above the launcher.",
				done: func(v *lessonView) bool { return v.picked(v.own(landerDef)) > 0 || v.sentToMoon() },
				keep: func(v *lessonView) bool { return v.picked(v.own(landerDef)) > 0 || v.sentToMoon() },
				next: func(v *lessonView) move {
					for _, u := range v.own(landerDef) {
						if u.Built >= 1 && u.Body == 1 {
							return v.pick(u, "Click the lander.")
						}
					}
					if s := v.unfinished(launcherDef); s != nil {
						return v.finish(s)
					}
					if len(v.own(launcherDef)) == 0 {
						return v.place(launcherDef, "Click open ground near your commander.")
					}
					return move{text: "Wait for the launcher to finish it.", do: gWait, at: v.unitsOf(launcherDef)}
				}},
			{title: "Go to the moon",
				why:  "Keep the lander selected.",
				hint: "[next_body] goes to the next world.",
				done: func(v *lessonView) bool { return v.focus == moonBody && !v.system || v.sentToMoon() },
				next: func(v *lessonView) move {
					if !v.system {
						return move{text: "Zoom out to space, or press [next_body].", do: gZoomOut}
					}
					return move{text: "Zoom in on the moon, or press [next_body].", do: gZoomOnto, at: []pointer{{kind: ptBody, body: moonBody, label: "Moon"}}}
				}},
			{title: "Send the lander",
				why:  "It sets a {fab_bot} down where you click.",
				hint: "It can't land on water.",
				done: func(v *lessonView) bool { return v.sentToMoon() },
				next: func(v *lessonView) move {
					if v.focus != moonBody || v.system {
						return move{text: "Go to the moon: press [next_body].", do: gKey, key: v.keys.Key(ActNextBody)}
					}
					return move{text: "Right-click the ground on the moon.", do: gRightClick, at: v.moonLanding()}
				}},
			{title: "Wait for the landing",
				why:  "This takes about fifteen seconds.",
				done: func(v *lessonView) bool { return v.onMoon() },
				keep: func(v *lessonView) bool { return v.onMoon() },
				next: func(v *lessonView) move { return move{text: "Watch the sky over the moon.", do: gWait} }},
			{title: "Claim the moon's metal",
				why:  "Your {fab_bot} can build a whole base.",
				done: func(v *lessonView) bool { return v.moonBase() },
				next: func(v *lessonView) move { return v.claimMoon() }},
		}},

	{id: "match", title: "Win a match", minutes: 6,
		end: "You are ready for a real match.",
		steps: []lessonStep{
			{title: "Get metal",
				why:   "More metal means more army.",
				done:  func(v *lessonView) bool { return v.built(metalDef) >= extractorsWanted },
				count: func(v *lessonView) (int, int) { return v.built(metalDef), extractorsWanted },
				next:  func(v *lessonView) move { return v.extractors(extractorsWanted) }},
			{title: "Get energy",
				why:   "Two {energy_plant}s are enough for now.",
				done:  func(v *lessonView) bool { return v.begun(plantDef) >= 2 },
				count: func(v *lessonView) (int, int) { return v.begun(plantDef), 2 },
				next:  func(v *lessonView) move { return v.plants(2) }},
			{title: "Build a {bot_factory}",
				why:  "Turn its front away from other buildings.",
				done: func(v *lessonView) bool { return v.begun(factoryDef) > 0 },
				keep: func(v *lessonView) bool { return v.begun(factoryDef) > 0 },
				next: func(v *lessonView) move { return v.factory() }},
			{title: "Order {artillery_bot}s",
				why:   "They outrange the enemy commander.",
				done:  func(v *lessonView) bool { return v.begun(lobberDef) >= scrappersWanted },
				count: func(v *lessonView) (int, int) { return v.begun(lobberDef), scrappersWanted },
				next:  func(v *lessonView) move { return v.queue(lobberDef, scrappersWanted-v.begun(lobberDef)) }},
			{title: "Put it on repeat",
				why: "Your army grows by itself.",
				done: func(v *lessonView) bool {
					return v.ownFactory(func(u *protocol.UnitState) bool { return u.Repeat }) != nil
				},
				next: func(v *lessonView) move {
					if m, ok := v.pickFactory(); !ok {
						return m
					}
					return move{text: "Press [repeat], or click the lit button.", do: gClick, at: []pointer{{kind: ptOrder, act: actRepeat}}}
				}},
			{title: "Gather an army",
				why:   "Meanwhile, build more extractors or a second factory.",
				hint:  "Metal full? Build a second factory.",
				done:  func(v *lessonView) bool { return len(v.fighters()) >= armyWanted },
				count: func(v *lessonView) (int, int) { return len(v.fighters()), armyWanted },
				next:  func(v *lessonView) move { return v.waitForArmy() }},
			{title: "March on the enemy",
				why:  "Dark ground is out of sight. Use an attack-move.",
				done: func(v *lessonView) bool { return v.attacked(v.spots[spotEnemy]) },
				next: func(v *lessonView) move { return v.attack(v.spots[spotEnemy], "Enemy base") }},
			{title: "Destroy the enemy commander",
				why:  "When it dies, you win.",
				hint: "Select the new units, too, and attack again.",
				done: func(v *lessonView) bool { return false }, // the match ends (matchOver)
				next: func(v *lessonView) move {
					if len(v.fighters()) < 4 {
						return v.waitForArmy()
					}
					if v.marching() {
						s := v.spots[spotEnemy]
						return move{text: "Watch the attack.", do: gWait, at: []pointer{{kind: ptGround, body: s.Body, pos: s.Pos, r: s.Radius, label: "Enemy base"}}}
					}
					return v.attack(v.spots[spotEnemy], "Enemy base")
				}},
		}},
}

// ---------------------------------------------------------------- moves the lessons share

// commander is the player's, or nil between planets.
func (v *lessonView) commander() *protocol.UnitState {
	for i := range v.curr.Units {
		if u := &v.curr.Units[i]; u.Owner == localPlayer && u.Def == commanderDef && u.Body != 0 {
			return u
		}
	}
	return nil
}

// pick is the move that selects u, or first brings it into view.
func (v *lessonView) pick(u *protocol.UnitState, text string) move {
	at := []pointer{{kind: ptUnit, id: u.ID, body: u.Body, pos: u.Pos, r: v.catalog[u.Def].Radius}}
	if v.inView(u) {
		return move{text: text, do: gClick, at: at}
	}
	away := v.system || u.Body != v.focus
	if b, ok := findBody(*v.curr, u.Body); ok && !away && u.Pos.Len() > 1.1*b.Radius { // in orbit: from close by it is over the camera's head
		if v.dist < 2.9 {
			return move{text: "Scroll back until you see it.", do: gZoomOut}
		}
		return move{text: "Turn the planet that way.", do: gPull, at: at}
	}
	if c := v.commander(); c != nil && c.Body == u.Body && (away || c.Pos.Norm().AngleTo(u.Pos.Norm()) < 0.3 && !v.inView(c)) {
		return move{text: "Press [commander] to go back to your commander.", do: gKey, key: v.keys.Key(ActCommander)}
	}
	if away {
		return move{text: "Press [next_body] to go to the right world.", do: gKey, key: v.keys.Key(ActNextBody)}
	}
	return move{text: "Turn the planet that way.", do: gPull, at: at}
}

// pickBuilder selects somebody who can build def. ok means one is selected.
func (v *lessonView) pickBuilder(def protocol.DefID, body protocol.BodyID) (m move, ok bool) {
	var best *protocol.UnitState
	for i := range v.curr.Units {
		u := &v.curr.Units[i]
		d := v.catalog[u.Def]
		if u.Owner != localPlayer || u.Built < 1 || u.Body != body || d.Kind != protocol.DefUnit || !contains(d.Builds, def) {
			continue
		}
		if v.sel.has(u.ID) {
			if !v.system && v.focus == body {
				return move{}, true
			}
			best = u
			break
		}
		if best == nil || u.Def == commanderDef {
			best = u
		}
	}
	if best == nil {
		return move{text: "Wait for a builder.", do: gWait}, false
	}
	if v.sel.has(best.ID) { // selected, but the camera is elsewhere
		m := v.pick(best, "")
		return m, m.text == ""
	}
	return v.pick(best, "Click your "+pickName(best.Def)+"."), false
}

func pickName(def protocol.DefID) string {
	if def == commanderDef {
		return "commander"
	}
	return "{" + string(def) + "}"
}

func contains(ds []protocol.DefID, d protocol.DefID) bool {
	for _, x := range ds {
		if x == d {
			return true
		}
	}
	return false
}

// tile is the move that picks def in the build menu.
func (v *lessonView) tile(def protocol.DefID) move {
	return move{text: "Press [build:" + string(def) + "], or click the lit tile.", do: gClick, at: []pointer{{kind: ptBuild, def: def}}}
}

// unfinished is an own site of def that nobody works on or is about to.
func (v *lessonView) unfinished(def protocol.DefID) *protocol.UnitState {
	for _, s := range v.own(def) {
		if s.Built >= 1 {
			continue
		}
		busy := false
		for i := range v.curr.Units {
			u := &v.curr.Units[i]
			if u.Owner != localPlayer {
				continue
			}
			busy = busy || u.Building == s.ID
			for _, o := range u.OrderQueue {
				busy = busy || o.Target == s.ID || o.Kind == protocol.OrderBuild && o.Pos.Dist(s.Pos) < 2
			}
		}
		if !busy {
			return s
		}
	}
	return nil
}

// finish is the move that goes on with s.
func (v *lessonView) finish(s *protocol.UnitState) move {
	if m, ok := v.pickBuilder(s.Def, s.Body); !ok {
		return m
	}
	return move{text: "Right-click the unfinished {" + string(s.Def) + "} to go on with it.", do: gRightClick,
		at: []pointer{{kind: ptUnit, id: s.ID, body: s.Body, pos: s.Pos, r: v.catalog[s.Def].Radius}}}
}

// extractors leads to want finished ones.
func (v *lessonView) extractors(want int) move {
	begun := v.begun(metalDef)
	if s := v.unfinished(metalDef); s != nil && v.busy() == nil {
		return v.finish(s)
	}
	if begun >= want {
		return move{text: "Wait until they are built.", do: gWait, at: v.sites(metalDef)}
	}
	if m, ok := v.pickBuilder(metalDef, 1); !ok {
		return m
	}
	if v.placing != metalDef {
		return v.tile(metalDef)
	}
	at := v.metalPointers(1, want-begun)
	if v.busy() != nil {
		return move{text: "Hold [Shift] and click the next gold spot.", do: gModClick, mod: modShift, at: at}
	}
	return move{text: "Click a gold spot. Hold [Shift] to queue more of them.", do: gModClick, mod: modShift, at: at}
}

// busy is a builder of the player's that has something to build.
func (v *lessonView) busy() *protocol.UnitState {
	for i := range v.curr.Units {
		u := &v.curr.Units[i]
		if u.Owner != localPlayer || v.catalog[u.Def].Kind != protocol.DefUnit {
			continue
		}
		for _, o := range u.OrderQueue {
			if o.Kind == protocol.OrderBuild {
				return u
			}
		}
	}
	return nil
}

func (v *lessonView) sites(def protocol.DefID) []pointer {
	var out []pointer
	for _, u := range v.own(def) {
		if u.Built < 1 {
			out = append(out, pointer{kind: ptUnit, id: u.ID, body: u.Body, pos: u.Pos, r: v.catalog[def].Radius})
		}
	}
	return out
}

func (v *lessonView) unitsOf(def protocol.DefID) []pointer {
	var out []pointer
	for _, u := range v.own(def) {
		out = append(out, pointer{kind: ptUnit, id: u.ID, body: u.Body, pos: u.Pos, r: v.catalog[def].Radius})
	}
	return out
}

// metalPointers are the n nearest free metal spots.
func (v *lessonView) metalPointers(body protocol.BodyID, n int) []pointer {
	near := mathx.Vec3{}
	for i := range v.curr.Units {
		if u := &v.curr.Units[i]; v.sel.has(u.ID) && u.Body == body {
			near = u.Pos
		}
	}
	var out []pointer
	for _, p := range v.freeSpots(body, near) {
		if len(out) == max(n, 1) {
			break
		}
		out = append(out, pointer{kind: ptGround, body: body, pos: p, r: 10})
	}
	return out
}

// plants leads to want energy plants: a line of them, by dragging.
func (v *lessonView) plants(want int) move {
	if s := v.unfinished(plantDef); s != nil && v.busy() == nil {
		return v.finish(s)
	}
	if m, ok := v.pickBuilder(plantDef, 1); !ok {
		return m
	}
	if v.placing != plantDef {
		return v.tile(plantDef)
	}
	m, shift := move{do: gPlace}, ""
	if v.busy() != nil { // a line without it would replace what is under way
		m.mod, shift = modShift, " with [Shift]"
	}
	n := want - v.begun(plantDef)
	r := v.catalog[plantDef].Radius
	if a, b, ok := v.roomLine(plantDef, n); ok && n > 1 {
		m.text = fmt.Sprintf("Drag over open ground%s until you see %d of them.", shift, n)
		m.at = []pointer{{kind: ptGround, body: 1, pos: a, r: r, label: "From here"}, {kind: ptGround, body: 1, pos: b, r: 5, label: "to here"}}
		return m
	}
	m.do, m.text = gModClick, "Click open ground"+shift+"."
	if p, ok := v.room(plantDef); ok {
		m.at = []pointer{{kind: ptGround, body: 1, pos: p, r: r}}
	}
	return m
}

// place leads to a building of def near the commander.
func (v *lessonView) place(def protocol.DefID, text string) move {
	if s := v.unfinished(def); s != nil {
		return v.finish(s)
	}
	if m, ok := v.pickBuilder(def, 1); !ok {
		return m
	}
	if v.placing != def {
		return v.tile(def)
	}
	m := move{text: text, do: gClick}
	if p, ok := v.room(def); ok {
		m.at = []pointer{{kind: ptGround, body: 1, pos: p, r: v.catalog[def].Radius}}
	}
	return m
}

// factory leads to a bot factory, turned by a short drag.
func (v *lessonView) factory() move {
	m := v.place(factoryDef, "Click open ground, or drag a little to turn the front.")
	if v.placing != factoryDef || len(m.at) != 1 || m.at[0].kind != ptGround {
		return m
	}
	m.at[0].label = "Press here"
	at := m.at[0]
	out := at.pos.Sub(v.home).ProjectOnPlane(at.pos.Norm()).Norm() // away from the rest
	front := v.onGround(at.body, at.pos.Add(out.Scale(at.r*1.45)))
	m.do, m.at = gPlace, append(m.at, pointer{kind: ptGround, body: at.body, pos: front, r: 4, label: "Front"})
	return m
}

// ownFactory is a bot factory of the player's for which ok holds.
func (v *lessonView) ownFactory(ok func(*protocol.UnitState) bool) *protocol.UnitState {
	for _, u := range v.own(factoryDef) {
		if ok == nil || ok(u) {
			return u
		}
	}
	return nil
}

// pickStructure selects a building of def. ok means one is selected.
func (v *lessonView) pickStructure(def protocol.DefID) (move, bool) {
	us := v.own(def)
	for _, u := range us {
		if v.sel.has(u.ID) && len(v.sel) == 1 {
			return move{}, true
		}
	}
	if len(us) > 0 {
		return v.pick(us[len(us)-1], "Click your {"+string(def)+"}."), false
	}
	if v.begun(def) > 0 {
		return move{text: "Wait until your commander gets there.", do: gWait}, false
	}
	return v.place(def, "Click open ground near your commander."), false
}

func (v *lessonView) pickFactory() (move, bool) { return v.pickStructure(factoryDef) }

// queue leads to n more of def ordered at the bot factory.
func (v *lessonView) queue(def protocol.DefID, n int) move {
	if m, ok := v.pickFactory(); !ok {
		return m
	}
	m := move{text: "Press [build:" + string(def) + "], or click the lit tile.", do: gClick, at: []pointer{{kind: ptQueue, def: def}}}
	if n >= 5 {
		m.text = "Hold [Shift] and press [build:" + string(def) + "] to order five at once."
		m.do, m.mod = gModClick, modShift
	}
	return m
}

// rallyPlace is open ground in front of the factory.
func (v *lessonView) rallyPlace() pointer {
	f := v.ownFactory(nil)
	if f == nil {
		return pointer{}
	}
	fwd := f.Forward.ProjectOnPlane(f.Pos.Norm()).Norm()
	return pointer{kind: ptGround, body: f.Body, pos: v.onGround(f.Body, f.Pos.Add(fwd.Scale(70))), r: 12, label: "Gather here"}
}

// helping reports whether a Rigger works on something.
func (v *lessonView) helping() bool {
	for _, u := range v.own(riggerDef) {
		if u.Building != 0 {
			return true
		}
		for _, o := range u.OrderQueue {
			if o.Kind == protocol.OrderAssist || o.Kind == protocol.OrderBuild {
				return true
			}
		}
	}
	return false
}

func (v *lessonView) help() move {
	f := v.ownFactory(nil)
	if f == nil {
		return v.factory()
	}
	rs := v.own(riggerDef)
	if len(rs) == 0 {
		if v.begun(riggerDef) == 0 {
			return v.queue(riggerDef, 1)
		}
		if s := v.unfinished(factoryDef); s != nil {
			return v.finish(s)
		}
		return move{text: "Wait for the {fab_bot} to come out.", do: gWait, at: v.unitsOf(factoryDef)}
	}
	if v.picked(rs) == 0 {
		return v.pick(rs[0], "Click the {fab_bot}.")
	}
	return move{text: "Right-click the factory.", do: gRightClick, at: v.unitsOf(factoryDef)[:1]}
}

// crowd is the fighter with the most others around it, and how many they are
// with it: where the army is, when some of it is elsewhere.
func (v *lessonView) crowd() (lead *protocol.UnitState, n int) {
	fs := v.fighters()
	for _, u := range fs {
		k := 0
		for _, o := range fs {
			if o.Body == u.Body && v.over(u.Body, o.Pos, u.Pos) < 130 {
				k++
			}
		}
		if k > n {
			lead, n = u, k
		}
	}
	return lead, n
}

// pickArmy selects the fighters, or most of them.
func (v *lessonView) pickArmy() move {
	lead, _ := v.crowd()
	if lead == nil {
		return v.waitForArmy()
	}
	if !v.inView(lead) {
		return v.pick(lead, "")
	}
	m := move{text: "Hold the left button and drag a box around your bots.", do: gBox}
	for _, u := range v.fighters() {
		if v.inView(u) {
			m.at = append(m.at, pointer{kind: ptUnit, id: u.ID, body: u.Body, pos: u.Pos, r: v.catalog[u.Def].Radius})
		}
	}
	return m
}

// armyReady reports whether an army is selected that can go somewhere.
func (v *lessonView) armyReady() (move, bool) {
	_, most := v.crowd()
	if n := v.picked(v.fighters()); n > 0 && n >= min(4, most) {
		return move{}, true
	}
	return v.pickArmy(), false
}

// waitForArmy is for when there are too few fighters.
func (v *lessonView) waitForArmy() move {
	if f := v.ownFactory(nil); f != nil {
		if len(f.Queue) == 0 && !f.Repeat {
			return v.queue(lobberDef, 5)
		}
		if s := v.unfinished(factoryDef); s != nil {
			return v.finish(s)
		}
		return move{text: "Your factory is at work. More of them come out faster.", do: gWait}
	}
	if len(v.spots) > 0 && v.spots[spotEnemy].Body != 0 {
		return v.factory()
	}
	return move{text: "New bots are on their way to your commander.", do: gWait}
}

// attack leads to an attack-move onto s.
func (v *lessonView) attack(s LessonSpot, label string) move {
	if m, ok := v.armyReady(); !ok {
		return m
	}
	at := []pointer{{kind: ptGround, body: s.Body, pos: s.Pos, r: s.Radius, label: label}}
	if v.mode != modeAttack {
		return move{text: "Press [attack_move].", do: gKey, key: v.keys.Key(ActAttackMove), at: at}
	}
	if v.system || v.focus != s.Body {
		return move{text: "Press [commander] to go back to your commander.", do: gKey, key: v.keys.Key(ActCommander)}
	}
	if !v.shows(s.Body, s.Pos) {
		return move{text: "Turn the planet until you see the marked ground.", do: gPull, at: at}
	}
	return move{text: "Click the marked ground.", do: gClick, at: at}
}

// attacked reports an order since the step began that fights at s.
func (v *lessonView) attacked(s LessonSpot) bool {
	if v.ordered(protocol.CmdAttackMove, func(c *protocol.Command) bool { return c.Body == s.Body && v.over(s.Body, c.Pos, s.Pos) < 2.5*s.Radius }) {
		return true
	}
	return v.ordered(protocol.CmdAttack, nil)
}

// cleared reports whether no enemy is left at s, as far as the player can see.
func (v *lessonView) cleared(s LessonSpot) bool { return v.sees(s) && len(v.enemiesAt(s)) == 0 }

// marching reports whether at least a third of the fighters have orders.
func (v *lessonView) marching() bool {
	n, all := 0, v.fighters()
	for _, u := range all {
		if u.Orders > 0 {
			n++
		}
	}
	return n > 0 && n*3 >= len(all)
}

// gathered is how many fighters stand at s.
func (v *lessonView) gathered(s LessonSpot) int {
	n := 0
	for _, u := range v.fighters() {
		if u.Body == s.Body && v.over(s.Body, u.Pos, s.Pos) < 2*s.Radius {
			n++
		}
	}
	return n
}

// across are two places half to the left and right of s, square to the way to to.
func (v *lessonView) across(s, to LessonSpot, half float64) (a, b mathx.Vec3) {
	up := s.Pos.Norm()
	side := up.Cross(to.Pos.Sub(s.Pos)).Norm()
	return v.onGround(s.Body, s.Pos.Add(side.Scale(half))), v.onGround(s.Body, s.Pos.Sub(side.Scale(half)))
}

// sentToMoon reports whether a lander is on its way, or has been there.
func (v *lessonView) sentToMoon() bool {
	for _, u := range v.own(landerDef) {
		if u.Body == 0 || u.Body == moonBody {
			return true
		}
	}
	return v.onMoon()
}

// onMoon reports whether a builder stands on the moon.
func (v *lessonView) onMoon() bool {
	for _, u := range v.own(riggerDef) {
		if u.Body == moonBody {
			return true
		}
	}
	return v.moonBase()
}

func (v *lessonView) moonBase() bool {
	for _, u := range v.own(metalDef) {
		if u.Body == moonBody {
			return true
		}
	}
	return false
}

// moonLanding is a place beside the metal of the moon that faces the camera.
func (v *lessonView) moonLanding() []pointer {
	for _, p := range v.freeSpots(moonBody, v.dir.Scale(250)) {
		return []pointer{{kind: ptGround, body: moonBody, pos: p, r: 16, label: "Land here"}}
	}
	return nil
}

func (v *lessonView) claimMoon() move {
	if m, ok := v.pickBuilder(metalDef, moonBody); !ok {
		return m
	}
	if v.placing != metalDef {
		return v.tile(metalDef)
	}
	return move{text: "Click a gold spot.", do: gClick, at: v.metalPointers(moonBody, 1)}
}

// savedSpot and savedGroup are the first number key that holds one, -1 = none.
func (v *lessonView) savedSpot() int {
	for i := range v.marks.spots {
		if v.marks.spots[i].saved {
			return i
		}
	}
	return -1
}

func (v *lessonView) savedGroup() int {
	for i, g := range v.marks.groups {
		if len(g.prune(v.curr.Units, localPlayer)) > 0 {
			return i
		}
	}
	return -1
}

// onGround is the place on body's surface above or below p.
func (v *lessonView) onGround(body protocol.BodyID, p mathx.Vec3) mathx.Vec3 {
	if v.surface == nil {
		return p
	}
	return v.surface(body, p)
}

// planned reports whether something is ordered to be built within r of p.
func (v *lessonView) planned(body protocol.BodyID, p mathx.Vec3, r float64) bool {
	for i := range v.curr.Units {
		for _, o := range v.curr.Units[i].OrderQueue {
			if o.Kind == protocol.OrderBuild && o.Body == body && o.Pos.Dist(p) < r+v.catalog[o.Def].Radius+4 {
				return true
			}
		}
	}
	return false
}

// roomLine is where to begin and end a drag for a line of n of def near the
// commander, all of it on open ground.
func (v *lessonView) roomLine(def protocol.DefID, n int) (a, b mathx.Vec3, ok bool) {
	c := v.commander()
	if c == nil || v.fits == nil || n < 1 {
		return a, b, false
	}
	info := v.catalog[def]
	step := lineStep(info, v.catalog)
	up := v.home.Norm()
	e1 := mathx.V3(0, 1, 0).ProjectOnPlane(up).Norm()
	e2 := e1.Cross(up)
	for ring := range 6 {
		d := 40 + float64(ring)*16
		for i := range 16 {
			s, co := math.Sincos(float64(i) * math.Pi / 8)
			mid := v.home.Add(e1.Scale(d * s)).Add(e2.Scale(d * co))
			along := e1.Scale(co).Sub(e2.Scale(s)) // square to the way to the commander
			good := true
			for k := range n {
				p := mid.Add(along.Scale((float64(k) - float64(n-1)/2) * step))
				q, ok := v.fits(def, c.Body, p)
				if good = ok && !v.planned(c.Body, q, info.Radius); !good {
					break
				}
			}
			if good {
				half := float64(n-1) / 2 * step
				return v.onGround(c.Body, mid.Sub(along.Scale(half))), v.onGround(c.Body, mid.Add(along.Scale(half+0.3*step))), true
			}
		}
	}
	return a, b, false
}

// room is open ground near the commander that def fits on.
func (v *lessonView) room(def protocol.DefID) (mathx.Vec3, bool) {
	c := v.commander()
	if c == nil || v.fits == nil {
		return mathx.Vec3{}, false
	}
	info := v.catalog[def]
	up := v.home.Norm()
	e1 := mathx.V3(0, 1, 0).ProjectOnPlane(up).Norm()
	e2 := e1.Cross(up)
	for ring := range 6 {
		d := 34 + info.Radius + float64(ring)*16
		for i := range 16 {
			s, co := math.Sincos(float64(i) * math.Pi / 8)
			p := v.home.Add(e1.Scale(d * s)).Add(e2.Scale(d * co))
			if q, ok := v.fits(def, c.Body, p); ok && !v.planned(c.Body, q, info.Radius) {
				return q, true
			}
		}
	}
	return mathx.Vec3{}, false
}
