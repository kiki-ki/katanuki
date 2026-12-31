package main

import (
	"os"
	"runtime/debug"
	"strings"

	"github.com/kiki-ki/katanuki/internal/cli"
)

var version = "dev"

func main() {
	if info, ok := debug.ReadBuildInfo(); ok && version == "dev" && strings.HasPrefix(info.Main.Version, "v") {
		version = info.Main.Version[len("v"):]
	}
	os.Exit(cli.Run(os.Args[1:], version, os.Stdin, os.Stdout, os.Stderr))
}
