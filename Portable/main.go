//go:build !desktop

// Standalone CLI. No web server, desktop assets or browser dependency.
package main

import (
	"embed"
	"os"
)

//go:embed bundle/Builtins bundle/Web/catalog.json
var resources embed.FS

func main() {
	os.Exit(runCLI(os.Args[1:]))
}
