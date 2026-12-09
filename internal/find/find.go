// Package find locates the spec directory and loads the specs in it.
package find

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/dotsem/specstate/internal/spec"
)

// TODO: find more elegant solution
// TODO: expand list if necessary
// layouts are the spec directories searched in each directory, in priority
// order. A bare "specs" or "spec" is also a common name for unrelated folders, so it only
// counts when it holds a numbered spec.
var layouts = []string{
	filepath.Join("docs", "specs"),
	"specs",
	filepath.Join("documents", "specs"),
	filepath.Join("doc", "specs"),
	// prefer 'specs' over 'spec'
	filepath.Join("docs", "spec"),
	filepath.Join("doc", "spec"),
	filepath.Join("documents", "spec"),
	"spec",
}

// Dir walks up from start until it finds a spec directory (see layouts).
func Dir(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", start, err)
	}
	for {
		for _, layout := range layouts {
			candidate := filepath.Join(dir, layout)
			if info, err := os.Stat(candidate); err != nil || !info.IsDir() {
				continue
			}
			if filepath.Base(layout) == layout && !hasNumberedSpec(candidate) {
				continue
			}
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no spec directory (docs/specs, documents/specs, ...) found above %s", start)
		}
		dir = parent
	}
}

func hasNumberedSpec(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		_, err := spec.Parse(e.Name(), "")
		return !e.IsDir() && err == nil
	})
}

// Load parses every .md file in dir, sorted by number. Files whose name is
// not NNN[NN]-slug.md are returned in invalid instead of failing the load.
func Load(dir string) (specs []spec.Spec, invalid []string, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", dir, err)
	}
	defer func() { _ = root.Close() }() // read-only handle, nothing to flush
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		content, err := root.ReadFile(e.Name())
		if err != nil {
			return nil, nil, fmt.Errorf("read spec: %w", err)
		}
		s, err := spec.Parse(e.Name(), string(content))
		if err != nil {
			invalid = append(invalid, e.Name())
			continue
		}
		specs = append(specs, s)
	}
	slices.SortFunc(specs, func(a, b spec.Spec) int {
		// the regex guarantees 3-5 digits, so Atoi cannot fail
		an, _ := strconv.Atoi(a.Number)
		bn, _ := strconv.Atoi(b.Number)
		return cmp.Or(cmp.Compare(an, bn), cmp.Compare(a.Number, b.Number), cmp.Compare(a.Slug, b.Slug))
	})
	return specs, invalid, nil
}
