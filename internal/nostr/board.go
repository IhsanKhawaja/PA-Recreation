// Package nostr leaves short messages at public relays, and picks them up.
//
// Nostr is an open network of small servers, relays, that take signed messages
// from anybody and hand them to whoever asks for them. Nobody needs an account.
// The game uses it for one thing: two players who know the same join code find
// each other there (package connect). A Board does the same at several relays
// at once, so that some of them may be down, slow or strict.
//
// Relays and everybody else can read what is on them, so content has to be
// encrypted already. What comes back can be from anybody.
package nostr

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
)

// Kind is the kind of the game's events. From 20000 to 29999 relays pass
// events on but don't keep them (NIP-01).
const Kind = 27911

// Event is what a relay passes on.
type Event struct {
	ID      string     `json:"id"`
	Pubkey  string     `json:"pubkey"`
	Created int64      `json:"created_at"`
	Kind    int        `json:"kind"`
	Tags    [][]string `json:"tags"`
	Content string     `json:"content"`
	Sig     string     `json:"sig"`
}

// Hash is what ID has to be. Topics are hex and contents base64, so nothing in
// them is written differently by different programs.
func (e *Event) Hash() [32]byte {
	b, _ := json.Marshal([]any{0, e.Pubkey, e.Created, e.Kind, e.Tags, e.Content})
	return sha256.Sum256(b)
}

func (s *signer) event(topic, content string) *Event {
	e := &Event{Pubkey: s.name, Created: time.Now().Unix(), Kind: Kind, Tags: [][]string{{"x", topic}}, Content: content}
	id, aux := e.Hash(), make([]byte, 32)
	rand.Read(aux)
	e.ID, e.Sig = hex.EncodeToString(id[:]), hex.EncodeToString(s.sign(id[:], aux))
	return e
}

const (
	dialTime  = 10 * time.Second
	firstWait = 2 * time.Second // before a relay is tried again, twice as long each time
	lastWait  = time.Minute
	refused   = 10 * time.Minute // for a relay that doesn't want the game's messages
	maxSeen   = 4096             // events that are remembered, so that each arrives once
)

// Board is the relays, with one topic to hear about.
type Board struct {
	topic  string
	log    func(format string, args ...any)
	signer *signer
	ctx    context.Context
	stop   context.CancelFunc
	got    chan string
	news   chan struct{}

	mu    sync.Mutex
	lines map[string]*meet.Conn // the relays that listen for the topic, by address
	posts map[string]post       // what a relay gets that comes later, by topic
	seen  map[string]bool
}

type post struct {
	msg   []byte
	until time.Time
}

// Open connects to the relays at urls, and stays connected until Close or the
// end of ctx. Topics are 64 hex digits.
func Open(ctx context.Context, urls []string, topic string, log func(format string, args ...any)) *Board {
	b := &Board{topic: topic, log: log, signer: newSigner(), got: make(chan string, 16), news: make(chan struct{}, 1),
		lines: map[string]*meet.Conn{}, posts: map[string]post{}, seen: map[string]bool{}}
	if log == nil {
		b.log = func(string, ...any) {}
	}
	b.ctx, b.stop = context.WithCancel(ctx)
	for _, u := range urls {
		go b.keep(u)
	}
	return b
}

// Close hangs up.
func (b *Board) Close() { b.stop() }

// Got has the contents that arrive about the topic, each once.
func (b *Board) Got() <-chan string { return b.got }

// Changed says when Up may have changed.
func (b *Board) Changed() <-chan struct{} { return b.news }

// Up is how many relays are listening for the topic.
func (b *Board) Up() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.lines)
}

// Put leaves content about topic at every relay, and for the time keep also at
// those that are reached only later. It takes the place of what was put about
// the topic before.
func (b *Board) Put(topic, content string, keep time.Duration) {
	msg, err := json.Marshal([]any{"EVENT", b.signer.event(topic, content)})
	if err != nil {
		return
	}
	now := time.Now()
	b.mu.Lock()
	for t, p := range b.posts {
		if now.After(p.until) {
			delete(b.posts, t)
		}
	}
	b.posts[topic] = post{msg, now.Add(keep)}
	var to []*meet.Conn
	for _, c := range b.lines {
		to = append(to, c)
	}
	b.mu.Unlock()
	for _, c := range to {
		go c.SendText(msg) // one that is stuck doesn't hold up the others
	}
}

