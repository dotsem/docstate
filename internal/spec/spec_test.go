package spec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		got, err := Parse("0004-foo-bar.md", "# 0004: Foo bar\nStatus: draft\n\n## Why\n")
		require.NoError(t, err)
		assert.Equal(t, Spec{Number: "0004", Slug: "foo-bar", Title: "Foo bar", Status: "draft"}, got)
	})

	t.Run("status keeps the PR suffix", func(t *testing.T) {
		got, err := Parse("0001-x.md", "# 0001: X\nStatus: done (#42)\n")
		require.NoError(t, err)
		assert.Equal(t, "done (#42)", got.Status)
	})

	t.Run("supersedes", func(t *testing.T) {
		got, err := Parse("0005-x.md", "# 0005: X\nStatus: draft\nSupersedes: 0003\n")
		require.NoError(t, err)
		assert.Equal(t, []string{"0003"}, got.Supersedes)
	})

	t.Run("crlf line endings", func(t *testing.T) {
		got, err := Parse("0002-x.md", "# 0002: X\r\nStatus: approved\r\n\r\n## Why\r\n")
		require.NoError(t, err)
		assert.Equal(t, "approved", got.Status)
		assert.Equal(t, "X", got.Title)
	})

	t.Run("status in the body is ignored", func(t *testing.T) {
		got, err := Parse("0006-x.md", "# 0006: X\n\n## Why\nStatus: done\n")
		require.NoError(t, err)
		assert.Empty(t, got.Status)
	})

	t.Run("missing status is not an error", func(t *testing.T) {
		got, err := Parse("0007-x.md", "# 0007: X\n")
		require.NoError(t, err)
		assert.Empty(t, got.Status)
	})

	t.Run("three to five digit numbers", func(t *testing.T) {
		for _, num := range []string{"004", "0004", "00004"} {
			got, err := Parse(num+"-foo.md", "# "+num+": Foo\nStatus: draft\n")
			require.NoError(t, err, num)
			assert.Equal(t, Spec{Number: num, Slug: "foo", Title: "Foo", Status: "draft"}, got)
		}
	})

	t.Run("bad filename", func(t *testing.T) {
		for _, name := range []string{"notes.md", "12-x.md", "000001-x.md", "0001.md", "0001-x.txt"} {
			_, err := Parse(name, "# 0001: X\nStatus: draft\n")
			assert.Error(t, err, name)
		}
	})
}

func TestParseFrontmatter(t *testing.T) {
	const header = "---\nstatus: done\npr: [166, 167]\ndepends: [0010]\nsupersedes: []\nsuperseded_by: [0012]\n---\n\n# 0011: Add and create more\n\n## Why\n"

	t.Run("reads every field", func(t *testing.T) {
		got, err := Parse("0011-x.md", header)
		require.NoError(t, err)
		want := Spec{
			Number: "0011", Slug: "x", Title: "Add and create more", Status: "done",
			PR: []string{"166", "167"}, Depends: []string{"0010"}, SupersededBy: []string{"0012"},
		}
		assert.Equal(t, want, got)
	})

	t.Run("unquoted numbers keep their leading zeros", func(t *testing.T) {
		got, err := Parse("0011-x.md", header)
		require.NoError(t, err)
		assert.Equal(t, []string{"0010"}, got.Depends)
	})

	t.Run("crlf line endings", func(t *testing.T) {
		got, err := Parse("0011-x.md", strings.ReplaceAll(header, "\n", "\r\n"))
		require.NoError(t, err)
		assert.Equal(t, "done", got.Status)
		assert.Equal(t, "Add and create more", got.Title)
	})

	t.Run("a Status line in the body does not override the frontmatter", func(t *testing.T) {
		got, err := Parse("0011-x.md", "---\nstatus: draft\n---\n\n# 0011: X\nStatus: done\n")
		require.NoError(t, err)
		assert.Equal(t, "draft", got.Status)
	})

	t.Run("unclosed block is reported, not guessed", func(t *testing.T) {
		got, err := Parse("0011-x.md", "---\nstatus: draft\n\n# 0011: X\n")
		require.NoError(t, err)
		assert.Contains(t, got.problem, "frontmatter")
		assert.Empty(t, got.Status)
	})

	t.Run("invalid yaml is reported", func(t *testing.T) {
		got, err := Parse("0011-x.md", "---\nstatus: [\n---\n\n# 0011: X\n")
		require.NoError(t, err)
		assert.Contains(t, got.problem, "frontmatter")
	})

	t.Run("old and new format side by side", func(t *testing.T) {
		old, err := Parse("0001-x.md", "# 0001: X\nStatus: done (#42)\n")
		require.NoError(t, err)
		cur, err := Parse("0002-x.md", "---\nstatus: done\n---\n\n# 0002: X\n")
		require.NoError(t, err)
		assert.Equal(t, []string{"done (#42)", "done"}, []string{old.Status, cur.Status})
	})
}
