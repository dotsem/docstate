// Command specs lists and lints the numbered design docs of a repo.
package main

import (
	"fmt"
	"os"

	"github.com/dotsem/docstate/internal/cli"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "specs:", err)
		os.Exit(cli.ExitUsage)
	}
	os.Exit(cli.Run(os.Args[1:], cwd, os.Stdout, os.Stderr))
}
