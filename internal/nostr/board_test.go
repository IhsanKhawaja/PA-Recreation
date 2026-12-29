package nostr_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr"
	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr/nostrtest"
)

var here, there = strings.Repeat("ab", 32), strings.Repeat("cd", 32)

func serve(t *testing.T, relays ...*nostrtest.Relay) (urls []string) {
	for _, r := range relays {
		s := httptest.NewServer(r)
		t.Cleanup(func() { r.Drop(); s.Close() })
		urls = append(urls, "ws"+strings.TrimPrefix(s.URL, "http"))
	}
	return urls
}

func open(t *testing.T, urls []string, topic string) *nostr.Board {
	b := nostr.Open(context.Background(), urls, topic, t.Logf)
	t.Cleanup(b.Close)
	return b
}

func up(t *testing.T, b *nostr.Board, n int) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); b.Up() != n; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%d relays, not %d", b.Up(), n)
		}
	}
}

func hear(t *testing.T, b *nostr.Board, want string) {
	t.Helper()
	select {
	case got := <-b.Got():
		if got != want {
			t.Fatalf("%q, not %q", got, want)
		}
	case <-time.After(8 * time.Second):
		t.Fatalf("nothing, not %q", want)
	}
}

func silent(t *testing.T, b *nostr.Board) {
	t.Helper()
	select {
	case got := <-b.Got():
		t.Fatalf("%q", got)
	case <-time.After(150 * time.Millisecond):
	}
}

// Each message arrives once, at whoever listens for its topic, though several
// relays pass it on and others don't work.
func TestBoard(t *testing.T) {
	refuses := &nostrtest.Relay{Refuse: "blocked: not here"}
	urls := serve(t, &nostrtest.Relay{Twice: true}, &nostrtest.Relay{Slow: 50 * time.Millisecond}, refuses, &nostrtest.Relay{Deaf: true})
	urls = append(urls, "ws://127.0.0.1:1", "nonsense")
	a, b := open(t, urls, here), open(t, urls, there)
	up(t, a, 3)
	up(t, b, 3)
	a.Put(there, "one", time.Second)
	hear(t, b, "one")
	silent(t, b)
	silent(t, a)
	b.Put(here, "two", time.Second)
	hear(t, a, "two")
	up(t, a, 2) // the one that takes nothing is left alone
	if refuses.Events() != 0 {
		t.Error("it did take them")
	}
}

// A message also gets to a relay that is reached only later, and a board
// comes back after its relay hung up.
func TestLateAndBack(t *testing.T) {
	r := &nostrtest.Relay{}
	urls := serve(t, r)
	b := open(t, urls, there)
	up(t, b, 1)
	a := open(t, urls, here)
	a.Put(there, "early", time.Minute)
	hear(t, b, "early")
	r.Drop()
	up(t, b, 0)
	up(t, b, 1)
	up(t, a, 1)
	silent(t, b) // a's relay got the same event again, but it was here already
	a.Put(there, "late", time.Minute)
	hear(t, b, "late")
}
