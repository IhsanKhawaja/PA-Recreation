// Package meet is the meeting point: the small server that players' games go
// to so that they find each other. Only Go's standard library is in it.
//
// Somebody who makes a match gets a short code from it. Somebody who types that
// code is introduced to them: the two games trade, through the meeting point,
// where they can be reached and which certificate to expect, and then
// connect to each other directly (package connect). When their networks don't
// allow that, the meeting point passes the bytes on. They are encrypted from
// one game to the other, so it can't read them; what players do trust it with
// is that it introduces the right two games.
//
// It keeps everything in memory and nothing of it for longer than the
// connections last.
package meet

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Note is what games and the meeting point tell each other. T says which:
//
//	game          point
//	host    ->               Key is the game's to choose, Print its certificate; Code asks for the same code again
//	        <-    code       Code to give to others
//	here    ->               the host's, now and then, for hosting services that stop a server nobody talks to
//	join    ->               Code and the guest's Offer
//	        <-    join       to the host: ID and the guest's Offer
//	answer  ->               the host's: ID and its Offer
//	        <-    answer     to the guest: the host's Offer and Print
//	relay   ->               the guest's: there was no direct way
//	        <-    relay      to the host: ID and Key for a second connection
//	fetch   ->               on that one: ID and Key
//	        <-    go         to both: what follows is the other's bytes
//	        <-    no         Why it doesn't work; the connection ends
type Note struct {
	T     string          `json:"t"`
	Code  string          `json:"code,omitempty"`
	Key   string          `json:"key,omitempty"`
	ID    string          `json:"id,omitempty"`
	Print string          `json:"print,omitempty"`
	Offer json.RawMessage `json:"offer,omitempty"`
	Why   string          `json:"why,omitempty"`
}

// letters are what a code is made of: nothing that looks like something else.
const letters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// CodeLen is how many of them a code from the meeting point has. LongLen is for
// one that a game made up itself, for the public relays (package connect).
const (
	CodeLen = 6
	LongLen = 8
)

// Normalize is a code as somebody typed it, with or without the dash and in
// any case, or "" if it can't be one.
func Normalize(s string) string {
	s = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(s))
	if len(s) != CodeLen && len(s) != LongLen || strings.Trim(s, letters) != "" {
		return ""
	}
	return s
}

// Pretty is a code the way it is easiest to read out.
func Pretty(code string) string {
	if len(code) != CodeLen && len(code) != LongLen {
		return code
	}
	return code[:len(code)/2] + "-" + code[len(code)/2:]
}

// CleanWhy is a Why for showing to a player: one short line, whoever wrote it.
func CleanWhy(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' {
			return -1
		}
		return r
	}, s[:min(len(s), 100)])
	if s == "" {
		return "The meeting point said no."
	}
	return s
}

// Limits keep one visitor, or many, from taking the whole server.
type Limits struct {
	Conns   int           // connections at once
	PerIP   int           // from one address
	Tries   int           // codes one address may try in a minute
	Rate    int           // bytes a second passed on each way in a match
	Burst   int           // and at once
	Relayed time.Duration // the longest a relayed match may last
}

// DefaultLimits are meant for a small server. A match needs about 3 KB a second.
var DefaultLimits = Limits{Conns: 2000, PerIP: 24, Tries: 20, Rate: 64 << 10, Burst: 4 << 20, Relayed: 12 * time.Hour}

// Point is the server. It is an http.Handler.
type Point struct {
	Limits Limits
	Header string // behind a hosting service: the header with the visitor's address, which visitors can't set themselves
	Log    func(format string, args ...any)

	mu    sync.Mutex
	rooms map[string]*room
	conns int
	perIP map[string]int
	tries map[string]int
	since time.Time // when tries began
}

// room is a match that others can join.
type room struct {
	host   *Conn
	key    string
	print  string
	guests map[string]*guest
}

