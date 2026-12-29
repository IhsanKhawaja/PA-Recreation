// Package nostrtest is a pretend relay for tests, on this computer.
package nostrtest

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr"
)

// Relay passes events on and keeps none, as NIP-01 says. The fields make it a
// bad one; they are set before it is used.
type Relay struct {
	Slow   time.Duration // before it passes an event on
	Refuse string        // it takes no events, and says this
	Deaf   bool          // it never answers
	Twice  bool          // it passes everything on two times

	mu   sync.Mutex
	subs map[*meet.Conn][]sub
	n    int
}

type sub struct {
	id     string
	kinds  []int
	topics []string
}

// Events is how many it has taken.
func (r *Relay) Events() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// Drop hangs up on everybody.
func (r *Relay) Drop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for c := range r.subs {
		c.Close()
	}
}

func (r *Relay) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	c, ok := meet.Upgrade(w, q)
	if !ok {
		return
	}
	defer c.Close()
	r.mu.Lock()
	if r.subs == nil {
		r.subs = map[*meet.Conn][]sub{}
	}
	r.subs[c] = nil
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.subs, c)
		r.mu.Unlock()
	}()
	say := func(v ...any) {
		b, _ := json.Marshal(v)
		c.SendText(b)
	}
	for {
		b, err := c.Text()
		if err != nil {
			return
		}
		var m []json.RawMessage
		var what string
		if json.Unmarshal(b, &m) != nil || len(m) < 2 || json.Unmarshal(m[0], &what) != nil {
			say("NOTICE", "error: not a message")
			continue
		}
		if r.Deaf {
			continue
		}
		switch what {
		case "REQ":
			var s sub
			var f struct {
				Kinds  []int    `json:"kinds"`
				Topics []string `json:"#x"`
			}
			if len(m) != 3 || json.Unmarshal(m[1], &s.id) != nil || json.Unmarshal(m[2], &f) != nil {
				say("NOTICE", "error: not a filter")
				continue
			}
			s.kinds, s.topics = f.Kinds, f.Topics
			r.mu.Lock()
			r.subs[c] = append(r.subs[c], s)
			r.mu.Unlock()
			say("EOSE", s.id)
		case "EVENT":
			var e nostr.Event
			if json.Unmarshal(m[1], &e) != nil {
				say("NOTICE", "error: not an event")
				continue
			}
			if id := e.Hash(); e.ID != hex.EncodeToString(id[:]) || len(e.Sig) != 128 {
				say("OK", e.ID, false, "invalid: wrong ID or signature")
				continue
			}
			if r.Refuse != "" {
				say("OK", e.ID, false, r.Refuse)
				continue
			}
			say("OK", e.ID, true, "")
			time.AfterFunc(r.Slow, func() { r.pass(e) })
		}
	}
}

func (r *Relay) pass(e nostr.Event) {
	type out struct {
		c  *meet.Conn
		id string
	}
	var to []out
	r.mu.Lock()
	r.n++
	for c, subs := range r.subs {
		for _, s := range subs {
			if slices.Contains(s.kinds, e.Kind) && len(e.Tags) > 0 && slices.Contains(s.topics, e.Tags[0][1]) {
				to = append(to, out{c, s.id})
			}
		}
	}
	r.mu.Unlock()
	for _, o := range to {
		b, _ := json.Marshal([]any{"EVENT", o.id, e})
		o.c.SendText(b)
		if r.Twice {
			o.c.SendText(b)
		}
	}
}
