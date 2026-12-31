package client

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The help line at the bottom left names the mouse buttons and keys that do
// something right now: they differ between the planet and the system view, and
// by what is selected. It is one line that fits the default window.

const helpSize = 16

// helpState is what the help line depends on.
type helpState struct {
	system    bool      // solar system view
	placing   bool      // a structure is on the cursor
	metal     bool      // one that needs a metal spot
	mode      orderMode // the armed order
	units     bool      // the selection can move
	reclaim   bool      // ... and reclaim
	special   bool      // ... and fire the Uber Cannon
	factories bool      // the selection has factories
	rally     bool      // ... whose units leave them
	selected  bool      // anything is selected
	kinds     bool      // ... of more than one kind
	deletable bool      // the selection has own structures
	alerts    bool      // there have been alerts
	turned    bool      // north is not up
	ping      bool      // there are people on the team
}

// helpText is the line for s, with the player's key names.
func helpText(s helpState, keys ActionMap) string {
	k := func(act Action) string { return keyName(keys.Key(act)) }
	var parts []string
	add := func(key, what string) { parts = append(parts, key+": "+what) }
	switch {
	case s.system:
		add("right-drag", "rotate")
		add("middle-drag", "pan")
		add("scroll onto a planet", "go there")
		add(k(ActNextBody), "next planet")
		add(k(ActCommander), "commander")
		add(k(ActMenu), "menu")
	case s.placing:
		add("click", "build")
		if s.metal {
			add("drag", "all metal in a circle")
		} else {
			add("drag", "turn it")
			add("drag farther", "a line of them")
		}
		add("shift", "queue more")
		add("right-click / "+k(ActMenu), "cancel")
		add("letters", "other structures")
	case s.mode != modeNone: // the cursor says what it is (modeHint)
		add("click", "give the order")
		add("shift+click", "queue it")
		if s.units && (s.mode == modeMove || s.mode == modeAttack) {
			add("right-drag", "form a line")
		}
		add(k(ActMenu), "cancel")
	case s.units:
		add("right-click", "move, attack, assist")
		add("right-drag", "form a line")
		add("shift", "queue")
		if s.kinds {
			add(k(ActNextBody), "next kind")
		}
		add(k(ActMove), "move")
		add(k(ActAttackMove), "attack-move")
		add(k(ActPatrol), "patrol")
		add(k(ActHold), "hold position")
		if s.reclaim {
			add(k(ActReclaim), "reclaim")
		}
		if s.special {
			add(k(ActSpecial), "Uber Cannon")
		}
		add(k(ActStop), "stop")
	case s.factories:
		add("letters", "queue")
		add("shift", "queue 5")
		add("right-click a tile", "take one off")
		add(k(ActStop), "clear the queue")
		if s.special {
			add(k(ActSpecial), "launch the missile")
		}
		if s.rally {
			add("right-click the ground", "rally point")
			add(k(ActRepeat), "repeat")
		}
		add(k(ActDelete), "delete")
	case s.selected:
		if s.deletable {
			add(k(ActDelete), "delete")
		}
		add("shift+click", "select more")
		add(k(ActMenu), "deselect")
	default:
		add("click or drag", "select")
		if s.ping {
			add(k(ActPing), "ping")
		} else if s.alerts { // the line is full
			add(k(ActLastAlert), "last alert")
		} else {
			add("double-click", "all of that type")
		}
		add(orbitKeys(keys)+" / middle-drag", "turn")
		if s.turned { // whoever has got here knows the wheel
			add(k(ActNorth), "north up")
		} else {
			add("scroll", "zoom")
		}
		add(k(ActNextBody), "next planet")
		add(k(ActCommander), "commander")
		add(k(ActMenu), "menu")
	}
	return strings.Join(parts, "   ")
}

// orbitKeys names the camera keys.
func orbitKeys(keys ActionMap) string {
	acts := [4]Action{ActCamLeft, ActCamRight, ActCamUp, ActCamDown}
	names, same := make([]string, len(acts)), true
	d := DefaultActionMap()
	for i, act := range acts {
		names[i] = keyName(keys.Key(act))
		same = same && keys.Key(act) == d.Key(act)
	}
	if same {
		return "arrows"
	}
	return strings.Join(names, "/")
}

func (a *App) helpState() helpState {
	in := &a.input
	units, cat := a.curr.Units, a.catalog
	return helpState{
		system:    a.sys.on,
		placing:   in.placing != "",
		metal:     cat[in.placing].NeedsMetalSpot,
		mode:      in.mode(),
		units:     len(mobileUnits(in.sel, units, cat, nil)) > 0,
		reclaim:   len(reclaimers(in.sel, units, cat)) > 0,
		special:   len(specialUnits(in.sel, units, cat)) > 0,
		factories: len(in.roles.factories) > 0,
		rally:     len(patrollers(in.sel, units, cat)) > 0,
		selected:  len(in.sel) > 0,
		kinds:     len(in.selGroups) > 1,
		alerts:    len(a.alerts.past) > 0,
		turned:    a.turned(),
		ping:      a.canPing(),
		deletable: len(deletableStructures(in.sel, units, cat, localPlayer)) > 0,
	}
}

// drawHelpLine draws the line at the bottom left while nothing is selected: the
// selection's tray has it otherwise.
func (a *App) drawHelpLine() {
	if spectating(a.curr, localPlayer) || a.curr.Landing.On || len(a.input.selRows) > 0 { // landingdraw.go has its own
		return
	}
	line, x := helpText(a.helpState(), a.keys), px(18)
	if a.sandboxOpen() { // its menu is there
		if a.tip != nil { // and so is what it says about a tile
			return
		}
		x += podWidth()
		line = fitText(line, lineSize(helpSize), int32(float64(rl.GetScreenWidth())-x-podWidth()))
	}
	shadowText(faceBody, line, int32(x), int32(rl.GetScreenHeight())-12-lineSize(helpSize), lineSize(helpSize), visorText)
}
