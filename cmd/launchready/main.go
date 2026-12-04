package main

import (
	"fmt"
	"io"
	"os"
)

var version = "dev"

func run(args []string, out io.Writer) int {
	if len(args) == 1 && args[0] == "version" {
		_, _ = fmt.Fprintln(out, "launchready", version)
		return 0
	}
	_, _ = fmt.Fprintln(out, "usage: launchready version")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
