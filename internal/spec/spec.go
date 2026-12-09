// Package spec parses and lints the numbered design docs in docs/specs.
package spec

import (
	"fmt"
	"regexp"
	"strings"
)

// Spec is the metadata of one docs/specs/NNNN-slug.md file.
type Spec struct {
	Number       string   `json:"number"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	PR           []string `json:"pr,omitempty"`
	Depends      []string `json:"depends,omitempty"`
	Supersedes   []string `json:"supersedes,omitempty"`
	SupersededBy []string `json:"superseded_by,omitempty"`

	// problem is a header the file's format could not read. Parse does not fail
	// on it, so one bad file never hides the rest; Lint reports it.
	problem string
}

var (
	fileName = regexp.MustCompile(`^(\d{3,5})-(.+)\.md$`)
	heading  = regexp.MustCompile(`^#\s+\d+:\s*(.*)$`)
)

// Parse reads the metadata from a spec's file name and content. The first
// format (see formats) that claims the content reads the metadata. Only the
// header (everything before the first "## ") holds the title, so text in the
// body is ignored. A missing Status or a malformed header is not an error;
// Lint reports it. Only a bad file name is.
func Parse(name, content string) (Spec, error) {
	m := fileName.FindStringSubmatch(name)
	if m == nil {
		return Spec{}, fmt.Errorf("parse %q: want NNN[NN]-slug.md", name)
	}
	s := Spec{Number: m[1], Slug: m[2]}
	content = strings.ReplaceAll(content, "\r\n", "\n")

	for _, f := range formats {
		if !f.claims(content) {
			continue
		}
		if err := f.read(&s, content); err != nil {
			s.problem = err.Error()
		}
		break
	}
	for line := range strings.SplitSeq(content, "\n") {
		if strings.HasPrefix(line, "## ") {
			break
		}
		if t := heading.FindStringSubmatch(line); t != nil {
			s.Title = strings.TrimSpace(t[1])
			break
		}
	}
	return s, nil
}
