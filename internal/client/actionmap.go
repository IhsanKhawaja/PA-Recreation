package client

import (
	"errors"
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Action map (U1): every keyboard input goes through one Action -> Key table
// instead of hardcoded rl.IsKeyPressed(rl.KeyX) calls, so the player can
// rebind keys in Settings > Controls and the binding survives a restart
// (settings.go stores it by action name and key name).
//
// Keys are raylib key codes. Build-menu and factory letters are not in this
// table: they come from the catalog's Hotkey fields (hud.go, resolveKey) and
// are data, not fixed bindings. Shift is a click/queue modifier, not an action.
// The number row belongs to unit groups and camera spots (bookmarks.go).
//
// Adding an action (e.g. G9 "Delete structure" on Delete/Backspace):
//  1. add an Action constant before numActions,
//  2. add its actionDefs entry (stable JSON name, label, default key, camera?),
//  3. handle it where keys are dispatched (input.go, keyActions / doKeyAction).
// Nothing else: the Controls tab, conflict detection, reset and persistence
// all iterate actionDefs.

// Action is a rebindable keyboard action.
type Action uint8

const (
	ActNone       Action = iota
	ActMenu              // Esc: close the innermost open thing, else open the pause menu
	ActStop              // stop the selected units
	ActAttackMove        // the next right-click is an attack-move
	ActNextBody          // several kinds selected: the next one (kinds.go), else camera focus: next planet / moon
	ActConfirm           // Enter: confirm a dialog; restart on the game-over screen
	ActCamLeft           // orbit the camera
	ActCamRight
	ActCamUp
	ActCamDown
	ActDelete       // delete the selected own structures (asks first, G9)
	ActDeleteAlt    // second key for ActDelete (an action has one key)
	ActMove         // the next click on the ground is a move (G14 command panel)
	ActPatrol       // the next press-and-drag on the ground is a patrol (G14)
	ActSpecial      // the next click fires the special weapon there (R3)
	ActReclaim      // the next press-and-drag on the ground is a circle to reclaim (R6)
	ActRepeat       // the selected factories build their queue over and over, or stop doing so
	ActRepair       // the next press-and-drag on the ground is a circle to repair
	ActCommander    // the camera goes back to the commander, as at the start of a match
	ActIdleBuilders // select the idle fabricators (armykeys.go)
	ActPower        // switch the selection off, to save energy, and on again (power.go)
	ActFire         // the next fire mode: at will, return fire, hold fire (firemode.go)
	ActPoint        // show allies the place under the mouse at once (ping.go)
	ActHold         // the selected units stay where they are (CmdHold)
	ActLastAlert    // the camera goes to the last alert, and to the ones before it (alerts.go)
	ActHoldMatch    // the match stands still, or goes on, and takes orders meanwhile; the Pause key does it too (tempo.go)
	ActSlower       // the match goes slower
	ActFaster       // and faster
	ActNorth        // the view turns once, until north is up (north.go)
	ActPing         // the next click shows allies a place (ping.go)
	ActFollow       // the camera goes along with the selection (camfollow.go)
	ActAssist       // the next click or press-and-drag is what to help build (areahelp.go)
	ActLoad         // ... is what transports pick up, or where they set it down; again: the other
	numActions
)

// actionDef describes one action. name is the stable id used in the settings
// file: never rename one, or saved bindings for it are lost.
type actionDef struct {
	act    Action
	name   string
	label  string
	key    int32 // default key
	camera bool  // moves the camera: letters are not allowed (CLAUDE.md, letters are hotkeys)
}

// actionDefs lists every action in Controls-tab order, which is also the
// priority order of ActionsFor.
var actionDefs = []actionDef{
	{ActMenu, "menu", "Pause menu / cancel", rl.KeyEscape, false},
	{ActStop, "stop", "Stop", rl.KeyS, false},
	{ActHold, "hold", "Hold position", rl.KeyH, false},
	{ActAttackMove, "attack_move", "Attack-move", rl.KeyA, false},
	{ActMove, "move", "Move", rl.KeyQ, false},
	{ActPatrol, "patrol", "Patrol", rl.KeyP, false},
	{ActReclaim, "reclaim", "Reclaim", rl.KeyC, false},
	{ActRepair, "repair", "Repair", rl.KeyComma, false},
	{ActAssist, "assist", "Assist", rl.KeyLeftBracket, false},
	{ActLoad, "load", "Load / unload transports", rl.KeyRightBracket, false},
	{ActSpecial, "special", "Uber Cannon", rl.KeyD, false},
	{ActFire, "fire", "Fire at will / return / hold", rl.KeyPeriod, false},
	{ActPower, "power", "Switch off / on (saves energy)", rl.KeySemicolon, false},
	{ActIdleBuilders, "idle_builders", "Select idle fabricators", rl.KeyF, false},
	{ActPing, "ping", "Ping, then click a place", rl.KeyG, false},
	{ActPoint, "point", "Ping under the cursor", rl.KeySlash, false},
	{ActRepeat, "repeat", "Repeat factory queue", rl.KeyW, false},
	{ActDelete, "delete", "Delete structures", rl.KeyBackspace, false},
	{ActDeleteAlt, "delete_alt", "Delete structures (2nd key)", rl.KeyDelete, false},
	{ActConfirm, "confirm", "Confirm dialog / restart", rl.KeyEnter, false},
	{ActHoldMatch, "hold_match", "Pause and give orders", rl.KeyBackSlash, false},
	{ActSlower, "slower", "Slower match", rl.KeyMinus, false},
	{ActFaster, "faster", "Faster match", rl.KeyEqual, false},
	{ActNextBody, "next_body", "Next kind selected / next planet", rl.KeyTab, true},
	{ActCommander, "commander", "Camera back to commander", rl.KeyF1, true},
	{ActNorth, "north", "Turn the view north", rl.KeyGrave, true}, // Titans' N builds something here, and letters never move the camera
	{ActFollow, "follow", "Camera follows the selection", rl.KeyApostrophe, true},
	{ActLastAlert, "last_alert", "Go to the last alert", rl.KeySpace, true},
	{ActCamLeft, "cam_left", "Camera orbit left", rl.KeyLeft, true},
	{ActCamRight, "cam_right", "Camera orbit right", rl.KeyRight, true},
	{ActCamUp, "cam_up", "Camera orbit up", rl.KeyUp, true},
	{ActCamDown, "cam_down", "Camera orbit down", rl.KeyDown, true},
}

func defOf(a Action) (actionDef, bool) {
	for _, d := range actionDefs {
		if d.act == a {
			return d, true
		}
	}
	return actionDef{}, false
}

// ActionMap maps each action to one key.
type ActionMap struct {
	keys [numActions]int32
}

// DefaultActionMap returns the default bindings.
func DefaultActionMap() ActionMap {
	var m ActionMap
	m.Reset()
	return m
}

// Reset restores every default binding.
func (m *ActionMap) Reset() {
	for _, d := range actionDefs {
		m.keys[d.act] = d.key
	}
}

// Key is the key bound to a (0 if none).
func (m ActionMap) Key(a Action) int32 {
	if a >= numActions {
		return 0
	}
	return m.keys[a]
}

// Rebind errors.
var (
	ErrUnknownAction = errors.New("unknown action")
	ErrUnknownKey    = errors.New("key cannot be bound")
	ErrLetterCamera  = errors.New("letter keys are reserved for hotkeys and never move the camera")
)

// Rebind binds a to key. Conflicts are allowed (the UI warns, see
// ConflictsWith); a letter on a camera action and keys keyName doesn't know
// are refused.
func (m *ActionMap) Rebind(a Action, key int32) error {
	d, ok := defOf(a)
	if !ok {
		return ErrUnknownAction
	}
	if _, ok := keyNames[key]; !ok {
		return ErrUnknownKey
	}
	if d.camera && isLetter(key) {
		return ErrLetterCamera
	}
	m.keys[a] = key
	return nil
}

// ConflictsWith lists the other actions bound to the same key as a, in
// actionDefs order.
func (m ActionMap) ConflictsWith(a Action) []Action {
	k := m.Key(a)
	if k == 0 {
		return nil
	}
	var out []Action
	for _, d := range actionDefs {
		if d.act != a && m.keys[d.act] == k {
			out = append(out, d.act)
		}
	}
	return out
}

// ActionsFor lists the actions bound to key, in actionDefs order.
func (m ActionMap) ActionsFor(key int32) []Action {
	var out []Action
	for _, d := range actionDefs {
		if key != 0 && m.keys[d.act] == key {
			out = append(out, d.act)
		}
	}
	return out
}

// Bound reports whether key is bound to a.
func (m ActionMap) Bound(a Action, key int32) bool { return key != 0 && m.Key(a) == key }

// Export returns the bindings by action name and key name (the settings file form).
func (m ActionMap) Export() map[string]string {
	out := make(map[string]string, len(actionDefs))
	for _, d := range actionDefs {
		out[d.name] = keyName(m.keys[d.act])
	}
	return out
}

// ActionMapFrom builds a map from the settings file form. Missing, unknown or
// invalid entries keep their defaults.
func ActionMapFrom(saved map[string]string) ActionMap {
	m := DefaultActionMap()
	for _, d := range actionDefs {
		name, ok := saved[d.name]
		if !ok {
			continue
		}
		if k, ok := keyFromName(name); ok {
			_ = m.Rebind(d.act, k) // refused bindings keep the default
		}
	}
	return m
}

func isLetter(key int32) bool { return key >= rl.KeyA && key <= rl.KeyZ }

// keyRune maps a letter key to 'a'..'z' (the catalog's Hotkey letters), and
// every other key to 0.
func keyRune(k int32) rune {
	if isLetter(k) {
		return 'a' + rune(k-rl.KeyA)
	}
	return 0
}

// keyNames names every bindable key. Keys missing here can't be bound.
var keyNames = func() map[int32]string {
	m := map[int32]string{
		rl.KeySpace: "Space", rl.KeyEscape: "Escape", rl.KeyEnter: "Enter", rl.KeyTab: "Tab",
		rl.KeyBackspace: "Backspace", rl.KeyInsert: "Insert", rl.KeyDelete: "Delete",
		rl.KeyRight: "Right", rl.KeyLeft: "Left", rl.KeyDown: "Down", rl.KeyUp: "Up",
		rl.KeyPageUp: "PageUp", rl.KeyPageDown: "PageDown", rl.KeyHome: "Home", rl.KeyEnd: "End",
		rl.KeyLeftShift: "LeftShift", rl.KeyLeftControl: "LeftCtrl", rl.KeyLeftAlt: "LeftAlt",
		rl.KeyRightShift: "RightShift", rl.KeyRightControl: "RightCtrl", rl.KeyRightAlt: "RightAlt",
		rl.KeyMinus: "-", rl.KeyEqual: "=", rl.KeyComma: ",", rl.KeyPeriod: ".", rl.KeySlash: "/",
		rl.KeySemicolon: ";", rl.KeyApostrophe: "'", rl.KeyLeftBracket: "[", rl.KeyRightBracket: "]",
		rl.KeyBackSlash: "\\", rl.KeyGrave: "`", rl.KeyKpEnter: "KpEnter",
	}
	for k := int32(rl.KeyA); k <= rl.KeyZ; k++ {
		m[k] = string(rune('A' + k - rl.KeyA))
	}
	for k := int32(rl.KeyZero); k <= rl.KeyNine; k++ {
		m[k] = string(rune('0' + k - rl.KeyZero))
	}
	for k := int32(rl.KeyKp0); k <= rl.KeyKp9; k++ {
		m[k] = fmt.Sprintf("Kp%d", k-rl.KeyKp0)
	}
	for k := int32(rl.KeyF1); k <= rl.KeyF12; k++ {
		m[k] = fmt.Sprintf("F%d", k-rl.KeyF1+1)
	}
	return m
}()

// keyName is the display and settings-file name of key ("" for none, "Key N" if unknown).
func keyName(key int32) string {
	if key == 0 {
		return ""
	}
	if n, ok := keyNames[key]; ok {
		return n
	}
	return fmt.Sprintf("Key %d", key)
}

// keyFromName is keyName's inverse for bindable keys.
func keyFromName(name string) (int32, bool) {
	for k, n := range keyNames { // names are unique, so order doesn't matter
		if n == name {
			return k, true
		}
	}
	return 0, false
}