func (b *Board) changed() {
	select {
	case b.news <- struct{}{}:
	default:
	}
}

var errRefused = errors.New("it doesn't want these messages")

// keep stays connected to one relay.
func (b *Board) keep(url string) {
	wait := firstWait
	for b.ctx.Err() == nil {
		up, err := b.visit(url)
		if b.ctx.Err() != nil {
			return
		}
		b.log("relay %s: %v", url, err)
		if up {
			wait = firstWait
		}
		pause := wait
		if errors.Is(err, errRefused) {
			pause = refused
		}
		select {
		case <-time.After(pause):
		case <-b.ctx.Done():
		}
		wait = min(2*wait, lastWait)
	}
}

// visit is one connection to a relay. up says that the relay was listening.
func (b *Board) visit(url string) (up bool, err error) {
	dctx, stop := context.WithTimeout(b.ctx, dialTime)
	defer stop()
	c, err := meet.Dial(dctx, url)
	if err != nil {
		return false, err
	}
	defer c.Close()
	defer context.AfterFunc(b.ctx, func() { c.Close() })()
	const sub = "orbitfall"
	req, _ := json.Marshal([]any{"REQ", sub, map[string]any{"kinds": []int{Kind}, "#x": []string{b.topic}}})
	if err := c.SendText(req); err != nil {
		return false, err
	}
	defer func() {
		b.mu.Lock()
		if b.lines[url] == c {
			delete(b.lines, url)
		}
		b.mu.Unlock()
		b.changed()
	}()
	late := time.AfterFunc(dialTime, func() { c.Close() }) // it connects but doesn't listen
	defer late.Stop()
	for {
		raw, err := c.Text()
		if err != nil {
			return up, err
		}
		var m []json.RawMessage
		if json.Unmarshal(raw, &m) != nil || len(m) < 2 {
			continue
		}
		switch word(m, 0) {
		case "EOSE": // that was everything from before; from now on it passes on what comes
			if up {
				continue
			}
			up = true
			late.Stop()
			b.mu.Lock()
			b.lines[url] = c
			var msgs [][]byte
			for _, p := range b.posts {
				if time.Now().Before(p.until) {
					msgs = append(msgs, p.msg)
				}
			}
			b.mu.Unlock()
			b.changed()
			for _, msg := range msgs {
				if err := c.SendText(msg); err != nil {
					return up, err
				}
			}
		case "EVENT":
			var e Event
			if len(m) < 3 || word(m, 1) != sub || json.Unmarshal(m[2], &e) != nil || !b.new(&e) {
				continue
			}
			select {
			case b.got <- e.Content:
			case <-b.ctx.Done():
				return up, b.ctx.Err()
			}
		case "OK": // the answer to an event: its ID, whether it was taken, and why not
			if len(m) > 3 && string(m[2]) == "false" {
				if why := word(m, 3); never(why) {
					return up, fmt.Errorf("%w: %.80q", errRefused, why)
				}
			}
		case "CLOSED":
			why := word(m, 2)
			if never(why) {
				return up, fmt.Errorf("%w: %.80q", errRefused, why)
			}
			return up, fmt.Errorf("it stopped listening: %.80q", why)
		}
	}
}

// new says whether e is about the topic, and hasn't arrived from another relay.
func (b *Board) new(e *Event) bool {
	if e.Kind != Kind || len(e.Tags) != 1 || len(e.Tags[0]) != 2 || e.Tags[0][1] != b.topic {
		return false
	}
	id := e.Hash()
	if e.ID != hex.EncodeToString(id[:]) {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.seen[e.ID] {
		return false
	}
	if len(b.seen) >= maxSeen {
		clear(b.seen)
	}
	b.seen[e.ID] = true
	return true
}

func word(m []json.RawMessage, i int) string {
	var s string
	if i < len(m) {
		json.Unmarshal(m[i], &s)
	}
	return s
}

// never says whether a relay's reason is one that waiting doesn't change.
func never(why string) bool {
	kind, _, _ := strings.Cut(why, ":")
	switch kind {
	case "blocked", "restricted", "auth-required", "pow":
		return true
	}
	return false
}
