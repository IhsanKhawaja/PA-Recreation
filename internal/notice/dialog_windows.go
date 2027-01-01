package notice

import (
	"syscall"
	"unsafe"
)

const iconError = 0x10 // MB_ICONERROR, with one OK button

func dialog(title, text string) {
	t, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	s, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	box := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	if box.Find() != nil {
		return
	}
	box.Call(0, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(t)), iconError)
}
