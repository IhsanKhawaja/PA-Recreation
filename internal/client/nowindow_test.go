package client

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// Without a screen raylib opens no window and only logs that. Run must say so: the
// first thing it drew used to call a null pointer, which took the whole game down.
func TestNoWindowIsAnError(t *testing.T) {
	if os.Getenv("ORBITFALL_NO_WINDOW") != "" { // the game itself, in a process of its own
		runtime.LockOSThread()
		err := New(Config{Width: 320, Height: 200, TickRate: 20}, &slowSim{}, nil, nil).Run()
		if err != ErrNoWindow {
			t.Fatalf("Run without a screen: %v", err)
		}
		return
	}
	if runtime.GOOS != "linux" {
		t.Skip("only there can a process be kept from the screen")
	}
	c := exec.Command(os.Args[0], "-test.run=^TestNoWindowIsAnError$")
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "DISPLAY=") && !strings.HasPrefix(v, "WAYLAND_") && !strings.HasPrefix(v, "XDG_RUNTIME_DIR=") {
			c.Env = append(c.Env, v)
		}
	}
	c.Env = append(c.Env, "ORBITFALL_NO_WINDOW=1", "DISPLAY=:99999")
	if out, err := c.CombinedOutput(); err != nil {
		t.Errorf("%v\n%.1500s", err, out)
	}
}
