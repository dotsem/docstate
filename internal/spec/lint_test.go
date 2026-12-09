package spec

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLint(t *testing.T) {
	ok := func(num, slug string) Spec { return Spec{Number: num, Slug: slug, Title: slug, Status: "draft"} }

	t.Run("clean set has no problems", func(t *testing.T) {
		assert.Empty(t, Lint([]Spec{ok("0001", "a"), ok("0002", "b")}, nil))
	})

	t.Run("missing status", func(t *testing.T) {
		s := ok("0001", "a")
		s.Status = ""
		assert.Equal(t, []Problem{{File: "0001-a.md", Message: "missing Status"}}, Lint([]Spec{s}, nil))
	})

	t.Run("duplicate number is reported on the later file", func(t *testing.T) {
		got := Lint([]Spec{ok("0001", "a"), ok("0001", "b")}, nil)
		assert.Equal(t, []Problem{{File: "0001-b.md", Message: "duplicate number 0001, also 0001-a.md"}}, got)
	})

	t.Run("dangling supersedes", func(t *testing.T) {
		s := ok("0002", "b")
		s.Supersedes = []string{"0009"}
		got := Lint([]Spec{ok("0001", "a"), s}, nil)
		assert.Equal(t, []Problem{{File: "0002-b.md", Message: "Supersedes 0009 does not exist"}}, got)
	})

	t.Run("supersedes an existing spec", func(t *testing.T) {
		s := ok("0002", "b")
		s.Supersedes = []string{"0001"}
		assert.Empty(t, Lint([]Spec{ok("0001", "a"), s}, nil))
	})

	t.Run("dangling depends and superseded_by", func(t *testing.T) {
		s := ok("0002", "b")
		s.Depends = []string{"0001", "0008"}
		s.SupersededBy = []string{"0009"}
		got := Lint([]Spec{ok("0001", "a"), s}, nil)
		assert.Equal(t, []Problem{
			{File: "0002-b.md", Message: "Depends 0008 does not exist"},
			{File: "0002-b.md", Message: "SupersededBy 0009 does not exist"},
		}, got)
	})

	t.Run("a header problem replaces the missing Status report", func(t *testing.T) {
		s := Spec{Number: "0001", Slug: "a", problem: "invalid frontmatter: unclosed"}
		assert.Equal(t, []Problem{{File: "0001-a.md", Message: "invalid frontmatter: unclosed"}}, Lint([]Spec{s}, nil))
	})

	t.Run("misnamed files", func(t *testing.T) {
		got := Lint(nil, []string{"README.md"})
		assert.Equal(t, []Problem{{File: "README.md", Message: "name is not NNN[NN]-slug.md"}}, got)
	})

	t.Run("problems keep spec order, then misnamed files", func(t *testing.T) {
		a, b := ok("0001", "a"), ok("0002", "b")
		a.Status, b.Status = "", ""
		got := Lint([]Spec{a, b}, []string{"x.md"})
		assert.Equal(t, []string{"0001-a.md", "0002-b.md", "x.md"}, []string{got[0].File, got[1].File, got[2].File})
	})
}
