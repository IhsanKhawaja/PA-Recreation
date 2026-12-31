// Package connect gives two players' games a connection with each other.
//
// With a join code they find each other at public relays (relays.go), or at a
// meeting point (package meet) if there is one, and
// then look for a direct way, the way video calls do it (ICE, from Pion): each
// asks a public STUN server how it looks from outside, both send to every
// address that the other might have, and the first way that works is kept. On
// top of its packets SCTP makes sure that everything arrives, in order. When
// there is no direct way, a meeting point passes the bytes on; public relays
// don't. With an
// address instead of a code it is a plain TCP connection.
//
// Whichever way it goes, TLS 1.3 is on top. The host makes a certificate for
// each match, and the guest accepts only the one that it was told about when
// they were introduced.
package connect

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
)

// Port is where a host listens for guests who have its address.
const Port = "27911"

// DefaultPoint is the meeting point that the game uses. "" for none: join codes go by the public relays then.
const DefaultPoint = ""

// Way is how two games are connected.
type Way string

// Ways to connect.
const (
	Direct  Way = "direct"  // from one player to the other
	Relayed Way = "relayed" // through the meeting point
	Address Way = "address" // to an address that the guest typed
)

// Options say how to connect. The zero value can only dial addresses.
type Options struct {
	Point  string   // the meeting point's address, "" for none
	Relays []string // public relays for join codes when there is no meeting point
	Port   string   // for a host: the port to listen at for guests with its address, "" for none
	Code   string   // for a host at the relays: the join code of the one before it, whose place it takes
	STUN   []string // servers that say how one looks from outside; nil for DefaultSTUN

	Not []string // certificates of hosts that aren't the one: this computer's own, which may have the same code (Listener.Print)

	Only     Way // try only this one; for tests
	Loopback bool
	Log      func(format string, args ...any)
}

// DefaultSTUN are public servers, free to use.
var DefaultSTUN = []string{"stun:stun.l.google.com:19302", "stun:stun.cloudflare.com:3478"}

// Meet sets how join codes work, as a player's settings say it: "" for the
// game's own way, "none" for no codes, or the address of a meeting point
// (https://...) or of relays (wss://..., separated by commas).
func (o *Options) Meet(where string) {
	o.Point, o.Relays = "", nil
	switch {
	case where == "" && DefaultPoint == "":
		o.Relays = DefaultRelays
	case where == "":
		o.Point = DefaultPoint
	case where == "none":
	case strings.HasPrefix(where, "wss://"), strings.HasPrefix(where, "ws://"):
		o.Relays = strings.Split(where, ",")
	default:
		o.Point = where
	}
}

// Codes says whether there are join codes.
func (o *Options) Codes() bool { return o.Point != "" || len(o.Relays) > 0 }

func (o *Options) log(format string, args ...any) {
	if o.Log != nil {
		o.Log(format, args...)
	}
}

const (
	directTime = 5 * time.Second  // to find a direct way, before asking for the other
	helloTime  = 15 * time.Second // for everything else about a new connection
	wakeTime   = 90 * time.Second // for the meeting point: on a free plan it sleeps when nobody plays, and takes a minute to wake up
	stillHere  = 4 * time.Minute  // a host says so this often, which keeps it awake
	maxNew     = 8                // guests being connected at a time
)

// Conn is a connection with the other game.
type Conn struct {
	*tls.Conn
	Way Way
}

// protocol is what both ends say they speak.
var protocol = []string{"orbitfall/1"}

// identity is a host's certificate for one match.
func identity() (tls.Certificate, string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return tls.Certificate{}, "", err
	}
	now := time.Now()
	t := &x509.Certificate{SerialNumber: n, NotBefore: now.AddDate(0, 0, -2), NotAfter: now.AddDate(0, 1, 0)}
	der, err := x509.CreateCertificate(rand.Reader, t, t, key.Public(), key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, printOf(der), nil
}

