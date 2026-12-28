package client

import (
	"fmt"
	"os"
	"slices"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// On the very first launch, before there is a settings file, the game times
// itself on the battle behind the main menu and drops the graphics quality from
// High to Low when High is too slow here. The choice is saved like one made in
// Settings, so it happens once.

const (
	trialBudget = 12.0 // ms of work a frame of the menu may take on High: battles with huge armies take longer
	trialWarm   = time.Second
	trialTime   = time.Second
	trialMax    = 5 * time.Second // on a computer so slow that the counts below aren't reached
	trialSkip   = 10              // frames that don't count: the first ones compile shaders and fill caches
	trialFrames = 10
	trialNotice = 12 * time.Second // how long the menu says that the quality was lowered
)

// speedTrial is the timing under way.
type speedTrial struct {
	on       bool
	start    time.Time // the first frame
	frame    time.Time // this frame
	skipped  int
	ms       []float64
	ready    bool // enough frames: trialVerdict decides
	lowered  bool
	loweredT time.Time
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
func (t *speedTrial) begin(now time.Time) {
	if t.start.IsZero() {
		t.start = now
	}
	t.frame = now
}

// add notes one frame's work, done at now. done is true once there is enough
// to judge by.
func (t *speedTrial) add(work time.Duration, now time.Time) (done bool) {
	since := now.Sub(t.start)
	if since < trialMax && (t.skipped < trialSkip || since < trialWarm) {
		t.skipped++
		return false
	}
	t.ms = append(t.ms, work.Seconds()*1000)
	return since >= trialMax || len(t.ms) >= trialFrames && since >= trialWarm+trialTime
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
	if !a.menuOn() { // the player was faster: ask again next time
		t.on = false
		return
	}
	rl.DrawRenderBatchActive()
	rl.UnloadImage(rl.LoadImageFromScreen())
	drawn := time.Now()
	rl.UnloadImage(rl.LoadImageFromScreen())
	now := time.Now()
	t.ready = t.add(max(drawn.Sub(t.frame)-now.Sub(drawn), 0), now)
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
		q, t.lowered, t.loweredT = QualityLow, true, time.Now()
	}
	fmt.Printf("first launch: a frame takes %.1f ms on High, starting on %s\n", ms, q)
	a.changeSettings(func(s *Settings) { s.Graphics.Quality = q.String() })
}

// drawTrial says on the main menu what is going on.
func (a *App) drawTrial() {
	t := &a.trial
	text := ""
	switch {
	case t.on:
		text = "Checking which graphics quality suits this computer..."
	case t.lowered && time.Since(t.loweredT) < trialNotice:
		text = "Graphics quality is on Low, which suits this computer. You can change it in Settings."
	default:
		return
	}
	const size = 18
	sw, sh := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	rl.DrawText(text, sw/2-rl.MeasureText(text, size)/2, sh-48, size, rl.LightGray)
}
