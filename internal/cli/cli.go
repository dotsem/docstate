// Package cli wires flags to find, spec and render. It owns exit codes.
package cli

import (
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"github.com/dotsem/specstate/internal/find"
	"github.com/dotsem/specstate/internal/render"
	"github.com/dotsem/specstate/internal/spec"
	"github.com/spf13/pflag"
)

// Exit codes returned by Run.
const (
	ExitOK    = 0
	ExitLint  = 1
	ExitUsage = 2
)

// Version is the release version, set at build time with -ldflags -X.
var Version = "dev"

// version prefers the ldflags value, then the module version that
// "go install …@vX.Y.Z" embeds, so both install paths report something real.
func version() string {
	if Version != "dev" {
		return Version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return Version
}

// Run executes the specstate command. cwd is where the spec directory lookup starts.
func Run(args []string, cwd string, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("specstate", pflag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: specstate [-s status] [--json] [--dir path]\n       specstate lint [--dir path]\n       specstate --version")
		_, _ = fmt.Fprint(stderr, fs.FlagUsages())
	}
	status := fs.StringP("status", "s", "", "only specs whose status starts with this (case-insensitive)")
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	showVersion := fs.Bool("version", false, "print the version and exit")
	dirFlag := fs.String("dir", "", "spec directory, instead of searching upwards from here")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return ExitOK
		}
		return ExitUsage
	}
	if *showVersion {
		_, err := fmt.Fprintf(stdout, "specstate %s\n", version())
		if err != nil {
			return fail(stderr, err)
		}
		return ExitOK
	}
	rest := fs.Args()
	lint := len(rest) > 0 && rest[0] == "lint"
	if lint {
		rest = rest[1:]
	}
	if len(rest) > 0 {
		return fail(stderr, fmt.Errorf("unknown argument %q", rest[0]))
	}

	return execute(options{lint: lint, asJSON: *asJSON, status: *status, dir: *dirFlag}, cwd, stdout, stderr)
}

// options are the parsed flags that decide what execute does.
type options struct {
	lint, asJSON bool
	status, dir  string
}

// execute loads the specs and writes the list or the lint problems.
func execute(o options, cwd string, stdout, stderr io.Writer) int {
	dir := o.dir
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
	case o.lint:
		// shortcut: lint ignores --status and --json, add them when someone needs filtered lint output
		problems := spec.Lint(specs, invalid)
		if len(problems) > 0 {
			code = ExitLint
		}
		out = render.Problems(stdout, problems)
	case o.asJSON:
		out = render.JSON(stdout, withStatus(specs, o.status))
	default:
		out = render.Table(stdout, withStatus(specs, o.status))
	}
	if out != nil {
		return fail(stderr, out)
	}
	return code
}

// fail reports err on stderr. A failed write has nowhere left to be reported.
func fail(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintln(stderr, "specstate:", err)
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
