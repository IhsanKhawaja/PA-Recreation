package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// What each weapon sounds like, by how its shots look (shotStyles, lookfx.go):
// a small gun cracks, a big one booms. Pure; audio.go plays them.

// fireSound is what a shot of def sounds like, and how loud next to the
// others. special is its special weapon.
func fireSound(s shotInfo, special bool) (sfxID, float64) {
	gain := min(0.55+0.2*s.power, 1)
	if special && s.style != shotNuke {
		return sfxUber, 1
	}
	switch s.style {
	case shotShell, shotFlak:
		if s.power >= 1.5 {
			return sfxCannon, gain
		}
		return sfxShell, gain
	case shotNuke:
		return sfxLaunch, 1
	case shotMissile:
		return sfxMissile, gain
	case shotTorpedo:
		return sfxMissile, 0.5 * gain
	case shotLance:
		return sfxLance, gain
	case shotBomb:
		return sfxBomb, gain
	case shotUnit:
		return sfxCannon, 1
	case shotMortar:
		return sfxMortar, gain
	case shotFire:
		return sfxFlame, gain
	case shotStomp:
		return sfxStomp, 1
	case shotStorm:
		return sfxThunder, gain
	}
	if s.power >= 1 {
		return sfxBolt, gain
	}
	return sfxFire, gain
}

// boomSound is what def's death sounds like.
func boomSound(d protocol.DefInfo) sfxID {
	if d.Kind == protocol.DefStructure || d.BlastRadius > 0 || d.MaxHealth >= 1500 {
		return sfxBlast
	}
	return sfxBoom
}

// hitscan reports whether def's weapon hits at once and leaves no projectile.
func hitscan(def protocol.DefID) bool {
	return def == "fighter" || def == "fighter_adv" || def == "solar_drone" || def == "bot_nanoswarm"
}

// gunFiring reports whether u's hitscan gun is most likely firing: its target
// is in range and ahead, like for the tracers (lookfx.go).
func (a *App) gunFiring(u *protocol.UnitState, s protocol.Snapshot) bool {
	if u.WeaponTarget == 0 || !hitscan(u.Def) {
		return false
	}
	i, ok := findUnit(s.Units, u.WeaponTarget)
	if !ok || s.Units[i].Body != u.Body {
		return false
	}
	to := s.Units[i].Pos.Sub(u.Pos)
	return to.Len() < a.catalog[u.Def].WeaponRange+10 && to.Norm().Dot(u.Forward.Norm()) > 0.7
}

// died reports whether u, gone from snapshot now, was destroyed. It wasn't if
// it just left sight (fog of war) or the planet, gave way to its upgrade, or
// was a building site somebody called off. doors are doorways of now.
func (a *App) died(u *protocol.UnitState, now protocol.Snapshot, doors []protocol.UnitState) bool {
	if u.Built < 1 && u.Health > 0.5*u.MaxHealth*u.Built {
		return false
	}
	return !bodyGone(now, u.Body) && !a.fogHidden(u.Body, u.Pos, u.Owner) && !leftWhole(u, doors, a.catalog)
}
