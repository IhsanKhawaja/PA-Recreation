package main

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// TestMain lets the test start itself as netbench, in processes of its own.
func TestMain(m *testing.M) {
	if os.Getenv("NETBENCH") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

func run(args ...string) (*exec.Cmd, *bytes.Buffer) {
	c := exec.Command(os.Args[0], args...)
	c.Env = append(os.Environ(), "NETBENCH=1")
	out := &bytes.Buffer{}
	c.Stdout, c.Stderr = out, out
	return c, out
}

var state = regexp.MustCompile(`tick +(\d+).* state ([0-9a-f]{16})`)

// Two copies of the game as separate processes, one hosting and one joining
// over TCP, and a third that drops out: 6000 ticks, and the same hash at every
// thousandth.
func TestProcessesStayInStep(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 6000 ticks")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	host, a := run("-host", addr, "-guests", "2", "-ai", "1", "-interval", "1ms", "-ticks", "6000", "-seed", "3")
	guest, b := run("-join", addr, "-name", "Ann", "-lag", "2ms", "-ticks", "6000")
	quits, c := run("-join", addr, "-name", "Bo", "-leave", "2500")
	for _, p := range []*exec.Cmd{host, guest, quits} {
		if err := p.Start(); err != nil {
			t.Fatal(err)
		}
		defer p.Process.Kill()
	}
	for _, p := range []*exec.Cmd{host, guest, quits} {
		if err := p.Wait(); err != nil {
			t.Fatalf("%v\nhost:\n%s\nguest:\n%s\nwho leaves:\n%s", err, a, b, c)
		}
	}
	hosts, guests := state.FindAllStringSubmatch(a.String(), -1), state.FindAllStringSubmatch(b.String(), -1)
	if len(hosts) != 6 || len(guests) != 6 {
		t.Fatalf("want 6 states from each\nhost:\n%s\nguest:\n%s", a, b)
	}
	for i := range hosts {
		if hosts[i][1] != guests[i][1] || hosts[i][2] != guests[i][2] {
			t.Fatalf("out of step at tick %s: %s and %s", hosts[i][1], hosts[i][2], guests[i][2])
		}
	}
	if !strings.Contains(b.String(), "Bo left") {
		t.Fatalf("the guest didn't hear that Bo left:\n%s", b)
	}
}
