package sim

import "testing"

// AT1: the home planet carries an atmosphere in its TerrainData; the moon is airless.
func TestAtmosphereHomeOnly(t *testing.T) {
	w := New(moonConfig(1))
	home, ok := w.Terrain(1)
	if !ok || !home.Atmosphere.HasAir() || home.Atmosphere != HomeAtmosphere {
		t.Fatalf("home atmosphere = %+v, want %+v", home.Atmosphere, HomeAtmosphere)
	}
	if h := home.Atmosphere.Height; h < 0.03 || h > 0.08 {
		t.Errorf("home shell height %.3f R, want 0.03..0.08", h)
	}
	moon, ok := w.Terrain(MoonID)
	if !ok || moon.Atmosphere.HasAir() {
		t.Fatalf("moon atmosphere = %+v, want none", moon.Atmosphere)
	}
}
