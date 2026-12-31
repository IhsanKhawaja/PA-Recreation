package main

import (
	"bytes"
	"fmt"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr/nostrtest"
)

// TestMain lets the test start itself as netbench, in processes of its own.
func TestMain(m *testing.M) {
	if os.Getenv("NETBENCH") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// output is what a process has written so far.
type output struct {
	mu sync.Mutex
	b  bytes.Buffer
}

var begun = time.Now()

func (o *output) Write(b []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	fmt.Fprintf(&o.b, "%6.1f ", time.Since(begun).Seconds())
	return o.b.Write(b)
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.b.String()
}

func run(args ...string) (*exec.Cmd, *output) {
	c := exec.Command(os.Args[0], args...)
	c.Env = append(os.Environ(), "NETBENCH=1")
	out := &output{}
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
	if !strings.Contains(b.String(), "Bo lost the connection") {
		t.Fatalf("the guest didn't hear that Bo left:\n%s", b)
	}
}

// The host leaves, then Ann's process dies, which has its place unless this
// computer was too busy to connect it with the others by then. The last two end
// in the same state, with a computer player that nobody hosted.
func TestProcessesGoOnWithoutTheHost(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 5000 ticks")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	all := [][]string{
		{"-host", addr, "-guests", "3", "-ai", "1", "-ticks", "5000", "-seed", "3", "-quit", "1500"},
		{"-join", addr, "-name", "Ann", "-ticks", "5000", "-leave", "3000"},
		{"-join", addr, "-name", "Bo", "-ticks", "5000", "-lag", "3ms", "-jitter", "3ms"},
		{"-join", addr, "-name", "Cem", "-ticks", "5000", "-lag", "5ms"},
	}
	var ps []*exec.Cmd
	var outs []*output
	for i, args := range all {
		c, out := run(append(args, "-interval", "2ms")...)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		defer c.Process.Kill()
		ps, outs = append(ps, c), append(outs, out)
		if i > 0 {
			time.Sleep(200 * time.Millisecond) // Ann comes first, then Bo
		}
	}
	for _, c := range ps {
		if err := c.Wait(); err != nil {
			t.Errorf("%v", err)
		}
	}
	bo, cem := state.FindAllStringSubmatch(outs[2].String(), -1), state.FindAllStringSubmatch(outs[3].String(), -1)
	if len(bo) != 5 || len(cem) != 5 {
		t.Fatalf("want 5 states from each\nBo:\n%s\nCem:\n%s\nAnn:\n%s", outs[2], outs[3], outs[1])
	}
	for i := range bo {
		if bo[i][1] != cem[i][1] || bo[i][2] != cem[i][2] {
			t.Fatalf("out of step at tick %s: %s and %s", bo[i][1], bo[i][2], cem[i][2])
		}
	}
	for _, want := range []string{"Host left", "is the host now", "Ann lost the connection"} {
		if !strings.Contains(outs[3].String(), want) {
			t.Errorf("Cem doesn't read %q:\n%s", want, outs[3])
		}
	}
}

// A match by join code. Ann's connection breaks, Bo's process dies and another one comes back in
// its place, then the host's dies, and that one comes back too, to whoever is the host by then.
// Cem only watches, and has to find the new host. All of them end in the same state.
func TestProcessesComeBack(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 6000 ticks")
	}
	relay := httptest.NewServer(&nostrtest.Relay{})
	defer relay.Close()
	point := "ws" + strings.TrimPrefix(relay.URL, "http")
	dir := t.TempDir()
	type proc struct {
		*exec.Cmd
		out *output
	}
	begin := func(args ...string) proc {
		c, out := run(append(args, "-point", point, "-stun", "stun:127.0.0.1:9", "-ticks", "6000", "-interval", "3ms", "-wait", "3m")...)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Process.Kill() })
		return proc{c, out}
	}
	key := func(name string) []string { return []string{"-key", filepath.Join(dir, name), "-name", name} }
	host := begin(append(key("Host"), "-guests", "2", "-watchers", "1", "-ai", "1", "-seed", "3", "-planets", "4", "-starts", "-teams", "1122", "-leave", "3500")...)
	code := ""
	for end := time.Now().Add(20 * time.Second); code == ""; time.Sleep(20 * time.Millisecond) {
		if m := regexp.MustCompile(`join code (\S+)`).FindStringSubmatch(host.out.String()); m != nil {
			code = m[1]
		} else if time.Now().After(end) {
			t.Fatalf("no join code:\n%s", host.out)
		}
	}
	cem := begin(append(key("Cem"), "-join", code, "-watch")...)
	time.Sleep(time.Second)
	ann := begin(append(key("Ann"), "-join", code, "-cut", "1000", "-lag", "5ms", "-jitter", "5ms")...)
	bo := begin(append(key("Bo"), "-join", code, "-leave", "2000")...)
	if err := bo.Wait(); err != nil {
		t.Fatalf("Bo: %v\n%s", err, bo.out)
	}
	bo = begin(append(key("Bo"), "-join", code, "-rejoin")...)
	if err := host.Wait(); err != nil {
		t.Fatalf("the host: %v\n%s", err, host.out)
	}
	host = begin(append(key("Host"), "-join", code, "-rejoin")...)
	all := map[string]proc{"Ann": ann, "Bo": bo, "Cem": cem, "Host": host}
	for name, p := range all {
		if err := p.Wait(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	states := map[string]string{}
	for name, p := range all {
		last := ""
		for _, m := range state.FindAllStringSubmatch(p.out.String(), -1) {
			if was, ok := states[m[1]]; ok && was != m[2] {
				t.Errorf("%s is out of step at tick %s", name, m[1])
			}
			states[m[1]], last = m[2], m[1]
		}
		if last != "6000" {
			t.Errorf("%s got to tick %s", name, last)
		}
	}
	for name, want := range map[string]string{"Ann": "caught up", "Bo": "caught up", "Host": "caught up", "Cem": "looks for it"} {
		if !strings.Contains(all[name].out.String(), want) {
			t.Errorf("%s doesn't read %q", name, want)
		}
	}
	if t.Failed() || testing.Verbose() {
		for name, p := range all {
			t.Logf("%s:\n%s", name, p.out)
		}
	}
}
