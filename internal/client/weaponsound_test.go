package client

import (
	"math"
	"testing"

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
	for i := range 1000 {
		l.hear(sfxFire, 0.8, mathx.Vec3{X: 500, Y: float64(100 + i)}, cam, 500)
	}
	l.hear(sfxFire, 0.8, mathx.Vec3{X: 500}, cam, 500)
	if want := 0.8 * distanceGain(100, 500); l[sfxFire] != want {
		t.Errorf("%.3f, want %.3f", l[sfxFire], want)
	}
	if l[sfxShell] != 0 {
		t.Error("nothing else was fired")
	}
}
