package galaxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// Book is what is kept between sessions: the war that is going on, or how the last
// one ended, and what the player has for the wars to come.
type Book struct {
	Version int      `json:"version"`
	Open    []string `json:"open"`           // loadouts
	Wars    int      `json:"wars,omitempty"` // how many were won
	War     *War     `json:"war,omitempty"`
}

const version = 1

// NewBook is before the first war.
func NewBook() Book { return Book{Version: version, Open: []string{Loadouts[0].ID}} }

// Has reports whether the player can begin with loadout id.
func (b *Book) Has(id string) bool { return slices.Contains(b.Open, id) }

// End is War.End, and keeps what the battle brought for later wars.
func (b *Book) End(of Battle, won bool, ticks uint64) bool {
	if b.War == nil || !b.War.End(of, won, ticks) {
		return false
	}
	for _, id := range b.War.Gained {
		if !b.Has(id) {
			b.Open = append(b.Open, id)
		}
	}
	if b.War.State == Won {
		b.Wars++
	}
	return true
}

// Check says whether the war could be like that.
func (w *War) Check() error {
	bad := errors.New("this is no war that can go on")
	if w.Size < 0 || w.Size >= len(Sizes) || w.Level < 0 || w.Level >= len(Levels) || w.Side < 0 || int(w.Side) >= len(Sides) ||
		len(w.Stars) != Sizes[w.Size].Stars || w.At < 0 || w.At >= len(w.Stars) || w.State > Lost || w.Banks < 0 || len(w.Techs) > w.Places() ||
		w.Ticks > 1<<40 || w.Battles < 0 || w.Lost < 0 {
		return bad
	}
	if _, ok := LoadoutOf(w.Loadout); !ok {
		return bad
	}
	for _, id := range slices.Concat(w.Techs, w.Offer) {
		if _, ok := TechOf(id); !ok {
			return bad
		}
	}
	for _, id := range slices.Concat(w.Prizes, w.Gained) {
		if _, ok := LoadoutOf(id); !ok && id != "" {
			return bad
		}
	}
	for _, s := range w.Stars {
		if s.Side < Nobody || int(s.Side) >= len(Sides) || (s.Side == Nobody) != (len(s.Foes) == 0) ||
			slices.ContainsFunc(s.Links, func(j int) bool { return j < 0 || j >= len(w.Stars) }) {
			return bad
		}
		if len(s.Foes) > 0 {
			if err := (Battle{Foes: s.Foes, World: s.World}).Check(); err != nil {
				return bad
			}
		}
	}
	return nil
}

func (b *Book) check() error {
	if b.Version > version {
		return errors.New("this war is from a newer version of the game")
	}
	if b.Version < 1 || b.Wars < 0 {
		return errors.New("this is no war that can go on")
	}
	b.Open = slices.DeleteFunc(b.Open, func(id string) bool { _, ok := LoadoutOf(id); return !ok })
	if first := Loadouts[0].ID; !b.Has(first) {
		b.Open = append(b.Open, first)
	}
	if b.War != nil {
		return b.War.Check()
	}
	return nil
}

// Load reads the book at path. Without a file it is a new one. A file that can't be
// used is put aside (path + ".old"), so that nothing writes over it, and the error
// says why; the loadouts in it are kept where they can be read.
func Load(path string) (Book, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return NewBook(), nil
	}
	if err != nil {
		return NewBook(), err
	}
	var b Book
	if json.Unmarshal(raw, &b) != nil {
		err = errors.New("the war's file can't be read")
	} else {
		err = b.check()
	}
	if err == nil {
		return b, nil
	}
	kept := NewBook()
	for _, l := range Loadouts {
		if b.Has(l.ID) && !kept.Has(l.ID) {
			kept.Open = append(kept.Open, l.ID)
		}
	}
	kept.Wars = max(b.Wars, 0)
	return kept, errors.Join(err, os.Rename(path, path+".old"))
}

// Save writes b to path, whole or not at all.
func (b Book) Save(path string) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("the war isn't saved: %w", err)
	}
	return os.Rename(tmp, path)
}
