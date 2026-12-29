package client

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowModesOn(t *testing.T) {
	if len(windowModesOn("windows")) != 3 || len(windowModesOn("darwin")) != 2 || len(windowModesOn("linux")) != 2 {
		t.Error("only Windows can tell full screen from a borderless window")
	}
	for i, m := range windowModes {
		if m == "" || windowModeNames[i] == "" {
			t.Errorf("mode %d has no name", i)
		}
	}
}

// Files from before there were modes, from other systems and broken ones.
func TestWindowModeFromOldFiles(t *testing.T) {
	covers := windowModes[len(windowModes)-1]
	for file, want := range map[string]string{
		`{"graphics":{"fullscreen":true}}`:                             covers,
		`{"graphics":{"fullscreen":false}}`:                            windowed,
		`{"general":{"north_up":true}}`:                                windowed,
		`{"graphics":{"window_mode":"borderless"}}`:                    borderless,
		`{"graphics":{"window_mode":"windowed","fullscreen":true}}`:    windowed,
		`{"graphics":{"window_mode":"fullscreen"}}`:                    covers,
		`{"graphics":{"window_mode":"holographic","fullscreen":true}}`: windowed,
	} {
		path := filepath.Join(t.TempDir(), "settings.json")
		if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
			t.Fatal(err)
		}
		s, err := LoadSettings(path)
		if err != nil || s.Graphics.WindowMode != want || s.Graphics.Fullscreen {
			t.Errorf("%s: %q, %v, want %q", file, s.Graphics.WindowMode, err, want)
		}
	}
}
