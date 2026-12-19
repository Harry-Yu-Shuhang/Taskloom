package main

import (
	"syscall"
	"unsafe"
)

func systemLanguages() []string {
	var buf [85]uint16
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return nil
	}
	return []string{syscall.UTF16ToString(buf[:])}
}
