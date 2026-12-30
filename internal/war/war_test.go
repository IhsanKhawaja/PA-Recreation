package war

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The seven matches fit together: everything named is there, and every group is
// won once.
func TestMissions(t *testing.T) {
	var won []Group
	ids := map[string]bool{}
	for i, m := range Missions {
		if ids[m.ID] || m.ID == "" || m.Title == "" || m.Aim == "" || m.Story == "" || m.Rule == "" || len(m.Enemies) == 0 {
			t.Errorf("match %d isn't whole", i+1)
		}
		ids[m.ID] = true
		if err := m.World.Check(); err != nil {
			t.Errorf("%s: %v", m.ID, err)
		}
		if last := i == len(Missions)-1; last != (len(m.Opens) == 0) || last != (len(m.Picks) == 0) {
			t.Errorf("%s brings %v and %v", m.ID, m.Opens, m.Picks)
		}
		if (m.Goal == Hold && m.Minutes == 0) || (m.Goal != Commanders) != (m.Won != "") || m.Landing && m.Minutes > 0 {
			t.Errorf("%s: its goal", m.ID)
		}
		if len(m.Story) > 110 || len(m.Rule) > 150 {
			t.Errorf("%s: a long text (%d, %d)", m.ID, len(m.Story), len(m.Rule))
		}
		won = append(won, m.Opens...)
		for _, id := range m.Picks {
			if _, ok := UpgradeOf(id); !ok {
				t.Errorf("%s: no upgrade %q", m.ID, id)
			}
		}
	}
	if !slices.Equal(won, Groups) {
		t.Errorf("won: %v", won)
	}
}

// A war from the first match to the last, with a loss, saved and read after every step.
func TestWarGoesOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "war.json")
	p, err := Load(path)
	if err != nil || p.Started() || p.Level != Usual {
		t.Fatal(p, err)
	}
	p.Began = time.Now()
	again := func() {
		t.Helper()
		if err := p.Save(path); err != nil {
			t.Fatal(err)
		}
		if p, err = Load(path); err != nil {
			t.Fatal(err)
		}
	}
	for i := range Missions {
		plan, ok := p.Plan()
		if !ok || plan.Mission != i || plan.Check() != nil || len(plan.Picks) != i {
			t.Fatalf("match %d: %+v", i+1, plan)
		}
		if !p.End(plan, false, 500) || p.Tries != 1 {
			t.Fatal("a loss doesn't count")
		}
		again()
		if next, _ := p.Plan(); next.Mission != i {
			t.Fatal("a lost match can't be tried again")
		}
		if !p.End(plan, true, 900) {
			t.Fatal("a win doesn't count")
		}
		if p.End(plan, true, 900) {
			t.Error("the same win counts twice")
		}
		again()
		if last := i == len(Missions)-1; last {
			break
		}
		if _, ok := p.Plan(); ok || p.Choosing() != i {
			t.Fatal("it goes on without a choice")
		}
		if p.Choose("nothing") || !p.Choose(Missions[i].Picks[i%2]) || p.Choose(Missions[i].Picks[0]) {
			t.Fatal("the choice")
		}
		again()
	}
	if !p.Over() || p.Choosing() >= 0 || p.Wins[3].Tries != 2 {
		t.Errorf("%+v", p)
	}
}

// Files that can't be are put aside and not written over.
func TestBadFiles(t *testing.T) {
	for _, s := range []string{``, `{`, `{}`, `{"version":9}`, `{"version":1,"level":7}`, `{"version":1,"level":1,"tries":-1}`,
		`{"version":1,"level":1,"wins":[{"mission":"sky"}]}`, `{"version":1,"level":1,"wins":[{"mission":"ground","pick":"yards"}]}`,
		`{"version":1,"level":1,"wins":[{"mission":"ground"},{"mission":"hold"}]}`} {
		path := filepath.Join(t.TempDir(), "war.json")
		os.WriteFile(path, []byte(s), 0o644)
		p, err := Load(path)
		if err == nil || p.Started() || p.Check() != nil {
			t.Errorf("%q: took it", s)
		}
		if b, err := os.ReadFile(path + ".old"); err != nil || string(b) != s {
			t.Errorf("%q: the old file is gone: %v", s, err)
		}
	}
	for _, p := range []Plan{{Mission: 7}, {Mission: -1}, {Mission: 1}, {Level: 3}, {Mission: 1, Picks: []string{"yards"}}} {
		if p.Check() == nil {
			t.Errorf("took %+v", p)
		}
	}
}
