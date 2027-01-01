//go:build !windows && !darwin

package notice

func dialog(title, text string) {}