type guest struct {
	conn    *Conn
	key     string // for the host's second connection; set once the guest asked for it
	fetched chan *Conn
}

// NewPoint is a meeting point.
func NewPoint() *Point {
	return &Point{Limits: DefaultLimits, Log: func(string, ...any) {}, rooms: map[string]*room{}, perIP: map[string]int{}, tries: map[string]int{}}
}

func (p *Point) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/": // also for the hosting service to see that it runs
		p.mu.Lock()
		n := len(p.rooms)
		p.mu.Unlock()
		fmt.Fprintf(w, "Orbitfall meeting point. Open matches: %d\n", n)
		return
	case "/v1":
	default:
		http.NotFound(w, r)
		return
	}
	ip := p.visitor(r)
	if !p.enter(ip) {
		http.Error(w, "too many connections", http.StatusTooManyRequests)
		return
	}
	defer p.leave(ip)
	c, ok := Upgrade(w, r)
	if !ok {
		return
	}
	defer c.Close()
	n, err := c.Receive()
	if err != nil {
		return
	}
	switch n.T {
	case "host":
		p.host(c, n)
	case "join":
		p.join(c, n, ip)
	case "fetch":
		p.fetch(c, n)
	}
}

// visitor is where r comes from. IPv6 addresses count by their network, since
// a home has more of them than there are stars.
func (p *Point) visitor(r *http.Request) string {
	s, _, _ := net.SplitHostPort(r.RemoteAddr)
	if p.Header != "" {
		f := strings.Split(strings.Join(r.Header.Values(p.Header), ","), ",")
		s = strings.TrimSpace(f[len(f)-1]) // of several, the last is the service's own word, the others may be the visitor's
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return "?"
	}
	if a = a.Unmap(); a.Is6() {
		if n, err := a.Prefix(64); err == nil {
			return n.String()
		}
	}
	return a.String()
}

func (p *Point) enter(ip string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conns >= p.Limits.Conns || p.perIP[ip] >= p.Limits.PerIP {
		return false
	}
	p.conns++
	p.perIP[ip]++
	return true
}

func (p *Point) leave(ip string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conns--
	if p.perIP[ip]--; p.perIP[ip] <= 0 {
		delete(p.perIP, ip)
	}
}

func no(c *Conn, why string) { c.Send(Note{T: "no", Why: why}) }

func secret() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func newCode() string { return RandomCode(CodeLen) }

// RandomCode is a new code with n letters.
func RandomCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		for { // evenly: a byte past the last whole round is drawn again
			rand.Read(b[i : i+1])
			if int(b[i]) < 256/len(letters)*len(letters) {
				b[i] = letters[int(b[i])%len(letters)]
				break
			}
		}
	}
	return string(b)
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// host keeps a match open until its game hangs up.
func (p *Point) host(c *Conn, n Note) {
	if len(n.Key) < 16 || len(n.Key) > 100 || len(n.Print) != 64 {
		return
	}
	r := &room{host: c, key: n.Key, print: n.Print, guests: map[string]*guest{}}
	p.mu.Lock()
	code := Normalize(n.Code) // back after its connection broke
	old := p.rooms[code]
	if len(code) != CodeLen || old != nil && !same(old.key, n.Key) {
		old = nil
		for code = newCode(); p.rooms[code] != nil; code = newCode() {
		}
	}
	p.rooms[code] = r
	open := len(p.rooms)
	p.mu.Unlock()
	p.Log("match opened, %d open", open)
	if old != nil {
		old.host.Close()
	}
	defer func() {
		p.mu.Lock()
		if p.rooms[code] == r {
			delete(p.rooms, code)
		}
		p.mu.Unlock()
	}()
	if c.Send(Note{T: "code", Code: code}) != nil {
		return
	}
	for {
		n, err := c.Receive()
		if err != nil {
			return
		}
		if n.T != "answer" {
			continue
		}
		p.mu.Lock()
		g := r.guests[n.ID]
		p.mu.Unlock()
		if g != nil {
			g.conn.Send(Note{T: "answer", Offer: n.Offer, Print: r.print})
		}
	}
}

