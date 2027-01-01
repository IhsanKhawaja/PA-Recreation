package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Player colors. Red and green look alike to people with red-green color
// blindness (about 1 in 12 men), so Settings > Gameplay has a second set in
// which player 3 is white and 5 to 8 differ in how light they are as well as in
// hue: there are too few hues that everybody can tell apart for eight players.
//
// Players 9 to 32 have colors that a search found: of all that are neither grey nor too dark
// to show, those farthest from each other and from the first eight, the most different ones
// first. So twelve players are about as easy to tell apart as eight; of 32 some are close, and
// the boxes at the top left say whose is whose.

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
		cs[5] = rl.NewColor(69, 32, 216, 255)   // indigo
		cs[6] = rl.NewColor(132, 33, 57, 255)   // maroon
		cs[7] = rl.NewColor(241, 185, 255, 255) // light pink
		cs[8] = rl.NewColor(0, 129, 143, 255)   // teal
	}
	more := &moreColors
	if set == playerColorsClear {
		more = &clearColors
	}
	for _, c := range more {
		cs = append(cs, rl.NewColor(uint8(c>>16), uint8(c>>8), uint8(c), 255))
	}
	return cs
}

// moreColors are those of players 9 and up (0xRRGGBB), clearColors the same in the second set.
var moreColors = [MaxSlots - 8]uint32{
	0x5a5a00, 0x009687, 0xa50f4b, 0x0f5aa5, 0xd2ff1e, 0x2d8700,
	0xb4c3ff, 0x96a52d, 0x0f87a5, 0x783c87, 0x1e694b, 0x001eff,
	0x8778b4, 0xb4872d, 0xff9687, 0xa5f0d2, 0xffc3ff, 0x875a1e,
	0x5ac3ff, 0xf0f0b4, 0x962d1e, 0xe10096, 0xffc396, 0xd287ff,
}

var clearColors = [MaxSlots - 8]uint32{
	0x4b9678, 0xd2ffc3, 0x00695a, 0x3c5a00, 0x00964b, 0xa5b496,
	0xc3d287, 0x0069a5, 0xb4e1c3, 0xc3a51e, 0x4b9696, 0xb40f5a,
	0x4b4bff, 0x00a5c3, 0xe1ff87, 0x872d78, 0x787800, 0xffe1ff,
	0xb4a569, 0xa53c3c, 0x008778, 0xff0078, 0x0087c3, 0x96a5ff,
}

// setPlayerColors switches the set while the game runs. Everything reads teamColors as
// it draws, but for the units' shader and the pictures of the player's own units.
func (a *App) setPlayerColors(set string) {
	own := teamColors[localPlayer]
	teamColors = a.battleColors(teamColorSet(set)) // galaxy.go
	if a.lookOn() {
		a.look.setTeams()
	}
	if a.icons != nil && teamColors[localPlayer] != own {
		a.icons.unload()
		a.icons = newIconSet(a.unitR, a.defOrder)
	}
}

// iconTint is a player's color on the 2D icons: white marks need something
// darker than white around them.
func iconTint(owner protocol.PlayerID) rl.Color {
	c := teamColors[int(owner)%len(teamColors)]
	if min(c.R, c.G, c.B) > 230 {
		return rl.NewColor(175, 175, 190, c.A)
	}
	return c
}
