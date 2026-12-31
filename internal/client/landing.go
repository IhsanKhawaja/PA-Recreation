package client

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The landing phase (G12): before the game begins, the player clicks where the
// commander comes down, inside a zone around a metal cluster. This file is
// pure (no raylib calls); landingdraw.go wires the mouse and paints. The sim
// decides which cells are open (LandingZone.Cells).

// landingZoneOf returns player's zone while the phase lasts.
func landingZoneOf(s protocol.LandingState, player protocol.PlayerID) (protocol.LandingZone, bool) {
	i := slices.IndexFunc(s.Zones, func(z protocol.LandingZone) bool { return z.Player == player })
	if !s.On || i < 0 {
		return protocol.LandingZone{}, false
	}
	return s.Zones[i], true
}

// landingCheck reports whether a commander can come down at pos (planet-local
// on body) in zone z, and if not why.
func landingCheck(z protocol.LandingZone, loc *geo.Locator, body protocol.BodyID, pos mathx.Vec3) (ok bool, reason string) {
	dir := pos.Norm()
	if body != z.Body || dir == (mathx.Vec3{}) {
		return false, "outside your landing zone"
	}
	if _, ok := slices.BinarySearch(z.Cells, loc.Nearest(dir)); ok {
		return true, ""
	}
	if z.Center.Norm().AngleTo(dir)*pos.Len() > z.Radius {
		return false, "outside your landing zone"
	}
	return false, "no room to land here"
}

// landCommand is the choice of pos.
func landCommand(player protocol.PlayerID, body protocol.BodyID, pos mathx.Vec3) protocol.Command {
	return protocol.Command{Player: player, Kind: protocol.CmdLand, Body: body, Pos: pos}
}

// landingSeconds is what the countdown shows: whole seconds, rounded up.
func landingSeconds(ticks, rate int) int { return (ticks + rate - 1) / rate }

// landingText is the banner: a title and what to do.
func landingText(z protocol.LandingZone, confirm string) (title, sub string) {
	if z.Chosen {
		return "READY TO LAND", "Waiting for the others. Click again to change your mind"
	}
	return "CHOOSE WHERE TO LAND", "Click near the yellow metal, or press " + confirm + " for the marked spot. Destroy the enemy commander to win"
}
