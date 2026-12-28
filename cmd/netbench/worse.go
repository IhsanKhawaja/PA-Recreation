package main

import (
	"math/rand/v2"
	"net"
	"time"
)

// worse is c with everything taking lag longer in each direction, and up to
// jitter more. Like a real connection it keeps the order.
func worse(c net.Conn, lag, jitter time.Duration) net.Conn {
	near, far := net.Pipe()
	go late(c, far, lag, jitter)
	go late(far, c, lag, jitter)
	return near
}

func late(to, from net.Conn, lag, jitter time.Duration) {
	type part struct {
		b   []byte
		due time.Time
	}
	line := make(chan part, 1<<16)
	go func() {
		defer close(line)
		buf := make([]byte, 64<<10)
		for {
			n, err := from.Read(buf)
			if n > 0 {
				d := lag
				if jitter > 0 {
					d += rand.N(jitter)
				}
				line <- part{append([]byte(nil), buf[:n]...), time.Now().Add(d)}
			}
			if err != nil {
				return
			}
		}
	}()
	for p := range line {
		time.Sleep(time.Until(p.due))
		if _, err := to.Write(p.b); err != nil {
			break
		}
	}
	to.Close()
	from.Close()
}
