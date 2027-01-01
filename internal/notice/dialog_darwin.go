package notice

import "os/exec"

func dialog(title, text string) {
	// The words go in as arguments, so that nothing in them is read as script.
	exec.Command("/usr/bin/osascript", "-e", "on run argv", "-e", "display alert (item 1 of argv) message (item 2 of argv) as critical", "-e", "end run", title, text).Run()
}
