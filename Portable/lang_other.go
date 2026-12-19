//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func systemLanguages() []string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		if v := os.Getenv(key); v != "" && languageCode(v) != "c" && languageCode(v) != "posix" {
			return strings.Split(v, ":")
		}
	}
	// Agent shells on macOS often export C.UTF-8 regardless of the user's UI language.
	if runtime.GOOS == "darwin" {
		if data, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output(); err == nil {
			return strings.FieldsFunc(string(data), func(r rune) bool { return strings.ContainsRune("(),\" \r\n\t", r) })
		}
	}
	return nil
}
