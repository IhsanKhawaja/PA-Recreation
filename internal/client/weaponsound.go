package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// What each weapon sounds like, by how its shots look (shotStyles, lookfx.go):
// a small gun cracks, a big one booms. Pure; audio.go plays them.

// shotVoice describes a shot's sound: a sinking tone for the body of it and
// filtered noise for the blast.
type shotVoice struct {
	sec              float64
	from, to, fade   float64 // the tone: Hz at the start and the end, and how fast it dies (per second)
	tone             float64 // its share, 0 to 1; the rest is noise
	cut, cutTo, blow float64 // the noise: low-pass in Hz at the start and the end, and how fast it dies
	attack           float64 // seconds until full volume
}

var shotVoices = map[sfxID]shotVoice{
	sfxFire:    {0.12, 1300, 420, 32, 0.7, 5000, 1500, 45, 0.001},  // light energy bolts
	sfxBolt:    {0.22, 760, 170, 17, 0.7, 3200, 700, 24, 0.002},    // heavy energy bolts
	sfxGun:     {0.10, 240, 120, 50, 0.25, 6500, 2500, 48, 0.0005}, // fighters' machine guns
	sfxShell:   {0.28, 210, 70, 18, 0.45, 3800, 500, 26, 0.001},    // a tank's gun
	sfxCannon:  {0.55, 120, 38, 8, 0.5, 2200, 200, 12, 0.002},      // ships' and heavy guns
	sfxMortar:  {0.45, 150, 48, 11, 0.65, 1100, 250, 15, 0.004},    // the thump of a lobbed shell
	sfxMissile: {0.55, 300, 90, 12, 0.12, 900, 4200, 6, 0.05},      // a rocket motor lighting
	sfxBomb:    {0.40, 900, 420, 4, 0.8, 1500, 900, 8, 0.05},       // a falling whistle
	sfxFlame:   {0.40, 110, 70, 9, 0.2, 700, 1800, 6, 0.04},        // burning fuel
	sfxLance:   {0.60, 1900, 260, 5, 0.8, 5200, 900, 7, 0.003},     // the satellite's beam
	sfxUber:    {1.10, 95, 28, 3.2, 0.55, 2600, 120, 4.5, 0.01},    // the Uber Cannon
	sfxStomp:   {1.30, 58, 22, 3.6, 0.6, 700, 80, 4, 0.004},        // a titan puts its foot down
	sfxThunder: {1.00, 320, 60, 9, 0.2, 7000, 260, 5, 0.0008},      // a crack and its rumble
	sfxBlast:   {1.60, 70, 24, 2.6, 0.4, 1500, 90, 3.2, 0.006},     // something big blows up
}

// synthShot renders v.
func synthShot(v shotVoice, seed uint32) []float64 {
	n := samplesFor(v.sec)
	out := make([]float64, n)
	nz := noise(seed)
	phase, lp, lp2, peak := 0.0, 0.0, 0.0, 0.0
	hiss := make([]float64, n)
	for i := range hiss {
		k := float64(i) / float64(max(n-1, 1))
		cut := v.cut * math.Pow(v.cutTo/v.cut, k)
		mix := 1 - math.Exp(-2*math.Pi*cut/audioRate)
		lp += mix * (nz.next() - lp)
		lp2 += mix * (lp - lp2) // twice, for a steeper filter
		hiss[i] = lp2 * math.Exp(-v.blow*float64(i)/audioRate)
		peak = max(peak, math.Abs(hiss[i]))
	}
	for i := range out {
		t := float64(i) / audioRate
		k := float64(i) / float64(max(n-1, 1))
		phase += 2 * math.Pi * v.from * math.Pow(v.to/v.from, k) / audioRate
		tail := min(1, float64(n-1-i)/200) // no click at the end
		out[i] = (v.tone*math.Sin(phase)*math.Exp(-v.fade*t) + (1-v.tone)*hiss[i]/peak) * min(1, t/v.attack) * tail
	}
	return normalize(out, 0.9)
}

// fireSound is what a shot of def sounds like, and how loud next to the
// others. special is its special weapon.
func fireSound(s shotInfo, special bool) (sfxID, float64) {
	gain := min(0.55+0.2*s.power, 1)
	if special && s.style != shotNuke {
		return sfxUber, 1
	}
	switch s.style {
	case shotShell:
		if s.power >= 1.5 {
			return sfxCannon, gain
		}
		return sfxShell, gain
	case shotNuke:
		return sfxMissile, 1
	case shotMissile:
		return sfxMissile, gain
	case shotLance:
		return sfxLance, gain
	case shotBomb:
		return sfxBomb, gain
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
func hitscan(def protocol.DefID) bool { return def == "fighter" || def == "fighter_adv" }

// gunFiring reports whether u's hitscan gun is most likely firing: its target
// is in range and ahead, like for the tracers (lookfx.go).
func (a *App) gunFiring(u *protocol.UnitState, s protocol.Snapshot) bool {
	if u.WeaponTarget == 0 || !hitscan(u.Def) {
		return false
	}
	i, ok := slices.BinarySearchFunc(s.Units, u.WeaponTarget, func(v protocol.UnitState, id protocol.EntityID) int { return cmp.Compare(v.ID, id) })
	if !ok || s.Units[i].Body != u.Body {
		return false
	}
	to := s.Units[i].Pos.Sub(u.Pos)
	return to.Len() < a.catalog[u.Def].WeaponRange+10 && to.Norm().Dot(u.Forward.Norm()) > 0.7
}

// died reports whether u, gone from snapshot now, was destroyed. It wasn't if
// it just left sight (fog of war) or the planet, gave way to its upgrade, or
// was a building site somebody called off.
func (a *App) died(u *protocol.UnitState, now protocol.Snapshot) bool {
	if u.Built < 1 && u.Health > 0.5*u.MaxHealth*u.Built {
		return false
	}
	return !a.fogHidden(u.Body, u.Pos, u.Owner) && !leftWhole(u, now.Units, a.catalog)
}
