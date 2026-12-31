package netplay

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"net"
	"testing"
	"time"
)

// home is who lives with the host when party.split is on.
func home(me *pc) bool { return me.name == "Host" || me.name == "Ann" }

// hostsNow counts them.
func (p *party) hostsNow() (n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, me := range p.pcs {
		if me.hosts() != nil {
			n++
		}
	}
	return n
}

// Two and two play in two homes, and the internet between them breaks for longer than the
// guests of the other home wait. There are two hosts then. Once it is back there is one match.
func TestTwoHalvesBecomeOne(t *testing.T) {
	t.Parallel()
	for _, wait := range []time.Duration{40 * time.Second, 300 * time.Millisecond} { // the second: both play on
		t.Run(wait.String(), func(t *testing.T) {
			t.Parallel()
			p := partyThatWaits(t, 4, 0, 60*time.Second, wait)
			p.split.Store(true)
			eventually(t, "two hosts", func() bool { return p.hostsNow() == 2 })
			time.Sleep(time.Second)
			p.split.Store(false)
			eventually(t, "one host", func() bool { return p.hostsNow() == 1 })
			for _, me := range p.pcs {
				p.back(me)
			}
			p.same(p.pcs...)
		})
	}
}

// All guests are away and the host plays on. They still get back in.
func TestPlayOnAndThenTheyComeBack(t *testing.T) {
	t.Parallel()
	p := &party{t: t, keep: 60 * time.Second, wait: 40 * time.Second, apart: func(a, b string) bool { return true }}
	p.gather(3, 0)
	p.serve()
	p.start()
	p.run(200, p.pcs...)
	host := p.pcs[0]
	host.off.Store(true)
	eventually(t, "the host is alone", func() bool { return host.c.Status().Alone })
	host.c.Pause(false)
	p.run(100, host)
	host.host.mu.Lock()
	host.host.looking = time.Now().Add(-time.Hour) // when it last looked for another host itself
	host.host.mu.Unlock()
	host.off.Store(false)
	for _, me := range p.pcs {
		p.back(me)
	}
	p.same(p.pcs...)
}

// The host's game crashes, and its guests have no connection with each other. One of
// them becomes the host, so that all find each other, the old host too.
func TestNobodyHasTheMatch(t *testing.T) {
	t.Parallel()
	p := &party{t: t, keep: 60 * time.Second, wait: 40 * time.Second, apart: func(a, b string) bool { return true }}
	p.gather(3, 0)
	p.serve()
	p.start()
	p.run(200, p.pcs...)
	host := p.pcs[0]
	p.crash(host)
	eventually(t, "both look", func() bool {
		_, a := p.pcs[1].c.Search()
		_, b := p.pcs[2].c.Search()
		return a && b
	})
	p.again(host)
	for _, me := range p.pcs {
		p.back(me)
	}
	p.same(p.pcs...)
	if n := p.hostsNow(); n != 1 {
		t.Errorf("%d hosts", n)
	}
}

// certified is a listener with TLS, as the real ones are, and how to connect with one.
func certified(t *testing.T) (net.Listener, func(addr string) net.Conn) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: big.NewInt(1)}, &x509.Certificate{SerialNumber: big.NewInt(1)}, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}, MinVersion: tls.VersionTLS13})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l, func(addr string) net.Conn {
		c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true}) // whoever answers, as with an address
		if err != nil {
			t.Error(err)
			return nil
		}
		return c
	}
}

// Somebody who has the code answers Ann in the host's place, and passes every word on
// between her and the real host. They get neither her place nor her out of the match.
func TestSomebodyBetween(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 3, 0, 60*time.Second, 40*time.Second)
	ann := p.pcs[1]
	real, dial := certified(t)
	go p.pcs[0].host.Serve(real)
	fake, _ := certified(t)
	got := make(chan msgKind, 100)
	go func() {
		for {
			a, err := fake.Accept()
			if err != nil {
				return
			}
			go func() {
				defer a.Close()
				b := dial(real.Addr().String())
				if b == nil {
					return
				}
				defer b.Close()
				toAnn, toHost := bufio.NewReader(b), bufio.NewReader(a)
				pass := func(in *bufio.Reader, out net.Conn) msgKind {
					k, m, err := readMessage(in, maxFromHost)
					if err != nil {
						return 0
					}
					out.Write(message(k, m))
					return k
				}
				pass(toHost, b) // the hello
				pass(toAnn, a)  // the question
				pass(toHost, b) // the answer
				got <- pass(toAnn, a)
			}()
		}
	}()
	way := func(to net.Listener) func(context.Context, string) (net.Conn, error) {
		return func(context.Context, string) (net.Conn, error) { return dial(to.Addr().String()), nil }
	}
	ann.c.mu.Lock()
	ann.c.cfg.Dial = way(fake)
	ann.c.mu.Unlock()
	cut(ann)
	for range 3 {
		select {
		case k := <-got:
			if k == msgWelcome {
				t.Fatal("somebody else has Ann's place")
			}
		case <-time.After(20 * time.Second):
			t.Fatal("she doesn't try")
		}
	}
	if err := ann.c.Err(); err != nil {
		t.Fatal("Ann is out: ", err)
	}
	ann.c.mu.Lock()
	ann.c.cfg.Dial = way(real)
	ann.c.mu.Unlock()
	p.back(ann)
	p.check(p.pcs...)
}

// Whatever a stranger answers at the code, it ends nobody's match, and no host gives its own up for them.
func TestStrangerAnswers(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 2, 0, 60*time.Second, 40*time.Second)
	host, ann := p.pcs[0], p.pcs[1]
	asked := make(chan bool, 1000)
	fake := func(ctx context.Context, code string) (net.Conn, error) {
		a, b := net.Pipe()
		go func() {
			defer b.Close()
			_, m, _ := readMessage(b, maxHello)
			var h hello
			json.Unmarshal(m, &h)
			if len(asked)%2 == 0 {
				b.Write(jsonMessage(msgBye, "That match is over."))
			} else {
				s := Start{Settings: json.RawMessage(`{}`), You: 1, Players: []Player{{ID: 1, Name: "x", Member: 1}, {ID: 2, Name: "y", Slot: 1, Member: 9}}}
				b.Write(jsonMessage(msgWelcome, welcome{Start: s, Member: 1, From: h.Back.Have + 1, Tick: h.Back.Have, Host: 9, View: 7}))
			}
			asked <- true
			time.Sleep(50 * time.Millisecond)
		}()
		return a, nil
	}
	for _, me := range []*pc{host, ann} {
		me.c.mu.Lock()
		me.c.cfg.Dial = fake
		me.c.mu.Unlock()
	}
	first := host.host
	host.off.Store(true)
	eventually(t, "both try", func() bool { return len(asked) > 12 })
	if first.Folded() || host.c.Err() != nil || ann.c.Err() != nil {
		t.Fatal("folded:", first.Folded(), host.c.Err(), ann.c.Err())
	}
	host.off.Store(false)
	for _, me := range []*pc{host, ann} {
		me.c.mu.Lock()
		me.c.cfg.Dial = p.dial(me)
		me.c.mu.Unlock()
	}
	p.back(host)
	p.back(ann)
	p.same(p.pcs...)
}
