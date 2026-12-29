package client

import (
	"fmt"
	"os"
	"slices"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the very first launch, before there is a settings file, the game times
// itself on the planet behind the main menu and drops the graphics quality from
// High to Low when High is too slow here. The choice is saved like one made in
// Settings, so it happens once.

const (
	// trialBudget is the ms of work a frame of the menu may take on High with
	// all its pixels. Battles take up to a quarter longer, and drawing fewer
	// pixels (easeoff.go) more than makes up for that.
	trialBudget = 16.0
	trialSkip   = 10  // frames that don't count: the first ones compile shaders and fill caches
	trialWarm   = 1.0 // and seconds of them
	trialFrames = 10  // frames judged
	trialTime   = 1.0 // and seconds of them
	// On a slow computer the counts above take too long: this many are enough.
	trialSlowSkip   = 3
	trialSlowFrames = 3
	trialGap        = 1.0              // seconds one frame can add: a longer one is a stall or a hidden window
	trialNotice     = 12 * time.Second // how long the menu says that the quality was lowered
)

// speedTrial is the timing under way.
type speedTrial struct {
	on      bool
	ready   bool // enough frames: trialVerdict decides
	seen    bool // the first frame is over, which loads too much to count
	frame   time.Time
	skipped int
	spent   float64 // seconds, of the frames skipped and then of those judged
	ms      []float64
	lowered time.Time // when this run went to Low
}

// wantsTrial reports whether this run picks the quality itself: a first
// launch into the main menu on High, with nothing on the command line that
// decides it or that must look the same everywhere.
func wantsTrial(cfg *Config, firstLaunch, menu bool, q Quality) bool {
	return firstLaunch && menu && q == QualityHigh && cfg.Look == "" && cfg.ScreenshotPath == "" && cfg.RecordDir == "" && !cfg.Perf.timed()
}

// firstLaunch reports whether path names a settings file that isn't there yet.
func firstLaunch(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

// begin marks the start of a frame.
func (t *speedTrial) begin(now time.Time) { t.frame = now }

// add notes one frame: the ms of work in it, and the seconds since the frame
// before. done is true once there is enough to judge by.
func (t *speedTrial) add(ms, gap float64) (done bool) {
	if !t.seen {
		t.seen = true
		return false
	}
	t.spent += min(gap, trialGap)
	if len(t.ms) == 0 && !(t.skipped >= trialSkip && t.spent >= trialWarm || t.skipped >= trialSlowSkip && t.spent >= 2*trialWarm) {
		t.skipped++
		return false
	}
	if len(t.ms) == 0 {
		t.spent = 0
	}
	t.ms = append(t.ms, ms)
	return t.spent >= trialTime && len(t.ms) >= trialFrames || t.spent >= 2*trialTime && len(t.ms) >= trialSlowFrames
}

// typical is the median frame, so one hiccup doesn't decide.
func (t *speedTrial) typical() float64 {
	s := slices.Clone(t.ms)
	slices.Sort(s)
	return s[len(s)/2]
}

// trialFrame times the frame just drawn, before it goes to the screen: waiting
// for the display says nothing about the computer. Reading the picture back
// waits for the graphics card; reading it again tells what reading costs.
func (a *App) trialFrame() {
	t := &a.trial
	if !t.on {
		return
	}
	if !a.menuOn() || a.menu.top() == mmDesign || a.menu.design.backdrop { // the player was faster, or the battle is gone: try again next time, unless another setting was saved meanwhile
		t.on = false
		return
	}
	rl.DrawRenderBatchActive()
	rl.UnloadImage(rl.LoadImageFromScreen())
	drawn := time.Now()
	rl.UnloadImage(rl.LoadImageFromScreen())
	now := time.Now()
	work := max(drawn.Sub(t.frame)-now.Sub(drawn), 0)
	t.ready = t.add(work.Seconds()*1000, float64(rl.GetFrameTime()))
}

// trialVerdict acts on a finished trial, between two frames.
func (a *App) trialVerdict() {
	t := &a.trial
	if !t.on || !t.ready {
		return
	}
	t.on = false
	ms := t.typical()
	q := QualityHigh
	if ms > trialBudget {
		q = QualityLow
	}
	fmt.Printf("first launch: a frame takes %.1f ms on High, starting on %s\n", ms, q)
	a.changeSettings(func(s *Settings) { s.Graphics.Quality = q.String() })
	if q == QualityLow {
		a.trial.lowered = time.Now() // after loading, which can take a while here
	}
}

// drawTrial says on the main menu what is going on.
func (a *App) drawTrial() {
	t := &a.trial
	text := ""
	switch {
	case t.on:
		text = "Checking which graphics quality suits this computer..."
	case a.quality == QualityLow && time.Since(t.lowered) < trialNotice:
		text = "Graphics quality is on Low, which suits this computer. You can change it in Settings."
	default:
		return
	}
	const size = 18
	sw, sh := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	shadowText(faceBody, text, sw/2-measureText(text, size)/2, sh-48, size, lightText)
}
