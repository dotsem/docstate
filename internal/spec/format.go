package spec

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// format reads the metadata of one header layout. Parse gives a file to the
// first format that claims it, so claims must be strict: a format that claims
// a file owns its errors instead of passing the file on to the next one.
type format struct {
	claims func(content string) bool
	read   func(s *Spec, content string) error
}

// formats are tried in order. legacy claims everything, so it stays last.
var formats = []format{
	{claims: hasFrontmatter, read: readFrontmatter},
	{claims: func(string) bool { return true }, read: readLegacy},
}

func hasFrontmatter(content string) bool { return strings.HasPrefix(content, "---\n") }

// readFrontmatter reads the YAML block between the leading "---" lines.
func readFrontmatter(s *Spec, content string) error {
	// the added newline lets a closing "---" at the end of the file match too
	block, _, ok := strings.Cut(strings.TrimPrefix(content, "---")+"\n", "\n---\n")
	if !ok {
		return fmt.Errorf("invalid frontmatter: no closing ---")
	}
	var raw struct {
		Status       string   `yaml:"status"`
		PR           []string `yaml:"pr"`
		Depends      []string `yaml:"depends"`
		Supersedes   []string `yaml:"supersedes"`
		SupersededBy []string `yaml:"superseded_by"`
	}
	if err := yaml.Unmarshal([]byte(block), &raw); err != nil {
		return fmt.Errorf("invalid frontmatter: %w", err)
	}
	s.Status = raw.Status
	s.PR, s.Depends = nonEmpty(raw.PR), nonEmpty(raw.Depends)
	s.Supersedes, s.SupersededBy = nonEmpty(raw.Supersedes), nonEmpty(raw.SupersededBy)
	return nil
}

// readLegacy reads the "Status:" and "Supersedes:" lines of the header.
func readLegacy(s *Spec, content string) error {
	for line := range strings.SplitSeq(content, "\n") {
		if strings.HasPrefix(line, "## ") {
			break
		}
		if v, ok := strings.CutPrefix(line, "Status:"); ok && s.Status == "" {
			s.Status = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(line, "Supersedes:"); ok && s.Supersedes == nil {
			s.Supersedes = []string{strings.TrimSpace(v)}
		}
	}
	return nil
}

// nonEmpty turns an empty YAML list ("[]") into nil, like a missing key.
func nonEmpty(v []string) []string {
	if len(v) == 0 {
		return nil
	}
	return v
}
