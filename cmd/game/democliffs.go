package main

import "flag"

// flatTerrain turns off T2's plateaus, ravines and cliffs, for before/after
// screenshots (-flat -screenshot before.png).
var flatTerrain = flag.Bool("flat", false, "no plateaus, ravines or cliffs (T2; for before/after screenshots)")

// demoFreq sets the home planet's geodesic frequency when the game starts
// without the setup screen (screenshots, frame-time runs at the 45/64/80 sizes).
var demoFreq = flag.Int("freq", 0, "home planet geodesic frequency without the setup screen (0 = default 45; setup sizes are 45/64/80)")
