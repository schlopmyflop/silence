package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/schlopmyflop/silence/internal/cli"
	"github.com/schlopmyflop/silence/internal/version"
)

var release string

func main() {
	info, _ := debug.ReadBuildInfo()

	deps := cli.Deps{
		Files:   os.DirFS("."),
		Version: version.Resolve(release, info),
	}

	if err := cli.Run(deps, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "silence:", err)
		os.Exit(1)
	}
}
