package cache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoreLoad(t *testing.T) {
	tests := []struct {
		name       string
		contents   string
		wantLength int
		wantError  string
	}{
		{
			name:       "valid cache",
			contents:   `{"projects":[{"path":"/tmp/project","title":"project"}]}`,
			wantLength: 1,
		},
		{
			name:      "malformed cache",
			contents:  `{`,
			wantError: "decode project cache",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "projects.json")
			require.NoError(t, os.WriteFile(path, []byte(test.contents), 0600))

			index, err := NewStore(path).Load()

			if test.wantError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), test.wantError)
				return
			}
			require.NoError(t, err)
			assert.Len(t, index.Projects, test.wantLength)
		})
	}
}

func TestStoreSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "projects.json")
	store := NewStore(path)
	input := Index{Projects: []Project{{
		Path:      "/tmp/project",
		Title:     "project",
		ScannedAt: time.Unix(1, 0).UTC(),
	}}}

	require.NoError(t, store.Save(input))
	loaded, err := store.Load()
	require.NoError(t, err)
	assert.Equal(t, input, loaded)

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestStoreLoadMissingFileReturnsEmptyIndex(t *testing.T) {
	index, err := NewStore(filepath.Join(t.TempDir(), "missing.json")).Load()

	require.NoError(t, err)
	assert.Empty(t, index.Projects)
}

func TestStoreSaveReplacesPreviousContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.json")
	store := NewStore(path)
	require.NoError(t, store.Save(Index{Projects: []Project{{Path: "/tmp/old"}}}))

	require.NoError(t, store.Save(Index{Projects: []Project{{Path: "/tmp/new"}}}))
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(contents), "/tmp/old")
	assert.Contains(t, string(contents), "/tmp/new")
}

func TestStoreLoadErrorIncludesPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.json")
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("x", 1)), 0600))

	_, err := NewStore(path).Load()

	require.Error(t, err)
	assert.Contains(t, err.Error(), path)
}
