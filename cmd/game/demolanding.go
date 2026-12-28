package main

import "flag"

// landingFlag opens a game started without the menu with the landing phase
// (G12), as games from the setup screen do.
var landingFlag = flag.Bool("landing", false, "without the menu: choose where to land first (G12), as after Play")
