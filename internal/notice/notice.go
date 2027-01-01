// Package notice tells the player something when the game has no window to say it in.
package notice

// Show puts text into a dialog of the system's own and waits until it is closed.
// Windows and Mac have one: a game started there with a click has no terminal, so
// nobody would see what it prints. Elsewhere it does nothing.
func Show(title, text string) { dialog(title, text) }
