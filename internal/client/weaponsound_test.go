package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// brightness is the mean frequency of s in Hz, by zero crossings.
func brightness(s []float64) float64 {
	n := 0
	for i := 1; i < len(s); i++ {
		if (s[i-1] < 0) != (s[i] < 0) {
			n++
		}
	}
	return float64(n) / 2 / (float64(len(s)) / audioRate)
}

func TestWeaponVoices(t *testing.T) {
	bright := map[sfxID]float64{}
	for id, v := range shotVoices {
		s := synthShot(v, uint32(id)+7)
		if len(s) != samplesFor(v.sec) {
			t.Errorf("%d: %d samples", id, len(s))
		}
		peak, head := 0.0, 0.0
		for i, x := range s {
			if math.IsNaN(x) {
				t.Fatalf("%d: NaN", id)
			}
			peak = max(peak, math.Abs(x))
			if i < len(s)/2 {
				head += x * x
			}
		}
		if math.Abs(peak-0.9) > 1e-9 || math.Abs(s[0]) > 0.05 || math.Abs(s[len(s)-1]) > 0.01 {
			t.Errorf("%d: peak %.2f, starts at %.2f, ends at %.2f: it would click", id, peak, s[0], s[len(s)-1])
		}
		if head == 0 {
			t.Errorf("%d: silent start", id)
		}
		bright[id] = brightness(s)
	}
	// Bigger is lower, or they would all sound the same.
	for _, c := range [][2]sfxID{{sfxFire, sfxBolt}, {sfxShell, sfxCannon}, {sfxCannon, sfxUber}, {sfxFire, sfxShell}, {sfxGun, sfxShell}, {sfxShell, sfxBlast}} {
		if bright[c[0]] < 1.2*bright[c[1]] {
			t.Errorf("sound %d (%.0f Hz) should be clearly brighter than %d (%.0f Hz)", c[0], bright[c[0]], c[1], bright[c[1]])
		}
	}
}

func TestFireSounds(t *testing.T) {
	a := &App{}
	for def, want := range map[protocol.DefID]sfxID{
		"assault_bot": sfxFire, "laser_tower": sfxBolt, "light_tank": sfxShell, "destroyer": sfxCannon, "battleship": sfxCannon,
		"artillery_bot": sfxMortar, "aa_vehicle": sfxMissile, "bomber": sfxBomb, "flame_tank": sfxFlame, "orbital_laser": sfxLance,
		"titan_bot": sfxStomp, "titan_vehicle": sfxCannon, "titan_air": sfxThunder,
		"bot_tesla": sfxThunder, "bot_aa": sfxMissile, "tank_armor": sfxFlame,
	} {
		if defs.Get(def) == nil {
			t.Errorf("no def %q", def)
		}
		if got, gain := fireSound(a.styleOf(def), false); got != want || gain <= 0.5 || gain > 1 {
			t.Errorf("%s: sound %d at %.2f, want %d", def, got, gain, want)
		}
	}
	if got, _ := fireSound(a.styleOf(defs.Commander), true); got != sfxUber {
		t.Errorf("Uber Cannon: %d", got)
	}
	for _, d := range defs.All {
		if want := d.Weapon.Range > 0 && d.Weapon.ProjectileSpeed == 0; hitscan(d.ID) != want {
			t.Errorf("hitscan(%s) = %v", d.ID, !want)
		}
	}
	for def, want := range map[protocol.DefID]sfxID{"assault_bot": sfxBoom, "energy_plant": sfxBlast, defs.Commander: sfxBlast} {
		if got := boomSound(defs.Info(defs.Get(def))); got != want {
			t.Errorf("%s dies with sound %d, want %d", def, got, want)
		}
	}
}

// Of a thousand shots in one tick, the nearest decides.
func TestSnapshotSounds(t *testing.T) {
	var l snapshotSounds
	cam := mathx.Vec3{X: 600}
	for i := range 1000 { // number 500 is the nearest
		l.hear(sfxFire, 0.8, mathx.Vec3{X: 500, Y: float64(i - 500)}, cam, 500)
	}
	if want := 0.8 * distanceGain(100, 500); l[sfxFire] != want {
		t.Errorf("%.3f, want %.3f", l[sfxFire], want)
	}
	if l[sfxShell] != 0 {
		t.Error("nothing else was fired")
	}
}

