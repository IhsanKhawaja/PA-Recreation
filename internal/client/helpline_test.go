package client

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// helpStates are the lines a player can see.
var helpStates = map[string]helpState{
	"nothing":    {},
	"alerted":    {alerts: true},
	"turned":     {alerts: true, turned: true},
	"system":     {system: true},
	"placing":    {placing: true, selected: true, units: true},
	"extractors": {placing: true, metal: true, selected: true, units: true},
	"units":      {units: true, selected: true},
	"commander":  {units: true, selected: true, reclaim: true, special: true},
	"mixed":      {units: true, selected: true, kinds: true, reclaim: true, special: true},
	"factories":  {factories: true, rally: true, selected: true, deletable: true},
	"structures": {selected: true, deletable: true},
	"attack":     {mode: modeAttack, units: true, selected: true},
	"patrol":     {mode: modePatrol, units: true, selected: true},
}

func TestHelpTextFits(t *testing.T) {
	// The font can only be measured in a window. The commander's line is 3.5 pixels
	// a character, so 200 fit between the build menu and the map at the default 1280.
	for name, s := range helpStates {
		if h := helpText(s, DefaultActionMap()); len(h) > 200 {
			t.Errorf("%s: %d characters: %q", name, len(h), h)
		}
	}
}

// Every order key that works on the selection is named, by the player's own
// binding.
func TestHelpTextKeys(t *testing.T) {
	keys := DefaultActionMap()
	keys.keys[ActAttackMove] = rl.KeyF
	h := helpText(helpStates["commander"], keys)
	for _, want := range []string{"F: attack-move", "Q: move", "P: patrol", "H: hold position", "C: reclaim", "D: Uber Cannon", "S: stop", "shift: queue", "right-drag: form a line"} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q in %q", want, h)
		}
	}
	if h := helpText(helpStates["units"], keys); strings.Contains(h, "reclaim") || strings.Contains(h, "Uber") {
		t.Errorf("tanks can't do that: %q", h)
	}
	if h := helpText(helpState{alerts: true}, keys); !strings.Contains(h, "Space: last alert") {
		t.Errorf("there was an alert: %q", h)
	}
	if h := helpText(helpState{}, keys); !strings.Contains(h, "arrows") {
		t.Errorf("default camera keys are the arrows: %q", h)
	}
	keys.keys[ActCamLeft] = rl.KeyHome
	if h := helpText(helpState{}, keys); strings.Contains(h, "arrows") || !strings.Contains(h, keyName(rl.KeyHome)+"/") {
		t.Errorf("rebound camera keys must show: %q", h)
	}
}
