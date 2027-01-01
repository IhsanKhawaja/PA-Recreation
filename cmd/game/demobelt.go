package main

import (
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
)

func init() {
	flag.Float64Var(&client.DemoBelt, "demo-belt", 0, "draw an asteroid belt this far from the sun, without one in the match, for screenshots and speed tests (the first planet is at 12000)")
}
