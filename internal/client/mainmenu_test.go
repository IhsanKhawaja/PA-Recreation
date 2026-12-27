package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Returning to the main menu after a match shows the same view as at launch:
// the default camera on the whole planet, out of system view.
func TestResetMenuViewMatchesLaunch(t *testing.T) {
	const r = 500.0
	a := &App{curr: protocol.Snapshot{Bodies: []protocol.BodyState{{ID: 1, Radius: r}}}, focus: 1}
	a.cam = NewOrbitCamera(r)
	a.cam.Dist = a.cam.MinDist // zoomed in on a base during the match
	a.cam.SetYawPitch(2.1, -0.4)
	a.cam.Tilt, a.cam.TiltOff = 1.2, 0.3
	a.sys = systemCam{on: true, mix: 1}

	a.resetMenuView()
	if a.cam != NewOrbitCamera(r) {
		t.Errorf("menu camera %+v, want the launch camera %+v", a.cam, NewOrbitCamera(r))
	}
	if a.sys.on || a.sys.mix != 0 {
		t.Errorf("still in system view: %+v", a.sys)
	}
}

func TestNoHoverOnMenu(t *testing.T) {
	cases := []struct{ sys, menu, want bool }{
		{false, false, true},
		{true, false, false},
		{false, true, false},
		{true, true, false},
	}
	for _, c := range cases {
		if got := hoverPicks(c.sys, c.menu); got != c.want {
			t.Errorf("system view %v, menu %v: picks %v, want %v", c.sys, c.menu, got, c.want)
		}
	}
}
