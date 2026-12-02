// Command simbench runs the simulation headless for N ticks and prints stats.
package main

import (
	"flag"
	"fmt"
)

func main() {
	ticks := flag.Int("ticks", 6000, "number of ticks to simulate")
	flag.Parse()
	fmt.Printf("simbench: %d ticks (sim not wired up yet)\n", *ticks)
}
