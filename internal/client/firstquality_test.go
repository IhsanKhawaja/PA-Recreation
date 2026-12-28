package client

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// trialOf runs a trial of frames that each take work and appear every gap.
func trialOf(work, gap time.Duration) (ms float64, took time.Duration, frames int) {
	var tr speedTrial
	start := time.Unix(100, 0)
	for now := start; ; now = now.Add(gap) {
		frames++
		tr.begin(now)
		if tr.add(work, now.Add(work)) {
			return tr.typical(), now.Add(work).Sub(start), frames
		}
	}
}

func TestSpeedTrial(t *testing.T) {
	// A quick computer behind a 60 Hz display: judged by its work.
	if ms, took, _ := trialOf(4*time.Millisecond, 16667*time.Microsecond); ms != 4 || took < trialWarm+trialTime || took > 3*time.Second {
		t.Errorf("quick: %.1f ms after %v", ms, took)
	}
	// 3 frames a second: it must not go on for ages.
	if ms, took, n := trialOf(333*time.Millisecond, 333*time.Millisecond); ms != 333 || took > trialMax+time.Second {
		t.Errorf("slow: %.1f ms after %v, %d frames", ms, took, n)
	}
	// Six seconds a frame: one is enough.
	if ms, _, n := trialOf(6*time.Second, 6*time.Second); ms != 6000 || n != 1 {
		t.Errorf("very slow: %.1f ms after %d frames", ms, n)
	}
}

func TestSpeedTrialSkipsSlowStart(t *testing.T) {
	var tr speedTrial
	now, work := time.Unix(100, 0), 200*time.Millisecond // compiling shaders
	for i := 0; ; i++ {
		if i == trialSkip {
			work = 5 * time.Millisecond
		}
		hiccup := work
		if i%8 == 7 {
			hiccup = 60 * time.Millisecond
		}
		tr.begin(now)
		now = now.Add(max(hiccup, 16*time.Millisecond))
		if tr.add(hiccup, now) {
			break
		}
	}
	if ms := tr.typical(); ms != 5 {
		t.Errorf("%.1f ms, want 5", ms)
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
