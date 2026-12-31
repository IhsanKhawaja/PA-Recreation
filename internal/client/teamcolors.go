package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Player colors. Red and green look alike to people with red-green color
// blindness (about 1 in 12 men), so Settings > Gameplay has a second set in
// which player 3 is white. The later colors of that set differ in how light
// they are more than in hue, as there are few hues left to tell eight players apart.

// Values of GameplaySettings.PlayerColors.
const (
	playerColorsStandard = "standard"
	playerColorsClear    = "red_green_clear"
)

var playerColorSets = []string{playerColorsStandard, playerColorsClear}

// teamColors is indexed by owner (0 = unowned).
var teamColors = teamColorSet(playerColorsStandard)

// numOwners is how many colors there are: one for each player, and that of
// what nobody owns. The unit shader has an array of this size (lookUnitVS).
const numOwners = MaxSlots + 1

func teamColorSet(set string) []rl.Color {
	cs := []rl.Color{
		rl.NewColor(180, 180, 180, 255), // 0: neutral
		rl.NewColor(60, 140, 255, 255),  // 1: blue
		rl.NewColor(235, 70, 60, 255),   // 2: red
		rl.NewColor(80, 210, 110, 255),  // 3: green
		rl.NewColor(240, 200, 60, 255),  // 4: yellow
		rl.NewColor(170, 60, 245, 255),  // 5: purple
		rl.NewColor(255, 134, 0, 255),   // 6: orange
		rl.NewColor(75, 238, 255, 255),  // 7: cyan
		rl.NewColor(238, 124, 180, 255), // 8: pink
	}
	if set == playerColorsClear {
		cs[3] = rl.NewColor(255, 255, 255, 255) // white
		cs[5] = rl.NewColor(39, 33, 255, 255)   // deep blue
		cs[6] = rl.NewColor(163, 32, 67, 255)   // dark red
		cs[7] = rl.NewColor(176, 202, 253, 255) // pale blue
		cs[8] = rl.NewColor(121, 21, 107, 255)  // plum
	}
	return cs
}

// setPlayerColors switches the set while the game runs. The renderers hold the
// colors, so they load again.
func (a *App) setPlayerColors(set string) {
	teamColors = teamColorSet(set)
	drawLoading("Changing player colors...")
	a.unloadGraphics()
	if got, err := a.loadGraphics(a.quality); err != nil {
		a.pause.status = err.Error()
		a.settings.Graphics.Quality = got.String()
	}
}

// iconTint is a player's color on the 2D icons: white marks need something
// darker than white around them.
func iconTint(owner protocol.PlayerID) rl.Color {
	c := teamColors[int(owner)%len(teamColors)]
	if min(c.R, c.G, c.B) > 200 {
		return rl.NewColor(175, 175, 190, c.A)
	}
	return c
}
