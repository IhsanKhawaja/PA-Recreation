package main

import "flag"

// demoTour records the way from the main menu into a match.
var demoTour = flag.Bool("demo-tour", false, "with -record: go from the main menu into a match and its pause menu by itself, about 600 frames; with -demo-menu setup or lobby-new: set up a match there, about 900 frames")