func printOf(der []byte) string {
	h := sha256.Sum256(der)
	return hex.EncodeToString(h[:])
}

// serve is the host's end of the encryption.
func serve(ctx context.Context, c net.Conn, cert tls.Certificate, way Way) (*Conn, error) {
	t := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, NextProtos: protocol, SessionTicketsDisabled: true})
	return shake(ctx, t, way)
}

// greet is the guest's. print is the certificate to expect, "" for any.
func greet(ctx context.Context, c net.Conn, print string, way Way) (*Conn, error) {
	return shake(ctx, tls.Client(c, &tls.Config{
		MinVersion: tls.VersionTLS13, NextProtos: protocol,
		// No authority vouches for a player's computer: what counts is that it
		// is the certificate that the meeting point named.
		InsecureSkipVerify: true,
		VerifyConnection: func(s tls.ConnectionState) error {
			if len(s.PeerCertificates) == 0 || print != "" && printOf(s.PeerCertificates[0].Raw) != print {
				return errors.New("this isn't the host's game")
			}
			return nil
		},
	}), way)
}

func shake(ctx context.Context, t *tls.Conn, way Way) (*Conn, error) {
	if err := t.HandshakeContext(ctx); err != nil {
		t.Close()
		return nil, err
	}
	return &Conn{Conn: t, Way: way}, nil
}

// Dial connects to the match at where: a join code, or an address with or
// without a port. Its errors are for the player to read.
func Dial(ctx context.Context, o Options, where string) (*Conn, error) {
	where = strings.TrimSpace(where)
	if code := meet.Normalize(where); code != "" {
		switch {
		case !o.Codes():
			return nil, errors.New("Join codes are switched off here. Use the host's address.")
		case o.Point == "" && len(code) != meet.LongLen:
			return nil, fmt.Errorf("A join code has %d letters and digits. This one has %d.", meet.LongLen, len(code))
		case o.Point == "":
			return joinRelays(ctx, o, code)
		}
		return join(ctx, o, code)
	}
	if where == "" {
		return nil, errors.New("Type a join code or an address.")
	}
	host, port, err := net.SplitHostPort(where)
	if err != nil {
		host, port = strings.Trim(where, "[]"), Port
	}
	if strings.ContainsAny(host, " /") || !strings.ContainsAny(host, ".:") && host != "localhost" {
		return nil, fmt.Errorf("%q is neither a join code nor an address.", where)
	}
	ctx, stop := context.WithTimeout(ctx, helloTime)
	defer stop()
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return nil, fmt.Errorf("Nobody answers at %s. Is the host's match open?", net.JoinHostPort(host, port))
	}
	g, err := greet(ctx, c, "", Address)
	if err != nil {
		return nil, fmt.Errorf("What answers at %s isn't a match.", net.JoinHostPort(host, port))
	}
	return g, nil
}

