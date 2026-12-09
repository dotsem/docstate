package render

import (
	"bytes"
	"testing"

	"github.com/dotsem/specstate/internal/spec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTable(t *testing.T) {
	t.Run("aligns columns", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, Table(&buf, []spec.Spec{
			{Number: "0001", Title: "First", Status: "done (#42)"},
			{Number: "0002", Title: "Second thing", Status: "draft"},
		}))
		assert.Equal(t, "done (#42)  0001  First\ndraft       0002  Second thing\n", buf.String())
	})

	t.Run("missing status shows a question mark", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, Table(&buf, []spec.Spec{{Number: "0001", Title: "First"}}))
		assert.Equal(t, "?  0001  First\n", buf.String())
	})

	t.Run("empty prints nothing", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, Table(&buf, nil))
		assert.Empty(t, buf.String())
	})
}

func TestJSON(t *testing.T) {
	t.Run("array with supersedes only when set", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, JSON(&buf, []spec.Spec{
			{Number: "0001", Slug: "a", Title: "A", Status: "done"},
			{Number: "0002", Slug: "b", Title: "B", Status: "draft", Supersedes: []string{"0001"}},
		}))
		want := `[
  {
    "number": "0001",
    "slug": "a",
    "title": "A",
    "status": "done"
  },
  {
    "number": "0002",
    "slug": "b",
    "title": "B",
    "status": "draft",
    "supersedes": [
      "0001"
    ]
  }
]
`
		assert.Equal(t, want, buf.String())
	})

	t.Run("empty is [] not null", func(t *testing.T) {
		var buf bytes.Buffer
		require.NoError(t, JSON(&buf, nil))
		assert.Equal(t, "[]\n", buf.String())
	})
}

func TestProblems(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, Problems(&buf, []spec.Problem{
		{File: "0001-a.md", Message: "missing Status"},
		{File: "README.md", Message: "name is not NNN[NN]-slug.md"},
	}))
	assert.Equal(t, "0001-a.md: missing Status\nREADME.md: name is not NNN[NN]-slug.md\n", buf.String())
}
