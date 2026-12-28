package client

import (
	"os"
	"path/filepath"
	"testing"
)

// trialOf runs a trial: frame i takes ms(i) of work and comes gap(i) seconds
// after the one before.
func trialOf(ms, gap func(i int) float64) (typical, took float64, frames int) {
	var tr speedTrial
	for i := 0; ; i++ {
		took += gap(i)
		if tr.add(ms(i), gap(i)) {
			return tr.typical(), took, i + 1
		}
	}
}

func same(v float64) func(int) float64 { return func(int) float64 { return v } }

func TestSpeedTrial(t *testing.T) {
	// A quick computer behind a 60 Hz display: judged by its work.
	if ms, took, _ := trialOf(same(4), same(1.0/60)); ms != 4 || took < trialWarm+trialTime || took > 2.5 {
		t.Errorf("quick: %.1f ms after %.1f s", ms, took)
	}
	// 3 frames a second, and one in 6 seconds: it must not go on for ages.
	if ms, took, n := trialOf(same(333), same(0.333)); ms != 333 || took > 6 {
		t.Errorf("slow: %.1f ms after %.1f s, %d frames", ms, took, n)
	}
	if ms, _, n := trialOf(same(6000), same(6)); ms != 6000 || n > 8 {
		t.Errorf("very slow: %.1f ms after %d frames", ms, n)
	}
}

// A quick computer has a slow start and stalls now and then: loading, a window
// being dragged or hidden.
func TestSpeedTrialHiccups(t *testing.T) {
	for name, bad := range map[string]func(i int) bool{
		"loading":       func(i int) bool { return i == 0 },
		"shaders":       func(i int) bool { return i < trialSkip },
		"hidden early":  func(i int) bool { return i == 5 },
		"hidden late":   func(i int) bool { return i == 70 },
		"every eighth":  func(i int) bool { return i%8 == 7 },
		"load and hide": func(i int) bool { return i == 0 || i == 1 || i == 6 },
	} {
		ms := func(i int) float64 {
			if bad(i) && name == "shaders" {
				return 200
			} else if bad(i) {
				return 5200
			}
			return 5
		}
		gap := func(i int) float64 { return max(ms(i)/1000, 1.0/60) }
		if got, _, n := trialOf(ms, gap); got != 5 {
			t.Errorf("%s: %.1f ms after %d frames, want 5", name, got, n)
		}
	}
}

func TestWantsTrial(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if !firstLaunch(path) || firstLaunch("") {
		t.Error("no file yet = first launch; no path = never")
	}
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if firstLaunch(path) {
		t.Error("the file is there")
	}
	for name, c := range map[string]struct {
		cfg         Config
		first, menu bool
		q           Quality
		want        bool
	}{
		"first launch":        {Config{}, true, true, QualityHigh, true},
		"later":               {Config{}, false, true, QualityHigh, false},
		"straight into a map": {Config{}, true, false, QualityHigh, false},
		"High doesn't work":   {Config{}, true, true, QualityLow, false},
		"-look":               {Config{Look: "high"}, true, true, QualityHigh, false},
		"screenshot":          {Config{ScreenshotPath: "x.png"}, true, true, QualityHigh, false},
		"timed run":           {Config{Perf: &PerfConfig{Seconds: 5}}, true, true, QualityHigh, false},
	} {
		if got := wantsTrial(&c.cfg, c.first, c.menu, c.q); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
