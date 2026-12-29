package main

import (
	"flag"
	"fmt"
)

// windowSize opens the window at another size, for screenshots.
var windowSize = flag.String("window", "", "the window's size, such as 1920x1200 (default 1280x800, or the setting)")

func openSize() (w, h int32) {
	if n, _ := fmt.Sscanf(*windowSize, "%dx%d", &w, &h); n != 2 || w < 640 || h < 400 {
		return 1280, 800
	}
	return w, h
}
