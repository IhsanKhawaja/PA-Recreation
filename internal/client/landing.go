package client

import (
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The landing phase (G12): before the game begins, the player clicks where the
// commander comes down, inside a zone around a metal cluster. Where there are several
// planets to start on, there is a zone on each that has room for the player, and a row of
// buttons goes from one to the other (landingdraw.go). This file is
// pure (no raylib calls); landingdraw.go wires the mouse and paints. The sim
// decides which cells are open (LandingZone.Cells).

// landingZones returns player's zones while the phase lasts, the one on the first planet first.
func landingZones(s protocol.LandingState, player protocol.PlayerID) (out []protocol.LandingZone) {
	for _, z := range s.Zones {
		if s.On && z.Player == player {
			out = append(out, z)
		}
	}
	return out
}

// landingZoneOf returns the one of them that player has chosen, or else the first.
func landingZoneOf(s protocol.LandingState, player protocol.PlayerID) (protocol.LandingZone, bool) {
	return zoneOn(landingZones(s, player), 0)
}

// zoneOn returns the one of a player's zones that is on body, or if there is none the chosen one,
// or the first.
func zoneOn(zones []protocol.LandingZone, body protocol.BodyID) (protocol.LandingZone, bool) {
	if len(zones) == 0 {
		return protocol.LandingZone{}, false
	}
	at := 0
	for i, z := range zones {
		if z.Body == body {
			return z, true
		}
		if z.Chosen {
			at = i
		}
	}
	return zones[at], true
}

// landingKey is the zone that number key n goes to, as its planet is numbered (0 for the tenth).
func landingKey(zones []protocol.LandingZone, n int) (protocol.LandingZone, bool) {
	for _, z := range zones {
		if int(z.Body)%10 == n && len(zones) > 1 {
			return z, true
		}
	}
	return protocol.LandingZone{}, false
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

// landingLeft is how much of the time from the last choice to the ground is left, 1 to 0.
func landingLeft(s *protocol.LandingState, alpha float64) float64 {
	left := float64(s.TicksLeft) + 1 - alpha
	if s.Stage == protocol.LandingCountdown {
		left += protocol.DropTicks
	}
	return mathx.Clamp(left/(protocol.CountdownTicks+protocol.DropTicks), 0, 1)
}

// teamView is where the camera shows zone z of a player together with those of the allies
// among zones on that planet, and how far out, in body radii: between the middle of all and
// the player's own, which must be easy to click.
func teamView(z protocol.LandingZone, zones []protocol.LandingZone, radius float64) (over mathx.Vec3, dist float64) {
	sum := z.Center.Norm()
	near := []protocol.LandingZone{z}
	for _, q := range zones {
		if q.Body == z.Body && q.Player != z.Player && allied(q.Player, z.Player) {
			near, sum = append(near, q), sum.Add(q.Center.Norm())
		}
	}
	if len(near) == 1 || sum.Len() < 0.5*float64(len(near)) { // alone, or all around the planet
		return z.Center, landingView
	}
	over = sum.Norm().Lerp(z.Center.Norm(), 0.4).Norm()
	wide := 0.0
	for _, q := range near {
		wide = math.Max(wide, over.AngleTo(q.Center.Norm())+q.Radius/radius)
	}
	return over, mathx.Clamp(1+wide/0.4, landingView, teamViewMost)
}

// alliesOn is who of me's team has chosen a place on body.
func alliesOn(s protocol.LandingState, body protocol.BodyID, me protocol.PlayerID) (out []protocol.PlayerID) {
	for _, z := range s.Zones {
		if z.Body == body && z.Chosen && z.Player != me && allied(z.Player, me) {
			out = append(out, z.Player)
		}
	}
	return out
}

// landingText is the banner: a title and what to do. z is the zone in view, one of zones.
func landingText(z protocol.LandingZone, zones []protocol.LandingZone, confirm string) (title, sub string) {
	if i := slices.IndexFunc(zones, func(z protocol.LandingZone) bool { return z.Chosen }); len(zones) > 1 {
		if i >= 0 {
			return fmt.Sprintf("READY TO LAND ON %d", zones[i].Body), "Waiting for the others. Choose again to change your mind"
		}
		return "CHOOSE WHERE TO LAND", "Pick a planet, then click near the yellow metal, or press " + confirm + " for the marked spot"
	}
	if z.Chosen {
		return "READY TO LAND", "Waiting for the others. Click again to change your mind"
	}
	return "CHOOSE WHERE TO LAND", "Click near the yellow metal, or press " + confirm + " for the marked spot. Destroy the enemy commander to win"
}