// mayTry counts a code that ip tries.
func (p *Point) mayTry(ip string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if now := time.Now(); now.Sub(p.since) > time.Minute {
		p.since = now
		clear(p.tries)
	}
	p.tries[ip]++
	return p.tries[ip] <= p.Limits.Tries
}

// join introduces a guest, and passes the bytes on if it comes to that.
func (p *Point) join(c *Conn, n Note, ip string) {
	if !p.mayTry(ip) {
		no(c, "Too many tries. Wait a minute.")
		return
	}
	g, id := &guest{conn: c, fetched: make(chan *Conn)}, secret()
	p.mu.Lock()
	r := p.rooms[Normalize(n.Code)]
	if r != nil && len(r.guests) < 16 {
		r.guests[id] = g
	}
	p.mu.Unlock()
	if r == nil {
		no(c, "There is no match with this code.")
		return
	}
	defer func() {
		p.mu.Lock()
		delete(r.guests, id)
		p.mu.Unlock()
	}()
	if r.host.Send(Note{T: "join", ID: id, Offer: n.Offer}) != nil {
		no(c, "The match is gone.")
		return
	}
	for { // hangs up when it has a direct connection
		n, err := c.Receive()
		if err != nil {
			return
		}
		if n.T == "relay" {
			break
		}
	}
	key := secret()
	p.mu.Lock()
	g.key = key
	p.mu.Unlock()
	if r.host.Send(Note{T: "relay", ID: id, Key: key}) != nil {
		no(c, "The match is gone.")
		return
	}
	select {
	case h := <-g.fetched:
		if h.Send(Note{T: "go"}) == nil && c.Send(Note{T: "go"}) == nil {
			p.Log("passing a match on")
			p.pass(c, h)
		}
		h.Close()
	case <-time.After(20 * time.Second):
		no(c, "The host doesn't answer.")
	}
}

// fetch is the host's second connection, for one guest. It lives until the
// match is over.
func (p *Point) fetch(c *Conn, n Note) {
	p.mu.Lock()
	var g *guest
	for _, r := range p.rooms {
		if x := r.guests[n.ID]; x != nil && x.key != "" && same(x.key, n.Key) {
			g, x.key = x, "" // once
		}
	}
	p.mu.Unlock()
	if g == nil {
		no(c, "Nobody waits for this.")
		return
	}
	select {
	case g.fetched <- c:
		<-c.gone
	case <-time.After(time.Second):
	}
}

// pass passes on what a and b send until one of them hangs up.
func (p *Point) pass(a, b *Conn) {
	stop := time.AfterFunc(p.Limits.Relayed, func() { a.Close(); b.Close() })
	defer stop.Stop()
	began := time.Now()
	done := make(chan struct{}, 2)
	var bytes atomic.Int64
	one := func(to, from *Conn) {
		bytes.Add(p.flow(to, from))
		to.Close()
		from.Close()
		done <- struct{}{}
	}
	go one(a, b)
	go one(b, a)
	<-done
	<-done
	p.Log("passed on %d KB in %v", bytes.Load()>>10, time.Since(began).Round(time.Second))
}

// flow copies at no more than the rate that is allowed, and says how much.
func (p *Point) flow(to io.Writer, from *Conn) (n int64) {
	room, last := float64(p.Limits.Burst), time.Now()
	for {
		b, err := from.message()
		if err != nil {
			return n
		}
		now := time.Now()
		room = min(room+now.Sub(last).Seconds()*float64(p.Limits.Rate), float64(p.Limits.Burst))
		last = now
		n += int64(len(b))
		if room -= float64(len(b)); room < 0 {
			time.Sleep(time.Duration(-room / float64(p.Limits.Rate) * float64(time.Second)))
		}
		if _, err := to.Write(b); err != nil {
			return n
		}
	}
}
