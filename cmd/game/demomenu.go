package main

import "flag"

// demoMenu shows the main menu in a screenshot (which normally skips it).
var demoMenu = flag.String("demo-menu", "", "with -screenshot: show the main menu ('main') or the setup screen ('setup'; 'setup-open' with the Home planet list open, 'setup-players' with four players and double metal, 'setup-slot' the same with player 4's list open, 'setup-metal' with the Starting metal list open)")
