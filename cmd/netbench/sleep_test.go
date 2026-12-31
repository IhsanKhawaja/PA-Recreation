//go:build unix

package main

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr/nostrtest"
)

// TestHostSleeps stops the host's process for longer than anybody waits to hear from it, as a
// laptop that is closed and opened again. One of the others is the host by then, and it finds them.
func TestHostSleeps(t *testing.T) {
	if testing.Short() {
		t.Skip("sleeps for 20 s")
	}
	relay := httptest.NewServer(&nostrtest.Relay{})
	defer relay.Close()
	common := []string{"-point", "ws" + strings.TrimPrefix(relay.URL, "http"), "-stun", "stun:127.0.0.1:9", "-ticks", "3000", "-interval", "3ms", "-wait", "3m"}
	host, out := run(append(common, "-name", "Host", "-guests", "2", "-seed", "3")...)
	if err := host.Start(); err != nil {
		t.Fatal(err)
	}
	defer host.Process.Kill()
	reads := func(o *output, what string) string {
		t.Helper()
		for end := time.Now().Add(40 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if m := regexp.MustCompile(what).FindStringSubmatch(o.String()); m != nil {
				return m[len(m)-1]
			}
		}
		t.Fatalf("never reads %q:\n%s", what, o)
		return ""
	}
	code := reads(out, `join code (\S+)`)
	outs := map[string]*output{"Host": out}
	waits := map[string]func() error{"Host": host.Wait}
	for _, name := range []string{"Ann", "Bo"} {
		c, o := run(append(common, "-name", name, "-join", code)...)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		defer c.Process.Kill()
		outs[name], waits[name] = o, c.Wait
	}
	reads(out, `tick +1000\b`)
	host.Process.Signal(syscall.SIGSTOP)
	time.Sleep(20 * time.Second)
	host.Process.Signal(syscall.SIGCONT)
	states := map[string]string{}
	for name, wait := range waits {
		if err := wait(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		last := ""
		for _, m := range state.FindAllStringSubmatch(outs[name].String(), -1) {
			if was, ok := states[m[1]]; ok && was != m[2] {
				t.Errorf("%s is out of step at tick %s", name, m[1])
			}
			states[m[1]], last = m[2], m[1]
		}
		if last != "3000" {
			t.Errorf("%s got to tick %s", name, last)
		}
	}
	if t.Failed() {
		for name, o := range outs {
			t.Logf("%s:\n%s", name, o)
		}
	}
}
