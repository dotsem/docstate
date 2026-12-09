// Package cli wires flags to find, spec and render. It owns exit codes.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/dotsem/specs/internal/find"
	"github.com/dotsem/specs/internal/render"
	"github.com/dotsem/specs/internal/spec"
)

// Exit codes returned by Run.
const (
	ExitOK    = 0
	ExitLint  = 1
	ExitUsage = 2
)

// Run executes the specs command. cwd is where the spec directory lookup starts.
func Run(args []string, cwd string, stdout, stderr io.Writer) int {
	lint := len(args) > 0 && args[0] == "lint"
	if lint {
		args = args[1:]
	}

	fs := flag.NewFlagSet("specs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: specs [--status s] [--json] [--dir path]\n       specs lint [--dir path]")
		fs.PrintDefaults()
	}
	status := fs.String("status", "", "only specs whose status starts with this (case-insensitive)")
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	dirFlag := fs.String("dir", "", "spec directory, instead of searching upwards from here")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		return ExitUsage
	}
	if fs.NArg() > 0 {
		return fail(stderr, fmt.Errorf("unknown argument %q", fs.Arg(0)))
	}

	dir := *dirFlag
	if dir == "" {
		var err error
		if dir, err = find.Dir(cwd); err != nil {
			return fail(stderr, err)
		}
	}
	specs, invalid, err := find.Load(dir)
	if err != nil {
		return fail(stderr, err)
	}

	var out error
	code := ExitOK
	switch {
	case lint:
		// shortcut: lint ignores --status and --json, add them when someone needs filtered lint output
		problems := spec.Lint(specs, invalid)
		if len(problems) > 0 {
			code = ExitLint
		}
		out = render.Problems(stdout, problems)
	case *asJSON:
		out = render.JSON(stdout, withStatus(specs, *status))
	default:
		out = render.Table(stdout, withStatus(specs, *status))
	}
	if out != nil {
		return fail(stderr, out)
	}
	return code
}

// fail reports err on stderr. A failed write has nowhere left to be reported.
func fail(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintln(stderr, "specs:", err)
	return ExitUsage
}

// withStatus keeps specs whose status starts with prefix, ignoring case.
func withStatus(specs []spec.Spec, prefix string) []spec.Spec {
	if prefix == "" {
		return specs
	}
	var kept []spec.Spec
	for _, s := range specs {
		if strings.HasPrefix(strings.ToLower(s.Status), strings.ToLower(prefix)) {
			kept = append(kept, s)
		}
	}
	return kept
}
