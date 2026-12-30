package client

import "testing"

// The name that the game gave goes when the player types their own; a name of their
// own is typed on.
func TestGivenNameGivesWay(t *testing.T) {
	const field, other = 3, 1
	g := givenName{}
	name := "Player"
	now := func(focus int, typed func(string) string) {
		g.look(focus, field, name, "Player")
		if focus == field {
			name = g.change(name, typed(name))
		}
	}
	add := func(s string) func(string) string { return func(was string) string { return was + s } }
	back := func(was string) string { return was[:max(len(was)-1, 0)] }
	now(other, add(""))
	now(field, add(""))
	if !g.fresh || name != "Player" {
		t.Fatalf("clicked: %q, fresh %v", name, g.fresh)
	}
	for _, r := range "Player" {
		now(field, add(string(r)))
	}
	if now(field, add("2")); name != "Player2" {
		t.Errorf("typed Player2, and it is %q", name)
	}
	now(other, add(""))
	if now(field, add("3")); name != "Player23" {
		t.Errorf("their own name typed on: %q", name)
	}
	name = "Player"
	now(other, add(""))
	now(field, add(""))
	if now(field, back); name != "" {
		t.Errorf("Backspace leaves %q", name)
	}
}
