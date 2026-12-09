// Package spec parses and lints the numbered design docs in docs/specs.
package spec

import (
	"fmt"
	"regexp"
	"strings"
)

// Spec is the metadata of one docs/specs/NNNN-slug.md file.
type Spec struct {
	Number     string `json:"number"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Supersedes string `json:"supersedes,omitempty"`
}

var (
	fileName = regexp.MustCompile(`^(\d{3,5})-(.+)\.md$`)
	heading  = regexp.MustCompile(`^#\s+\d+:\s*(.*)$`)
)

// Parse reads the metadata from a spec's file name and content. Only the
// header (everything before the first "## ") is scanned, so a "Status:" line
// in the body is ignored. A missing Status is not an error; Lint reports it.
func Parse(name, content string) (Spec, error) {
	m := fileName.FindStringSubmatch(name)
	if m == nil {
		return Spec{}, fmt.Errorf("parse %q: want NNN[NN]-slug.md", name)
	}
	s := Spec{Number: m[1], Slug: m[2]}

	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "## ") {
			break
		}
		if t := heading.FindStringSubmatch(line); t != nil && s.Title == "" {
			s.Title = strings.TrimSpace(t[1])
		}
		if v, ok := strings.CutPrefix(line, "Status:"); ok && s.Status == "" {
			s.Status = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(line, "Supersedes:"); ok && s.Supersedes == "" {
			s.Supersedes = strings.TrimSpace(v)
		}
	}
	return s, nil
}
