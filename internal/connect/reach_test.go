package connect

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr/nostrtest"
)

// Two guests connect with nothing but the notes that they pass each other.
func TestReach(t *testing.T) {
	t.Parallel()
	o := Options{STUN: []string{stunServer(t)}, Loopback: true, Log: t.Logf}
	type result struct {
		c   net.Conn
		err error
	}
	meet := func(spoil func([]byte) []byte) (a, b result) {
		ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
		defer stop()
		to, from := make(chan []byte, 4), make(chan []byte, 4)
		other := make(chan result, 1)
		go func() {
			c, err := Reach(o)(ctx, false, func(b []byte) { from <- spoil(b) }, to)
			other <- result{c, err}
		}()
		c, err := Reach(o)(ctx, true, func(b []byte) { to <- b }, from)
		return result{c, err}, <-other
	}
	a, b := meet(func(b []byte) []byte { return b })
	if a.err != nil || b.err != nil {
		t.Fatal(a.err, b.err)
	}
	talk(t, a.c, b.c)

	// Somebody who names no certificate, or another one, isn't believed.
	other := make([]byte, 0)
	for _, spoil := range []func([]byte) []byte{
		func([]byte) []byte { return []byte(`{"offer":{}}`) },
		func([]byte) []byte { return other },
		func(b []byte) []byte {
			b = append([]byte(nil), b...)
			for i, c := range b { // the first digit of the print that isn't 0
				if string(b[max(0, i-9):i]) == `"print":"` {
					if b[i] = '0'; c == '0' {
						b[i] = '1'
					}
					break
				}
			}
			return b
		},
	} {
		if a, b := meet(spoil); a.err == nil {
			t.Error("connected with a stranger", b.err)
		}
	}
}

// The next host opens the match with the code that the players have already.
func TestNextHostKeepsTheCode(t *testing.T) {
	o := relays(t, &nostrtest.Relay{})
	first := listen(t, o)
	c := code(t, first)
	first.Close()
	o.Code = c
	next := listen(t, o)
	if again := code(t, next); again != c {
		t.Fatalf("code %s became %s", c, again)
	}
	hello(t, next, o, c)
}
