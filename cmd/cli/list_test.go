package cli

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/lian-rr/rex-sessionizer/internal/cache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListProjects(t *testing.T) {
	tests := []struct {
		name      string
		index     cache.Index
		want      string
		wantError string
	}{
		{
			name: "lists absolute paths",
			index: cache.Index{Projects: []cache.Project{
				{Path: "/tmp/one"},
				{Path: "/tmp/two with spaces"},
			}},
			want: "/tmp/one\n/tmp/two with spaces\n",
		},
		{
			name:      "empty cache",
			wantError: "project cache is empty; run res scan first",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := cache.NewStore(filepath.Join(t.TempDir(), "projects.json"))
			if test.index.Projects != nil {
				require.NoError(t, store.Save(test.index))
			}
			var output bytes.Buffer

			err := listProjects(store, &output)

			if test.wantError != "" {
				require.Error(t, err)
				assert.EqualError(t, err, test.wantError)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.want, output.String())
		})
	}
}
