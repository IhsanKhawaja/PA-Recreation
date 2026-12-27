package main

import "flag"

// demoMenu shows the main menu in a screenshot (which normally skips it):
// "main", "setup", or "setup-open" (setup with the World size dropdown open).
var demoMenu = flag.String("demo-menu", "", "with -screenshot: show the main menu ('main'), the setup screen ('setup') or setup with the World size dropdown open ('setup-open')")
