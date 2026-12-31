package main

import "flag"

// demoMenu shows the main menu in a screenshot (which normally skips it).
var demoMenu = flag.String("demo-menu", "", "with -screenshot: show the main menu ('main'), Multiplayer ('online') or the setup screen ('setup'; 'setup-open' or 'setup-systems' with the Solar system list open, 'setup-players' with four players and double metal, 'setup-starts' four on six planets with several to start on, 'setup-eight' and 'setup-alone' with eight players on three and on eight teams and ten planets, 'setup-slot' four players with the last one's list open, 'setup-metal' and 'setup-rules' with those lists open), the lobby of a match with other people ('lobby', 'lobby-new', 'lobby-guest', 'lobby-rules', 'lobby-guest-rules'), the lists ('tutorial', 'saves'), the tutorial's offer ('main-new'), a lesson ('lesson'), the solar systems ('systems', 'systems-premade'), the war ('war', 'war-go', 'war-pick', 'war-won') or the designer ('designer', 'designer-moon', 'designer-close', 'designer-islands', 'designer-small', 'designer-ten', 'designer-unsaved')")
