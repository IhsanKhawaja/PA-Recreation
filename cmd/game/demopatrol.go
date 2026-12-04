package main

import (
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
)

// -demo-patrol (G14) registers itself here so main.go stays untouched: the
// flag hands its value straight to the client while flag.Parse runs.
func init() {
	flag.Func("demo-patrol", "with -screenshot: commander selected and patrolling a circle around itself, a second patrol circle held mid-drag beside it, command panel shown (G14); any non-empty value", func(s string) error {
		client.SetDemoPatrol(s)
		return nil
	})
}
