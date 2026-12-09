package find

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func TestDir(t *testing.T) {
	t.Run("finds it from a nested directory", func(t *testing.T) {
		root := t.TempDir()
		want := filepath.Join(root, "docs", "specs")
		require.NoError(t, os.MkdirAll(want, 0o750))
		nested := filepath.Join(root, "a", "b")
		require.NoError(t, os.MkdirAll(nested, 0o750))

		got, err := Dir(nested)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("finds all possible layouts", func(t *testing.T) {
		for _, layout := range layouts {
			root := t.TempDir()
			want := filepath.Join(root, layout)
			write(t, filepath.Join(want, "0001-a.md"), "# 0001: A\n")

			got, err := Dir(root)
			require.NoError(t, err)
			assert.Equal(t, want, got, layout)
		}
	})

	t.Run("finds a root specs directory that holds numbered specs", func(t *testing.T) {
		root := t.TempDir()
		want := filepath.Join(root, "specs")
		write(t, filepath.Join(want, "0001-a.md"), "# 0001: A\n")

		got, err := Dir(root)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("skips a root specs directory without numbered specs", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "specs", "README.md"), "# readme\n")
		want := filepath.Join(root, "docs", "specs")
		require.NoError(t, os.MkdirAll(want, 0o750))
		nested := filepath.Join(root, "specs", "sub")
		require.NoError(t, os.MkdirAll(nested, 0o750))

		got, err := Dir(nested)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("docs/specs wins over the other layouts in the same directory", func(t *testing.T) {
		root := t.TempDir()
		want := filepath.Join(root, "docs", "specs")
		require.NoError(t, os.MkdirAll(want, 0o750))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "documents", "specs"), 0o750))
		write(t, filepath.Join(root, "specs", "0001-a.md"), "# 0001: A\n")

		got, err := Dir(root)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("errors when there is none", func(t *testing.T) {
		_, err := Dir(t.TempDir())
		assert.Error(t, err)
	})

	t.Run("a docs/specs file is not a directory", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "docs", "specs"), "x")
		_, err := Dir(root)
		assert.Error(t, err)
	})
}

func TestLoad(t *testing.T) {
	t.Run("sorts numerically, not lexically", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "100-b.md"), "# 100: B\nStatus: draft\n")
		write(t, filepath.Join(dir, "099-a.md"), "# 099: A\nStatus: done\n")
		write(t, filepath.Join(dir, "0002-c.md"), "# 0002: C\nStatus: draft\n")

		specs, invalid, err := Load(dir)
		require.NoError(t, err)
		assert.Empty(t, invalid)
		var got []string
		for _, s := range specs {
			got = append(got, s.Number)
		}
		assert.Equal(t, []string{"0002", "099", "100"}, got)
	})

	t.Run("reports misnamed md files and ignores the rest", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "0001-a.md"), "# 0001: A\nStatus: draft\n")
		write(t, filepath.Join(dir, "README.md"), "# readme\n")
		write(t, filepath.Join(dir, "notes.txt"), "x")
		require.NoError(t, os.Mkdir(filepath.Join(dir, "0002-dir.md"), 0o750))

		specs, invalid, err := Load(dir)
		require.NoError(t, err)
		assert.Len(t, specs, 1)
		assert.Equal(t, []string{"README.md"}, invalid)
	})

	t.Run("missing directory", func(t *testing.T) {
		_, _, err := Load(filepath.Join(t.TempDir(), "nope"))
		assert.Error(t, err)
	})
}
