//go:build linux

package main

import (
	"fmt"
	"os"
	"syscall"
)

// A replacement symlink can have the same text as our original link.
func linkIdentity(_ string, info os.FileInfo) (string, error) {
	stat := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d:%d", stat.Dev, stat.Ino, info.ModTime().UnixNano()), nil
}
