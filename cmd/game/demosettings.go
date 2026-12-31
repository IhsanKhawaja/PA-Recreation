package main

import "flag"

// settingsTour times the settings (internal/client/settingstour.go).
var settingsTour = flag.Bool("settings-tour", false, "go through the settings by itself, print the slowest frame at each stop and quit; on the main menu, or with -horde or -demo-match in a match")