// audible is an App that counts plays: raylib ignores sounds with no data.
func audible() *App {
	a := &App{catalog: map[protocol.DefID]protocol.DefInfo{}, focus: 1, settings: DefaultSettings()}
	for _, d := range defs.Catalog() {
		a.catalog[d.ID] = d
	}
	a.curr = protocol.Snapshot{Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
	a.cam = NewOrbitCamera(500)
	a.audio.ok = true
	for i := range a.audio.sfx {
		a.audio.sfx[i] = sfx{voices: make([]rl.Sound, 1), limit: rateLimiter{max: 9, window: 0.1}}
	}
	return a
}

func TestAudioSnapshot(t *testing.T) {
	top := mathx.Vec3{Y: 1}
	unit := func(id protocol.EntityID, def protocol.DefID, health, built float64) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: def, Owner: 2, Body: 1, Pos: top.Scale(500), Health: health, MaxHealth: 100, Built: built, Forward: mathx.Vec3{X: 1}}
	}
	own := func(u protocol.UnitState) protocol.UnitState { u.Owner = localPlayer; return u }
	foe := unit(9, "bomber", 100, 1)
	foe.Pos = mathx.Vec3{X: 50, Y: 500}
	behind := foe
	behind.Pos.X = -50
	fighter := unit(1, "fighter", 100, 1)
	fighter.WeaponTarget = foe.ID
	one := func(us ...protocol.UnitState) protocol.Snapshot { return protocol.Snapshot{Tick: 2, Units: us} }
	for name, c := range map[string]struct {
		prev, curr protocol.Snapshot
		want       sfxID // sfxCount = silence
	}{
		"one shot kill":        {one(unit(1, "assault_bot", 100, 1)), one(), sfxBoom},
		"factory":              {one(unit(1, "bot_factory", 10, 1)), one(), sfxBlast},
		"site shot down":       {one(unit(1, "bot_factory", 5, 0.9)), one(), sfxBlast},
		"site called off":      {one(unit(1, "bot_factory", 90, 0.9)), one(), sfxCount},
		"lander takes off":     {one(unit(1, "orbital_lander", 100, 1)), one(), sfxCount},
		"own lander shot down": {one(own(unit(1, "orbital_lander", 100, 1))), one(), sfxBoom},
		"extractor upgraded":   {one(unit(1, "metal_extractor", 100, 1), unit(2, "metal_extractor_adv", 90, 0.9)), one(unit(2, "metal_extractor_adv", 100, 1)), sfxCount},
		"fighter fires":        {one(fighter, foe), one(fighter, foe), sfxGun},
		"fighter turns":        {one(fighter, behind), one(fighter, behind), sfxCount},
		"a tank fires":         {one(), protocol.Snapshot{Projectiles: []protocol.ProjectileState{{ID: 1, Body: 1, Pos: top.Scale(500), From: "light_tank"}}}, sfxShell},
		"on the other planet":  {one(), protocol.Snapshot{Projectiles: []protocol.ProjectileState{{ID: 1, Body: 2, Pos: top.Scale(500), From: "light_tank"}}}, sfxCount},
	} {
		a := audible()
		a.audioSnapshot(c.prev, c.curr)
		for id := range sfxCount {
			if played := len(a.audio.sfx[id].limit.times) > 0; played != (id == c.want) {
				t.Errorf("%s: sound %d played = %v, want only %d", name, id, played, c.want)
			}
		}
	}
}

// The Colossus's rings run out to where its stomp does full damage.
func TestQuakeReach(t *testing.T) {
	if got := defs.Get(defs.BotTitan).Weapon.SplashFull; got != quakeReach {
		t.Errorf("drawn %v, does full damage within %v", float64(quakeReach), got)
	}
}
