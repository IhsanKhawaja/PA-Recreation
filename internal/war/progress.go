package war

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Progress is how far the player is. It is kept in a file of its own, so that
// going back to the usual settings doesn't cost a war.
type Progress struct {
	Version int       `json:"version"`
	Began   time.Time `json:"began"` // the war's first match; zero = there is no war yet
	Level   int       `json:"level"`
	Wins    []Win     `json:"wins,omitempty"`  // one for each match won, in order
	Tries   int       `json:"tries,omitempty"` // lost ones at the match to come
}

// Win is a match that is won.
type Win struct {
	Mission string `json:"mission"`
	Pick    string `json:"pick,omitempty"` // the upgrade chosen after it, "" = not yet, or there is none
	Ticks   uint64 `json:"ticks"`
	Tries   int    `json:"tries"` // how many it took
}

const version = 1

// New is before the first match.
func New() Progress { return Progress{Version: version, Level: Usual} }

// Started reports whether a match of this war has been played.
func (p Progress) Started() bool { return !p.Began.IsZero() }

// Choosing is the match whose upgrade is still to be chosen, or -1.
func (p Progress) Choosing() int {
	if n := len(p.Wins) - 1; n >= 0 && p.Wins[n].Pick == "" && len(Missions[n].Picks) > 0 {
		return n
	}
	return -1
}

// Over reports whether the war is won.
func (p Progress) Over() bool { return len(p.Wins) >= len(Missions) }

// Plan is the match to come. ok is false while there is none: an upgrade is to
// be chosen first, or the war is over.
func (p Progress) Plan() (Plan, bool) {
	if p.Over() || p.Choosing() >= 0 {
		return Plan{}, false
	}
	return Plan{Mission: len(p.Wins), Picks: p.Picks(), Level: p.Level}, true
}

// Picks are the upgrades the player has.
func (p Progress) Picks() []string {
	var out []string
	for _, w := range p.Wins {
		if w.Pick != "" {
			out = append(out, w.Pick)
		}
	}
	return out
}

// End notes how the match of plan went. It reports whether that brought the war
// on: a match that was won before, from an older save, doesn't.
func (p *Progress) End(plan Plan, won bool, ticks uint64) bool {
	next, ok := p.Plan()
	if !ok || next.Mission != plan.Mission || !slices.Equal(next.Picks, plan.Picks) {
		return false
	}
	p.Tries++
	if won {
		p.Wins = append(p.Wins, Win{Mission: plan.Match().ID, Ticks: ticks, Tries: p.Tries})
		p.Tries = 0
	}
	return true
}

// Choose takes the upgrade id after the match that was won last.
func (p *Progress) Choose(id string) bool {
	n := p.Choosing()
	if n < 0 || !slices.Contains(Missions[n].Picks, id) {
		return false
	}
	p.Wins[n].Pick = id
	return true
}

// Check says whether the war could have gone like that.
func (p Progress) Check() error {
	if p.Version > version {
		return errors.New("this war is from a newer version of the game")
	}
	if p.Version < 1 || p.Level < 0 || p.Level >= len(Levels) || len(p.Wins) > len(Missions) || p.Tries < 0 {
		return errors.New("this is no war that can go on")
	}
	for i, w := range p.Wins {
		picked := slices.Contains(Missions[i].Picks, w.Pick)
		if w.Mission != Missions[i].ID || !picked && (w.Pick != "" || i < len(p.Wins)-1) {
			return errors.New("this war is from another version of the game")
		}
	}
	return nil
}

// Load reads the war at path. Without a file it is a new one. A file that can't
// be used is put aside (path + ".old"), so that nothing writes over it, and the
// error says why.
func Load(path string) (Progress, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return New(), nil
	}
	if err != nil {
		return New(), err
	}
	var p Progress
	if json.Unmarshal(b, &p) != nil {
		err = errors.New("the war's file can't be read")
	} else {
		err = p.Check()
	}
	if err != nil {
		return New(), errors.Join(err, os.Rename(path, path+".old"))
	}
	return p, nil
}

// Save writes p to path, whole or not at all.
func (p Progress) Save(path string) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return fmt.Errorf("the war isn't saved: %w", err)
	}
	return os.Rename(tmp, path)
}
