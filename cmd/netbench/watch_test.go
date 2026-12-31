package main

import (
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Somebody comes to watch a match that has long begun, in a process of its own: they see the same
// match from its start, never what has only just happened, and its end after everybody has left.
func TestProcessesWatchLate(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 4500 ticks")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	begin := func(args ...string) (*exec.Cmd, *output) {
		c, out := run(args...)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Process.Kill() })
		return c, out
	}
	at := func(o *output) (n int) {
		for _, m := range state.FindAllStringSubmatch(o.String(), -1) {
			n, _ = strconv.Atoi(m[1])
		}
		return n
	}
	const delay = 1500
	host, a := begin("-host", addr, "-guests", "1", "-ai", "1", "-interval", "3ms", "-seed", "3", "-delay", "1500", "-print", "100", "-quit", "4500")
	guest, b := begin("-join", addr, "-name", "Ann", "-print", "100", "-quit", "4000")
	for end := time.Now().Add(60 * time.Second); at(a) < 2500; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the match doesn't get on:\n%s\n%s", a, b)
		}
	}
	cem, c := begin("-join", addr, "-name", "Cem", "-watch", "-lag", "3ms", "-print", "100")
	done := make(chan error, 1)
	go func() { done <- host.Wait() }()
	for on := true; on; {
		select {
		case err := <-done:
			if on = false; err != nil {
				t.Errorf("the host: %v", err)
			}
		case <-time.After(2 * time.Millisecond):
			sees := at(c) // first, or the match goes on in between
			if now := at(a); now < 4400 && sees > now+100-delay {
				t.Fatalf("Cem is at tick %d, the match at %d", sees, now)
			}
		}
	}
	for name, p := range map[string]*exec.Cmd{"Ann": guest, "Cem": cem} {
		if err := p.Wait(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	states := map[string]string{}
	for _, m := range state.FindAllStringSubmatch(a.String(), -1) {
		states[m[1]] = m[2]
	}
	same := 0
	for _, m := range state.FindAllStringSubmatch(c.String(), -1) {
		if was, ok := states[m[1]]; ok && was != m[2] {
			t.Errorf("Cem is out of step at tick %s", m[1])
		} else if ok {
			same++
		}
	}
	if same < 44 || !regexp.MustCompile(`tick 4\d\d\d: Ann left`).MatchString(c.String()) || !strings.Contains(c.String(), "The match is over.") || at(c) != 4600 {
		t.Errorf("Cem saw %d states", same)
	}
	if t.Failed() || testing.Verbose() {
		t.Logf("host:\n%s\nAnn:\n%s\nCem:\n%s", a, b, c)
	}
}
