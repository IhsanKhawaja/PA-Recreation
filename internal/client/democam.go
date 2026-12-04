package client

// setupCamDemo (-demo-cam3 pan|focus) stages the CAM3 free camera for
// screenshots, after -demo-system has set the system view up. "pan" moves the
// target off the sun; "focus" flies the free camera next to the moon, so the
// next frame's scroll-to-focus check hands the camera over to it.
func (a *App) setupCamDemo() {
	if !a.sys.on {
		return
	}
	switch a.cfg.DemoCam {
	case "pan":
		a.sys.cam.Pan(0.7*a.homeOrbitRadius(), -0.2*a.homeOrbitRadius())
	case "focus":
		for _, b := range a.curr.Bodies {
			if b.ID == 2 {
				a.sys.cam.Target = vec(b.Pos)
				a.sys.cam.Dist = 4.5 * b.Radius
			}
		}
	}
}
