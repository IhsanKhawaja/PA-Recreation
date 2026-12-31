package connect

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr"
)

// Join codes without a server of the game's own: the host makes up the code,
// and the two games leave each other notes at public relays (package nostr)
// until they have found a direct way. Everybody can see those notes. So the
// code itself, which only the players know, says where they are and encrypts
// them: whoever doesn't have the code sees neither which match nor whose
// addresses.
//
//	guest -> host's topic    join: ID and the guest's Offer
//	host  -> guest's topic   answer: Print and the host's Offer
//
// A guest repeats its note until there is an answer, and the host repeats the
// answer, because relays lose some and don't keep any.

// DefaultRelays are public relays, free to use without an account. Host and
// guest go to all of them, and one that both reach is enough. All of them passed
// messages on when tried on 2026-12-28; `go run ./cmd/netbench -relays` tries them again.
var DefaultRelays = []string{
	"wss://relay.primal.net",
	"wss://relay.snort.social",
	"wss://relay.nostr.net",
	"wss://relay.nostr.com",
	"wss://bucket.coracle.social",
	"wss://relay.ditto.pub",
	"wss://nostr-01.yakihonne.com",
	"wss://nostr.liberty.fans",
}

const (
	stretch    = 500_000          // rounds of PBKDF2: a tenth of a second here, years for whoever tries all codes
	repeat     = 3 * time.Second  // between a guest's notes
	onlyDirect = 12 * time.Second // to find a direct way, when there is no other
	maxGuests  = 200              // that a host remembers
)

var ( // for the tests to change
	answerTime = 20 * time.Second // for the host's first answer
	quietTime  = 8 * time.Second  // without any relay, before a host is told
)

// slip is what the two write.
type slip struct {
	ID    string          `json:"id"`
	Print string          `json:"print,omitempty"`
	Offer json.RawMessage `json:"offer"`
}

// secret is what follows from a join code.
type secret struct {
	base []byte
	aead cipher.AEAD
}

func secretOf(code string) (*secret, error) {
	base, err := pbkdf2.Key(sha256.New, code, []byte("orbitfall join code 1"), stretch, 32)
	if err != nil {
		return nil, err
	}
	s := &secret{base: base}
	b, err := aes.NewCipher(s.derive("key"))
	if err != nil {
		return nil, err
	}
	s.aead, err = cipher.NewGCM(b)
	return s, err
}

func (s *secret) derive(what string) []byte {
	h := hmac.New(sha256.New, s.base)
	h.Write([]byte(what))
	return h.Sum(nil)
}

// topic is where the host listens, or with a guest's ID that guest.
func (s *secret) topic(id string) string { return hex.EncodeToString(s.derive("topic " + id)) }

// seal encrypts n for topic.
func (s *secret) seal(topic string, n slip) string {
	b, err := json.Marshal(n)
	if err != nil {
		return ""
	}
	nonce := make([]byte, s.aead.NonceSize())
	rand.Read(nonce)
	return base64.StdEncoding.EncodeToString(s.aead.Seal(nonce, nonce, b, []byte(topic)))
}

// open is seal's other direction. It fails for whatever wasn't written with the code.
func (s *secret) open(topic, content string) (slip, bool) {
	var n slip
	b, err := base64.StdEncoding.DecodeString(content)
	if err != nil || len(b) < s.aead.NonceSize() {
		return n, false
	}
	at := s.aead.NonceSize()
	if b, err = s.aead.Open(nil, b[:at], b[at:], []byte(topic)); err != nil {
		return n, false
	}
	err = json.Unmarshal(b, &n)
	return n, err == nil && len(n.ID) == 32
}

// board waits at the relays for guests.
func (l *Listener) board() {
	code := meet.Normalize(l.o.Code)
	if len(code) != meet.LongLen {
		code = meet.RandomCode(meet.LongLen)
	}
	s, err := secretOf(code)
	if err != nil {
		l.o.log("relays: %v", err)
		return
	}
	mine := s.topic("")
	b := nostr.Open(l.ctx, l.o.Relays, mine, l.o.Log)
	defer b.Close()
	answers := map[string]*slip{} // nil while the guest's is being made
	made := make(chan slip)
	up := false
	quiet := time.NewTimer(quietTime)
	defer quiet.Stop()
	put := func(n slip) {
		to := s.topic(n.ID)
		b.Put(to, s.seal(to, n), answerTime)
	}
	for {
		select {
		case <-l.ctx.Done():
			return
		case <-b.Changed():
			was := up
			if up = b.Up() > 0; up {
				quiet.Stop()
				l.mu.Lock()
				if l.code == "" {
					l.o.log("join code %s", meet.Pretty(code))
				}
				l.code, l.open, l.err = code, true, nil
				l.mu.Unlock()
			} else if was {
				quiet.Reset(quietTime)
			}
		case <-quiet.C:
			l.mu.Lock()
			l.open, l.err = false, errors.New("The public relays don't answer. Trying again.")
			l.mu.Unlock()
		case n := <-made:
			answers[n.ID] = &n
			put(n)
		case c := <-b.Got():
			n, ok := s.open(mine, c)
			if !ok {
				continue
			}
			if a, known := answers[n.ID]; known {
				if a != nil {
					put(*a) // it may not have got the first one
				}
				continue
			}
			if len(answers) >= maxGuests {
				clear(answers)
			}
			answers[n.ID] = nil
			l.guest(func(ctx context.Context) (*Conn, error) {
				return l.reach(ctx, n.ID, n.Offer, onlyDirect, func(offer json.RawMessage) error {
					select {
					case made <- slip{ID: n.ID, Print: l.print, Offer: offer}:
						return nil
					case <-ctx.Done():
						return ctx.Err()
					}
				})
			}, func() { delete(answers, n.ID) }) // too many at once: its next note gets another chance
		}
	}
}

// joinRelays finds the host by a code from board.
func joinRelays(ctx context.Context, o Options, code string) (*Conn, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	s, err := secretOf(code)
	if err != nil {
		return nil, err
	}
	id := newKey()
	mine, host := s.topic(id), s.topic("")
	b := nostr.Open(ctx, o.Relays, mine, o.Log)
	defer b.Close()
	way, offer, err := newPath(ctx, o)
	if err != nil {
		o.log("no direct way: %v", err)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("This computer has no connection to the internet.")
	}
	defer func() {
		if way != nil {
			way.Close()
		}
	}()
	ask := func() { b.Put(host, s.seal(host, slip{ID: id, Offer: offer}), answerTime) }
	ask()
	again, late := time.NewTicker(repeat), time.NewTimer(answerTime)
	defer again.Stop()
	defer late.Stop()
	var n slip
	reached := false
	for len(n.Print) != 64 {
		select {
		case <-b.Changed():
			reached = reached || b.Up() > 0
		case <-again.C:
			ask()
		case c := <-b.Got():
			if a, ok := s.open(mine, c); ok && a.ID == id && !slices.Contains(o.Not, a.Print) {
				n = a
			}
		case <-late.C:
			if !reached {
				return nil, errors.New("The public relays don't answer. Is this computer online?")
			}
			return nil, errors.New("Nobody answers to this code. Check it, and that the host still has the match open.")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	dctx, stop2 := context.WithTimeout(ctx, onlyDirect)
	defer stop2()
	c, err := way.connect(dctx, n.Offer, true)
	if err == nil {
		var g *Conn
		if g, err = greet(dctx, c, n.Print, Direct); err == nil {
			way = nil // it is the connection's now
			return g, nil
		}
	}
	o.log("no direct way: %v", err)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, errors.New("Your network and the host's don't allow a direct connection. It may work if one of you uses another network.")
}