// join finds the host by its code.
func join(ctx context.Context, o Options, code string) (*Conn, error) {
	wctx, stop := context.WithTimeout(ctx, wakeTime)
	defer stop()
	p, err := meet.DialPoint(wctx, o.Point)
	if err != nil {
		o.log("meeting point: %v", err)
		return nil, errors.New("The meeting point doesn't answer. Try again in a minute.")
	}
	keep := false
	defer func() {
		if !keep {
			p.Close()
		}
	}()
	defer context.AfterFunc(ctx, func() { p.Close() })()

	var way *path
	offer := noOffer
	if o.Only != Relayed {
		if way, offer, err = newPath(ctx, o); err != nil {
			o.log("no direct way: %v", err)
			way, offer = nil, noOffer
		}
	}
	defer func() {
		if way != nil {
			way.Close()
		}
	}()
	if p.Send(meet.Note{T: "join", Code: code, Offer: offer}) != nil {
		return nil, errGone
	}
	n, err := next(p, helloTime)
	if err != nil {
		return nil, err
	}
	if n.T != "answer" || len(n.Print) != 64 {
		return nil, errGone
	}
	if slices.Contains(o.Not, n.Print) {
		return nil, errOwn
	}
	print := n.Print
	if way != nil {
		dctx, stop := context.WithTimeout(ctx, directTime)
		defer stop()
		c, err := way.connect(dctx, n.Offer, true)
		if err == nil {
			var g *Conn
			if g, err = greet(dctx, c, print, Direct); err == nil {
				way = nil // it is the connection's now
				return g, nil
			}
		}
		o.log("no direct way: %v", err)
		way.Close()
		way = nil
	}
	if o.Only == Direct {
		return nil, errors.New("There is no direct way to the host.")
	}
	if p.Send(meet.Note{T: "relay"}) != nil {
		return nil, errGone
	}
	for n.T != "go" { // an answer may still be on its way
		if n, err = next(p, 25*time.Second); err != nil {
			return nil, err
		}
	}
	rctx, stop2 := context.WithTimeout(ctx, helloTime)
	defer stop2()
	p.SetReadDeadline(time.Time{})
	g, err := greet(rctx, p, print, Relayed)
	if err != nil {
		o.log("passed on: %v", err)
		return nil, errGone
	}
	keep = true
	return g, nil
}

var errGone = errors.New("The connection to the host broke. Try again.")

var errOwn = errors.New("Nobody else answers to this code.")

// next is the meeting point's next word.
func next(p *meet.Conn, within time.Duration) (meet.Note, error) {
	t := time.AfterFunc(within, func() { p.Close() })
	defer t.Stop()
	n, err := p.Receive()
	if err != nil {
		return n, errGone
	}
	if n.T == "no" {
		return n, errors.New(meet.CleanWhy(n.Why))
	}
	return n, nil
}

// closing are connections that still send their last words.
var closing sync.WaitGroup

// Finish waits until closed connections have sent their last words, for at
// most d. A game does this before it exits.
func Finish(d time.Duration) {
	done := make(chan struct{})
	go func() { closing.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
	}
}

// Reach connects two guests of the same match with each other, for
// netplay.Reach: they pass their notes through the host, so it takes no relay
// and no meeting point. There is only the direct way.
func Reach(o Options) func(ctx context.Context, lead bool, send func(note []byte), recv <-chan []byte) (net.Conn, error) {
	return func(ctx context.Context, lead bool, send func(note []byte), recv <-chan []byte) (net.Conn, error) {
		if o.Only == Relayed {
			return nil, errors.New("only through the meeting point")
		}
		var theirs slip
		hear := func() error {
			select {
			case b := <-recv:
				return json.Unmarshal(b, &theirs)
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if !lead {
			if err := hear(); err != nil {
				return nil, err
			}
		}
		way, offer, err := newPath(ctx, o)
		if err != nil {
			return nil, err
		}
		done := false
		defer func() {
			if !done {
				way.Close()
			}
		}()
		mine := slip{Offer: offer}
		var cert tls.Certificate
		if !lead {
			if cert, mine.Print, err = identity(); err != nil {
				return nil, err
			}
		}
		b, err := json.Marshal(mine)
		if err != nil {
			return nil, err
		}
		send(b)
		if lead {
			if err := hear(); err != nil {
				return nil, err
			}
			if len(theirs.Print) != 64 { // greet takes anybody without one
				return nil, errors.New("the other guest names no certificate")
			}
		}
		ctx, stop := context.WithTimeout(ctx, onlyDirect)
		defer stop()
		c, err := way.connect(ctx, theirs.Offer, lead)
		if err != nil {
			return nil, err
		}
		var g *Conn
		if lead {
			g, err = greet(ctx, c, theirs.Print, Direct)
		} else {
			g, err = serve(ctx, c, cert, Direct)
		}
		if err != nil {
			return nil, err
		}
		done = true
		return g, nil
	}
}
