package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixture writes files (name -> content) into <root>/docs/specs and returns root.
func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "docs", "specs")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	for name, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	return root
}

func run(t *testing.T, cwd string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Run(args, cwd, &out, &errb)
	return code, out.String(), errb.String()
}

var sample = map[string]string{
	"0001-first.md":  "# 0001: First\nStatus: done (#42)\n",
	"0002-second.md": "# 0002: Second\nStatus: draft\n",
}

func TestList(t *testing.T) {
	t.Run("table", func(t *testing.T) {
		code, out, _ := run(t, fixture(t, sample))
		assert.Equal(t, ExitOK, code)
		assert.Equal(t, "done (#42)  0001  First\ndraft       0002  Second\n", out)
	})

	t.Run("status filter is a case-insensitive prefix match", func(t *testing.T) {
		root := fixture(t, sample)
		_, out, _ := run(t, root, "--status", "DONE")
		assert.Equal(t, "done (#42)  0001  First\n", out)
	})

	t.Run("short status flag", func(t *testing.T) {
		_, out, _ := run(t, fixture(t, sample), "-s", "draft")
		assert.Equal(t, "draft  0002  Second\n", out)
	})

	t.Run("old and new header formats in one directory", func(t *testing.T) {
		root := fixture(t, map[string]string{
			"0001-old.md": "# 0001: Old\nStatus: done (#42)\n",
			"0002-new.md": "---\nstatus: draft\npr: []\n---\n\n# 0002: New\n",
		})
		_, out, _ := run(t, root)
		assert.Equal(t, "done (#42)  0001  Old\ndraft       0002  New\n", out)
	})

	t.Run("json", func(t *testing.T) {
		_, out, _ := run(t, fixture(t, sample), "--json", "--status", "draft")
		assert.Contains(t, out, `"number": "0002"`)
		assert.NotContains(t, out, `"0001"`)
	})

	t.Run("misnamed files do not break the list", func(t *testing.T) {
		root := fixture(t, map[string]string{"0001-a.md": "# 0001: A\nStatus: draft\n", "README.md": "# hi\n"})
		code, out, _ := run(t, root)
		assert.Equal(t, ExitOK, code)
		assert.Equal(t, "draft  0001  A\n", out)
	})

	t.Run("works from a nested directory", func(t *testing.T) {
		root := fixture(t, sample)
		nested := filepath.Join(root, "a", "b")
		require.NoError(t, os.MkdirAll(nested, 0o750))
		code, _, _ := run(t, nested)
		assert.Equal(t, ExitOK, code)
	})

	t.Run("dir flag skips the lookup", func(t *testing.T) {
		root := fixture(t, sample)
		code, out, _ := run(t, t.TempDir(), "--dir", filepath.Join(root, "docs", "specs"))
		assert.Equal(t, ExitOK, code)
		assert.Contains(t, out, "0001")
	})
}

func TestLint(t *testing.T) {
	t.Run("clean exits 0 and prints nothing", func(t *testing.T) {
		code, out, _ := run(t, fixture(t, sample), "lint")
		assert.Equal(t, ExitOK, code)
		assert.Empty(t, out)
	})

	t.Run("problems exit 1", func(t *testing.T) {
		root := fixture(t, map[string]string{"0001-a.md": "# 0001: A\n", "README.md": "# hi\n"})
		code, out, _ := run(t, root, "lint")
		assert.Equal(t, ExitLint, code)
		assert.Equal(t, "0001-a.md: missing Status\nREADME.md: name is not NNN[NN]-slug.md\n", out)
	})

	t.Run("broken frontmatter exits 1", func(t *testing.T) {
		root := fixture(t, map[string]string{"0001-a.md": "---\nstatus: draft\n\n# 0001: A\n"})
		code, out, _ := run(t, root, "lint")
		assert.Equal(t, ExitLint, code)
		assert.Contains(t, out, "0001-a.md: invalid frontmatter")
	})

	t.Run("dir flag works after the subcommand", func(t *testing.T) {
		root := fixture(t, sample)
		code, _, _ := run(t, t.TempDir(), "lint", "--dir", filepath.Join(root, "docs", "specs"))
		assert.Equal(t, ExitOK, code)
	})

	t.Run("dir flag works before the subcommand", func(t *testing.T) {
		root := fixture(t, map[string]string{"0001-a.md": "# 0001: A\n"})
		code, out, _ := run(t, t.TempDir(), "--dir", filepath.Join(root, "docs", "specs"), "lint")
		assert.Equal(t, ExitLint, code)
		assert.Equal(t, "0001-a.md: missing Status\n", out)
	})
}

func TestVersion(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })
	Version = "1.2.3"

	t.Run("prints the version without needing a spec directory", func(t *testing.T) {
		code, out, _ := run(t, t.TempDir(), "--version")
		assert.Equal(t, ExitOK, code)
		assert.Equal(t, "specstate 1.2.3\n", out)
	})

	t.Run("falls back to dev when nothing is known", func(t *testing.T) {
		Version = "dev"
		_, out, _ := run(t, t.TempDir(), "--version")
		assert.Equal(t, "specstate dev\n", out)
	})
}

func TestUsageErrors(t *testing.T) {
	t.Run("no spec directory", func(t *testing.T) {
		code, out, errOut := run(t, t.TempDir())
		assert.Equal(t, ExitUsage, code)
		assert.Empty(t, out)
		assert.Contains(t, errOut, "no spec directory")
	})

	t.Run("unknown subcommand", func(t *testing.T) {
		code, _, errOut := run(t, fixture(t, sample), "frobnicate")
		assert.Equal(t, ExitUsage, code)
		assert.Contains(t, errOut, "frobnicate")
	})

	t.Run("unknown flag", func(t *testing.T) {
		code, _, _ := run(t, fixture(t, sample), "--nope")
		assert.Equal(t, ExitUsage, code)
	})
}
